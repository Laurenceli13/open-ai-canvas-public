package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"yingce/backend/internal/model"

	"gorm.io/gorm"
)

const (
	githubAssetSourceSettingKey        = "github_asset_source"
	defaultGitHubAssetRepoURL          = "https://github.com/Deeyu/ai-costume-gallery-zh"
	defaultOpenPoseCostumeRepoURL      = "https://github.com/hongye007/open-pose-costume"
	defaultOpenPoseCostumeCatalogURL   = "https://raw.githubusercontent.com/hongye007/open-pose-costume/main/public/data/catalog.json"
	defaultOpenPoseCostumeAssetBaseURL = "https://omilic.com"
	githubGalleryFormatOpenPoseCostume = "open-pose-costume"

	githubGalleryKindGeneric          = "generic"
	githubGalleryKindCostume          = "costume"
	githubGalleryKindPose             = "pose"
	githubGalleryKindPortrait         = "portrait"
	githubGalleryKindDepth            = "depth"
	githubGalleryKindAnime            = "anime"
	maxGitHubAssetFeeds               = 24
	maxGitHubAssetExternalIDLength    = 240
	maxOfficialPrimaryCategoryRunes   = 80
	maxOfficialSecondaryCategoryRunes = 120
)

type GitHubAssetFeed struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Kind                  string `json:"kind"`
	Format                string `json:"format,omitempty"`
	DataURL               string `json:"dataUrl"`
	AssetBaseURL          string `json:"assetBaseUrl"`
	RepoURL               string `json:"repoUrl,omitempty"`
	SourceName            string `json:"sourceName,omitempty"`
	LicenseNote           string `json:"licenseNote,omitempty"`
	UsageNote             string `json:"usageNote,omitempty"`
	RemoteReferencePolicy string `json:"remoteReferencePolicy,omitempty"`
}

type GitHubAssetSource struct {
	Name                  string            `json:"name"`
	RepoURL               string            `json:"repoUrl"`
	Feeds                 []GitHubAssetFeed `json:"feeds"`
	DataURL               string            `json:"dataUrl,omitempty"`
	AssetBaseURL          string            `json:"assetBaseUrl,omitempty"`
	LicenseNote           string            `json:"licenseNote"`
	UsageNote             string            `json:"usageNote"`
	RemoteReferencePolicy string            `json:"remoteReferencePolicy"`
}

type GitHubAssetSourceSetting struct {
	Source        GitHubAssetSource `json:"source"`
	LastSyncAt    *time.Time        `json:"lastSyncAt,omitempty"`
	LastSyncCount int               `json:"lastSyncCount"`
	LastSyncError string            `json:"lastSyncError,omitempty"`
}

type GitHubAssetSourceView struct {
	Source        GitHubAssetSource `json:"source"`
	LastSyncAt    *time.Time        `json:"lastSyncAt,omitempty"`
	LastSyncCount int               `json:"lastSyncCount"`
	LastSyncError string            `json:"lastSyncError,omitempty"`
}

type GitHubAssetSyncResult struct {
	SourceName  string                      `json:"sourceName"`
	Fetched     int                         `json:"fetched"`
	Created     int                         `json:"created"`
	Updated     int                         `json:"updated"`
	Unpublished int                         `json:"unpublished"`
	Feeds       []GitHubAssetFeedSyncResult `json:"feeds"`
	LastSyncAt  time.Time                   `json:"lastSyncAt"`
}

type GitHubAssetFeedSyncResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Fetched int    `json:"fetched"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
}

type githubGalleryRecord struct {
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Prompt       string             `json:"prompt"`
	Image        string             `json:"image"`
	CoverURL     string             `json:"coverUrl"`
	Thumb        string             `json:"缩略图"`
	Preview      string             `json:"预览图"`
	Original     string             `json:"原图"`
	LineArt      string             `json:"线稿"`
	System       string             `json:"体系"`
	Number       string             `json:"姿势编号"`
	Category     string             `json:"分类"`
	Name         string             `json:"姿势名称"`
	ItemName     string             `json:"名称"`
	Angle        string             `json:"角度"`
	CategoryZH   string             `json:"分类_zh"`
	KeywordsZH   flexibleStringList `json:"关键词"`
	KeywordsEN   string             `json:"英文关键词"`
	Mode         string             `json:"模式"`
	Type         string             `json:"类型"`
	HairLength   string             `json:"发长"`
	HairStyle    string             `json:"发型"`
	OriginalName string             `json:"原始名称"`
	OriginalType string             `json:"原始分类"`
	HairColor    string             `json:"发色"`
	Subtype      string             `json:"子类型"`
	Parent       string             `json:"父级"`
	TagsEN       flexibleStringList `json:"标签"`
	TagsZH       flexibleStringList `json:"标签_zh"`
}

type flexibleStringList []string

func (value *flexibleStringList) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		text = strings.TrimSpace(text)
		if text == "" {
			*value = nil
		} else {
			*value = []string{text}
		}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return nil
	}
	*value = list
	return nil
}

type githubGalleryItem struct {
	ExternalID           string
	SortOrder            int
	Title                string
	Description          string
	Tags                 []string
	Category             model.AssetCategory
	PrimaryCategory      string
	SecondaryCategory    string
	ContentRating        string
	ExternalURL          string
	ExternalThumbnailURL string
}

func normalizeOfficialAssetTaxonomy(primary, secondary string) (string, string) {
	primary = clipRunes(strings.TrimSpace(primary), maxOfficialPrimaryCategoryRunes)
	secondary = clipRunes(strings.TrimSpace(secondary), maxOfficialSecondaryCategoryRunes)
	if primary == "" {
		primary = "其他素材"
	}
	if secondary == "" {
		secondary = "其他"
	}
	return primary, secondary
}

func defaultGitHubAssetSource() GitHubAssetSource {
	return GitHubAssetSource{
		Name:                  "AI 参考图库合集",
		RepoURL:               defaultGitHubAssetRepoURL,
		Feeds:                 defaultGitHubAssetFeeds(),
		LicenseNote:           "代码采用 MIT 许可；图片、原始数据和中文整理数据不适用 MIT，商用或再分发前请遵守各原站许可。姿势中文数据同时保留 Anhao 署名。详见仓库 THIRD_PARTY_NOTICES.md。",
		UsageNote:             "远程按需引用，仅供创作参考；请勿批量下载、镜像、打包或转售原始图片。",
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
	}
}

func defaultGitHubAssetFeeds() []GitHubAssetFeed {
	rawBase := "https://raw.githubusercontent.com/Deeyu/ai-costume-gallery-zh/main"
	deeyu := []GitHubAssetFeed{
		{
			ID: "real-costume", Name: "写实服装", Kind: githubGalleryKindCostume,
			DataURL: rawBase + "/data/costume-zh.json", AssetBaseURL: "https://ai-costume-gallery.pages.dev",
		},
		{
			ID: "anime-costume", Name: "动画服装", Kind: githubGalleryKindCostume,
			DataURL: rawBase + "/costume-anime/data/costume-zh.json", AssetBaseURL: "https://ai-costume-anime-gallery.pages.dev",
		},
		{
			ID: "pose", Name: "人物姿势", Kind: githubGalleryKindPose,
			DataURL: rawBase + "/pose/data/pose-zh.json", AssetBaseURL: "https://ai-pose-gallery.pages.dev",
		},
		{
			ID: "portrait", Name: "人物脸型", Kind: githubGalleryKindPortrait,
			DataURL: rawBase + "/portrait/data/portrait-zh.json", AssetBaseURL: "https://ai-portrait-gallery.pages.dev",
		},
		{
			ID: "depth", Name: "姿势深度图", Kind: githubGalleryKindDepth,
			DataURL: rawBase + "/depth/data/depth-zh.json", AssetBaseURL: "https://ai-pose-depth-gallery.pages.dev",
		},
		{
			ID: "anime", Name: "二次元角色素材", Kind: githubGalleryKindAnime,
			DataURL: rawBase + "/anime/data/anime-zh.json", AssetBaseURL: "https://charadb-2fi.pages.dev",
		},
	}
	return append(deeyu, defaultOpenPoseCostumeFeeds()...)
}

func defaultOpenPoseCostumeFeeds() []GitHubAssetFeed {
	const (
		licenseNote = "项目代码采用 MIT；图片、原始数据和自建素材不适用 MIT。仅导入非自建上游元数据与原站图片地址，上游素材允许作品参考但禁止图片数据再分发、镜像和转售；详见仓库 SOURCES.md、THIRD_PARTY_NOTICES.md 与 public/custom/LICENSE.txt。"
		usageNote   = "仅同步非自建上游元数据并按需远程加载原站图片；不下载、不转存、不批量缓存或再分发。自建 custom 素材不接入。"
	)
	feeds := []struct {
		id, name, kind string
	}{
		{"open-pose-pose", "姿势", githubGalleryKindPose},
		{"open-pose-costume", "服装", githubGalleryKindCostume},
		{"open-pose-character", "人物形象", githubGalleryKindPortrait},
	}
	result := make([]GitHubAssetFeed, 0, len(feeds))
	for _, item := range feeds {
		result = append(result, GitHubAssetFeed{
			ID:                    item.id,
			Name:                  item.name,
			Kind:                  item.kind,
			Format:                githubGalleryFormatOpenPoseCostume,
			DataURL:               defaultOpenPoseCostumeCatalogURL,
			AssetBaseURL:          defaultOpenPoseCostumeAssetBaseURL,
			RepoURL:               defaultOpenPoseCostumeRepoURL,
			SourceName:            "Open Pose & Costume",
			LicenseNote:           licenseNote,
			UsageNote:             usageNote,
			RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
		})
	}
	return result
}

func normalizeGitHubAssetSource(value GitHubAssetSource) (GitHubAssetSource, error) {
	value.Name = strings.TrimSpace(value.Name)
	value.RepoURL = strings.TrimRight(strings.TrimSpace(value.RepoURL), "/")
	value.DataURL = strings.TrimSpace(value.DataURL)
	value.AssetBaseURL = strings.TrimRight(strings.TrimSpace(value.AssetBaseURL), "/")
	value.LicenseNote = strings.TrimSpace(value.LicenseNote)
	value.UsageNote = strings.TrimSpace(value.UsageNote)
	value.RemoteReferencePolicy = strings.TrimSpace(value.RemoteReferencePolicy)
	sourcePolicyExplicit := value.RemoteReferencePolicy != ""
	if value.Name == "" {
		value.Name = defaultGitHubAssetSource().Name
	}
	if utf8.RuneCountInString(value.Name) > 240 {
		return value, BadAuthRequest("素材源名称不能超过 240 个字符")
	}
	if value.RepoURL != "" {
		if _, err := ValidateOutboundURL(value.RepoURL); err != nil {
			return value, BadAuthRequest("GitHub 仓库地址无效：" + err.Error())
		}
	}
	if len(value.Feeds) == 0 && value.DataURL != "" {
		value.Feeds = []GitHubAssetFeed{{
			ID: "legacy", Name: value.Name, Kind: githubGalleryKindGeneric,
			DataURL: value.DataURL, AssetBaseURL: value.AssetBaseURL,
		}}
	}
	if len(value.Feeds) == 0 {
		return value, BadAuthRequest("请至少配置一个素材图库数据源")
	}
	if value.RemoteReferencePolicy == "" {
		if value.RepoURL == defaultGitHubAssetRepoURL || strings.Contains(value.UsageNote, "远程按需引用") {
			value.RemoteReferencePolicy = model.OfficialAssetRemoteReferencePolicyOnDemand
		} else {
			value.RemoteReferencePolicy = model.OfficialAssetRemoteReferencePolicyURLOnly
		}
	}
	if !validOfficialAssetRemoteReferencePolicy(value.RemoteReferencePolicy) {
		return value, BadAuthRequest("远程素材读取策略只支持 url_only 或 on_demand")
	}
	if len(value.Feeds) > maxGitHubAssetFeeds {
		return value, BadAuthRequest("单个 GitHub 素材源最多配置 24 个图库")
	}
	seenIDs := map[string]struct{}{}
	for index := range value.Feeds {
		feed := &value.Feeds[index]
		feed.ID = strings.TrimSpace(feed.ID)
		feed.Name = strings.TrimSpace(feed.Name)
		feed.Kind = normalizeGitHubGalleryKind(feed.Kind)
		feed.Format = strings.TrimSpace(feed.Format)
		feed.DataURL = strings.TrimSpace(feed.DataURL)
		feed.AssetBaseURL = strings.TrimRight(strings.TrimSpace(feed.AssetBaseURL), "/")
		feed.RepoURL = strings.TrimRight(strings.TrimSpace(feed.RepoURL), "/")
		feed.SourceName = strings.TrimSpace(feed.SourceName)
		feed.LicenseNote = strings.TrimSpace(feed.LicenseNote)
		feed.UsageNote = strings.TrimSpace(feed.UsageNote)
		feed.RemoteReferencePolicy = strings.TrimSpace(feed.RemoteReferencePolicy)
		if feed.RemoteReferencePolicy == "" {
			if feed.Format == githubGalleryFormatOpenPoseCostume || feed.RepoURL == defaultOpenPoseCostumeRepoURL || strings.Contains(feed.SourceName, "Open Pose & Costume") {
				feed.RemoteReferencePolicy = model.OfficialAssetRemoteReferencePolicyOnDemand
			} else if isDefaultDeeyuFeed(*feed) || strings.Contains(feed.UsageNote, "远程按需引用") {
				feed.RemoteReferencePolicy = model.OfficialAssetRemoteReferencePolicyOnDemand
			} else if sourcePolicyExplicit {
				feed.RemoteReferencePolicy = value.RemoteReferencePolicy
			} else {
				feed.RemoteReferencePolicy = model.OfficialAssetRemoteReferencePolicyURLOnly
			}
		}
		if !validOfficialAssetRemoteReferencePolicy(feed.RemoteReferencePolicy) {
			return value, BadAuthRequest(feed.Name + "：远程素材读取策略只支持 url_only 或 on_demand")
		}
		if feed.ID == "" {
			feed.ID = "feed-" + githubAssetFeedKey(*feed)
		}
		if len(feed.ID) > 40 || strings.ContainsAny(feed.ID, " /\\:") {
			return value, BadAuthRequest("图库 ID 只能包含字母、数字、短横线或下划线，且不超过 40 个字符")
		}
		if _, exists := seenIDs[feed.ID]; exists {
			return value, BadAuthRequest("图库 ID 不能重复：" + feed.ID)
		}
		seenIDs[feed.ID] = struct{}{}
		if feed.Name == "" {
			feed.Name = defaultGitHubFeedName(feed.Kind)
		}
		if utf8.RuneCountInString(feed.Name) > 80 {
			return value, BadAuthRequest("图库名称不能超过 80 个字符")
		}
		if feed.DataURL == "" {
			return value, BadAuthRequest(feed.Name + "：请填写数据 JSON 地址")
		}
		if _, err := ValidateOutboundURL(feed.DataURL); err != nil {
			return value, BadAuthRequest(feed.Name + "：数据地址无效：" + err.Error())
		}
		if feed.AssetBaseURL != "" {
			if _, err := ValidateOutboundURL(feed.AssetBaseURL); err != nil {
				return value, BadAuthRequest(feed.Name + "：图片 Base URL 无效：" + err.Error())
			}
		}
		if feed.Format != "" && feed.Format != githubGalleryFormatOpenPoseCostume {
			return value, BadAuthRequest(feed.Name + "：不支持的图库解析格式")
		}
		if feed.RepoURL != "" {
			if _, err := ValidateOutboundURL(feed.RepoURL); err != nil {
				return value, BadAuthRequest(feed.Name + "：来源仓库地址无效：" + err.Error())
			}
		}
		if utf8.RuneCountInString(feed.SourceName) > 120 {
			return value, BadAuthRequest(feed.Name + "：来源名称不能超过 120 个字符")
		}
		if utf8.RuneCountInString(feed.LicenseNote) > 4000 || utf8.RuneCountInString(feed.UsageNote) > 4000 {
			return value, BadAuthRequest(feed.Name + "：授权说明和使用说明不能超过 4000 个字符")
		}
	}
	value.DataURL = value.Feeds[0].DataURL
	value.AssetBaseURL = value.Feeds[0].AssetBaseURL
	if utf8.RuneCountInString(value.LicenseNote) > 4000 || utf8.RuneCountInString(value.UsageNote) > 4000 {
		return value, BadAuthRequest("授权说明和使用说明不能超过 4000 个字符")
	}
	return value, nil
}

func validOfficialAssetRemoteReferencePolicy(value string) bool {
	return value == model.OfficialAssetRemoteReferencePolicyURLOnly || value == model.OfficialAssetRemoteReferencePolicyOnDemand
}

func isDefaultDeeyuFeed(feed GitHubAssetFeed) bool {
	for _, known := range defaultGitHubAssetFeeds() {
		if known.SourceName == "" && feed.DataURL == known.DataURL && (feed.ID == "" || feed.ID == known.ID) {
			return true
		}
	}
	return false
}

func normalizeGitHubGalleryKind(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case githubGalleryKindCostume:
		return githubGalleryKindCostume
	case githubGalleryKindPose:
		return githubGalleryKindPose
	case githubGalleryKindPortrait:
		return githubGalleryKindPortrait
	case githubGalleryKindDepth:
		return githubGalleryKindDepth
	case githubGalleryKindAnime:
		return githubGalleryKindAnime
	default:
		return githubGalleryKindGeneric
	}
}

func defaultGitHubFeedName(kind string) string {
	switch normalizeGitHubGalleryKind(kind) {
	case githubGalleryKindCostume:
		return "服装参考"
	case githubGalleryKindPose:
		return "人物姿势"
	case githubGalleryKindPortrait:
		return "人物脸型"
	case githubGalleryKindDepth:
		return "姿势深度图"
	case githubGalleryKindAnime:
		return "二次元素材"
	default:
		return "GitHub 素材"
	}
}

func (s *Service) readGitHubAssetSource() (GitHubAssetSourceSetting, error) {
	setting, err := s.repo.SystemSettingOptional(githubAssetSourceSettingKey)
	if err != nil {
		return GitHubAssetSourceSetting{}, err
	}
	if setting == nil {
		return GitHubAssetSourceSetting{Source: defaultGitHubAssetSource()}, nil
	}
	var value GitHubAssetSourceSetting
	if err := json.Unmarshal([]byte(setting.ValueJSON), &value); err != nil {
		return GitHubAssetSourceSetting{}, errors.New("GitHub 素材源配置格式无效")
	}
	source, err := normalizeGitHubAssetSource(value.Source)
	if err != nil {
		return GitHubAssetSourceSetting{}, err
	}
	value.Source = source
	return value, nil
}

func (s *Service) saveGitHubAssetSource(value GitHubAssetSourceSetting, actorID string) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	setting := &model.SystemSetting{Key: githubAssetSourceSettingKey, ValueJSON: string(encoded), UpdatedBy: actorID}
	if old, oldErr := s.repo.SystemSettingOptional(githubAssetSourceSettingKey); oldErr == nil && old != nil {
		setting.CreatedAt = old.CreatedAt
	}
	return s.repo.SaveSystemSetting(setting)
}

func (s *Service) AdminGitHubAssetSource(actor *model.User) (*GitHubAssetSourceView, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	value, err := s.readGitHubAssetSource()
	if err != nil {
		return nil, err
	}
	return &GitHubAssetSourceView{
		Source: value.Source, LastSyncAt: value.LastSyncAt, LastSyncCount: value.LastSyncCount, LastSyncError: value.LastSyncError,
	}, nil
}

func (s *Service) UpdateGitHubAssetSource(actor *model.User, source GitHubAssetSource) (*GitHubAssetSourceView, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	current, err := s.readGitHubAssetSource()
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeGitHubAssetSource(source)
	if err != nil {
		return nil, err
	}
	current.Source = normalized
	if err := s.saveGitHubAssetSource(current, actor.ID); err != nil {
		return nil, err
	}
	return &GitHubAssetSourceView{
		Source: current.Source, LastSyncAt: current.LastSyncAt, LastSyncCount: current.LastSyncCount, LastSyncError: current.LastSyncError,
	}, nil
}

func githubAssetSourceKey(repoURL string) string {
	sum := sha256.Sum256([]byte(repoURL))
	return hex.EncodeToString(sum[:8])
}

func githubAssetFeedKey(feed GitHubAssetFeed) string {
	sum := sha256.Sum256([]byte(feed.ID + "\x00" + feed.DataURL))
	return hex.EncodeToString(sum[:8])
}

func githubAssetExternalID(source GitHubAssetSource, feed GitHubAssetFeed, recordID string) string {
	repoURL := firstNonEmpty(feed.RepoURL, source.RepoURL)
	prefix := "github:" + githubAssetSourceKey(repoURL) + ":" + githubAssetFeedKey(feed) + ":"
	value := prefix + strings.TrimSpace(recordID)
	if len(value) <= maxGitHubAssetExternalIDLength {
		return value
	}
	sum := sha256.Sum256([]byte(recordID))
	return prefix + hex.EncodeToString(sum[:16])
}

type preparedGitHubAssetFeed struct {
	feed  GitHubAssetFeed
	items []githubGalleryItem
}

func (s *Service) SyncGitHubAssets(ctx context.Context, actor *model.User) (*GitHubAssetSyncResult, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	current, err := s.readGitHubAssetSource()
	if err != nil {
		return nil, err
	}
	source := current.Source
	now := time.Now().UTC()
	prepared := make([]preparedGitHubAssetFeed, 0, len(source.Feeds))
	totalFetched := 0
	payloadCache := map[string][]byte{}
	for _, feed := range source.Feeds {
		payload, cached := payloadCache[feed.DataURL]
		if !cached {
			var fetchErr error
			payload, fetchErr = fetchGitHubAssetPayload(ctx, feed.DataURL)
			if fetchErr != nil {
				detail := fmt.Errorf("%s：%w", feed.Name, fetchErr)
				current.LastSyncError = detail.Error()
				_ = s.saveGitHubAssetSource(current, actor.ID)
				return nil, detail
			}
			payloadCache[feed.DataURL] = payload
		}
		items, parseErr := parseGitHubGalleryItems(payload, source, feed)
		if parseErr != nil {
			detail := fmt.Errorf("%s：%w", feed.Name, parseErr)
			current.LastSyncError = detail.Error()
			_ = s.saveGitHubAssetSource(current, actor.ID)
			return nil, detail
		}
		prepared = append(prepared, preparedGitHubAssetFeed{feed: feed, items: items})
		totalFetched += len(items)
	}

	created, updated := 0, 0
	feedResults := make([]GitHubAssetFeedSyncResult, 0, len(prepared))
	for _, group := range prepared {
		feedCreated, feedUpdated := 0, 0
		sourceName := firstNonEmpty(group.feed.SourceName, source.Name) + " · " + group.feed.Name
		sourceURL := firstNonEmpty(group.feed.RepoURL, source.RepoURL, group.feed.DataURL)
		licenseNote := firstNonEmpty(group.feed.LicenseNote, source.LicenseNote)
		usageNote := firstNonEmpty(group.feed.UsageNote, source.UsageNote)
		remoteReferencePolicy := firstNonEmpty(group.feed.RemoteReferencePolicy, source.RemoteReferencePolicy, model.OfficialAssetRemoteReferencePolicyURLOnly)
		for _, item := range group.items {
			fields := map[string]any{
				"external_id":             item.ExternalID,
				"external_url":            item.ExternalURL,
				"external_thumbnail_url":  item.ExternalThumbnailURL,
				"title":                   item.Title,
				"description":             item.Description,
				"media_type":              model.OfficialAssetMediaTypeImage,
				"category":                item.Category,
				"primary_category":        item.PrimaryCategory,
				"secondary_category":      item.SecondaryCategory,
				"content_rating":          item.ContentRating,
				"tags_json":               mustOfficialTags(item.Tags),
				"source_name":             sourceName,
				"source_url":              sourceURL,
				"license_note":            licenseNote,
				"usage_note":              usageNote,
				"remote_reference_policy": remoteReferencePolicy,
				"sort_order":              item.SortOrder,
				"status":                  model.OfficialAssetStatusPublished,
				"updated_at":              now,
				"deleted_at":              nil,
			}
			existing, findErr := s.repo.OfficialAssetByExternalID(item.ExternalID)
			if findErr == nil {
				if existing.DeletedAt != nil {
					continue
				}
				if existing.PublishedAt == nil {
					fields["published_at"] = now
				}
				if _, updateErr := s.repo.UpdateOfficialAssetFields(existing.ID, fields); updateErr != nil {
					return nil, updateErr
				}
				updated++
				feedUpdated++
				continue
			}
			if !errors.Is(findErr, gorm.ErrRecordNotFound) {
				return nil, findErr
			}
			asset := &model.OfficialAsset{
				ID: newID(), ExternalID: item.ExternalID, ExternalURL: item.ExternalURL, ExternalThumbnailURL: item.ExternalThumbnailURL,
				Title: item.Title, Description: item.Description, MediaType: model.OfficialAssetMediaTypeImage,
				Category: item.Category, PrimaryCategory: item.PrimaryCategory, SecondaryCategory: item.SecondaryCategory,
				ContentRating: item.ContentRating,
				TagsJSON:      mustOfficialTags(item.Tags), SourceName: sourceName,
				SourceURL: sourceURL, LicenseNote: licenseNote, UsageNote: usageNote,
				RemoteReferencePolicy: remoteReferencePolicy,
				Status:                model.OfficialAssetStatusPublished, SortOrder: item.SortOrder,
				CreatedBy: actor.ID, CreatedAt: now, UpdatedAt: now, PublishedAt: &now,
			}
			if createErr := s.repo.CreateOfficialAsset(asset); createErr != nil {
				return nil, createErr
			}
			created++
			feedCreated++
		}
		feedResults = append(feedResults, GitHubAssetFeedSyncResult{
			ID: group.feed.ID, Name: group.feed.Name, Kind: group.feed.Kind,
			Fetched: len(group.items), Created: feedCreated, Updated: feedUpdated,
		})
	}
	unpublished, err := s.repo.UnpublishStaleExternalOfficialAssets(now, now)
	if err != nil {
		return nil, err
	}
	current.LastSyncAt = &now
	current.LastSyncCount = totalFetched
	current.LastSyncError = ""
	if err := s.saveGitHubAssetSource(current, actor.ID); err != nil {
		return nil, err
	}
	return &GitHubAssetSyncResult{
		SourceName: source.Name, Fetched: totalFetched, Created: created, Updated: updated,
		Unpublished: int(unpublished), Feeds: feedResults, LastSyncAt: now,
	}, nil
}

func fetchGitHubAssetPayload(ctx context.Context, rawURL string) ([]byte, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, BadAuthRequest("GitHub 数据地址无效")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := OutboundHTTPClient(90 * time.Second).Do(request)
	if err != nil {
		return nil, fmt.Errorf("读取 GitHub 素材数据失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("读取 GitHub 素材数据失败（HTTP %d）", response.StatusCode)
	}
	const maxBytes = 16 << 20
	payload, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(payload) > maxBytes {
		return nil, errors.New("GitHub 素材数据超过 16 MB，已拒绝")
	}
	return payload, nil
}

func parseGitHubGalleryItems(payload []byte, source GitHubAssetSource, feed GitHubAssetFeed) ([]githubGalleryItem, error) {
	if strings.TrimSpace(feed.Format) == githubGalleryFormatOpenPoseCostume {
		return parseOpenPoseCostumeGalleryItems(payload, source, feed)
	}
	var records []githubGalleryRecord
	if err := json.Unmarshal(payload, &records); err != nil {
		var wrapper struct {
			Records []githubGalleryRecord `json:"records"`
			Items   []githubGalleryRecord `json:"items"`
			Data    []githubGalleryRecord `json:"data"`
		}
		if wrapperErr := json.Unmarshal(payload, &wrapper); wrapperErr != nil {
			return nil, errors.New("GitHub 素材数据不是有效的 JSON 数组")
		}
		records = append(append(wrapper.Records, wrapper.Items...), wrapper.Data...)
	}
	if len(records) == 0 {
		return nil, errors.New("GitHub 素材数据没有可同步的条目")
	}
	items := make([]githubGalleryItem, 0, len(records))
	seen := map[string]struct{}{}
	for index, record := range records {
		id := strings.TrimSpace(record.ID)
		if id == "" {
			id = fmt.Sprintf("%d", index+1)
		}
		item, ok := githubGalleryItemForRecord(source, feed, record, id)
		if !ok {
			continue
		}
		if _, duplicate := seen[item.ExternalID]; duplicate {
			continue
		}
		seen[item.ExternalID] = struct{}{}
		item.SortOrder = len(items)
		item.Tags = model.NormalizeOfficialAssetTags(item.Tags)
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, errors.New("GitHub 素材数据没有可展示的图片条目")
	}
	return items, nil
}

func githubGalleryItemForRecord(source GitHubAssetSource, feed GitHubAssetFeed, record githubGalleryRecord, id string) (githubGalleryItem, bool) {
	kind := normalizeGitHubGalleryKind(feed.Kind)
	if kind == githubGalleryKindGeneric {
		kind = inferGitHubGalleryKind(record)
	}
	baseURL := firstNonEmpty(feed.AssetBaseURL, source.AssetBaseURL)
	thumb := resolveGalleryImageURL(baseURL, record.Thumb)
	preview := resolveGalleryImageURL(baseURL, record.Preview)
	original := resolveGalleryImageURL(baseURL, record.Original)
	image := resolveGalleryImageURL(baseURL, record.Image)
	cover := resolveGalleryImageURL(baseURL, record.CoverURL)
	lineArt := resolveGalleryImageURL(baseURL, record.LineArt)
	externalID := githubAssetExternalID(source, feed, id)
	keywords := append([]string{}, record.KeywordsZH...)
	keywords = append(keywords, strings.Fields(record.KeywordsEN)...)
	keywords = append(keywords, record.TagsZH...)
	keywords = append(keywords, record.TagsEN...)
	keywords = model.NormalizeOfficialAssetTags(keywords)

	var item githubGalleryItem
	secondary := ""
	switch kind {
	case githubGalleryKindCostume:
		category := firstNonEmpty(record.CategoryZH, record.Category)
		secondary = category
		title := githubGalleryTitle(feed.Name, id, category, strings.Join(limitStrings(keywords, 3), " / "))
		description := strings.TrimSpace(record.Prompt)
		if description == "" {
			description = "请参考这套无人物服装的版型、颜色、材质、层次和搭配方式，将服装自然应用到目标人物身上；保持服装结构清晰，不要复制参考图中的展示背景。"
			if len(keywords) > 0 {
				description += "关键词：" + strings.Join(limitStrings(keywords, 12), "、") + "。"
			}
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: title, Description: description,
			Tags:                 limitedTags(append([]string{"服装参考", feed.Name, category}, keywords...), 16),
			Category:             model.AssetCategoryMaterial,
			ExternalThumbnailURL: firstNonEmpty(thumb, preview, original),
			ExternalURL:          firstNonEmpty(preview, original, thumb),
		}
	case githubGalleryKindPose:
		secondary = firstNonEmpty(record.Category, record.System)
		title := githubGalleryTitle(feed.Name, id, record.Number, record.Name, record.Angle)
		description := "请以参考图作为人物动作与镜头姿势参考，复现“" + strings.TrimSpace(record.Name) + "”；保持参考人物的身份、五官、发型、服装和外观一致，不复制白模材质。"
		if record.System != "" || record.Category != "" || record.Angle != "" {
			description += "体系：" + record.System + "；动作分类：" + record.Category + "；镜头角度：" + record.Angle + "。"
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: title, Description: description,
			Tags:                 limitedTags([]string{"人物姿势", "姿势参考", feed.Name, record.System, record.Category, record.Angle}, 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: firstNonEmpty(thumb, original),
			ExternalURL:          firstNonEmpty(original, thumb),
		}
	case githubGalleryKindDepth:
		secondary = firstNonEmpty(record.Category, record.System)
		title := githubGalleryTitle(feed.Name, id, firstNonEmpty(record.Number, record.Name), record.Angle)
		description := "请以灰度深度图作为人物姿态、肢体遮挡、透视和空间远近的参考；白色表示更近、黑色表示更远。参考其空间关系，不要把灰度图直接当作最终画面材质。"
		if record.Name != "" || record.Category != "" || record.Angle != "" {
			description += "姿势：" + record.Name + "；动作分类：" + record.Category + "；镜头角度：" + record.Angle + "。"
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: title, Description: description,
			Tags:                 limitedTags([]string{"姿势深度图", "空间透视", feed.Name, record.System, record.Category, record.Angle}, 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: firstNonEmpty(thumb, original),
			ExternalURL:          firstNonEmpty(original, thumb),
		}
	case githubGalleryKindPortrait:
		secondary = strings.Join(nonEmptyJoin(record.Type, record.HairLength), " · ")
		title := githubGalleryTitle(feed.Name, id, record.Type, record.HairLength, record.HairStyle, record.HairColor)
		description := "请参考这张虚构人物的脸型、五官比例、发型和整体造型；不要用于冒充真实人物，也不要声称参考图中的人物为真实人物。"
		if record.Type != "" || record.HairLength != "" || record.HairStyle != "" {
			description += "类型：" + record.Type + "；发长：" + record.HairLength + "；发型：" + record.HairStyle + "。"
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: title, Description: description,
			Tags:                 limitedTags([]string{"人物脸型", "发型参考", feed.Name, record.Type, record.HairLength, record.HairStyle, record.HairColor}, 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: firstNonEmpty(thumb, original),
			ExternalURL:          firstNonEmpty(original, thumb),
		}
	case githubGalleryKindAnime:
		secondary = firstNonEmpty(record.Category, record.Type, record.Mode)
		name := firstNonEmpty(record.ItemName, record.Title, record.Name)
		title := githubGalleryTitle(feed.Name, id, record.Type, name, record.HairColor)
		description := strings.TrimSpace(record.Prompt)
		if description == "" {
			description = "请参考这张二次元角色素材的造型语言、发型或服装结构，用于原创角色设计；不要直接把参考图作为最终作品出售或重新分发。"
			if len(keywords) > 0 {
				description += "标签：" + strings.Join(limitStrings(keywords, 12), "、") + "。"
			}
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: title, Description: description,
			Tags:                 limitedTags(append([]string{"二次元素材", "角色参考", feed.Name, record.Type, record.Category, record.HairColor}, keywords...), 16),
			Category:             model.AssetCategoryCharacter,
			ExternalThumbnailURL: firstNonEmpty(thumb, original, lineArt),
			ExternalURL:          firstNonEmpty(original, image, lineArt, thumb),
		}
	default:
		secondary = firstNonEmpty(record.CategoryZH, record.Category, record.Type, record.Name)
		title := firstNonEmpty(record.Title, record.ItemName, record.Name)
		if title == "" {
			title = "素材 " + id
		}
		item = githubGalleryItem{
			ExternalID: externalID, Title: githubGalleryTitle(feed.Name, title), Description: strings.TrimSpace(record.Prompt),
			Tags:                 limitedTags(append([]string{"GitHub 素材", feed.Name}, keywords...), 16),
			Category:             model.AssetCategoryMaterial,
			ExternalThumbnailURL: firstNonEmpty(thumb, preview, image, cover, original),
			ExternalURL:          firstNonEmpty(preview, original, image, cover, thumb),
		}
	}
	item.PrimaryCategory, item.SecondaryCategory = normalizeOfficialAssetTaxonomy(feed.Name, secondary)
	ratingSourceName := firstNonEmpty(feed.SourceName, source.Name) + " · " + feed.Name
	if firstNonEmpty(feed.RepoURL, source.RepoURL) == defaultGitHubAssetRepoURL {
		ratingSourceName = "Deeyu AI 参考图库 · " + feed.Name
	}
	item.ContentRating = model.OfficialAssetContentRating(
		ratingSourceName,
		item.PrimaryCategory,
		item.SecondaryCategory,
	)
	return item, item.ExternalURL != "" || item.ExternalThumbnailURL != ""
}

func inferGitHubGalleryKind(record githubGalleryRecord) string {
	switch {
	case strings.TrimSpace(record.Number) != "" || (strings.TrimSpace(record.Name) != "" && strings.TrimSpace(record.System) != ""):
		return githubGalleryKindPose
	case len(record.KeywordsZH) > 0 || strings.TrimSpace(record.Preview) != "":
		return githubGalleryKindCostume
	case strings.TrimSpace(record.HairLength) != "" || strings.TrimSpace(record.HairStyle) != "":
		return githubGalleryKindPortrait
	case strings.TrimSpace(record.OriginalName) != "" || strings.TrimSpace(record.HairColor) != "" || strings.TrimSpace(record.LineArt) != "":
		return githubGalleryKindAnime
	default:
		return githubGalleryKindGeneric
	}
}

func githubGalleryTitle(parts ...string) string {
	return clipRunes(strings.TrimSpace(strings.Join(nonEmptyJoin(parts...), " · ")), 240)
}

func limitStrings(values []string, limit int) []string {
	values = model.NormalizeOfficialAssetTags(values)
	if limit > 0 && len(values) > limit {
		return values[:limit]
	}
	return values
}

func limitedTags(values []string, limit int) []string {
	return limitStrings(values, limit)
}

func resolveGalleryImageURL(baseURL, value string) string {
	value = strings.ReplaceAll(strings.TrimSpace(value), "\\", "/")
	if value == "" {
		return ""
	}
	if parsed, err := url.Parse(value); err == nil && parsed.IsAbs() {
		return parsed.String()
	}
	base, err := url.Parse(strings.TrimRight(baseURL, "/") + "/")
	if err != nil {
		return value
	}
	parts := strings.Split(strings.Trim(value, "/"), "/")
	if len(parts) >= 3 {
		value = parts[0] + "/" + parts[len(parts)-1]
	}
	relative, err := url.Parse(value)
	if err != nil {
		return value
	}
	return base.ResolveReference(relative).String()
}

func mustOfficialTags(tags []string) string {
	value, err := model.EncodeOfficialAssetTags(tags)
	if err != nil {
		return "[]"
	}
	return value
}

func nonEmptyJoin(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}

func clipRunes(value string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit])
}
