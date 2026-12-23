package app

import (
	"slices"
	"testing"
)

func TestVideoModelPresetsAreValid(t *testing.T) {
	for key, preset := range videoModelPresets {
		if err := validateVideoCapabilityConfig(&preset); err != nil {
			t.Fatalf("%s/%s preset is invalid: %v", key[0], key[1], err)
		}
		if _, err := NormalizeModelCapabilityConfigForModel("video", key[0], key[1], &ModelCapabilityConfig{Version: 1, Video: &preset}); err != nil {
			t.Fatalf("%s/%s preset does not normalize: %v", key[0], key[1], err)
		}
	}
}

func TestAPIMartNewVideoModelPresets(t *testing.T) {
	tests := []struct {
		model             string
		durationMin       int
		durationMax       int
		defaultDuration   int
		durationValues    []int
		defaultResolution string
		resolutions       []string
		defaultRatio      string
		maxImages         int
		maxVideos         int
		maxAudios         int
		maxVideoBytes     int64
		generateAudio     bool
		watermark         bool
		draftFinal        []string
	}{
		{"grok-imagine-1.5-video-apimart", 1, 15, 6, nil, "480p", []string{"480p", "720p", "1080p"}, "16:9", 14, 0, 0, 0, false, false, nil},
		{"grok-imagine-video-1.5", 1, 15, 8, nil, "480p", []string{"480p", "720p", "1080p"}, "16:9", 14, 0, 0, 0, false, false, nil},
		{"seedance-2-5-flash", 4, 30, 5, nil, "720p", []string{"480p", "720p"}, "adaptive", 10, 5, 5, 209715200, true, true, nil},
		{"seedance-2-6-flash", 4, 30, 5, nil, "720p", []string{"480p", "720p", "1080p"}, "adaptive", 10, 5, 5, 209715200, true, true, nil},
		{"seedance-2.5", 4, 30, 5, nil, "720p", []string{"480p", "720p", "1080p", "4k"}, "adaptive", 30, 10, 10, 209715200, true, true, []string{"1080p", "4k"}},
		{"kling-3.0-turbo", 3, 15, 5, nil, "720p", []string{"720p", "1080p"}, "16:9", 1, 0, 0, 0, false, true, nil},
		{"kling-v2-6", 0, 0, 5, []int{5, 10}, "720p", []string{"720p", "1080p"}, "16:9", 2, 0, 0, 0, true, true, nil},
		{"happywan", 2, 45, 5, nil, "1080P", []string{"480P", "720P", "1080P"}, "adaptive", 50, 10, 10, 209715200, true, true, nil},
		{"happywan-prime", 2, 45, 5, nil, "1080P", []string{"480P", "720P", "1080P", "4K"}, "adaptive", 50, 10, 10, 209715200, true, true, nil},
		{"wan3.0-video", 2, 30, 5, nil, "1080P", []string{"480P", "720P", "1080P"}, "adaptive", 10, 5, 5, 104857600, true, true, nil},
		{"wan3.0-video-prime", 2, 30, 5, nil, "1080P", []string{"480P", "720P", "1080P"}, "adaptive", 10, 5, 5, 104857600, true, true, nil},
	}
	for _, test := range tests {
		t.Run(test.model, func(t *testing.T) {
			profile := DefaultModelCapabilityConfigForModel("apimart-video", test.model)
			if profile == nil || profile.Video == nil {
				t.Fatal("missing video preset")
			}
			video := profile.Video
			if video.Duration.Min != test.durationMin || video.Duration.Max != test.durationMax || video.Duration.Default != test.defaultDuration || !slices.Equal(video.Duration.Values, test.durationValues) {
				t.Fatalf("duration = %#v", video.Duration)
			}
			if video.DefaultResolution != test.defaultResolution || !slices.Equal(video.Resolutions, test.resolutions) {
				t.Fatalf("resolutions = %q %#v", video.DefaultResolution, video.Resolutions)
			}
			if video.DefaultRatio != test.defaultRatio {
				t.Fatalf("default ratio = %q", video.DefaultRatio)
			}
			if video.References.MaxImages != test.maxImages || video.References.MaxVideos != test.maxVideos || video.References.MaxAudios != test.maxAudios || video.References.MaxVideoBytes != test.maxVideoBytes {
				t.Fatalf("references = %#v", video.References)
			}
			if video.GenerateAudio.Supported != test.generateAudio || video.Watermark.Supported != test.watermark {
				t.Fatalf("audio/watermark = %#v %#v", video.GenerateAudio, video.Watermark)
			}
			if test.draftFinal == nil {
				if video.Draft != nil {
					t.Fatalf("unexpected draft capability: %#v", video.Draft)
				}
			} else if video.Draft == nil || video.Draft.Resolution != "480p" || !slices.Equal(video.Draft.FinalResolutions, test.draftFinal) {
				t.Fatalf("draft = %#v", video.Draft)
			}
			if slices.Contains(video.Operations, "extend") {
				t.Fatalf("unsupported extend operation remains enabled: %#v", video.Operations)
			}
		})
	}
}
