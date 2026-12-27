package app

import (
	"strings"
	"testing"
)

func TestCloudAgentAdaptSkillInstruction(t *testing.T) {
	const original = "---\nname: Muse\n---\n\n# 上游正文\n"
	cases := []struct {
		skillID string
		wants   []string
	}{
		{"muse-video-prompt-skill", []string{"generate_media", "4–30", "resume_from_snapshot_id", "sourceNodeId", "referenceNodeIds", "videoStartFrameNodeId"}},
		{"muse-video-replica", []string{"generate_media", "10 秒硬顶", "referenceNodeIds", "ffprobe", "授权素材"}},
		{"muse-ugc-video", []string{"画布节点", "generate_media", "sourceNodeId", "referenceNodeIds", "Base URL", "一次只做一步"}},
		{"drama-dialogue-audio", []string{"audioMuseMode", "audioMuseDuration", "referenceNodeIds", "audioVoiceBindings", "不是客户端拼接", "声音克隆"}},
	}
	for _, tc := range cases {
		t.Run(tc.skillID, func(t *testing.T) {
			got := cloudAgentAdaptSkillInstruction(tc.skillID, original)
			if !strings.HasPrefix(got, "---\nname: Muse\n---\n") {
				t.Fatalf("frontmatter changed: %q", got[:min(len(got), 80)])
			}
			if !strings.Contains(got, "# 上游正文") {
				t.Fatal("original instruction lost")
			}
			for _, want := range tc.wants {
				if !strings.Contains(got, want) {
					t.Fatalf("adapted instruction missing %q", want)
				}
			}
			if again := cloudAgentAdaptSkillInstruction(tc.skillID, got); again != got {
				t.Fatal("adaptation should be idempotent")
			}
		})
	}
	if got := cloudAgentAdaptSkillInstruction("unknown-skill", original); got != original {
		t.Fatal("unknown skill should remain unchanged")
	}
}
