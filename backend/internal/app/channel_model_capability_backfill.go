package app

import (
	"encoding/json"
	"log/slog"
	"reflect"
	"strings"
	"time"
)

// backfillSystemChannelModelCapabilities fills only empty profiles. Existing
// administrator choices are never overwritten.
func (s *Service) backfillSystemChannelModelCapabilities() (int, error) {
	channels, err := s.repo.SystemChannels(true)
	if err != nil {
		return 0, err
	}
	registry := s.protocolRegistry()
	updated := 0
	for index := range channels {
		items, err := s.repo.ChannelModels(channels[index].ID, true)
		if err != nil {
			return updated, err
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			if !channelModelCapabilityMissing(item.CapabilityConfigJSON) || strings.TrimSpace(string(item.Protocol)) == "" {
				continue
			}
			capability := normalizeCapability(item.Capability)
			defaults := DefaultModelCapabilityConfigForModel(string(item.Protocol), firstNonEmpty(item.ProviderModelKey, item.ModelKey))
			var input *ModelCapabilityConfig
			switch capability {
			case "text":
				input = &ModelCapabilityConfig{Version: 1, Text: defaults.Text}
			case "image":
				input = &ModelCapabilityConfig{Version: 1, Image: defaults.Image}
			case "video":
				input = &ModelCapabilityConfig{Version: 1, Video: defaults.Video}
			default:
				continue
			}
			normalized, err := NormalizeModelCapabilityConfigForModel(capability, string(item.Protocol), firstNonEmpty(item.ProviderModelKey, item.ModelKey), input, registry)
			if err != nil {
				slog.Warn("channel model capability backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", err)
				continue
			}
			encoded, err := json.Marshal(normalized)
			if err != nil {
				return updated, err
			}
			wrote, err := s.repo.BackfillChannelModelCapabilityIfEmpty(item.ID, item.CapabilityVersion, string(encoded), time.Now())
			if err != nil {
				return updated, err
			}
			if wrote {
				updated++
			}
		}
	}
	if updated > 0 {
		s.invalidateRouteCatalog()
		slog.Info("channel model capability profiles backfilled", "updated", updated)
	}
	return updated, nil
}

// backfillChannelModelImageSizePresets persists the legacy ratio-to-pixel
// conversion table for existing image models. It never replaces an existing
// preset table and leaves ratio-only protocols (for example Gemini) untouched.
func (s *Service) backfillChannelModelImageSizePresets() (int, error) {
	channels, err := s.repo.SystemChannels(true)
	if err != nil {
		return 0, err
	}
	registry := s.protocolRegistry()
	updated := 0
	now := time.Now()
	for index := range channels {
		items, err := s.repo.ChannelModels(channels[index].ID, true)
		if err != nil {
			return updated, err
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			if normalizeCapability(item.Capability) != "image" || strings.TrimSpace(string(item.Protocol)) == "" {
				continue
			}
			raw, decodeErr := DecodeModelCapabilityConfig(item.CapabilityConfigJSON)
			if decodeErr != nil {
				slog.Warn("channel model image size preset backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", decodeErr)
				continue
			}
			if raw == nil || raw.Image == nil || len(raw.Image.Size.Presets) > 0 {
				continue
			}
			normalized, normalizeErr := normalizedChannelModelCapability(item, registry)
			if normalizeErr != nil || normalized == nil || normalized.Image == nil || len(normalized.Image.Size.Presets) == 0 {
				if normalizeErr != nil {
					slog.Warn("channel model image size preset backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", normalizeErr)
				}
				continue
			}
			if presetErr := imageSizePresetReadyError(normalized.Image, string(item.Protocol)); presetErr != nil {
				slog.Warn("channel model image size preset backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", presetErr)
				continue
			}
			encoded, encodeErr := json.Marshal(normalized)
			if encodeErr != nil {
				return updated, encodeErr
			}
			wrote, updateErr := s.repo.BackfillChannelModelCapabilityPresets(item.ID, item.CapabilityVersion, string(encoded), now)
			if updateErr != nil {
				return updated, updateErr
			}
			if wrote {
				updated++
			}
		}
	}
	if updated > 0 {
		s.invalidateRouteCatalog()
		slog.Info("channel model image size presets backfilled", "updated", updated)
	}
	return updated, nil
}

