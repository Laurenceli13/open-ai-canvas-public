package protocol

import (
	"context"
	"testing"
)

func TestOfficialMuse2APIVideoProfile(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-video.yingce-plugin", "muse2api-video")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "muse2-model",
		Prompt:      "一只小猫在草地上走动",
		Duration:    5,
		AspectRatio: "16:9",
		Images:      []MediaReference{{URL: "https://example.com/reference.png"}},
	}

	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/v1/videos" || create.ContentType != "application/json" {
		t.Fatalf("create = %#v", create)
	}
	body := manifestTestBody(t, create)
	if len(body) != 6 || body["model"] != request.Model || body["prompt"] != request.Prompt || body["duration"] != float64(5) || body["size"] != request.AspectRatio || body["aspect_ratio"] != request.AspectRatio {
		t.Fatalf("create body = %#v", body)
	}
	images, ok := body["images"].([]any)
	if !ok || len(images) != 1 {
		t.Fatalf("upstream images = %#v", body["images"])
	}
	image, _ := images[0].(map[string]any)
	if image["url"] != "https://example.com/reference.png" {
		t.Fatalf("upstream image = %#v", images[0])
	}

	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"task_xxx","status":"queued"}`))
	if err != nil || created.TaskID != "task_xxx" || created.Status != StatusPending {
		t.Fatalf("created = %#v error=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || poll.Method != "GET" || poll.Path != "/v1/videos/task_xxx" {
		t.Fatalf("poll = %#v error=%v", poll, err)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"status":"succeeded","result":{"url":"/v1/media/xxx.mp4"}}`))
	if err != nil || state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 {
		t.Fatalf("poll state = %#v error=%v", state, err)
	}
	if got := state.Result.Videos[0]; got.URL != "/v1/media/xxx.mp4" || !got.Ephemeral {
		t.Fatalf("video result = %#v", got)
	}
}

func TestOfficialMuse2APIVideoSupportsReferencesAndMode(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-video.yingce-plugin", "muse2api-video")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "muse-video-2.0",
		Prompt:      "Edit @Video1 with @Image1",
		Duration:    8,
		AspectRatio: "21:9",
		Resolution:  "720p",
		Images:      []MediaReference{{URL: "https://example.com/image.png"}},
		Videos:      []MediaReference{{URL: "https://example.com/source.mp4"}},
		Audios:      []MediaReference{{URL: "https://example.com/voice.mp3"}},
		ProviderOptions: map[string]map[string]any{
			"muse2api-video": {"videoMode": "edit", "timeout": 300, "extra": "保持人物一致"},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["model"] != request.Model || body["duration"] != float64(8) || body["aspect_ratio"] != "21:9" || body["resolution"] != "720p" || body["video_mode"] != "edit" || body["timeout"] != float64(300) || body["extra"] != "保持人物一致" {
		t.Fatalf("create body = %#v", body)
	}
	for _, key := range []string{"images", "videos", "audios"} {
		items, ok := body[key].([]any)
		if !ok || len(items) != 1 {
			t.Fatalf("%s = %#v", key, body[key])
		}
	}

	tooMany := request
	tooMany.Images = make([]MediaReference, 11)
	for index := range tooMany.Images {
		tooMany.Images[index] = MediaReference{URL: "https://example.com/image.png"}
	}
	tooMany.Videos = nil
	tooMany.Audios = nil
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: tooMany}); err == nil {
		t.Fatal("more than ten total reference media should fail")
	}
}
