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
	if item.PrimaryCategory != "人物姿势" || item.SecondaryCategory != "站姿" {
		t.Fatalf("taxonomy = %q / %q", item.PrimaryCategory, item.SecondaryCategory)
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
	if item.PrimaryCategory != "通用素材" || item.SecondaryCategory != "其他" {
		t.Fatalf("taxonomy = %q / %q", item.PrimaryCategory, item.SecondaryCategory)
	}
}

func TestDefaultGitHubSourceContainsDeeyuAndOpenPoseFeeds(t *testing.T) {
	source, err := normalizeGitHubAssetSource(defaultGitHubAssetSource())
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Feeds) != 9 {
		t.Fatalf("feeds = %d", len(source.Feeds))
	}
	if source.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand {
		t.Fatalf("source remote reference policy = %q", source.RemoteReferencePolicy)
	}
	kinds := map[string]bool{}
	openPoseFeeds := 0
	for _, feed := range source.Feeds {
		kinds[feed.Kind] = true
		if feed.DataURL == "" {
			t.Fatalf("feed %s has no data URL", feed.ID)
		}
		if feed.Format == githubGalleryFormatOpenPoseCostume {
			openPoseFeeds++
			if feed.RepoURL != defaultOpenPoseCostumeRepoURL || feed.SourceName != "Open Pose & Costume" || feed.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand {
				t.Fatalf("open pose feed metadata = %#v", feed)
			}
		} else if feed.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand {
			t.Fatalf("deeyu feed remote reference policy = %#v", feed)
		}
	}
	for _, kind := range []string{githubGalleryKindCostume, githubGalleryKindPose, githubGalleryKindPortrait, githubGalleryKindDepth, githubGalleryKindAnime} {
		if !kinds[kind] {
			t.Fatalf("missing gallery kind %s", kind)
		}
	}
	if openPoseFeeds != 3 {
		t.Fatalf("open pose feeds = %d", openPoseFeeds)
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
	if source.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyURLOnly || source.Feeds[0].RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyURLOnly {
		t.Fatalf("unknown source must default to url_only: %#v", source)
	}
}

