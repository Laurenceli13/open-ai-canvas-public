package audiovoices

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
)

const Version = "2026-12-26"

//go:embed catalogs.json
var embedded []byte

type Voice struct {
	ID         string `json:"id"`
	Value      string `json:"value"`
	Label      string `json:"label"`
	Name       string `json:"name"`
	Model      string `json:"model"`
	Scene      string `json:"scene"`
	Language   string `json:"language"`
	Gender     string `json:"gender"`
	Age        string `json:"age"`
	Trait      string `json:"trait"`
	VoiceType  string `json:"voiceType"`
	Tier       string `json:"tier"`
	Region     string `json:"region"`
	SampleURL  string `json:"sampleUrl"`
	SampleRate string `json:"sampleRate"`
	Emotion    string `json:"emotion"`
	Search     string `json:"search"`
}

type ProviderCatalog struct {
	Protocol string  `json:"protocol"`
	Voices   []Voice `json:"voices"`
}

type Catalog struct {
	Version   string                     `json:"version"`
	Providers map[string]ProviderCatalog `json:"providers"`
}

var (
	once    sync.Once
	current Catalog
	loadErr error
)

func load() (Catalog, error) {
	once.Do(func() {
		loadErr = json.Unmarshal(embedded, &current)
	})
	return current, loadErr
}

func Providers() ([]string, error) {
	_, err := load()
	if err != nil {
		return nil, err
	}
	return []string{"doubao", "aliyun", "tencent"}, nil
}

func Current(provider string) (ProviderCatalog, bool, error) {
	catalog, err := load()
	if err != nil {
		return ProviderCatalog{}, false, err
	}
	value, ok := catalog.Providers[strings.ToLower(strings.TrimSpace(provider))]
	return value, ok, nil
}

func ProviderForProtocol(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "doubao-streaming-tts":
		return "doubao"
	case "aliyun-cosyvoice", "aliyun_cosyvoice":
		return "aliyun"
	case "tencent-tts", "tencent_tts":
		return "tencent"
	default:
		return ""
	}
}

func ProtocolForProvider(provider string) string {
	catalog, err := load()
	if err != nil {
		return ""
	}
	return catalog.Providers[strings.ToLower(strings.TrimSpace(provider))].Protocol
}

func Voices(provider, model string) ([]Voice, error) {
	catalog, ok, err := Current(provider)
	if err != nil || !ok {
		return nil, err
	}
	model = strings.ToLower(strings.TrimSpace(model))
	result := make([]Voice, 0, len(catalog.Voices))
	for _, voice := range catalog.Voices {
		if model == "" || voice.Model == "" || strings.EqualFold(voice.Model, model) {
			result = append(result, voice)
		}
	}
	return result, nil
}

func Checksum(provider string) (string, error) {
	catalog, ok, err := Current(provider)
	if err != nil || !ok {
		return "", err
	}
	encoded, err := json.Marshal(catalog)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func VoiceTier(protocol, voice string) string {
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	if protocol != "tencent-tts" && protocol != "tencent_tts" {
		return ""
	}
	voice = strings.TrimSpace(voice)
	key := voice
	if strings.HasPrefix(strings.ToLower(key), "tencent:") {
		key = key[len("tencent:"):]
	}
	if catalog, ok, err := Current("tencent"); err == nil && ok {
		for _, item := range catalog.Voices {
			if item.ID == key || item.Value == voice || item.Name == voice || item.Label == voice {
				return item.Tier
			}
		}
	}
	parts := strings.Split(key, ":")
	if len(parts) > 2 {
		return "default"
	}
	id, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil {
		return "default"
	}
	if len(parts) == 2 && strings.TrimSpace(parts[1]) == "" {
		return "default"
	}
	switch {
	case id >= 300_000_000:
		return "clone_basic"
	case id >= 200_000_000 && id < 300_000_000:
		return "clone_2"
	case id >= 100_000_000 && id < 200_000_000:
		return "clone_1"
	case id >= 402_000 && id < 405_000:
		return "super_natural_2"
	case id >= 502_000 && id < 503_000:
		return "super_natural_1"
	case id >= 501_000 && id < 502_000:
		return "large_model"
	case id >= 101_000 && id < 102_000:
		return "premium"
	default:
		return "default"
	}
}

type VoiceChange struct {
	ID      string `json:"id"`
	Model   string `json:"model,omitempty"`
	Name    string `json:"name"`
	OldName string `json:"oldName,omitempty"`
}

type ChangeSet struct {
	Added   []VoiceChange `json:"added"`
	Removed []VoiceChange `json:"removed"`
	Renamed []VoiceChange `json:"renamed"`
	Updated []VoiceChange `json:"updated"`
}

func Compare(previous, next []Voice) ChangeSet {
	oldByKey := make(map[string]Voice, len(previous))
	for _, voice := range previous {
		oldByKey[voice.Model+"\x00"+voice.ID] = voice
	}
	nextByKey := make(map[string]Voice, len(next))
	changes := ChangeSet{Added: []VoiceChange{}, Removed: []VoiceChange{}, Renamed: []VoiceChange{}, Updated: []VoiceChange{}}
	for _, voice := range next {
		key := voice.Model + "\x00" + voice.ID
		nextByKey[key] = voice
		old, exists := oldByKey[key]
		if !exists {
			changes.Added = append(changes.Added, VoiceChange{ID: voice.ID, Model: voice.Model, Name: voice.Label})
			continue
		}
		if old.Label != voice.Label || old.Name != voice.Name {
			changes.Renamed = append(changes.Renamed, VoiceChange{ID: voice.ID, Model: voice.Model, Name: voice.Label, OldName: old.Label})
		} else if old != voice {
			changes.Updated = append(changes.Updated, VoiceChange{ID: voice.ID, Model: voice.Model, Name: voice.Label})
		}
	}
	for _, voice := range previous {
		if _, exists := nextByKey[voice.Model+"\x00"+voice.ID]; !exists {
			changes.Removed = append(changes.Removed, VoiceChange{ID: voice.ID, Model: voice.Model, Name: voice.Label})
		}
	}
	return changes
}
