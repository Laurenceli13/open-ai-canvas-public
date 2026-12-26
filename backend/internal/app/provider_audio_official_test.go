package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"yingce/backend/internal/model"
)

func TestRunTencentTTSTaskUsesTC3AndDecodesAudio(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "1")
	audio := []byte{0xff, 0xfb, 0x90, 0x64, 0x00, 0x00}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" || request.Header.Get("X-TC-Action") != "TextToVoice" || !strings.HasPrefix(request.Header.Get("Authorization"), "TC3-HMAC-SHA256 ") {
			t.Fatalf("unexpected request path/headers: %s %#v", request.URL.Path, request.Header)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["Text"] != "你好" || body["VoiceType"] != float64(101001) || body["Codec"] != "mp3" {
			t.Fatalf("request body = %#v", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"Response":{"Audio":"` + base64.StdEncoding.EncodeToString(audio) + `","RequestId":"req-1"}}`))
	}))
	defer server.Close()

	result, err := runTencentTTSTask(context.Background(), canvasGenerationInput{
		Mode:   "audio",
		Prompt: "你好",
		Config: providerConfig{
			BaseURL:       server.URL,
			APIKey:        "secret-id",
			SecretKey:     "secret-key",
			InterfaceType: string(model.ChannelInterfaceTencentTTS),
			Model:         "tencent-tts",
			AudioVoice:    "tencent:101001",
			AudioFormat:   "mp3",
			AudioSpeed:    "1",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	audioResult, ok := result["audio"].(map[string]interface{})
	if !ok || !strings.HasPrefix(audioResult["dataUrl"].(string), "data:audio/") {
		t.Fatalf("result = %#v", result)
	}
}

func TestAliyunCosyVoiceURLUsesWorkspaceHeader(t *testing.T) {
	raw, err := aliyunCosyVoiceURL(providerConfig{
		BaseURL: "https://cn-beijing.maas.aliyuncs.com",
		Headers: []OutboundHeader{{Name: "X-DashScope-WorkSpace", Value: "workspace-1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if raw != "wss://workspace-1.cn-beijing.maas.aliyuncs.com/api-ws/v1/inference" {
		t.Fatalf("url = %q", raw)
	}
	if _, err := aliyunCosyVoiceURL(providerConfig{BaseURL: "https://cn-beijing.maas.aliyuncs.com"}); err == nil {
		t.Fatal("expected missing workspace error")
	}
	raw, err = aliyunCosyVoiceURL(providerConfig{
		BaseURL: "https://ap-southeast-1.maas.aliyuncs.com",
		Headers: []OutboundHeader{{Name: "X-DashScope-WorkSpace", Value: "workspace-sg"}},
	})
	if err != nil || raw != "wss://workspace-sg.ap-southeast-1.maas.aliyuncs.com/api-ws/v1/inference" {
		t.Fatalf("singapore url = %q, err = %v", raw, err)
	}
}

func TestAliyunDefaultVoiceFollowsSelectedModel(t *testing.T) {
	if got := aliyunDefaultVoice("cosyvoice-v2"); got == "longanyang" || got == "" {
		t.Fatalf("v2 default voice = %q", got)
	}
	if got := aliyunDefaultVoice("cosyvoice-v3-flash"); got != "longanyang" {
		t.Fatalf("v3-flash default voice = %q", got)
	}
}

func TestTencentTTSTextLimit(t *testing.T) {
	if !tencentTTSTextWithinLimit(strings.Repeat("中", 150)) {
		t.Fatal("150 Chinese characters should be accepted")
	}
	if tencentTTSTextWithinLimit(strings.Repeat("中", 151)) {
		t.Fatal("151 Chinese characters should be rejected")
	}
	if !tencentTTSTextWithinLimit(strings.Repeat("a", 500)) {
		t.Fatal("500 ASCII letters should be accepted")
	}
	if tencentTTSTextWithinLimit(strings.Repeat("a", 501)) {
		t.Fatal("501 ASCII letters should be rejected")
	}
}

func TestSplitTencentTTSTextKeepsProviderLimitAndBoundaries(t *testing.T) {
	long := strings.Repeat("这是第一句。", 35)
	chunks := splitTencentTTSText(long)
	if len(chunks) < 2 {
		t.Fatalf("chunks = %d", len(chunks))
	}
	joined := strings.Join(chunks, "")
	if joined != strings.TrimSpace(long) {
		t.Fatal("chunking dropped or reordered text")
	}
	for _, chunk := range chunks {
		if !tencentTTSTextWithinLimit(chunk) {
			t.Fatalf("chunk exceeds provider limit: %q", chunk)
		}
	}
	english := splitTencentTTSText(strings.Repeat("a", 501))
	if len(english) != 2 {
		t.Fatalf("501 ASCII letters chunks = %d, want 2", len(english))
	}
}

func TestTencentTTSSessionIDStaysStableForResumeAndChunks(t *testing.T) {
	if got := tencentTTSSessionID("resume-1", 0); got != "resume-1" {
		t.Fatalf("first session ID = %q", got)
	}
	if got := tencentTTSSessionID("resume-1", 1); got != "resume-1-002" {
		t.Fatalf("second session ID = %q", got)
	}
}

func TestRunTencentTTSTaskSplitsAndMergesLongText(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	allowLoopbackProviderTest(t)
	audio, err := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "0.2", "-c:a", "libmp3lame", "-b:a", "32k", "-f", "mp3", "pipe:1").Output()
	if err != nil || len(audio) == 0 {
		t.Fatalf("generate test mp3: %v", err)
	}
	sessionIDs := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		sessionIDs = append(sessionIDs, strings.TrimSpace(body["SessionId"].(string)))
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"Response":{"Audio":"` + base64.StdEncoding.EncodeToString(audio) + `","RequestId":"req-1"}}`))
	}))
	defer server.Close()

	result, err := runTencentTTSTask(context.Background(), canvasGenerationInput{
		Mode:   "audio",
		Prompt: strings.Repeat("中", 151),
		Config: providerConfig{
			BaseURL: server.URL, APIKey: "secret-id", SecretKey: "secret-key",
			InterfaceType: string(model.ChannelInterfaceTencentTTS), Model: "tencent-tts",
			AudioVoice: "tencent:101001", AudioFormat: "mp3", AudioSpeed: "1",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(sessionIDs) != 2 || sessionIDs[1] != sessionIDs[0]+"-002" {
		t.Fatalf("session IDs = %#v, want stable base and -002 suffix", sessionIDs)
	}
	if result["segments"] != 2 {
		t.Fatalf("segments = %#v", result["segments"])
	}
}

func TestOfficialTextTTSRejectsReferenceAudio(t *testing.T) {
	for _, interfaceType := range []model.ChannelInterfaceType{model.ChannelInterfaceTencentTTS, model.ChannelInterfaceAliyunCosyVoice} {
		_, err := runAudioTask(context.Background(), canvasGenerationInput{
			Mode:            "audio",
			Prompt:          "你好",
			ReferenceAudios: []providerMedia{{URL: "https://example.com/reference.mp3"}},
			Config:          providerConfig{InterfaceType: string(interfaceType)},
		})
		if err == nil || !strings.Contains(err.Error(), "不支持参考音频") {
			t.Fatalf("%s reference audio error = %v", interfaceType, err)
		}
	}
}

func TestOfficialTextTTSRejectsRawPCM(t *testing.T) {
	if _, err := normalizePlatformAudioFormat("pcm"); err == nil {
		t.Fatal("raw PCM should be rejected until duration billing can verify it")
	}
	if format, err := normalizePlatformAudioFormat(""); err != nil || format != "mp3" {
		t.Fatalf("default format = %q, err = %v", format, err)
	}
}

func TestRunAliyunCosyVoiceTaskStreamsProtocol(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "1")
	audio := []byte{0xff, 0xfb, 0x90, 0x64, 0x00, 0x00}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		conn, err := websocket.Accept(writer, request, nil)
		if err != nil {
			t.Errorf("accept websocket: %v", err)
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		defer cancel()
		_, runPayload, err := conn.Read(ctx)
		if err != nil {
			t.Errorf("read run-task: %v", err)
			return
		}
		var runTask struct {
			Header struct {
				Action string `json:"action"`
				TaskID string `json:"task_id"`
			} `json:"header"`
			Payload struct {
				Parameters struct {
					Voice  string `json:"voice"`
					Format string `json:"format"`
				} `json:"parameters"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(runPayload, &runTask); err != nil {
			t.Errorf("decode run-task: %v", err)
			return
		}
		if runTask.Header.Action != "run-task" || runTask.Header.TaskID == "" || runTask.Payload.Parameters.Voice != "longanyang" || runTask.Payload.Parameters.Format != "mp3" {
			t.Errorf("run-task = %#v", runTask)
			return
		}
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-started"}}`))
		_, continuePayload, err := conn.Read(ctx)
		if err != nil {
			t.Errorf("read continue-task: %v", err)
			return
		}
		var continueTask struct {
			Header struct {
				Action string `json:"action"`
			} `json:"header"`
			Payload struct {
				Input struct {
					Text string `json:"text"`
				} `json:"input"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(continuePayload, &continueTask); err != nil {
			t.Errorf("decode continue-task: %v", err)
			return
		}
		if continueTask.Header.Action != "continue-task" || continueTask.Payload.Input.Text != "你好" {
			t.Errorf("continue-task = %#v", continueTask)
			return
		}
		_, finishPayload, err := conn.Read(ctx)
		if err != nil {
			t.Errorf("read finish-task: %v", err)
			return
		}
		var finishTask struct {
			Header struct {
				Action string `json:"action"`
			} `json:"header"`
		}
		if err := json.Unmarshal(finishPayload, &finishTask); err != nil || finishTask.Header.Action != "finish-task" {
			t.Errorf("finish-task = %s, err = %v", finishPayload, err)
			return
		}
		_ = conn.Write(ctx, websocket.MessageBinary, audio)
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-finished"}}`))
	}))
	defer server.Close()

	result, err := runAliyunCosyVoiceTask(context.Background(), canvasGenerationInput{
		Mode:   "audio",
		Prompt: "你好",
		Config: providerConfig{
			BaseURL:       server.URL,
			APIKey:        "dashscope-key",
			InterfaceType: string(model.ChannelInterfaceAliyunCosyVoice),
			Model:         "cosyvoice-v3-flash",
			AudioVoice:    "aliyun:longanyang",
			AudioFormat:   "mp3",
			AudioSpeed:    "1",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	audioResult, ok := result["audio"].(map[string]interface{})
	if !ok || !strings.HasPrefix(audioResult["dataUrl"].(string), "data:audio/") {
		t.Fatalf("result = %#v", result)
	}
}

func TestRunAliyunCosyVoiceTaskReadsPayloadError(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "1")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		conn, err := websocket.Accept(writer, request, nil)
		if err != nil {
			t.Errorf("accept websocket: %v", err)
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		defer cancel()
		if _, _, err := conn.Read(ctx); err != nil {
			t.Errorf("read run-task: %v", err)
			return
		}
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-failed"},"payload":{"code":"InvalidParameter","message":"音色不存在"}}`))
	}))
	defer server.Close()

	_, err := runAliyunCosyVoiceTask(context.Background(), canvasGenerationInput{
		Mode:   "audio",
		Prompt: "你好",
		Config: providerConfig{
			BaseURL:       server.URL,
			APIKey:        "dashscope-key",
			InterfaceType: string(model.ChannelInterfaceAliyunCosyVoice),
			Model:         "cosyvoice-v3-flash",
			AudioVoice:    "aliyun:longanyang",
			AudioFormat:   "mp3",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "音色不存在") {
		t.Fatalf("error = %v", err)
	}
}
