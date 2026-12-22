package app

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

//go:embed image_model_presets.json
var imageModelPresetsJSON []byte

var imageModelPresets = func() map[[2]string]ImageCapabilityConfig {
	var presets []struct {
		Provider string
		Models   []string
		Image    ImageCapabilityConfig
	}
	if err := json.Unmarshal(imageModelPresetsJSON, &presets); err != nil {
		panic(err)
	}
	profiles := make(map[[2]string]ImageCapabilityConfig)
	for _, preset := range presets {
		for _, name := range preset.Models {
			profiles[[2]string{preset.Provider, strings.TrimSpace(name)}] = preset.Image
		}
	}
	return profiles
}()

func officialImagePreset(provider, modelName string) *ImageCapabilityConfig {
	normalizedModel := strings.TrimPrefix(strings.TrimSpace(modelName), "models/")
	profile, ok := imageModelPresets[[2]string{strings.TrimSpace(provider), normalizedModel}]
	if !ok {
		return nil
	}
	profile.Size.Values = slices.Clone(profile.Size.Values)
	profile.Size.Presets = slices.Clone(profile.Size.Presets)
	profile.Resolution.Values = slices.Clone(profile.Resolution.Values)
	profile.Quality.Values = slices.Clone(profile.Quality.Values)
	profile.Parameters = slices.Clone(profile.Parameters)
	return &profile
}