// backfillChannelModelVideoPresets upgrades only profiles that still exactly
// match a known legacy default. Administrator edits and custom profiles are
// left untouched.
func (s *Service) backfillChannelModelVideoPresets() (int, error) {
	channels, err := s.repo.SystemChannels(true)
	if err != nil {
		return 0, err
	}
	registry := s.protocolRegistry()
	updated := 0
	now := time.Now()
	for index := range channels {
		items, err := s.repo.ChannelModels(channels[index].ID, true)
		if err != nil {
			return updated, err
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			if normalizeCapability(item.Capability) != "video" || strings.TrimSpace(string(item.Protocol)) == "" {
				continue
			}
			raw, decodeErr := DecodeModelCapabilityConfig(item.CapabilityConfigJSON)
			if decodeErr != nil {
				slog.Warn("channel model video preset backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", decodeErr)
				continue
			}
			if raw == nil || raw.Video == nil {
				continue
			}
			modelName := firstNonEmpty(item.ProviderModelKey, item.ModelKey)
			defaults := DefaultModelCapabilityConfigForModel(string(item.Protocol), modelName)
			if defaults == nil || defaults.Video == nil {
				continue
			}
			normalized, normalizeErr := NormalizeModelCapabilityConfigForModel(
				"video",
				string(item.Protocol),
				modelName,
				&ModelCapabilityConfig{Version: 1, Video: defaults.Video},
				registry,
			)
			if normalizeErr != nil || normalized == nil || normalized.Video == nil {
				if normalizeErr != nil {
					slog.Warn("channel model video preset backfill skipped", "channel", channels[index].Name, "model", item.ModelKey, "error", normalizeErr)
				}
				continue
			}
			current := comparableVideoCapability(*raw.Video)
			target := comparableVideoCapability(*normalized.Video)
			if reflect.DeepEqual(current, target) || !matchesLegacyVideoCapability(current, string(item.Protocol)) {
				continue
			}
			encoded, encodeErr := json.Marshal(normalized)
			if encodeErr != nil {
				return updated, encodeErr
			}
			wrote, updateErr := s.repo.BackfillChannelModelCapabilityPresets(item.ID, item.CapabilityVersion, string(encoded), now)
			if updateErr != nil {
				return updated, updateErr
			}
			if wrote {
				updated++
			}
		}
	}
	if updated > 0 {
		s.invalidateRouteCatalog()
		slog.Info("channel model video presets backfilled", "updated", updated)
	}
	return updated, nil
}

func comparableVideoCapability(value VideoCapabilityConfig) VideoCapabilityConfig {
	value.providerID = ""
	value.providerModel = ""
	value.referenceContract = nil
	value.attachmentsOnly = false
	return value
}

func matchesLegacyVideoCapability(value VideoCapabilityConfig, protocol string) bool {
	legacy := []VideoCapabilityConfig{legacyGenericVideoCapabilityConfig()}
	switch strings.TrimSpace(protocol) {
	case "muse2api-video":
		legacy = append(legacy, legacyMuseVideoCapabilityConfig())
	case "metaso-h3":
		legacy = append(legacy, legacyMetasoH3VideoCapabilityConfig())
	}
	for _, candidate := range legacy {
		if reflect.DeepEqual(value, comparableVideoCapability(candidate)) {
			return true
		}
	}
	return false
}

func legacyGenericVideoCapabilityConfig() VideoCapabilityConfig {
	return VideoCapabilityConfig{
		References: VideoReferenceConfig{
			PromptMaxChars: DefaultVideoPromptMaxChars,
			MaxImages:      9,
			MaxImageBytes:  30 * 1024 * 1024,
		},
		Duration:          VideoDurationConfig{Selection: "range", Min: 1, Max: 15, Step: 1, Default: 6},
		Ratios:            []string{"16:9", "9:16", "1:1", "4:3", "3:4", "21:9"},
		DefaultRatio:      "16:9",
		Resolutions:       []string{"480p", "720p", "1080p", "1440p", "2160p"},
		DefaultResolution: "720p",
		GenerateAudio:     VideoBooleanConfig{Supported: false, Default: false},
		Watermark:         VideoBooleanConfig{Supported: false, Default: false},
		Operations:        []string{"text_to_video", "image_to_video"},
		DefaultOperation:  "text_to_video",
	}
}

func legacyMuseVideoCapabilityConfig() VideoCapabilityConfig {
	value := legacyGenericVideoCapabilityConfig()
	value.References = VideoReferenceConfig{
		PromptMaxChars: DefaultVideoPromptMaxChars,
		MaxImages:      4,
		MaxImageBytes:  30 * 1024 * 1024,
	}
	value.Duration = VideoDurationConfig{Selection: "range", Min: 1, Max: 30, Step: 1, Default: 5}
	value.Ratios = []string{"16:9", "9:16", "1:1"}
	value.Resolutions = []string{"480p", "720p"}
	return value
}

func legacyMetasoH3VideoCapabilityConfig() VideoCapabilityConfig {
	value := legacyGenericVideoCapabilityConfig()
	maxVideoDuration := 15
	maxAudioDuration := 15
	value.References = VideoReferenceConfig{
		PromptMaxChars:        DefaultVideoPromptMaxChars,
		MaxImages:             9,
		MaxImageBytes:         30 * 1024 * 1024,
		MaxVideos:             3,
		MaxVideoBytes:         50 * 1024 * 1024,
		MaxTotalVideoDuration: &maxVideoDuration,
		MaxAudios:             3,
		MaxAudioBytes:         15 * 1024 * 1024,
		MaxTotalAudioDuration: &maxAudioDuration,
	}
	value.Duration = VideoDurationConfig{
		Selection: "enum",
		Values:    []int{4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30},
		Default:   5,
	}
	value.Ratios = []string{"adaptive", "21:9", "16:9", "4:3", "1:1", "3:4", "9:16"}
	value.Resolutions = []string{"480p", "768P", "1080p", "2K"}
	value.DefaultResolution = "768P"
	value.Watermark = VideoBooleanConfig{Supported: true, Default: false}
	value.Operations = []string{"text_to_video", "image_to_video", "reference_to_video"}
	return value
}

func channelModelCapabilityMissing(raw string) bool {
	value := strings.ToLower(strings.TrimSpace(raw))
	return value == "" || value == "null" || value == "{}"
}
