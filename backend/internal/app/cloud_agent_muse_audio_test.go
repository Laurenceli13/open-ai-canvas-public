package app

import (
	"strings"
	"testing"
)

func TestCloudAgentMediaOptionsCarryMuseAudioFields(t *testing.T) {
	options := cloudAgentMediaOptions(cloudAgentMediaArgs{
		Mode:                "audio",
		AudioMuseMode:       "mix",
		AudioMuseDuration:   "42",
		AudioMuseMusic:      "轻柔钢琴",
		AudioMuseBackground: "雨夜",
		AudioSpeed:          "稍快",
	})
	if options.AudioMuseMode == nil || *options.AudioMuseMode != "mix" ||
		options.AudioMuseDuration == nil || *options.AudioMuseDuration != "42" ||
		options.AudioMuseMusic == nil || *options.AudioMuseMusic != "轻柔钢琴" ||
		options.AudioSpeed == nil || *options.AudioSpeed != "稍快" {
		t.Fatalf("audio options = %#v", options)
	}
}

func TestCloudAgentMediaAllowsPureMuseMusicWithoutPrompt(t *testing.T) {
	args := cloudAgentMediaArgs{
		NodeID:              "media-node-1",
		Mode:                "audio",
		Title:               "雨夜钢琴",
		AudioMuseMusic:      "轻柔钢琴",
		AudioMuseBackground: "雨夜",
		SnapshotHash:        strings.Repeat("a", 64),
	}
	if err := validateCloudAgentMediaShape(args, &cloudAgentRuntime{}); err != nil {
		t.Fatalf("pure Muse music should pass shape validation: %v", err)
	}
	args.Mode = "image"
	if err := validateCloudAgentMediaShape(args, &cloudAgentRuntime{}); err == nil {
		t.Fatal("image generation without prompt must still be rejected")
	}
	instructionsOnly := cloudAgentMediaArgs{
		NodeID:            "media-node-2",
		Mode:              "audio",
		Title:             "通用语音",
		AudioInstructions: "自然、平静",
		SnapshotHash:      strings.Repeat("b", 64),
	}
	if err := validateCloudAgentMediaShape(instructionsOnly, &cloudAgentRuntime{}); err != nil {
		t.Fatalf("instructions-only audio shape should reach model admission: %v", err)
	}
}
