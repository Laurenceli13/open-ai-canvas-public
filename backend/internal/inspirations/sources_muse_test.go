package inspirations

import (
	"context"
	"strings"
	"testing"
)

func TestMuseVideoPromptsLoaderPreservesAttributionAndAvailableMedia(t *testing.T) {
	payload := `[
		{
			"id":"MV001",
			"title_zh":"午后居家·落地镜与黑猫",
			"title_en":"Afternoon at home",
			"category":"multi-shot-reference",
			"category_zh":"多镜头卡点（参考图模板）",
			"language":"Chinese",
			"author":"@beizhi606",
			"url":"https://x.com/beizhi606/status/1",
			"poster_url":"https://pbs.twimg.com/example.jpg",
			"text":"中文完整提示词",
			"date":"2026-10-23",
			"seconds":10.11,
			"aspect":"16:9",
			"needs_reference":true
		},
		{
			"id":"MV002",
			"title_en":"Text-only prompt",
			"category":"cinematic-story",
			"category_zh":"电影感 / 剧情",
			"author":"@creator",
			"url":"https://x.com/creator/status/2",
			"poster_url":"",
			"text":"Text-only prompt body",
			"date":"2026-10-24"
		}
	]`
	got, err := loadMuseVideoPrompts(context.Background(), legacyFetch(map[string]string{
		githubRaw + museVideoPromptsRepo + "/main/data/prompts.json": payload,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.upstream != 2 || len(got.entries) != 2 {
		t.Fatalf("batch = %#v", got)
	}
	first := got.entries[0]
	if first.ID != "muse-video-prompts:MV001" || first.SourceID != "muse-video-prompts" || first.Mode != "video" {
		t.Fatalf("first identity = %#v", first)
	}
	if first.Title != "午后居家·落地镜与黑猫" || first.Prompt != "中文完整提示词" || first.Credit != "@beizhi606" {
		t.Fatalf("first content = %#v", first)
	}
	if first.SourceURL != "https://x.com/beizhi606/status/1" || first.Category != "multi-shot-reference" {
		t.Fatalf("first source/category = %#v", first)
	}
	if first.Image != "https://pbs.twimg.com/example.jpg" || got.categories[first.Category] != "多镜头卡点（参考图模板）" {
		t.Fatalf("first media/categories = %#v / %#v", first, got.categories)
	}
	if !strings.Contains(strings.Join(first.Tags, ","), "需要参考图") || !strings.Contains(strings.Join(first.Tags, ","), "10.11秒") {
		t.Fatalf("first tags = %#v", first.Tags)
	}
	second := got.entries[1]
	if second.Image != "" {
		t.Fatalf("missing cover should stay empty, got %q", second.Image)
	}
}

func TestMuseAigenLoaderUsesChinesePromptAndDerivesCredit(t *testing.T) {
	payload := `{
		"topics":[
			{"slug":"selfie-vlog-video","titleEn":"Selfie Vlog","titleZh":"自拍Vlog"}
		],
		"prompts":[
			{
				"slug":"selfie-one",
				"topicSlug":"selfie-vlog-video",
				"kind":"video",
				"modelName":"Muse Video",
				"tagsZh":["自拍Vlog","情绪特写"],
				"ratio":"9:16",
				"titleZh":"暗室自拍",
				"titleEn":"Dark room selfie",
				"promptZh":"中文提示词正文",
				"promptEn":"English prompt body",
				"coverUrl":"https://img.example/cover.webp",
				"localThumb":"assets/thumbs/selfie.jpg",
				"sourceUrl":"https://x.com/bobolv235824/status/3",
				"urlZh":"https://museaigen.com/gallery/selfie-one"
			},
			{
				"slug":"image-one",
				"topicSlug":"",
				"kind":"image",
				"modelName":"Muse Image",
				"titleZh":"图片提示词",
				"promptZh":"中文图片提示词",
				"coverUrl":"",
				"localThumb":"assets/thumbs/image.jpg",
				"urlEn":"https://museaigen.com/gallery/image-one"
			}
		]
	}`
	got, err := loadMuseAigenPrompts(context.Background(), legacyFetch(map[string]string{
		githubRaw + museAigenRepo + "/main/data/prompts.json": payload,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.upstream != 2 || len(got.entries) != 2 {
		t.Fatalf("batch = %#v", got)
	}
	first := got.entries[0]
	if first.ID != "museaigen:selfie-one" || first.Prompt != "中文提示词正文" || first.Credit != "@bobolv235824" {
		t.Fatalf("first = %#v", first)
	}
	if first.Category != "selfie-vlog-video" || got.categories[first.Category] != "自拍Vlog" || first.SourceURL != "https://x.com/bobolv235824/status/3" {
		t.Fatalf("first category/source = %#v / %#v", first, got.categories)
	}
	second := got.entries[1]
	if second.Mode != "image" || second.Category != "muse-image" || got.categories[second.Category] != "Muse 图片" {
		t.Fatalf("second category = %#v / %#v", second, got.categories)
	}
	if second.Image != githubRaw+museAigenRepo+"/main/assets/thumbs/image.jpg" || second.Credit != "MuseAIGen" {
		t.Fatalf("second media/credit = %#v", second)
	}
}
