package inspirations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"yingce/backend/internal/model"
)

const (
	museVideoPromptsRepo = "apimodels/muse-video-prompts"
	museAigenRepo        = "museaigen/awesome-muse-prompts"
	museVideoFallbackURL = "https://opengraph.githubassets.com/1/apimodels/muse-video-prompts"
)

type museVideoPromptRecord struct {
	ID         string   `json:"id"`
	TitleEN    string   `json:"title_en"`
	TitleZH    string   `json:"title_zh"`
	Category   string   `json:"category"`
	CategoryZH string   `json:"category_zh"`
	Language   string   `json:"language"`
	Author     string   `json:"author"`
	URL        string   `json:"url"`
	PosterURL  string   `json:"poster_url"`
	Text       string   `json:"text"`
	TextAlt    []string `json:"text_alt"`
	Date       string   `json:"date"`
	Seconds    float64  `json:"seconds"`
	Aspect     string   `json:"aspect"`
	NeedsRef   bool     `json:"needs_reference"`
	UsageNote  string   `json:"usage_note"`
}

func loadMuseVideoPrompts(ctx context.Context, fetch fetchFunc) (batch, error) {
	data, err := fetch(ctx, githubRaw+museVideoPromptsRepo+"/main/data/prompts.json", maxCasesBytes)
	if err != nil {
		return batch{}, err
	}
	var records []museVideoPromptRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return batch{}, fmt.Errorf("解析 Muse Video Prompts 失败：%w", err)
	}
	result := newLegacyBatch()
	for _, record := range records {
		title := firstNonEmpty(record.TitleZH, record.TitleEN, record.ID)
		prompt := strings.TrimSpace(record.Text)
		if prompt == "" {
			for _, alternate := range record.TextAlt {
				if prompt = strings.TrimSpace(alternate); prompt != "" {
					break
				}
			}
		}
		if strings.TrimSpace(record.ID) == "" || title == "" || prompt == "" {
			continue
		}
		result.upstream++

		image, ok := httpsURL(record.PosterURL)
		if !ok {
			image, _ = httpsURL(museVideoFallbackURL)
		}
		category := categoryCode(record.Category)
		categoryLabel := firstNonEmpty(record.CategoryZH, record.Category, "Muse Video")
		if category == "" {
			category = legacyCategoryLabel(result.categories, categoryLabel)
		} else {
			result.categories[category] = categoryLabel
		}
		tags := []string{"Muse Video", categoryLabel, record.Language, record.Aspect}
		if record.Seconds > 0 {
			tags = append(tags, strconv.FormatFloat(record.Seconds, 'f', -1, 64)+"秒")
		}
		if record.NeedsRef {
			tags = append(tags, "需要参考图")
		}
		description := categoryLabel
		if strings.TrimSpace(record.UsageNote) != "" {
			description = record.UsageNote
		}
		entry := model.InspirationFeedEntry{
			ID:          "muse-video-prompts:" + strings.TrimSpace(record.ID),
			SourceID:    "muse-video-prompts",
			Mode:        "video",
			Title:       clipText(title, titleLimit),
			Description: clipText(description, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    category,
			Tags:        cleanTags(tags),
			Credit:      clipText(record.Author, creditLimit),
			SourceURL:   optionalURL(record.URL),
			PublishedAt: legacyTime(record.Date),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if len(result.entries) == 0 {
		return batch{}, errors.New("Muse Video Prompts 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

type museAigenCatalog struct {
	Topics  []museAigenTopic  `json:"topics"`
	Prompts []museAigenPrompt `json:"prompts"`
}

type museAigenTopic struct {
	Slug    string `json:"slug"`
	TitleEN string `json:"titleEn"`
	TitleZH string `json:"titleZh"`
}

type museAigenPrompt struct {
	Slug       string   `json:"slug"`
	TopicSlug  string   `json:"topicSlug"`
	Kind       string   `json:"kind"`
	ModelName  string   `json:"modelName"`
	TagsZH     []string `json:"tagsZh"`
	Ratio      string   `json:"ratio"`
	TitleEN    string   `json:"titleEn"`
	TitleZH    string   `json:"titleZh"`
	PromptEN   string   `json:"promptEn"`
	PromptZH   string   `json:"promptZh"`
	CoverURL   string   `json:"coverUrl"`
	LocalThumb string   `json:"localThumb"`
	SourceURL  string   `json:"sourceUrl"`
	URLZH      string   `json:"urlZh"`
	URLEN      string   `json:"urlEn"`
}

func loadMuseAigenPrompts(ctx context.Context, fetch fetchFunc) (batch, error) {
	data, err := fetch(ctx, githubRaw+museAigenRepo+"/main/data/prompts.json", maxCasesBytes)
	if err != nil {
		return batch{}, err
	}
	var catalog museAigenCatalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return batch{}, fmt.Errorf("解析 MuseAIGen 提示词失败：%w", err)
	}
	result := newLegacyBatch()
	topicLabels := make(map[string]string, len(catalog.Topics))
	for _, topic := range catalog.Topics {
		slug := categoryCode(topic.Slug)
		if slug == "" {
			continue
		}
		label := firstNonEmpty(topic.TitleZH, topic.TitleEN, topic.Slug)
		topicLabels[slug] = label
		result.categories[slug] = label
	}
	assetBase := githubRaw + museAigenRepo + "/main/"
	for _, record := range catalog.Prompts {
		slug := strings.TrimSpace(record.Slug)
		title := firstNonEmpty(record.TitleZH, record.TitleEN, slug)
		prompt := firstNonEmpty(record.PromptZH, record.PromptEN)
		if slug == "" || title == "" || prompt == "" {
			continue
		}
		mode := strings.ToLower(strings.TrimSpace(record.Kind))
		if mode != "image" && mode != "video" {
			mode = "video"
		}
		image, ok := httpsURL(record.CoverURL)
		if !ok {
			image, ok = legacyHTTPSURL(assetBase, record.LocalThumb)
		}
		if !ok {
			continue
		}
		result.upstream++

		category := categoryCode(record.TopicSlug)
		categoryLabel := topicLabels[category]
		if category == "" || categoryLabel == "" {
			if mode == "image" {
				category, categoryLabel = "muse-image", "Muse 图片"
			} else {
				category, categoryLabel = "muse-video", "Muse 视频"
			}
			result.categories[category] = categoryLabel
		}
		sourceURL := optionalURL(firstNonEmpty(record.SourceURL, record.URLZH, record.URLEN))
		credit := museAigenCredit(sourceURL)
		if credit == "" {
			credit = "MuseAIGen"
		}
		tags := append([]string{"Muse Video"}, record.TagsZH...)
		if mode == "image" {
			tags[0] = "Muse Image"
		}
		tags = append(tags, record.ModelName, record.Ratio)
		entry := model.InspirationFeedEntry{
			ID:          "museaigen:" + slug,
			SourceID:    "museaigen",
			Mode:        mode,
			Title:       clipText(title, titleLimit),
			Description: clipText(categoryLabel, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    category,
			Tags:        cleanTags(tags),
			Credit:      clipText(credit, creditLimit),
			SourceURL:   sourceURL,
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if len(result.entries) == 0 {
		return batch{}, errors.New("MuseAIGen 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

func museAigenCredit(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Host != "x.com" && parsed.Host != "twitter.com" && parsed.Host != "www.x.com" && parsed.Host != "www.twitter.com") {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" || strings.EqualFold(parts[0], "i") {
		return ""
	}
	return "@" + parts[0]
}
