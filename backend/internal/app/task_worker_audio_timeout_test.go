package app

import (
	"testing"
	"time"

	"yingce/backend/internal/model"
)

func TestMuseAudioTaskExecutionTimeoutHonorsRequestedWait(t *testing.T) {
	base := 8 * time.Minute
	input := map[string]any{"config": map[string]any{
		"interfaceType":    "muse2api-audio",
		"audioMuseTimeout": "600",
	}}
	if got := taskExecutionTimeoutWithAudioInput(base, input); got != 12*time.Minute {
		t.Fatalf("timeout = %s, want 12m", got)
	}
}

func TestMuseAudioTaskExecutionTimeoutIsBoundedAndOnlyForMuse(t *testing.T) {
	base := 20 * time.Minute
	if got := taskExecutionTimeoutWithAudioInput(base, map[string]any{"config": map[string]any{
		"interfaceType":    "muse2api-audio",
		"audioMuseTimeout": "99999",
	}}); got != 62*time.Minute {
		t.Fatalf("bounded timeout = %s, want 62m", got)
	}
	if got := taskExecutionTimeoutWithAudioInput(base, map[string]any{"config": map[string]any{
		"interfaceType":    "openai-audio",
		"audioMuseTimeout": "600",
	}}); got != base {
		t.Fatalf("non-Muse timeout = %s, want %s", got, base)
	}
}

func TestMuseAudioTaskInputFallbackContent(t *testing.T) {
	input := map[string]any{"config": map[string]any{
		"interfaceType":       "muse2api-audio",
		"audioMuseMusic":      "轻柔钢琴",
		"audioMuseBackground": "雨夜",
	}}
	if !taskInputIsMuseAudio(input) || !taskInputHasAudioFallbackContent(input) {
		t.Fatal("Muse music fallback content was not recognized")
	}
	input["config"] = map[string]any{"interfaceType": "openai-audio", "audioMuseMusic": "轻柔钢琴"}
	if taskInputIsMuseAudio(input) {
		t.Fatal("non-Muse audio must not be treated as Muse")
	}
}

func TestOnlyMuseAsyncCanvasAudioUsesUpstreamReportedProgress(t *testing.T) {
	service := &Service{}
	muse := &model.Task{Type: "canvas_audio", InputJSON: `{"config":{"interfaceType":"muse2api-audio"}}`}
	if !service.taskUsesUpstreamReportedProgress(muse) {
		t.Fatal("Muse async audio should use upstream progress")
	}
	other := &model.Task{Type: "canvas_audio", InputJSON: `{"config":{"interfaceType":"openai-audio"}}`}
	if service.taskUsesUpstreamReportedProgress(other) {
		t.Fatal("non-Muse audio must keep internal progress")
	}
}
