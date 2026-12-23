package inspirations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"time"

	"yingce/backend/internal/model"
)

const (
	gptImage2PromptsRepo        = "tigerowo/awesome-gpt-image-2-prompts"
	awesomeGPTImageRepo         = "ZeroLu/awesome-gpt-image"
	awesomeGPT4oPromptsRepo     = "ImgEdify/Awesome-GPT4o-Image-Prompts"
	xianyuGPTImage2Repo         = "xianyu110/awesome-gptimage2"
	davidWuGPTImage2PromptsRepo = "davidwuw0811-boop/awesome-gpt-image2-prompts"
	bananaPromptQuickerDataURL  = "https://glidea.github.io/banana-prompt-quicker/prompts.json"
	freestyleflyCasesURL        = "https://raw.githubusercontent.com/freestylefly/awesome-gpt-image-2/main/data/cases.json"
	freestyleflyAssetBaseURL    = "https://raw.githubusercontent.com/freestylefly/awesome-gpt-image-2/main"
)

var gptImage2CaseFiles = []string{
	"README.md", "cases/ad-creative.md", "cases/character.md", "cases/comparison.md",
	"cases/ecommerce.md", "cases/portrait.md", "cases/poster.md", "cases/ui.md",
}

var (
	legacyImageHTML           = regexp.MustCompile(`<img[^>]+src="([^"]+)"`)
	legacyImageMarkdown       = regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)
	legacyMarkdownLink        = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	legacySourceLink          = regexp.MustCompile(`(?i)\*\*(?:来源|Source):\*\*.*?\((https?://[^)]+)\)`)
	legacySourceCredit        = regexp.MustCompile(`(?i)\*\*(?:来源|Source):\*\*.*?\[([^\]]+)\]\((https?://[^)]+)\)`)
	legacyHeading             = regexp.MustCompile(`(?m)^#{2,3}\s+(.+)$`)
	legacyGPTImageCasePattern = regexp.MustCompile("(?s)### Case \\d+: \\[[^\\]]+\\]\\(([^)]+)\\).*?\\*\\*(?:Prompt|提示词):\\*\\*\\s*\\r?\\n\\s*```[\\w-]*\\r?\\n(.*?)\\r?\\n```")
	legacyGPTImageDir         = regexp.MustCompile(`images/\w+_case\d+`)
	legacyAwesomePrompt       = regexp.MustCompile("(?is)\\*\\*(?:Prompt|提示词):\\*\\*\\s*\\r?\\n\\s*```[\\w-]*\\r?\\n(.*?)\\r?\\n```")
	legacyAwesome4oPrompt     = regexp.MustCompile("(?s)- \\*\\*提示词文本：\\*\\*\\s*`(.*?)`")
	legacyAwesome4oAuthor     = regexp.MustCompile(`(?m)- \*\*作者：\*\*\s*\[([^\]]+)\]\(([^)]+)\)`)
)

type legacyGalleryRecord struct {
	ID               any      `json:"id"`
	Title            string   `json:"title"`
	TitleCN          string   `json:"title_cn"`
	TitleEN          string   `json:"title_en"`
	Prompt           string   `json:"prompt"`
	Image            string   `json:"image"`
	CoverURL         string   `json:"coverUrl"`
	Preview          string   `json:"preview"`
	Category         string   `json:"category"`
	CategoryCN       string   `json:"category_cn"`
	SubCategory      string   `json:"sub_category"`
	Author           string   `json:"author"`
	Source           string   `json:"source"`
	SourceURL        string   `json:"sourceUrl"`
	SourceLabel      string   `json:"sourceLabel"`
	Link             string   `json:"link"`
	CreatedAt        string   `json:"createdAt"`
	Created          string   `json:"created"`
	Styles           []string `json:"styles"`
	Scenes           []string `json:"scenes"`
	Tags             []string `json:"tags"`
	ReferenceURLs    []string `json:"referenceImageUrls"`
	ReferenceURLsAlt []string `json:"reference_image_urls"`
}

type legacyGPTImageRecord struct {
	TweetURL string `json:"tweet_url"`
	Author   string `json:"author_handle"`
	Title    string `json:"title"`
	Category string `json:"category"`
	ImageDir string `json:"image_dir"`
	AddedAt  string `json:"added_at"`
}

type legacyGPTImageCaseData struct {
	prompt string
	image  string
}

