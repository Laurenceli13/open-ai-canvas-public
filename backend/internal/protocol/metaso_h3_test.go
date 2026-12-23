package protocol

import (
	"context"
	"strconv"
	"testing"
)

func TestMetasoH3VideoDurationRange(t *testing.T) {
	adapter := officialPackageAdapter(t, "metaso-h3.yingce-plugin", "metaso-h3")
	for seconds := 4; seconds <= 30; seconds++ {
		t.Run(strconv.Itoa(seconds), func(t *testing.T) {
			spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{Model: "MiniMax-H3", Prompt: "a clip", Duration: seconds}})
			if err != nil {
				t.Fatal(err)
			}
			if spec.Path != "/api/minimax/v2/video_generation" {
				t.Fatalf("create path = %q", spec.Path)
			}
			if !spec.OriginPath {
				t.Fatal("Metaso create path must be relative to the origin")
			}
			if duration := manifestTestBody(t, spec)["duration"]; duration != float64(seconds) {
				t.Fatalf("upstream duration = %#v, want %d", duration, seconds)
			}
			body := manifestTestBody(t, spec)
			if body["fast_mode"] != false || body["context_ir_enabled"] != false {
				t.Fatalf("unpriced METASO options must stay disabled: fast_mode=%#v context_ir_enabled=%#v", body["fast_mode"], body["context_ir_enabled"])
			}
		})
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: "task-1"})
	if err != nil {
		t.Fatal(err)
	}
	if poll.Path != "/api/minimax/v2/query/video_generation/task-1" || !poll.OriginPath {
		t.Fatalf("poll path = %q, originPath = %t", poll.Path, poll.OriginPath)
	}
}

func TestMetasoH3MapsUnifiedWatermark(t *testing.T) {
	adapter := officialPackageAdapter(t, "metaso-h3.yingce-plugin", "metaso-h3")
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Model:     "MiniMax-H3",
		Prompt:    "a clip",
		Duration:  5,
		Watermark: true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := manifestTestBody(t, spec)["aigc_watermark"]; got != true {
		t.Fatalf("aigc_watermark = %#v, want true", got)
	}
}
