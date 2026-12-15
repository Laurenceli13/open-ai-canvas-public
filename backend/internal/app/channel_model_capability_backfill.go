package app

import (
	"encoding/json"
	"log/slog"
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

func channelModelCapabilityMissing(raw string) bool {
	value := strings.ToLower(strings.TrimSpace(raw))
	return value == "" || value == "null" || value == "{}"
}
