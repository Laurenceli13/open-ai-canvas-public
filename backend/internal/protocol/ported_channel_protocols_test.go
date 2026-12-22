package protocol

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestOfficialMuse2APIImageTextAndEdit(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-image.yingce-plugin", "muse2api-image")

	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "muse-image",
		Prompt:      "product photo",
		AspectRatio: "16:9",
		ImageCount:  1,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if create.Path != "/v1/images/generations" {
		t.Fatalf("text-to-image path = %q", create.Path)
	}
	body := manifestTestBody(t, create)
	if body["model"] != "muse-image" || body["size"] != "16:9" || body["n"] != float64(1) {
		t.Fatalf("text-to-image body = %#v", body)
	}

	edit, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityImage,
		Model:      "muse-image",
		Prompt:     "keep the product shape",
		Images:     []MediaReference{{URL: "https://cdn.example/product.png"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if edit.Path != "/v1/images/edits" {
		t.Fatalf("edit path = %q", edit.Path)
	}
	editBody := manifestTestBody(t, edit)
	images, ok := editBody["images"].([]any)
	if !ok || len(images) != 1 {
		t.Fatalf("edit images = %#v", editBody["images"])
	}

	result, err := adapter.ParseCreate(context.Background(), []byte(`{"data":[{"url":"https://cdn.example/result.webp"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != StatusSucceeded || result.Result == nil || len(result.Result.Images) != 1 || result.Result.Images[0].URL != "https://cdn.example/result.webp" {
		t.Fatalf("result = %#v", result)
	}
	empty, err := adapter.ParseCreate(context.Background(), []byte(`{"data":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if empty.Status != StatusFailed || !strings.Contains(empty.Message, "没有返回图片") {
		t.Fatalf("empty result = %#v", empty)
	}
}

func TestOfficialChatGPT2APIImageFormatsAndGIFParameters(t *testing.T) {
	adapter := officialPackageAdapter(t, "chatgpt2api-image.yingce-plugin", "chatgpt2api-image")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "gpt-image-2.6",
		Prompt:      "loop a turtle swimming",
		AspectRatio: "1024x1024",
		ImageParameters: map[string]any{
			"outputFormat":    "gif",
			"frameCount":      8,
			"frameDurationMs": 120,
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["output_format"] != "gif" || body["frame_count"] != float64(8) || body["frame_duration_ms"] != float64(120) {
		t.Fatalf("GIF body = %#v", body)
	}

	svg, err := adapter.ParseCreate(context.Background(), []byte(`{"data":[{"b64_json":"PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciLz4=","output_format":"svg"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if svg.Result == nil || len(svg.Result.Images) != 1 || !strings.HasPrefix(svg.Result.Images[0].DataURL, "data:image/svg+xml;base64,") {
		t.Fatalf("SVG result = %#v", svg.Result)
	}
	empty, err := adapter.ParseCreate(context.Background(), []byte(`{"data":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if empty.Status != StatusFailed || !strings.Contains(empty.Message, "没有返回图片") {
		t.Fatalf("empty result = %#v", empty)
	}

	_, err = adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:      CapabilityImage,
		Model:           "gpt-image-2.6",
		Prompt:          "vector logo",
		Images:          []MediaReference{{URL: "https://cdn.example/reference.png"}},
		ImageParameters: map[string]any{"outputFormat": "svg"},
	}})
	if err == nil || !strings.Contains(err.Error(), "SVG") {
		t.Fatalf("SVG with reference error = %v", err)
	}

	_, err = adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:      CapabilityImage,
		Model:           "gpt-image-legacy",
		Prompt:          "animated loop",
		ImageParameters: map[string]any{"outputFormat": "gif"},
	}})
	if err == nil || !strings.Contains(err.Error(), "gpt-image-2.6") {
		t.Fatalf("unsupported animation model error = %v", err)
	}
}

func TestOfficialFlow2APIImageAndVideoExtraction(t *testing.T) {
	image := officialPackageAdapter(t, "flow2api.yingce-plugin", "flow2api-image")
	create, err := image.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityImage,
		Model:      "gemini-3.1-flash-image-landscape-2k",
		Prompt:     "a clean product poster",
		Images:     []MediaReference{{DataURL: "data:image/png;base64,QUJD"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if create.Path != "/v1/chat/completions" {
		t.Fatalf("Flow2API image path = %q", create.Path)
	}
	body := manifestTestBody(t, create)
	messages, _ := body["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("Flow2API messages = %#v", body["messages"])
	}

	parsedImage, err := image.ParseCreate(context.Background(), []byte(`{"choices":[{"message":{"content":"done ![result](https://cdn.example/image.webp)"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if parsedImage.Result == nil || len(parsedImage.Result.Images) != 1 || parsedImage.Result.Images[0].URL != "https://cdn.example/image.webp" {
		t.Fatalf("Flow2API image result = %#v", parsedImage.Result)
	}
	emptyImage, err := image.ParseCreate(context.Background(), []byte(`{"choices":[{"message":{"content":"no media returned"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if emptyImage.Status != StatusFailed || !strings.Contains(emptyImage.Message, "没有返回图片地址") {
		t.Fatalf("Flow2API empty image result = %#v", emptyImage)
	}
	failedImage, err := image.ParseCreate(context.Background(), []byte(`{"error":{"message":"Google Flow 配额不足"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if failedImage.Status != StatusFailed || failedImage.Message != "Google Flow 配额不足" {
		t.Fatalf("Flow2API upstream image error = %#v", failedImage)
	}

	video := officialPackageAdapter(t, "flow2api.yingce-plugin", "flow2api-video")
	parsedVideo, err := video.ParseCreate(context.Background(), []byte(`{"choices":[{"message":{"content":"<video src=\"https://cdn.example/result.mp4\" controls></video>"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if parsedVideo.Result == nil || len(parsedVideo.Result.Videos) != 1 || parsedVideo.Result.Videos[0].URL != "https://cdn.example/result.mp4" {
		t.Fatalf("Flow2API video result = %#v", parsedVideo.Result)
	}
	emptyVideo, err := video.ParseCreate(context.Background(), []byte(`{"choices":[{"message":{"content":"no media returned"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if emptyVideo.Status != StatusFailed || !strings.Contains(emptyVideo.Message, "没有返回视频地址") {
		t.Fatalf("Flow2API empty video result = %#v", emptyVideo)
	}
	failedVideo, err := video.ParseCreate(context.Background(), []byte(`{"error":{"message":"Google Flow 视频额度不足"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if failedVideo.Status != StatusFailed || failedVideo.Message != "Google Flow 视频额度不足" {
		t.Fatalf("Flow2API upstream video error = %#v", failedVideo)
	}

	_, err = video.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "veo-3.1-fast-8s-landscape",
		Prompt:     "too many references",
		Images:     []MediaReference{{URL: "https://cdn.example/1.png"}, {URL: "https://cdn.example/2.png"}, {URL: "https://cdn.example/3.png"}, {URL: "https://cdn.example/4.png"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "3") {
		t.Fatalf("Flow2API reference limit error = %v", err)
	}
}

func TestOfficialAPIMartVideoMapsReferenceAudios(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-video.yingce-plugin", "apimart-video")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "seedance-2.0-fast",
		Prompt:      "use the references",
		Duration:    8,
		AspectRatio: "16:9",
		Resolution:  "720p",
		Images:      []MediaReference{{URL: "https://cdn.example/image.png"}},
		Videos:      []MediaReference{{URL: "https://cdn.example/video.mp4"}},
		Audios:      []MediaReference{{URL: "https://cdn.example/audio.mp3"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	for key, want := range map[string]string{
		"image_urls": "https://cdn.example/image.png",
		"video_urls": "https://cdn.example/video.mp4",
		"audio_urls": "https://cdn.example/audio.mp3",
	} {
		items, ok := body[key].([]any)
		if !ok || len(items) != 1 || items[0] != want {
			t.Fatalf("%s = %#v, want [%q]", key, body[key], want)
		}
	}
}

func TestOfficial88APIVideoCreatePollAndDownload(t *testing.T) {
	adapter := officialPackageAdapter(t, "88api-video.yingce-plugin", "88api-video")
	request := GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "veo-3.1-fast",
		Prompt:        "camera slowly pushes in",
		Duration:      8,
		GenerateAudio: true,
		Images: []MediaReference{
			{URL: "https://cdn.example/reference.png", Role: "reference_image"},
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
		Videos: []MediaReference{{URL: "https://cdn.example/reference.mp4"}},
		Audios: []MediaReference{{URL: "https://cdn.example/reference.mp3"}},
		ProviderOptions: map[string]map[string]any{
			"88api-video": {"negativePrompt": "blurry"},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Path != "/v1/videos" {
		t.Fatalf("88API create path = %q", create.Path)
	}
	body := manifestTestBody(t, create)
	if body["seconds"] != float64(8) || body["generate_audio"] != true || body["negative_prompt"] != "blurry" {
		t.Fatalf("88API body = %#v", body)
	}
	images, _ := body["images"].([]any)
	metadata, _ := body["metadata"].(map[string]any)
	if len(images) != 1 || metadata["firstFrame"] != "https://cdn.example/first.png" || metadata["lastFrame"] != "https://cdn.example/last.png" {
		t.Fatalf("88API media binding = %#v", body)
	}

	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"task-88","status":"queued"}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "task-88" || created.Status != StatusPending {
		t.Fatalf("88API create result = %#v", created)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID, Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if poll.Path != "/v1/videos/task-88" {
		t.Fatalf("88API poll path = %q", poll.Path)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID, Request: request}, []byte(`{"id":"task-88","status":"completed","video_url":"https://cdn.example/out.mp4"}`))
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != StatusSucceeded || completed.Result == nil || len(completed.Result.Videos) != 1 {
		t.Fatalf("88API poll result = %#v", completed)
	}

	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("88API adapter does not implement result download")
	}
	download, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: created.TaskID, Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if download.Path != "/v1/videos/task-88/content" || download.Headers["Accept"] != "video/mp4" {
		t.Fatalf("88API result request = %#v", download)
	}
}

func TestPortableChannelManifestsSerializeWithoutUnexpectedNulls(t *testing.T) {
	for _, provider := range []struct {
		packageName string
		providerID  string
	}{
		{packageName: "muse2api-image.yingce-plugin", providerID: "muse2api-image"},
		{packageName: "chatgpt2api-image.yingce-plugin", providerID: "chatgpt2api-image"},
		{packageName: "flow2api.yingce-plugin", providerID: "flow2api-image"},
		{packageName: "88api-video.yingce-plugin", providerID: "88api-video"},
	} {
		t.Run(provider.packageName, func(t *testing.T) {
			adapter := officialPackageAdapter(t, provider.packageName, provider.providerID)
			if adapter.Metadata().ID == "" {
				t.Fatal("empty provider metadata")
			}
			data, err := json.Marshal(adapter.Metadata())
			if err != nil || len(data) == 0 {
				t.Fatalf("metadata marshal = %s, %v", data, err)
			}
		})
	}
}