func TestNormalizeLegacyDeeyuSourceInfersOnDemandPolicy(t *testing.T) {
	source, err := normalizeGitHubAssetSource(GitHubAssetSource{
		Name: "AI 参考图库合集", RepoURL: defaultGitHubAssetRepoURL,
		UsageNote: "远程按需引用，仅供创作参考",
		Feeds: []GitHubAssetFeed{{
			ID: "pose", Name: "人物姿势", Kind: githubGalleryKindPose,
			DataURL:      "https://raw.githubusercontent.com/Deeyu/ai-costume-gallery-zh/main/pose/data/pose-zh.json",
			AssetBaseURL: "https://ai-pose-gallery.pages.dev",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if source.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand || source.Feeds[0].RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand {
		t.Fatalf("legacy deeyu source downgraded: %#v", source)
	}
}

func TestNormalizeOpenPoseFeedDefaultsOnDemandPolicy(t *testing.T) {
	source, err := normalizeGitHubAssetSource(GitHubAssetSource{
		Name: "AI 参考图库合集", RepoURL: defaultGitHubAssetRepoURL,
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
		Feeds: []GitHubAssetFeed{{
			ID: "open-pose-pose", Name: "姿势", Kind: githubGalleryKindPose,
			Format: githubGalleryFormatOpenPoseCostume, RepoURL: defaultOpenPoseCostumeRepoURL,
			DataURL: defaultOpenPoseCostumeCatalogURL, AssetBaseURL: defaultOpenPoseCostumeAssetBaseURL,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if source.Feeds[0].RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand {
		t.Fatalf("open pose policy = %#v", source.Feeds[0])
	}
}

func TestNormalizeCustomFeedInsideDeeyuSourceDefaultsURLOnly(t *testing.T) {
	source, err := normalizeGitHubAssetSource(GitHubAssetSource{
		Name: "AI 参考图库合集", RepoURL: defaultGitHubAssetRepoURL,
		UsageNote: "远程按需引用，仅供创作参考",
		Feeds: []GitHubAssetFeed{{
			ID: "custom-pose", Name: "自定义姿势", Kind: githubGalleryKindPose,
			DataURL:      "https://raw.githubusercontent.com/example/custom/main/pose.json",
			AssetBaseURL: "https://example.com",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if source.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyOnDemand || source.Feeds[0].RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyURLOnly {
		t.Fatalf("custom feed inherited inferred on_demand policy: %#v", source)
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

func TestExternalIDUsesFeedRepositoryOverride(t *testing.T) {
	source := GitHubAssetSource{Name: "合集", RepoURL: defaultGitHubAssetRepoURL}
	baseFeed := GitHubAssetFeed{ID: "open-pose-pose", DataURL: defaultOpenPoseCostumeCatalogURL}
	overrideFeed := baseFeed
	overrideFeed.RepoURL = defaultOpenPoseCostumeRepoURL
	if githubAssetExternalID(source, baseFeed, "pose-1:front") == githubAssetExternalID(source, overrideFeed, "pose-1:front") {
		t.Fatal("feed repository override did not affect external ID")
	}
}

func TestParseOpenPoseCostumeGalleryItems(t *testing.T) {
	payload := []byte(`{
		"items": [
			{
				"id": "pose-1", "kind": "pose", "code": "P001",
				"title": {"zh": "自然站姿"}, "category": {"zh": "站姿"}, "series": {"zh": "全身"},
				"keywords": {"zh": "自然 站立"}, "tags": [{"zh": "女性"}],
				"source": "https://ai-pose-gallery.pages.dev/",
				"variants": [
					{"id": "pose-1-front", "angle": "front", "label": {"zh": "正面"}, "thumbnail": "https://ai-pose-gallery.pages.dev/thumbs/pose-1-front.jpg", "original": "https://ai-pose-gallery.pages.dev/img/pose-1-front.png"},
					{"id": "pose-1-side", "angle": "side", "label": {"zh": "侧面"}, "thumbnail": "https://ai-pose-gallery.pages.dev/thumbs/pose-1-side.jpg", "original": "https://ai-pose-gallery.pages.dev/img/pose-1-side.png"}
				]
			},
			{
				"id": "SPR-0001", "kind": "costume", "code": "SPR-0001",
				"title": {"zh": "针织连衣裙"}, "category": {"zh": "春装"}, "series": {"zh": "服装参考"},
				"keywords": {"zh": "针织 连衣裙"}, "tags": [{"zh": "写实"}],
				"source": "https://ai-costume-gallery.pages.dev/",
				"variants": [{"id": "SPR-0001", "label": {"zh": "正面"}, "thumbnail": "https://ai-costume-gallery.pages.dev/thumbs/SPR-0001.webp", "original": "https://ai-costume-gallery.pages.dev/png/SPR-0001.png"}]
			},
			{
				"id": "ANM-0001", "kind": "costume", "code": "ANM-0001",
				"title": {"zh": "动漫连衣裙"}, "category": {"zh": "夏装"}, "series": {"zh": "动漫服饰参考"},
				"source": "https://ai-costume-anime-gallery.pages.dev/",
				"variants": [{"id": "ANM-0001", "label": {"zh": "正面"}, "thumbnail": "https://ai-costume-anime-gallery.pages.dev/thumbs/ANM-0001.webp", "original": "https://ai-costume-anime-gallery.pages.dev/png/ANM-0001.png"}]
			},
			{
				"id": "character-1", "kind": "character", "code": "C001",
				"title": {"zh": "短发人脸"}, "category": {"zh": "人脸"}, "series": {"zh": "短发"},
				"keywords": {"zh": "虚构人物 短发"}, "tags": [{"zh": "动漫"}],
				"source": "https://ai-portrait-gallery.pages.dev/",
				"variants": [{"id": "character-1", "label": {"zh": "人脸"}, "thumbnail": "https://ai-portrait-gallery.pages.dev/img/thumb/character-1.webp", "original": "https://ai-portrait-gallery.pages.dev/img/full/character-1.png"}]
			},
			{
				"id": "custom-pose", "kind": "pose", "code": "CUSTOM",
				"title": {"zh": "自建姿势"}, "source": "custom", "collection": "custom",
				"variants": [{"id": "custom-pose-front", "label": {"zh": "正面"}, "original": "https://example.com/custom.png"}]
			}
		]
	}`)
	source := GitHubAssetSource{Name: "AI 参考图库合集", RepoURL: defaultGitHubAssetRepoURL}
	openPoseFeed := GitHubAssetFeed{
		ID: "open-pose-pose", Name: "Open Pose · 姿势", Kind: githubGalleryKindPose,
		Format: githubGalleryFormatOpenPoseCostume, DataURL: defaultOpenPoseCostumeCatalogURL,
		RepoURL: defaultOpenPoseCostumeRepoURL,
	}
	poseItems, err := parseGitHubGalleryItems(payload, source, openPoseFeed)
	if err != nil {
		t.Fatal(err)
	}
	if len(poseItems) != 2 {
		t.Fatalf("pose items = %d", len(poseItems))
	}
	if poseItems[0].ExternalID == poseItems[1].ExternalID {
		t.Fatal("pose variants collided")
	}
	if poseItems[0].Category != model.AssetCategoryCharacter || !strings.Contains(poseItems[0].Title, "自然站姿") || !strings.Contains(poseItems[0].Description, "人物动作与镜头姿势") {
		t.Fatalf("pose item = %#v", poseItems[0])
	}
	if poseItems[0].ExternalURL != "https://ai-pose-gallery.pages.dev/img/pose-1-front.png" || poseItems[0].ExternalThumbnailURL != "https://ai-pose-gallery.pages.dev/thumbs/pose-1-front.jpg" {
		t.Fatalf("pose urls = %#v", poseItems[0])
	}
	if poseItems[0].PrimaryCategory != "人物姿势" || poseItems[0].SecondaryCategory != "站姿" {
		t.Fatalf("pose taxonomy = %q / %q", poseItems[0].PrimaryCategory, poseItems[0].SecondaryCategory)
	}

	costumeFeed := openPoseFeed
	costumeFeed.ID, costumeFeed.Name, costumeFeed.Kind = "open-pose-costume", "Open Pose · 服装", githubGalleryKindCostume
	costumeItems, err := parseGitHubGalleryItems(payload, source, costumeFeed)
	if err != nil {
		t.Fatal(err)
	}
	if len(costumeItems) != 2 || costumeItems[0].Category != model.AssetCategoryMaterial || !strings.Contains(costumeItems[0].Description, "服装") {
		t.Fatalf("costume items = %#v", costumeItems)
	}
	if costumeItems[0].PrimaryCategory != "写实服装" || costumeItems[0].SecondaryCategory != "春装" {
		t.Fatalf("costume taxonomy = %q / %q", costumeItems[0].PrimaryCategory, costumeItems[0].SecondaryCategory)
	}
	if costumeItems[1].PrimaryCategory != "动画服装" || costumeItems[1].SecondaryCategory != "夏装" {
		t.Fatalf("anime costume taxonomy = %q / %q", costumeItems[1].PrimaryCategory, costumeItems[1].SecondaryCategory)
	}

	characterFeed := openPoseFeed
	characterFeed.ID, characterFeed.Name, characterFeed.Kind = "open-pose-character", "Open Pose · 人物形象", githubGalleryKindPortrait
	characterItems, err := parseGitHubGalleryItems(payload, source, characterFeed)
	if err != nil {
		t.Fatal(err)
	}
	if len(characterItems) != 1 || characterItems[0].Category != model.AssetCategoryCharacter || !strings.Contains(characterItems[0].Description, "虚构人物") {
		t.Fatalf("character items = %#v", characterItems)
	}
	if characterItems[0].PrimaryCategory != "人物形象" || characterItems[0].SecondaryCategory != "人脸" {
		t.Fatalf("character taxonomy = %q / %q", characterItems[0].PrimaryCategory, characterItems[0].SecondaryCategory)
	}
	for _, item := range append(append(poseItems, costumeItems...), characterItems...) {
		if strings.Contains(item.ExternalURL, "custom.png") {
			t.Fatalf("custom asset was included: %#v", item)
		}
	}
}

func TestParseOpenPosePoseContentRatingBySelectedCategory(t *testing.T) {
	payload := []byte(`{
		"items": [
			{
				"id": "adult-pose", "kind": "pose", "code": "P001",
				"title": {"zh": "双人侧卧"}, "category": {"zh": "双人侧卧"},
				"series": {"zh": "双人"}, "source": "https://example.com/source",
				"variants": [{"id": "front", "label": {"zh": "正面"}, "original": "https://example.com/adult.png"}]
			},
			{
				"id": "general-pose", "kind": "pose", "code": "P002",
				"title": {"zh": "跪立"}, "category": {"zh": "跪立"},
				"series": {"zh": "全身单人"}, "source": "https://example.com/source",
				"variants": [{"id": "front", "label": {"zh": "正面"}, "original": "https://example.com/general.png"}]
			}
		]
	}`)
	source := GitHubAssetSource{Name: "AI 参考图库合集", RepoURL: defaultGitHubAssetRepoURL}
	feed := GitHubAssetFeed{
		ID: "open-pose-pose", Name: "Open Pose · 姿势", Kind: githubGalleryKindPose,
		Format: githubGalleryFormatOpenPoseCostume, DataURL: defaultOpenPoseCostumeCatalogURL,
		RepoURL: defaultOpenPoseCostumeRepoURL,
	}
	items, err := parseGitHubGalleryItems(payload, source, feed)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d", len(items))
	}
	ratings := map[string]string{}
	for _, item := range items {
		ratings[item.SecondaryCategory] = item.ContentRating
	}
	if ratings["双人侧卧"] != model.ContentRatingAdult || ratings["跪立"] != model.ContentRatingGeneral {
		t.Fatalf("ratings = %#v", ratings)
	}
}

func TestParseDeeyuGalleryKinds(t *testing.T) {
	source := GitHubAssetSource{Name: "Deeyu", RepoURL: defaultGitHubAssetRepoURL}
	cases := []struct {
		name      string
		feed      GitHubAssetFeed
		payload   string
		category  model.AssetCategory
		primary   string
		secondary string
		titlePart string
		urlPart   string
		rating    string
	}{
		{
			name:      "costume",
			feed:      GitHubAssetFeed{ID: "real-costume", Name: "写实服装", Kind: githubGalleryKindCostume, DataURL: "https://example.com/costume.json", AssetBaseURL: "https://costume.example"},
			payload:   `[{"id":"SPR-0001","分类":"春装","关键词":["象牙白","荷叶边"],"英文关键词":"ivory frill","缩略图":"thumbs/SPR-0001.webp","预览图":"img/SPR-0001.webp","原图":"png/SPR-0001.png"}]`,
			category:  model.AssetCategoryMaterial,
			primary:   "写实服装",
			secondary: "春装",
			titlePart: "春装",
			urlPart:   "https://costume.example/img/SPR-0001.webp",
			rating:    model.ContentRatingGeneral,
		},
		{
			name:      "portrait",
			feed:      GitHubAssetFeed{ID: "portrait", Name: "人物脸型", Kind: githubGalleryKindPortrait, DataURL: "https://example.com/portrait.json"},
			payload:   `[{"id":"face-1","模式":"face","类型":"正面脸图","发长":"短发","发型":"","缩略图":"https://portrait.example/thumb.jpg","原图":"https://portrait.example/full.png"}]`,
			category:  model.AssetCategoryCharacter,
			primary:   "人物脸型",
			secondary: "正面脸图 · 短发",
			titlePart: "正面脸图",
			urlPart:   "https://portrait.example/full.png",
			rating:    model.ContentRatingGeneral,
		},
		{
			name:      "depth",
			feed:      GitHubAssetFeed{ID: "depth", Name: "姿势深度图", Kind: githubGalleryKindDepth, DataURL: "https://example.com/depth.json"},
			payload:   `[{"id":"depth-1","体系":"全身单人","姿势编号":"P001","分类":"站姿","姿势名称":"自然站姿","角度":"正面","缩略图":"https://depth.example/thumb.jpg","原图":"https://depth.example/full.png"}]`,
			category:  model.AssetCategoryCharacter,
			primary:   "姿势深度图",
			secondary: "站姿",
			titlePart: "深度图",
			urlPart:   "https://depth.example/full.png",
			rating:    model.ContentRatingGeneral,
		},
		{
			name:      "pose adult",
			feed:      GitHubAssetFeed{ID: "pose", Name: "人物姿势", Kind: githubGalleryKindPose, DataURL: "https://example.com/pose.json"},
			payload:   `[{"id":"pair-1","体系":"双人","姿势编号":"P001","分类":"后入位","姿势名称":"测试姿势","角度":"正面","原图":"https://pose.example/full.png"}]`,
			category:  model.AssetCategoryCharacter,
			primary:   "人物姿势",
			secondary: "后入位",
			titlePart: "测试姿势",
			urlPart:   "https://pose.example/full.png",
			rating:    model.ContentRatingAdult,
		},
		{
			name:      "anime",
			feed:      GitHubAssetFeed{ID: "anime", Name: "二次元角色素材", Kind: githubGalleryKindAnime, DataURL: "https://example.com/anime.json"},
			payload:   `[{"id":"H001","模式":"hair","类型":"发型与眼睛","分类":"发型","名称":"长发","发色":"brown","标签":"long hair","缩略图":"https://anime.example/thumb.webp","原图":"https://anime.example/full.jpg"}]`,
			category:  model.AssetCategoryCharacter,
			primary:   "二次元角色素材",
			secondary: "发型",
			titlePart: "长发",
			urlPart:   "https://anime.example/full.jpg",
			rating:    model.ContentRatingGeneral,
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
			if item.PrimaryCategory != test.primary || item.SecondaryCategory != test.secondary {
				t.Fatalf("taxonomy = %q / %q", item.PrimaryCategory, item.SecondaryCategory)
			}
			if item.ContentRating != test.rating {
				t.Fatalf("content rating = %q, want %q", item.ContentRating, test.rating)
			}
			if !strings.Contains(item.ExternalID, githubAssetFeedKey(test.feed)) {
				t.Fatalf("external ID missing feed key: %s", item.ExternalID)
			}
		})
	}
}
