package app

import "testing"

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
