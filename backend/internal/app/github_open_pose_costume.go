package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"yingce/backend/internal/model"
)

type openPoseCostumeCatalog struct {
	Items []openPoseCostumeRecord `json:"items"`
}

type openPoseCostumeText struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

type openPoseCostumeTag struct {
	ID string `json:"id"`
	ZH string `json:"zh"`
	EN string `json:"en"`
}

type openPoseCostumeVariant struct {
	ID        string              `json:"id"`
	Angle     string              `json:"angle"`
	Label     openPoseCostumeText `json:"label"`
	Thumbnail string              `json:"thumbnail"`
	Image     string              `json:"image"`
	Original  string              `json:"original"`
}

type openPoseCostumeRecord struct {
	ID         string                   `json:"id"`
	Kind       string                   `json:"kind"`
	Code       string                   `json:"code"`
	Source     string                   `json:"source"`
	Collection string                   `json:"collection"`
	Title      openPoseCostumeText      `json:"title"`
	Category   openPoseCostumeText      `json:"category"`
	Series     openPoseCostumeText      `json:"series"`
	Keywords   openPoseCostumeText      `json:"keywords"`
	Tags       []openPoseCostumeTag     `json:"tags"`
	Variants   []openPoseCostumeVariant `json:"variants"`
}

func parseOpenPoseCostumeGalleryItems(payload []byte, source GitHubAssetSource, feed GitHubAssetFeed) ([]githubGalleryItem, error) {
	var catalog openPoseCostumeCatalog
	if err := json.Unmarshal(payload, &catalog); err != nil {
		return nil, fmt.Errorf("Open Pose & Costume 目录解析失败：%w", err)
	}
	if len(catalog.Items) == 0 {
		return nil, errors.New("Open Pose & Costume 目录没有可同步的条目")
	}
	requiredKind := openPoseCostumeFeedKind(feed)
	baseURL := firstNonEmpty(feed.AssetBaseURL, source.AssetBaseURL)
	items := make([]githubGalleryItem, 0, len(catalog.Items))
	seen := map[string]struct{}{}
	for index, record := range catalog.Items {
		kind := strings.ToLower(strings.TrimSpace(record.Kind))
		sourceURL := strings.TrimSpace(record.Source)
		if sourceURL == "" || strings.EqualFold(sourceURL, "custom") || strings.EqualFold(strings.TrimSpace(record.Collection), "custom") {
			continue
		}
		if !strings.HasPrefix(sourceURL, "http://") && !strings.HasPrefix(sourceURL, "https://") {
			continue
		}
		if requiredKind != "" && kind != requiredKind {
			continue
		}
		baseID := firstNonEmpty(record.ID, record.Code, fmt.Sprintf("%d", index+1))
		title := firstNonEmpty(record.Title.ZH, record.Title.EN, record.Code, record.ID)
		category := firstNonEmpty(record.Category.ZH, record.Category.EN)
		series := firstNonEmpty(record.Series.ZH, record.Series.EN)
		keywords := firstNonEmpty(record.Keywords.ZH, record.Keywords.EN)
		tags := make([]string, 0, len(record.Tags))
		for _, tag := range record.Tags {
			if value := firstNonEmpty(tag.ZH, tag.EN, tag.ID); value != "" {
				tags = append(tags, value)
			}
		}
		for _, variant := range record.Variants {
			variantID := strings.TrimSpace(variant.ID)
			if variantID == "" {
				variantID = firstNonEmpty(variant.Angle, "variant")
			}
			recordID := baseID + ":" + variantID
			thumb := resolveGalleryImageURL(baseURL, variant.Thumbnail)
			image := resolveGalleryImageURL(baseURL, variant.Image)
			original := resolveGalleryImageURL(baseURL, variant.Original)
			fullURL := firstNonEmpty(original, image, thumb)
			thumbURL := firstNonEmpty(thumb, image, original)
			if fullURL == "" && thumbURL == "" {
				continue
			}
			angle := firstNonEmpty(variant.Label.ZH, variant.Label.EN, variant.Angle)
			item := openPoseCostumeGalleryItem(source, feed, record, kind, baseID, recordID, title, category, series, keywords, angle, tags, thumbURL, fullURL, len(record.Variants) > 1)
			primary := feed.Name
			switch kind {
			case "pose":
				primary = "人物姿势"
			case "costume":
				primary = "写实服装"
				if strings.Contains(strings.ToLower(sourceURL), "anime") {
					primary = "动画服装"
				}
			case "character":
				primary = "人物形象"
			}
			item.PrimaryCategory, item.SecondaryCategory = normalizeOfficialAssetTaxonomy(primary, firstNonEmpty(category, series))
			item.ContentRating = model.OfficialAssetContentRating(
				"Open Pose & Costume · Open Pose · 姿势",
				item.PrimaryCategory,
				item.SecondaryCategory,
			)
			if _, duplicate := seen[item.ExternalID]; duplicate {
				continue
			}
			seen[item.ExternalID] = struct{}{}
			item.SortOrder = len(items)
			item.Tags = model.NormalizeOfficialAssetTags(item.Tags)
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return nil, errors.New("Open Pose & Costume 目录没有可同步的上游图片条目")
	}
	return items, nil
}

func openPoseCostumeFeedKind(feed GitHubAssetFeed) string {
	switch normalizeGitHubGalleryKind(feed.Kind) {
	case githubGalleryKindPose:
		return "pose"
	case githubGalleryKindCostume, githubGalleryKindAnime:
		return "costume"
	case githubGalleryKindPortrait:
		return "character"
	default:
		return ""
	}
}

func openPoseCostumeGalleryItem(
	source GitHubAssetSource,
	feed GitHubAssetFeed,
	record openPoseCostumeRecord,
	kind, baseID, recordID, title, category, series, keywords, angle string,
	tags []string,
	thumbURL, fullURL string,
	includeAngle bool,
) githubGalleryItem {
	externalID := githubAssetExternalID(source, feed, recordID)
	code := firstNonEmpty(record.Code, baseID)
	commonTags := []string{feed.Name, series, category, angle}
	commonTags = append(commonTags, tags...)
	switch kind {
	case "pose":
		description := "请以参考图作为人物动作与镜头姿势参考，复现“" + title + "”；保持参考人物的身份、五官、发型、服装和外观一致，不复制白模材质。"
		if details := openPoseCostumeDetails(series, category, angle, keywords); details != "" {
			description += details
		}
		return githubGalleryItem{
			ExternalID:           externalID,
			Title:                githubGalleryTitle(feed.Name, code, title, angle),
			Description:          description,
			Tags:                 limitedTags(append([]string{"人物姿势", "姿势参考"}, commonTags...), 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: thumbURL,
			ExternalURL:          fullURL,
		}
	case "costume":
		description := "请参考这套服装的版型、颜色、材质、层次和搭配方式，将服装自然应用到目标人物身上；保持服装结构清晰，不要复制参考图中的展示背景。"
		if details := openPoseCostumeDetails(series, category, angle, keywords); details != "" {
			description += details
		}
		titleAngle := ""
		if includeAngle {
			titleAngle = angle
		}
		return githubGalleryItem{
			ExternalID:           externalID,
			Title:                githubGalleryTitle(feed.Name, code, title, titleAngle),
			Description:          description,
			Tags:                 limitedTags(append([]string{"服装参考"}, commonTags...), 16),
			Category:             model.AssetCategoryMaterial,
			ExternalThumbnailURL: thumbURL,
			ExternalURL:          fullURL,
		}
	default:
		description := "请参考这张虚构人物的脸型、五官比例、发型、肤色和整体造型；不要用于冒充真实人物，也不要声称参考图中的人物为真实人物。"
		if details := openPoseCostumeDetails(series, category, angle, keywords); details != "" {
			description += details
		}
		return githubGalleryItem{
			ExternalID:           externalID,
			Title:                githubGalleryTitle(feed.Name, code, title, angle),
			Description:          description,
			Tags:                 limitedTags(append([]string{"人物形象", "角色参考"}, commonTags...), 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: thumbURL,
			ExternalURL:          fullURL,
		}
	}
}

func openPoseCostumeDetails(series, category, angle, keywords string) string {
	parts := make([]string, 0, 4)
	if series != "" {
		parts = append(parts, "系列："+series)
	}
	if category != "" {
		parts = append(parts, "分类："+category)
	}
	if angle != "" {
		parts = append(parts, "视角："+angle)
	}
	if keywords != "" {
		parts = append(parts, "关键词："+keywords)
	}
	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, "；") + "。"
}
