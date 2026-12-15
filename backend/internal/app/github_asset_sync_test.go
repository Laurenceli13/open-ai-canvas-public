package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestParseGitHubGalleryItemsPose(t *testing.T) {
	source := GitHubAssetSource{
		Name: "AI 姿势参考库", RepoURL: "https://github.com/anhao/ai-pose-gallery-zh", DataURL: "https://raw.githubusercontent.com/anhao/ai-pose-gallery-zh/main/data/pose-zh.json", AssetBaseURL: "https://images.example",
	}
	feed := GitHubAssetFeed{ID: "pose", Name: "人物姿势", Kind: githubGalleryKindPose, DataURL: source.DataURL, AssetBaseURL: source.AssetBaseURL}
	payload := []byte(`[{"id":"pose-1","体系":"全身单人","姿势编号":"P001","分类":"站姿","姿势名称":"自然站姿","角度":"正面","缩略图":"thumbs/pose-1.jpg","原图":"img/pose-1.png"}]`)

	items, err := parseGitHubGalleryItems(payload, source, feed)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	item := items[0]
	if item.Category != model.AssetCategoryCharacter || !strings.Contains(item.Title, "自然站姿") {
		t.Fatalf("item = %#v", item)
	}
	if item.ExternalThumbnailURL != "https://images.example/thumbs/pose-1.jpg" || item.ExternalURL != "https://images.example/img/pose-1.png" {
		t.Fatalf("urls = %q / %q", item.ExternalThumbnailURL, item.ExternalURL)
	}
	if !strings.Contains(item.Description, "人物动作与镜头姿势") {
		t.Fatalf("description = %q", item.Description)
	}
}

func TestParseGitHubGalleryItemsStandardRecord(t *testing.T) {
	source := GitHubAssetSource{
		Name: "素材库", RepoURL: "https://github.com/example/assets", DataURL: "https://raw.githubusercontent.com/example/assets/main/data/items.json", AssetBaseURL: "https://cdn.example",
	}
	feed := GitHubAssetFeed{ID: "items", Name: "通用素材", Kind: githubGalleryKindGeneric, DataURL: source.DataURL, AssetBaseURL: source.AssetBaseURL}
	payload := []byte(`{"items":[{"id":"a-1","title":"城市夜景","prompt":"电影感城市夜景","image":"covers/a-1.jpg","tags":["城市","夜景"]}]}`)

	items, err := parseGitHubGalleryItems(payload, source, feed)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	item := items[0]
	if !strings.Contains(item.Title, "城市夜景") || item.ExternalURL != "https://cdn.example/covers/a-1.jpg" || item.Category != model.AssetCategoryMaterial {
		t.Fatalf("item = %#v", item)
	}
}

func TestDefaultGitHubSourceContainsSixDeeyuFeeds(t *testing.T) {
	source, err := normalizeGitHubAssetSource(defaultGitHubAssetSource())
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Feeds) != 6 {
		t.Fatalf("feeds = %d", len(source.Feeds))
	}
	kinds := map[string]bool{}
	for _, feed := range source.Feeds {
		kinds[feed.Kind] = true
		if feed.DataURL == "" {
			t.Fatalf("feed %s has no data URL", feed.ID)
		}
	}
	for _, kind := range []string{githubGalleryKindCostume, githubGalleryKindPose, githubGalleryKindPortrait, githubGalleryKindDepth, githubGalleryKindAnime} {
		if !kinds[kind] {
			t.Fatalf("missing gallery kind %s", kind)
		}
	}
}

