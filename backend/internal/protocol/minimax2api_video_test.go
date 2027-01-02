package protocol

import (
	"context"
	"strings"
	"testing"
)

func TestOfficialMiniMax2APIVideoCreatePollAndDownload(t *testing.T) {
	adapter := officialPackageAdapter(t, "minimax2api-video.yingce-plugin", "minimax2api-video")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "minimax-h3",
		Prompt:      "一只橘猫在窗台上缓慢伸懒腰",
		Duration:    6,
		AspectRatio: "16:9",
		Resolution:  "768P",
		Images: []MediaReference{{
			URL:  "https://cdn.example.com/cat.png",
			Role: "reference_image",
		}},
		ProviderOptions: map[string]map[string]any{
			"minimax2api-video": {"accountId": "acct-1"},
		},
	}

	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/v1/videos/generations" || create.ContentType != "application/json" {
		t.Fatalf("create = %#v", create)
	}
	body := manifestTestBody(t, create)
	if body["model"] != request.Model || body["prompt"] != request.Prompt || body["duration"] != float64(6) || body["ratio"] != "16:9" || body["resolution"] != "768P" || body["account_id"] != "acct-1" {
		t.Fatalf("create body = %#v", body)
	}
	if _, exists := body["input_image"]; exists {
		t.Fatalf("reference mode unexpectedly sent input_image: %#v", body)
	}
	references, ok := body["reference_images"].([]any)
	if !ok || len(references) != 1 || references[0] != "https://cdn.example.com/cat.png" {
		t.Fatalf("reference_images = %#v", body["reference_images"])
	}

	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"video_123","status":"queued","url":null,"data":[]}`))
	if err != nil || created.TaskID != "video_123" || created.Status != StatusPending {
		t.Fatalf("created = %#v error=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || poll.Method != "GET" || poll.Path != "/v1/videos/video_123" {
		t.Fatalf("poll = %#v error=%v", poll, err)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"id":"video_123","status":"completed","url":"https://cdn.example.com/result.mp4","data":[{"url":"https://cdn.example.com/result.mp4"}]}`))
	if err != nil || state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 {
		t.Fatalf("poll state = %#v error=%v", state, err)
	}
	if got := state.Result.Videos[0]; got.URL != "https://cdn.example.com/result.mp4" || !got.Ephemeral {
		t.Fatalf("video result = %#v", got)
	}

	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("MiniMax2API adapter does not expose binary result download")
	}
	result, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || result.Method != "GET" || result.Path != "/v1/videos/video_123/content" || result.Headers["Accept"] != "video/mp4" {
		t.Fatalf("result download = %#v error=%v", result, err)
	}
}

func TestOfficialMiniMax2APIVideoFrameRolesAndLimits(t *testing.T) {
	adapter := officialPackageAdapter(t, "minimax2api-video.yingce-plugin", "minimax2api-video")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "minimax-h3-max",
		Prompt:      "首尾帧平滑过渡",
		Duration:    8,
		AspectRatio: "16:9",
		Resolution:  "1080P",
		Images: []MediaReference{
			{URL: "https://cdn.example.com/first.png", Role: "first_frame"},
			{URL: "https://cdn.example.com/last.png", Role: "last_frame"},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["input_image"] != "https://cdn.example.com/first.png" || body["last_frame_image"] != "https://cdn.example.com/last.png" || body["reference_type"] != "first_frame" {
		t.Fatalf("frame body = %#v", body)
	}
	if _, exists := body["reference_images"]; exists {
		t.Fatalf("frame mode unexpectedly sent reference_images: %#v", body)
	}

	referenceOnly := request
	referenceOnly.Images = []MediaReference{{URL: "https://cdn.example.com/ref.png", Role: "reference_image"}}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: referenceOnly}); err == nil || !strings.Contains(err.Error(), "reference_images") {
		t.Fatalf("H3 Max reference collection error = %v", err)
	}

	mixed := request
	mixed.Images = append(mixed.Images, MediaReference{URL: "https://cdn.example.com/ref.png", Role: "reference_image"})
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: mixed}); err == nil || !strings.Contains(err.Error(), "混用") {
		t.Fatalf("mixed reference error = %v", err)
	}

	lastOnly := request
	lastOnly.Images = []MediaReference{{URL: "https://cdn.example.com/last.png", Role: "last_frame"}}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: lastOnly}); err == nil || !strings.Contains(err.Error(), "首帧") {
		t.Fatalf("last frame without first error = %v", err)
	}
}

func TestOfficialMiniMax2APIVideoHailuoOmitsRatio(t *testing.T) {
	adapter := officialPackageAdapter(t, "minimax2api-video.yingce-plugin", "minimax2api-video")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "minimax-hailuo-2-3",
		Prompt:      "固定机位的小球滚动",
		Duration:    6,
		AspectRatio: "16:9",
		Resolution:  "768P",
		Images:      []MediaReference{{URL: "https://cdn.example.com/first.png", Role: "first_frame"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if _, exists := body["ratio"]; exists {
		t.Fatalf("Hailuo unexpectedly sent ratio: %#v", body)
	}
	if body["input_image"] != "https://cdn.example.com/first.png" || body["reference_type"] != "first_frame" {
		t.Fatalf("Hailuo first frame = %#v", body)
	}

	tooMany := request
	tooMany.Images = []MediaReference{
		{URL: "https://cdn.example.com/1.png", Role: "first_frame"},
		{URL: "https://cdn.example.com/2.png", Role: "reference_image"},
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: tooMany}); err == nil {
		t.Fatal("Hailuo accepted more than one image")
	}

	lastFrame := request
	lastFrame.Images = []MediaReference{
		{URL: "https://cdn.example.com/first.png", Role: "first_frame"},
		{URL: "https://cdn.example.com/last.png", Role: "last_frame"},
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: lastFrame}); err == nil || !strings.Contains(err.Error(), "尾帧") {
		t.Fatalf("Hailuo last frame error = %v", err)
	}
}

func TestOfficialMiniMax2APIVideoErrorAndReferenceLimit(t *testing.T) {
	adapter := officialPackageAdapter(t, "minimax2api-video.yingce-plugin", "minimax2api-video")
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "video_123"}, []byte(`{"id":"video_123","status":"failed","error":"account credits exhausted"}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "account credits exhausted" {
		t.Fatalf("failed poll = %#v error=%v", failed, err)
	}

	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "minimax-h3",
		Prompt:     "too many references",
	}
	for index := 0; index < 10; index++ {
		request.Images = append(request.Images, MediaReference{URL: "https://cdn.example.com/ref.png", Role: "reference_image"})
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "9") {
		t.Fatalf("reference limit error = %v", err)
	}
}
