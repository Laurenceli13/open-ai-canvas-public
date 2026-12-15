package protocol

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTokenDanceImageSelectsArkAndOpenAIPaths(t *testing.T) {
	adapter := tokenDanceImageAdapter()
	openAI, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityImage, Model: "gpt-image-1", Prompt: "a product photo", AspectRatio: "1024x1024",
	}})
	if err != nil || openAI.Path != "/v1/images/generations" {
		t.Fatalf("OpenAI create = %#v, %v", openAI, err)
	}
	ark, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityImage, Model: "doubao-seedream-4-0", Prompt: "a product photo",
		Images: []MediaReference{{Kind: "image", DataURL: "data:image/png;base64,QUJD"}},
	}})
	if err != nil || ark.Path != "/ark/v3/images/generations" {
		t.Fatalf("Ark create = %#v, %v", ark, err)
	}
	body, _ := ark.Body.(map[string]any)
	if body["image"] != "data:image/png;base64,QUJD" {
		t.Fatalf("Ark image = %#v", body["image"])
	}
}

func TestTokenDanceVideoEncodesProtocolAndPollsOriginalPath(t *testing.T) {
	adapter := tokenDanceVideoAdapter()
	request := GenerationRequest{
		Capability: CapabilityVideo, Model: "kling-3-0", Prompt: "walk forward", Duration: 5, AspectRatio: "9:16", Resolution: "1080P",
		Images: []MediaReference{{Kind: "image", Role: "first_frame", URL: "https://cdn.example/first.png"}},
	}
	created, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil || created.Path != "/kling/v1/image2video" {
		t.Fatalf("create = %#v, %v", created, err)
	}
	parsed, err := adapter.(RequestAwareCreateParser).ParseCreateWithRequest(context.Background(), request, []byte(`{"data":{"task_id":"task-1","status":"submitted"}}`))
	if err != nil || parsed.TaskID != "kling:image2video::task-1" {
		t.Fatalf("parsed create = %#v, %v", parsed, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: parsed.TaskID})
	if err != nil || poll.Path != "/kling/v1/image2video/task-1" {
		t.Fatalf("poll = %#v, %v", poll, err)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: parsed.TaskID}, []byte(`{"data":{"status":"succeeded","video_url":"https://cdn.example/video.mp4"}}`))
	if err != nil || completed.Status != StatusSucceeded || completed.Result == nil || len(completed.Result.Videos) != 1 {
		t.Fatalf("completed = %#v, %v", completed, err)
	}
}

func TestTokenDanceVideoBodyUsesWanMediaContract(t *testing.T) {
	body, err := tokenDanceVideoBody("wan3:video-synthesis", "wan3-pro", GenerationRequest{
		Prompt: "slow orbit", Duration: 6, AspectRatio: "16:9", Resolution: "1080P",
		Images: []MediaReference{{Kind: "image", URL: "https://cdn.example/product.png"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(body)
	if string(encoded) == "" || body["input"] == nil || body["parameters"] == nil {
		t.Fatalf("Wan body = %#v", body)
	}
}

func TestTokenDanceHostPackagePreservesRequestAwareCreateParsing(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", "tokendance-video.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	adapters, err := LoadInstalledProviders(pkg.ManifestRaw, func(name string) (Adapter, bool) {
		return Builtins().Get(name)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(adapters) != 1 {
		t.Fatalf("adapters = %d", len(adapters))
	}
	parser, ok := adapters[0].(RequestAwareCreateParser)
	if !ok {
		t.Fatal("host package adapter lost RequestAwareCreateParser")
	}
	request := GenerationRequest{Capability: CapabilityVideo, Model: "kling-3-0", Prompt: "walk forward"}
	created, err := parser.ParseCreateWithRequest(context.Background(), request, []byte(`{"data":{"task_id":"task-2","status":"submitted"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "kling:text2video::task-2" || created.Status != StatusPending {
		t.Fatalf("created = %#v", created)
	}
}