func TestNormalizeLegacySingleSourceCreatesFeed(t *testing.T) {
	source, err := normalizeGitHubAssetSource(GitHubAssetSource{
		Name: "旧姿势源", RepoURL: "https://github.com/anhao/ai-pose-gallery-zh",
		DataURL: "https://raw.githubusercontent.com/anhao/ai-pose-gallery-zh/main/data/pose-zh.json", AssetBaseURL: "https://ai-pose-gallery.anhao.app",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Feeds) != 1 || source.Feeds[0].ID != "legacy" || source.Feeds[0].Kind != githubGalleryKindGeneric {
		t.Fatalf("feeds = %#v", source.Feeds)
	}
}

func TestExternalIDSeparatesFeedsWithSameRecordID(t *testing.T) {
	source := GitHubAssetSource{Name: "Deeyu", RepoURL: defaultGitHubAssetRepoURL}
	realFeed := GitHubAssetFeed{ID: "real-costume", DataURL: "https://example.com/real.json"}
	animeFeed := GitHubAssetFeed{ID: "anime-costume", DataURL: "https://example.com/anime.json"}
	realID := githubAssetExternalID(source, realFeed, "SPR-0001")
	animeID := githubAssetExternalID(source, animeFeed, "SPR-0001")
	if realID == animeID {
		t.Fatalf("external IDs collided: %s", realID)
	}
	if len(realID) > maxGitHubAssetExternalIDLength || len(animeID) > maxGitHubAssetExternalIDLength {
		t.Fatalf("external ID too long: %d / %d", len(realID), len(animeID))
	}
}

func TestParseDeeyuGalleryKinds(t *testing.T) {
	source := GitHubAssetSource{Name: "Deeyu", RepoURL: defaultGitHubAssetRepoURL}
	cases := []struct {
		name      string
		feed      GitHubAssetFeed
		payload   string
		category  model.AssetCategory
		titlePart string
		urlPart   string
	}{
		{
			name:      "costume",
			feed:      GitHubAssetFeed{ID: "real-costume", Name: "写实服装", Kind: githubGalleryKindCostume, DataURL: "https://example.com/costume.json", AssetBaseURL: "https://costume.example"},
			payload:   `[{"id":"SPR-0001","分类":"春装","关键词":["象牙白","荷叶边"],"英文关键词":"ivory frill","缩略图":"thumbs/SPR-0001.webp","预览图":"img/SPR-0001.webp","原图":"png/SPR-0001.png"}]`,
			category:  model.AssetCategoryMaterial,
			titlePart: "春装",
			urlPart:   "https://costume.example/img/SPR-0001.webp",
		},
		{
			name:      "portrait",
			feed:      GitHubAssetFeed{ID: "portrait", Name: "人物脸型", Kind: githubGalleryKindPortrait, DataURL: "https://example.com/portrait.json"},
			payload:   `[{"id":"face-1","模式":"face","类型":"正面脸图","发长":"短发","发型":"","缩略图":"https://portrait.example/thumb.jpg","原图":"https://portrait.example/full.png"}]`,
			category:  model.AssetCategoryCharacter,
			titlePart: "正面脸图",
			urlPart:   "https://portrait.example/full.png",
		},
		{
			name:      "depth",
			feed:      GitHubAssetFeed{ID: "depth", Name: "姿势深度图", Kind: githubGalleryKindDepth, DataURL: "https://example.com/depth.json"},
			payload:   `[{"id":"depth-1","体系":"全身单人","姿势编号":"P001","分类":"站姿","姿势名称":"自然站姿","角度":"正面","缩略图":"https://depth.example/thumb.jpg","原图":"https://depth.example/full.png"}]`,
			category:  model.AssetCategoryCharacter,
			titlePart: "深度图",
			urlPart:   "https://depth.example/full.png",
		},
		{
			name:      "anime",
			feed:      GitHubAssetFeed{ID: "anime", Name: "二次元角色素材", Kind: githubGalleryKindAnime, DataURL: "https://example.com/anime.json"},
			payload:   `[{"id":"H001","模式":"hair","类型":"发型与眼睛","分类":"发型","名称":"长发","发色":"brown","标签":"long hair","缩略图":"https://anime.example/thumb.webp","原图":"https://anime.example/full.jpg"}]`,
			category:  model.AssetCategoryCharacter,
			titlePart: "长发",
			urlPart:   "https://anime.example/full.jpg",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			items, err := parseGitHubGalleryItems([]byte(test.payload), source, test.feed)
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != 1 {
				t.Fatalf("items = %d", len(items))
			}
			item := items[0]
			if item.Category != test.category || !strings.Contains(item.Title, test.titlePart) || item.ExternalURL != test.urlPart {
				t.Fatalf("item = %#v", item)
			}
			if !strings.Contains(item.ExternalID, githubAssetFeedKey(test.feed)) {
				t.Fatalf("external ID missing feed key: %s", item.ExternalID)
			}
		})
	}
}