type legacyParsedItem struct {
	key  string
	item model.InspirationFeedEntry
}

func loadGPTImage2Prompts(ctx context.Context, fetch fetchFunc) (batch, error) {
	data, err := fetch(ctx, githubRaw+gptImage2PromptsRepo+"/main/data/ingested_tweets.json", maxCasesBytes)
	if err != nil {
		return batch{}, err
	}
	var payload struct {
		Records []legacyGPTImageRecord `json:"records"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return batch{}, fmt.Errorf("解析 GPT Image 2 案例索引失败：%w", err)
	}
	cases := map[string]legacyGPTImageCaseData{}
	for _, file := range gptImage2CaseFiles {
		markdown, fetchErr := fetch(ctx, githubRaw+gptImage2PromptsRepo+"/main/"+file, maxReadmeBytes)
		if fetchErr != nil {
			continue
		}
		collectLegacyGPTImageCases(cases, string(markdown), "https://raw.githubusercontent.com/"+gptImage2PromptsRepo+"/main")
	}
	result := newLegacyBatch()
	for _, record := range payload.Records {
		title := strings.TrimSpace(record.Title)
		if title == "" {
			continue
		}
		item, ok := cases[record.TweetURL]
		if !ok || item.prompt == "" {
			item, ok = cases[record.ImageDir]
		}
		if !ok || item.prompt == "" {
			continue
		}
		image, validImage := legacyHTTPSURL("", item.image)
		if !validImage {
			continue
		}
		result.upstream++
		category := legacyCategoryLabel(result.categories, record.Category)
		entry := model.InspirationFeedEntry{
			ID:          legacyID("gpt-image-2-prompts", firstNonEmpty(record.TweetURL, record.ImageDir, title)),
			SourceID:    "gpt-image-2-prompts",
			Mode:        "image",
			Title:       clipText(title, titleLimit),
			Description: clipText(item.prompt, descriptionLimit),
			Image:       image,
			Prompt:      item.prompt,
			Category:    category,
			Tags:        cleanTags([]string{"gpt-image-2", record.Category}),
			Credit:      clipText(record.Author, creditLimit),
			SourceURL:   optionalURL(record.TweetURL),
			PublishedAt: legacyTime(record.AddedAt),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if result.upstream == 0 {
		return batch{}, errors.New("GPT Image 2 Prompts 没有解析出有效案例，上游格式可能已变化")
	}
	return result, nil
}

func collectLegacyGPTImageCases(cases map[string]legacyGPTImageCaseData, markdown, baseURL string) {
	for _, match := range legacyGPTImageCasePattern.FindAllStringSubmatch(markdown, -1) {
		prompt := strings.TrimSpace(match[2])
		if prompt == "" {
			continue
		}
		images := legacyMarkdownImages(baseURL, match[0])
		image := ""
		if len(images) > 0 {
			image = images[0]
		}
		item := legacyGPTImageCaseData{prompt: prompt, image: image}
		cases[match[1]] = item
		if dir := legacyGPTImageDir.FindString(match[0]); dir != "" {
			cases[dir] = item
		}
	}
}

func loadAwesomeGPTImage(ctx context.Context, fetch fetchFunc) (batch, error) {
	var (
		english       []legacyParsedItem
		chinese       []legacyParsedItem
		englishLabels map[string]string
		chineseLabels map[string]string
		errs          []string
	)
	if data, err := fetch(ctx, githubRaw+awesomeGPTImageRepo+"/main/README.md", maxReadmeBytes); err == nil {
		english, englishLabels = parseLegacyAwesomeGPTImage(string(data), "https://raw.githubusercontent.com/"+awesomeGPTImageRepo+"/main")
	} else {
		errs = append(errs, err.Error())
	}
	if data, err := fetch(ctx, githubRaw+awesomeGPTImageRepo+"/main/README.zh-CN.md", maxReadmeBytes); err == nil {
		chinese, chineseLabels = parseLegacyAwesomeGPTImage(string(data), "https://raw.githubusercontent.com/"+awesomeGPTImageRepo+"/main")
	} else {
		errs = append(errs, err.Error())
	}
	if len(english) == 0 && len(chinese) == 0 {
		return batch{}, fmt.Errorf("Awesome GPT Image 中英文提示词源均解析失败：%s", strings.Join(errs, "；"))
	}
	result := newLegacyBatch()
	for code, label := range englishLabels {
		result.categories[code] = label
	}
	for code, label := range chineseLabels {
		result.categories[code] = label
	}
	localized := map[string]model.InspirationFeedEntry{}
	for _, item := range chinese {
		localized[item.key] = item.item
	}
	seen := map[string]bool{}
	appendItem := func(parsed legacyParsedItem) {
		if parsed.key != "" {
			if seen[parsed.key] {
				return
			}
			seen[parsed.key] = true
		}
		result.upstream++
		result.entries = append(result.entries, withContentHash(parsed.item))
	}
	for _, parsed := range english {
		if localizedItem, ok := localized[parsed.key]; ok && parsed.key != "" {
			parsed.item = localizedItem
		}
		appendItem(parsed)
	}
	for _, parsed := range chinese {
		appendItem(parsed)
	}
	if result.upstream == 0 {
		return batch{}, errors.New("Awesome GPT Image 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

func parseLegacyAwesomeGPTImage(markdown, baseURL string) ([]legacyParsedItem, map[string]string) {
	result := newLegacyBatch()
	var items []legacyParsedItem
	for _, section := range legacySplitBefore(markdown, "## ") {
		heading := strings.TrimSpace(firstSubmatch(legacyHeading, section))
		label := legacyHeadingLabel(heading)
		for _, block := range legacySplitBefore(section, "### ") {
			title := strings.TrimSpace(legacyMarkdownLink.ReplaceAllString(firstSubmatch(legacyHeading, block), "$1"))
			prompt := strings.TrimSpace(firstSubmatch(legacyAwesomePrompt, block))
			if title == "" || prompt == "" {
				continue
			}
			images := legacyMarkdownImages(baseURL, block)
			image := ""
			if len(images) > 0 {
				image = images[0]
			}
			if _, ok := httpsURL(image); !ok {
				continue
			}
			key := firstNonEmpty(image, firstSubmatch(legacySourceLink, block), title)
			credit, sourceURL := "", ""
			if match := legacySourceCredit.FindStringSubmatch(block); len(match) == 3 {
				credit, sourceURL = strings.TrimSpace(match[1]), optionalURL(match[2])
			}
			entry := model.InspirationFeedEntry{
				ID:          legacyID("awesome-gpt-image", key),
				SourceID:    "awesome-gpt-image",
				Mode:        "image",
				Title:       clipText(title, titleLimit),
				Description: clipText(prompt, descriptionLimit),
				Image:       image,
				Prompt:      prompt,
				Category:    legacyCategoryLabel(result.categories, label),
				Tags:        cleanTags([]string{"gpt-image", label}),
				Credit:      clipText(credit, creditLimit),
				SourceURL:   sourceURL,
			}
			items = append(items, legacyParsedItem{key: key, item: withContentHash(entry)})
		}
	}
	return items, result.categories
}

func loadAwesomeGPT4oPrompts(ctx context.Context, fetch fetchFunc) (batch, error) {
	data, err := fetch(ctx, githubRaw+awesomeGPT4oPromptsRepo+"/main/README.zh-CN.md", maxReadmeBytes)
	if err != nil {
		return batch{}, err
	}
	result := newLegacyBatch()
	baseURL := "https://raw.githubusercontent.com/" + awesomeGPT4oPromptsRepo + "/main"
	for _, block := range legacySplitBefore(string(data), "### ") {
		title := strings.TrimSpace(firstSubmatch(legacyHeading, block))
		prompt := strings.TrimSpace(firstSubmatch(legacyAwesome4oPrompt, block))
		if title == "" || prompt == "" {
			continue
		}
		images := legacyMarkdownImages(baseURL, block)
		image := ""
		if len(images) > 0 {
			image = images[0]
		}
		if _, ok := httpsURL(image); !ok {
			continue
		}
		result.upstream++
		authorMatch := legacyAwesome4oAuthor.FindStringSubmatch(block)
		credit, sourceURL := "", ""
		if len(authorMatch) == 3 {
			credit, sourceURL = strings.TrimSpace(authorMatch[1]), optionalURL(authorMatch[2])
		}
		key := firstNonEmpty(image, sourceURL, title)
		entry := model.InspirationFeedEntry{
			ID:          legacyID("awesome-gpt4o-image-prompts", key),
			SourceID:    "awesome-gpt4o-image-prompts",
			Mode:        "image",
			Title:       clipText(title, titleLimit),
			Description: clipText(prompt, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    legacyCategoryLabel(result.categories, "GPT-4o 图像"),
			Tags:        cleanTags([]string{"gpt4o", "gpt-image"}),
			Credit:      clipText(credit, creditLimit),
			SourceURL:   sourceURL,
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if result.upstream == 0 {
		return batch{}, errors.New("Awesome GPT4o Image Prompts 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

func loadXianyuGPTImage2(ctx context.Context, fetch fetchFunc) (batch, error) {
	result := newLegacyBatch()
	baseURL := "https://raw.githubusercontent.com/" + xianyuGPTImage2Repo + "/main"
	if data, err := fetch(ctx, githubRaw+xianyuGPTImage2Repo+"/main/README.md", maxReadmeBytes); err == nil {
		parseLegacyXianyuMarkdown(&result, string(data), baseURL)
	}
	if data, err := fetch(ctx, githubRaw+xianyuGPTImage2Repo+"/main/data/latest-prompts.json", maxCasesBytes); err == nil {
		parseLegacyXianyuLatest(&result, data)
	}
	if len(result.entries) == 0 {
		return batch{}, errors.New("Xianyu Awesome GPT Image 2 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

func parseLegacyXianyuMarkdown(result *batch, markdown, baseURL string) {
	section := legacyMarkdownSection(markdown, "## 提示词合集", "## 高级技巧")
	if section == "" {
		return
	}
	currentCategory, currentTitle := "", ""
	lines := []string{}
	finish := func() {
		if currentTitle == "" || currentCategory == "补充案例提示词" {
			return
		}
		block := strings.Join(lines, "\n")
		prompt := legacyXianyuCodeBlock(block)
		if prompt == "" {
			prompt = legacyXianyuFallback(block)
		}
		if prompt == "" {
			return
		}
		images := legacyMarkdownImages(baseURL, block)
		image := ""
		if len(images) > 0 {
			image = images[0]
		}
		if _, ok := httpsURL(image); !ok {
			return
		}
		result.upstream++
		key := firstNonEmpty(image, currentCategory+"\n"+currentTitle)
		entry := model.InspirationFeedEntry{
			ID:          legacyID("xianyu-awesome-gptimage2", key),
			SourceID:    "xianyu-awesome-gptimage2",
			Mode:        "image",
			Title:       clipText(currentTitle, titleLimit),
			Description: clipText(prompt, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    legacyCategoryLabel(result.categories, currentCategory),
			Tags:        cleanTags([]string{"gpt-image-2", currentCategory}),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "### ") {
			finish()
			currentCategory = legacyXianyuCategoryLabel(strings.TrimSpace(strings.TrimPrefix(line, "### ")))
			currentTitle, lines = "", nil
			continue
		}
		if strings.HasPrefix(line, "#### ") {
			finish()
			currentTitle = legacyXianyuPromptTitle(strings.TrimSpace(strings.TrimPrefix(line, "#### ")))
			lines = nil
			continue
		}
		if currentTitle != "" {
			lines = append(lines, line)
		}
	}
	finish()
}

func parseLegacyXianyuLatest(result *batch, data []byte) {
	var payload struct {
		Dates []struct {
			Items []struct {
				XURL            string   `json:"x_url"`
				URL             string   `json:"url"`
				Author          string   `json:"author"`
				CreatedAt       string   `json:"created_at"`
				Prompt          string   `json:"prompt"`
				Reason          string   `json:"reason"`
				ImageURLs       []string `json:"image_urls"`
				PrimaryImageURL string   `json:"primary_image_url"`
			} `json:"items"`
		} `json:"dates"`
		Items []struct {
			XURL            string   `json:"x_url"`
			URL             string   `json:"url"`
			Author          string   `json:"author"`
			CreatedAt       string   `json:"created_at"`
			Prompt          string   `json:"prompt"`
			Reason          string   `json:"reason"`
			ImageURLs       []string `json:"image_urls"`
			PrimaryImageURL string   `json:"primary_image_url"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return
	}
	seen := map[string]bool{}
	appendItem := func(xURL, url, author, createdAt, prompt, reason string, images []string, primary string) {
		prompt = strings.TrimSpace(prompt)
		if prompt == "" {
			return
		}
		key := firstNonEmpty(xURL, url, author+createdAt+prompt)
		if seen[key] {
			return
		}
		seen[key] = true
		image := strings.TrimSpace(primary)
		if image == "" {
			for _, candidate := range images {
				if image = strings.TrimSpace(candidate); image != "" {
					break
				}
			}
		}
		if _, ok := httpsURL(image); !ok {
			return
		}
		result.upstream++
		title := firstNonEmpty(reason, author, "X Prompt")
		entry := model.InspirationFeedEntry{
			ID:          legacyID("xianyu-awesome-gptimage2", key),
			SourceID:    "xianyu-awesome-gptimage2",
			Mode:        "image",
			Title:       clipText(title, titleLimit),
			Description: clipText(prompt, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    legacyCategoryLabel(result.categories, "最新 X 案例"),
			Tags:        cleanTags([]string{"gpt-image-2", "x"}),
			Credit:      clipText(author, creditLimit),
			SourceURL:   optionalURL(firstNonEmpty(xURL, url)),
			PublishedAt: legacyTime(createdAt),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	for _, group := range payload.Dates {
		for _, item := range group.Items {
			appendItem(item.XURL, item.URL, item.Author, item.CreatedAt, item.Prompt, item.Reason, item.ImageURLs, item.PrimaryImageURL)
		}
	}
	for _, item := range payload.Items {
		appendItem(item.XURL, item.URL, item.Author, item.CreatedAt, item.Prompt, item.Reason, item.ImageURLs, item.PrimaryImageURL)
	}
}

func loadDavidWuGPTImage2Prompts(ctx context.Context, fetch fetchFunc) (batch, error) {
	data, err := fetch(ctx, githubRaw+davidWuGPTImage2PromptsRepo+"/main/prompts.json", maxCasesBytes)
	if err != nil {
		return batch{}, err
	}
	var records []struct {
		ID         any    `json:"id"`
		TitleEN    string `json:"title_en"`
		TitleCN    string `json:"title_cn"`
		Category   string `json:"category"`
		CategoryCN string `json:"category_cn"`
		Prompt     string `json:"prompt"`
		Note       string `json:"note"`
		Author     string `json:"author"`
		Source     string `json:"source"`
		NeedsRef   bool   `json:"needs_ref"`
		Image      string `json:"image"`
	}
	if err := json.Unmarshal(data, &records); err != nil {
		return batch{}, fmt.Errorf("解析 David Wu 提示词失败：%w", err)
	}
	result := newLegacyBatch()
	baseURL := "https://raw.githubusercontent.com/" + davidWuGPTImage2PromptsRepo + "/main"
	for _, record := range records {
		title := firstNonEmpty(record.TitleCN, record.TitleEN)
		prompt := strings.TrimSpace(record.Prompt)
		if title == "" || prompt == "" {
			continue
		}
		image, ok := legacyHTTPSURL(baseURL, record.Image)
		if !ok {
			continue
		}
		result.upstream++
		key := firstNonEmpty(legacyAnyString(record.ID), image, title)
		description := firstNonEmpty(record.Note, prompt)
		tags := []string{"gpt-image-2", record.CategoryCN, record.Category, record.Author, record.Source}
		if record.NeedsRef {
			tags = append(tags, "需要参考图")
		}
		entry := model.InspirationFeedEntry{
			ID:          legacyID("davidwu-gpt-image2-prompts", key),
			SourceID:    "davidwu-gpt-image2-prompts",
			Mode:        "image",
			Title:       clipText(title, titleLimit),
			Description: clipText(description, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    legacyCategoryLabel(result.categories, firstNonEmpty(record.CategoryCN, record.Category)),
			Tags:        cleanTags(tags),
			Credit:      clipText(record.Author, creditLimit),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if result.upstream == 0 {
		return batch{}, errors.New("David Wu GPT Image 2 Prompts 没有解析出有效提示词，上游格式可能已变化")
	}
	return result, nil
}

func loadBananaPromptQuicker(ctx context.Context, fetch fetchFunc) (batch, error) {
	return loadLegacyStandardJSON(ctx, fetch, "banana-prompt-quicker", bananaPromptQuickerDataURL, "", "Banana Prompt")
}

func loadFreestyleflyGPTImage2(ctx context.Context, fetch fetchFunc) (batch, error) {
	return loadLegacyStandardJSON(ctx, fetch, "freestylefly-gpt-image-2", freestyleflyCasesURL, freestyleflyAssetBaseURL, "Freestylefly GPT Image")
}

func loadLegacyStandardJSON(ctx context.Context, fetch fetchFunc, sourceID, dataURL, assetBaseURL, defaultCategory string) (batch, error) {
	data, err := fetch(ctx, dataURL, maxCasesBytes)
	if err != nil {
		return batch{}, err
	}
	records, err := decodeLegacyStandardRecords(data)
	if err != nil {
		return batch{}, err
	}
	linkCounts := map[string]int{}
	for _, record := range records {
		if link := strings.TrimSpace(record.Link); link != "" {
			linkCounts[link]++
		}
	}
	seenLinks := map[string]bool{}
	result := newLegacyBatch()
	for _, record := range records {
		title := firstNonEmpty(record.Title, record.TitleCN, record.TitleEN)
		prompt := strings.TrimSpace(record.Prompt)
		if title == "" || prompt == "" {
			continue
		}
		image, ok := legacyHTTPSURL(assetBaseURL, firstNonEmpty(record.CoverURL, record.Preview, record.Image))
		if !ok {
			continue
		}
		result.upstream++
		categoryParts := make([]string, 0, 2)
		for _, value := range []string{record.Category, record.SubCategory} {
			if value = strings.TrimSpace(value); value != "" && !slices.Contains(categoryParts, value) {
				categoryParts = append(categoryParts, value)
			}
		}
		categoryLabel := strings.Join(categoryParts, " · ")
		if categoryLabel == "" {
			categoryLabel = defaultCategory
		}
		tags := append([]string{}, record.Tags...)
		tags = append(tags, record.Styles...)
		tags = append(tags, record.Scenes...)
		tags = append(tags, record.Category, record.SubCategory)
		key := firstNonEmpty(legacyAnyString(record.ID), record.SourceURL, record.Link, image, title)
		if link := strings.TrimSpace(record.Link); link != "" && key == link && linkCounts[link] > 1 {
			if seenLinks[link] {
				key = link + "\x1f" + image
			} else {
				seenLinks[link] = true
			}
		}
		entry := model.InspirationFeedEntry{
			ID:          legacyID(sourceID, key),
			SourceID:    sourceID,
			Mode:        "image",
			Title:       clipText(title, titleLimit),
			Description: clipText(prompt, descriptionLimit),
			Image:       image,
			Prompt:      prompt,
			Category:    legacyCategoryLabel(result.categories, categoryLabel),
			Tags:        cleanTags(tags),
			Credit:      clipText(firstNonEmpty(record.SourceLabel, record.Author), creditLimit),
			SourceURL:   optionalURL(firstNonEmpty(record.SourceURL, record.Link)),
			PublishedAt: legacyTime(firstNonEmpty(record.CreatedAt, record.Created)),
		}
		result.entries = append(result.entries, withContentHash(entry))
	}
	if result.upstream == 0 {
		return batch{}, fmt.Errorf("%s 没有解析出有效提示词，上游格式可能已变化", defaultCategory)
	}
	return result, nil
}

func decodeLegacyStandardRecords(data []byte) ([]legacyGalleryRecord, error) {
	var list []legacyGalleryRecord
	if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 {
		return list, nil
	}
	var wrapper struct {
		Cases   []legacyGalleryRecord `json:"cases"`
		Prompts []legacyGalleryRecord `json:"prompts"`
		Records []legacyGalleryRecord `json:"records"`
		Items   []legacyGalleryRecord `json:"items"`
		Data    []legacyGalleryRecord `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}
	for _, candidate := range [][]legacyGalleryRecord{wrapper.Cases, wrapper.Prompts, wrapper.Records, wrapper.Items, wrapper.Data} {
		if len(candidate) > 0 {
			return candidate, nil
		}
	}
	return nil, errors.New("标准 JSON 中没有提示词数组")
}

func newLegacyBatch() batch {
	return batch{categories: map[string]string{}}
}

func legacyCategoryLabel(categories map[string]string, label string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "未分类"
	}
	code := categoryCode(label)
	if code == "" {
		digest := sha256.Sum256([]byte(label))
		code = "c-" + hex.EncodeToString(digest[:6])
	}
	if categories != nil {
		categories[code] = label
	}
	return code
}

func legacyID(sourceID, key string) string {
	key = strings.TrimSpace(key)
	digest := sha256.Sum256([]byte(key))
	id := sourceID + ":" + hex.EncodeToString(digest[:8])
	if len(id) > maxIDLength {
		return id[:maxIDLength]
	}
	return id
}

func legacyHTTPSURL(baseURL, raw string) (string, bool) {
	raw = html.UnescapeString(strings.TrimSpace(raw))
	if raw == "" {
		return "", false
	}
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return httpsURL(raw)
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return "", false
	}
	return httpsURL(baseURL + "/" + strings.TrimLeft(strings.TrimPrefix(raw, "."), "/"))
}

func legacyMarkdownImages(baseURL, block string) []string {
	seen := map[string]bool{}
	var images []string
	for _, pattern := range []*regexp.Regexp{legacyImageHTML, legacyImageMarkdown} {
		for _, match := range pattern.FindAllStringSubmatch(block, -1) {
			if len(match) < 2 {
				continue
			}
			image, ok := legacyHTTPSURL(baseURL, match[1])
			if !ok || seen[image] {
				continue
			}
			seen[image] = true
			images = append(images, image)
		}
	}
	return images
}

func legacySplitBefore(markdown, prefix string) []string {
	lines := strings.Split(markdown, "\n")
	var blocks []string
	var current []string
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) && len(current) > 0 {
			blocks = append(blocks, strings.Join(current, "\n"))
			current = nil
		}
		current = append(current, line)
	}
	return append(blocks, strings.Join(current, "\n"))
}

func legacyHeadingLabel(value string) string {
	value = strings.TrimSpace(value)
	if match := legacyMarkdownLink.FindStringSubmatch(value); len(match) == 2 {
		value = strings.TrimSpace(match[1])
	}
	value = strings.TrimLeft(value, "#*-0123456789.、 ")
	return strings.TrimSpace(value)
}

func legacyMarkdownSection(markdown, startHeading, endHeading string) string {
	start := strings.Index(markdown, startHeading)
	if start < 0 {
		return ""
	}
	rest := markdown[start+len(startHeading):]
	end := strings.Index(rest, endHeading)
	if end < 0 {
		return markdown[start:]
	}
	return markdown[start : start+len(startHeading)+end]
}

func legacyXianyuCategoryLabel(value string) string {
	value = strings.TrimSpace(value)
	for _, sep := range []string{"、", ".", "．", " "} {
		if index := strings.Index(value, sep); index >= 0 {
			prefix := strings.TrimSpace(value[:index])
			if prefix != "" && len([]rune(prefix)) <= 4 {
				return strings.TrimSpace(value[index+len(sep):])
			}
			break
		}
	}
	return value
}

func legacyXianyuPromptTitle(value string) string {
	value = strings.TrimSpace(value)
	if index := strings.Index(value, " "); index > 0 {
		prefix := value[:index]
		if strings.Contains(prefix, ".") || strings.Contains(prefix, "．") {
			return strings.TrimSpace(value[index+1:])
		}
	}
	return value
}

func legacyXianyuCodeBlock(block string) string {
	var lines []string
	inCode := false
	for _, line := range strings.Split(block, "\n") {
		text := strings.TrimSpace(line)
		if strings.HasPrefix(text, "```") {
			if inCode {
				break
			}
			inCode = true
			continue
		}
		if inCode {
			lines = append(lines, line)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func legacyXianyuFallback(block string) string {
	var lines []string
	for _, line := range strings.Split(block, "\n") {
		text := strings.TrimSpace(line)
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, "---") ||
			strings.HasPrefix(text, "![") || strings.HasPrefix(text, "|") || strings.HasPrefix(text, ">") ||
			strings.HasPrefix(text, "```") || strings.HasPrefix(text, "- 原文链接") ||
			strings.HasPrefix(text, "- 公众号") || strings.HasPrefix(text, "- 作者") ||
			strings.HasPrefix(text, "- 本次补充") || strings.HasPrefix(text, "- 说明") {
			continue
		}
		text = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(text, "-")), "*"))
		if strings.HasPrefix(text, "提示词：") {
			text = strings.TrimSpace(strings.TrimPrefix(text, "提示词："))
		}
		if text != "" && !strings.HasPrefix(text, "http") {
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, "\n")
}

func legacyTime(value string) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, time.RFC1123Z, time.RFC1123, "2006-01-02"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			parsed = parsed.UTC()
			return &parsed
		}
	}
	return nil
}

func legacyAnyString(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case float64:
		if typed == 0 {
			return ""
		}
		return fmt.Sprintf("%.0f", typed)
	case json.Number:
		return typed.String()
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
