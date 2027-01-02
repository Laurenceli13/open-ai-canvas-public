package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	_ "golang.org/x/image/webp"
	"gorm.io/gorm"

	"yingce/backend/internal/model"
)

const (
	officialReferenceFetchTimeout = 20 * time.Second
	officialReferenceFetchHardMax = int64(64 << 20)
	officialReferenceTaskBudget   = int64(128 << 20)
)

type officialReferenceCache map[string]officialReferenceMedia

type officialReferenceMedia struct {
	dataURL  string
	mimeType string
	bytes    int64
	width    int
	height   int
}

func (c officialReferenceCache) totalBytes() int64 {
	var total int64
	for _, item := range c {
		total += item.bytes
	}
	return total
}

func (s *Service) hydrateOfficialProviderMedia(userID string, media *providerMedia, policy providerMediaHydrationPolicy, cache officialReferenceCache) error {
	officialID := strings.TrimSpace(media.OfficialAssetID)
	if s == nil || s.repo == nil {
		return errors.New("官方参考素材服务暂不可用")
	}
	if media.Type != "" && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(media.Type)), "image") {
		return errors.New("官方素材当前仅支持图片参考")
	}
	official, err := s.repo.OfficialAssetByID(officialID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("官方参考素材不存在或已下架")
		}
		return fmt.Errorf("读取官方参考素材失败：%w", err)
	}
	if official == nil || official.DeletedAt != nil || official.Status != model.OfficialAssetStatusPublished || official.MediaType != model.OfficialAssetMediaTypeImage {
		return errors.New("官方参考素材不存在、已下架或类型不匹配")
	}
	if strings.TrimSpace(official.ResourceID) != "" {
		media.StorageKey = "resource:" + strings.TrimSpace(official.ResourceID)
		media.OfficialAssetID = ""
		media.URL = ""
		media.DataURL = ""
		return s.hydrateProviderMediaWithOfficialCache(userID, media, policy, cache)
	}
	externalURL := strings.TrimSpace(official.ExternalURL)
	if externalURL == "" {
		return errors.New("官方参考素材没有可用的远程图片地址")
	}
	parsed, err := ValidateOutboundURL(externalURL)
	if err != nil {
		return fmt.Errorf("官方参考素材地址无效：%w", err)
	}

	media.OfficialAssetID = official.ID
	media.Type = model.OfficialAssetMediaTypeImage
	media.StorageKey = ""
	if officialReferenceCanUseURL(policy) {
		media.URL = parsed.String()
		media.DataURL = ""
		media.MimeType = officialReferenceURLMimeType(parsed)
		media.Bytes = 0
		media.Width = 0
		media.Height = 0
		return nil
	}
	if !official.AllowsOnDemandRemoteRead() {
		return errors.New("该官方素材来源仅允许远程 URL 引用，当前模型需要文件或 Base64，请更换支持图片 URL 的模型")
	}

	cached, ok := cache[official.ID]
	if !ok {
		remaining := officialReferenceTaskBudget - cache.totalBytes()
		if remaining <= 0 {
			return officialReferenceTaskBudgetError()
		}
		fetched, fetchErr := s.fetchOfficialReferenceImage(parsed, policy, remaining)
		if fetchErr != nil {
			return fetchErr
		}
		cached = fetched
		if cache != nil {
			cache[official.ID] = cached
		}
	}
	media.URL = ""
	media.DataURL = cached.dataURL
	media.MimeType = cached.mimeType
	media.Bytes = cached.bytes
	media.Width = cached.width
	media.Height = cached.height
	return nil
}

func officialReferenceCanUseURL(policy providerMediaHydrationPolicy) bool {
	if policy.imageOnly {
		return false
	}
	if policy.explicitTransport == "url" {
		return true
	}
	return policy.requireURL || policy.preferURL
}

func (s *Service) fetchOfficialReferenceImage(target *url.URL, policy providerMediaHydrationPolicy, taskRemaining int64) (officialReferenceMedia, error) {
	runtimePolicy, err := s.RuntimePolicy()
	if err != nil {
		return officialReferenceMedia{}, err
	}
	modelLimit := min(megabytes(runtimePolicy.Resource.ResourceUploadMB), officialReferenceFetchHardMax)
	if policy.imageOnly {
		modelLimit = min(modelLimit, textModelImageCompressionMaxInput)
	} else if policy.maxBytes > 0 {
		modelLimit = min(modelLimit, policy.maxBytes)
	}
	limit := min(modelLimit, taskRemaining)
	if limit <= 0 {
		return officialReferenceMedia{}, errors.New("官方远程参考素材大小限制无效")
	}

	ctx, cancel := context.WithTimeout(context.Background(), officialReferenceFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return officialReferenceMedia{}, fmt.Errorf("官方远程参考素材地址无效：%w", err)
	}
	req.Header.Set("Accept", "image/png,image/jpeg,image/webp,image/gif;q=0.9,*/*;q=0.1")
	ApplyDefaultOutboundHeaders(req)
	resp, err := OutboundHTTPClient(officialReferenceFetchTimeout).Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return officialReferenceMedia{}, errors.New("官方远程参考素材读取超时，请稍后重试")
		}
		return officialReferenceMedia{}, errors.New("官方远程参考素材读取失败，请检查素材源是否可访问")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return officialReferenceMedia{}, fmt.Errorf("官方远程参考素材读取失败：HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		if taskRemaining < modelLimit && resp.ContentLength > taskRemaining {
			return officialReferenceMedia{}, officialReferenceTaskBudgetError()
		}
		return officialReferenceMedia{}, errors.New("官方远程参考素材超过当前模型大小限制")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return officialReferenceMedia{}, errors.New("官方远程参考素材读取超时，请稍后重试")
		}
		return officialReferenceMedia{}, errors.New("官方远程参考素材读取失败，请稍后重试")
	}
	if len(data) == 0 {
		return officialReferenceMedia{}, errors.New("官方远程参考素材内容为空")
	}
	if int64(len(data)) > limit {
		if taskRemaining < modelLimit && int64(len(data)) > taskRemaining {
			return officialReferenceMedia{}, officialReferenceTaskBudgetError()
		}
		return officialReferenceMedia{}, errors.New("官方远程参考素材超过当前模型大小限制")
	}
	mimeType, width, height, err := validateOfficialReferenceImage(data)
	if err != nil {
		return officialReferenceMedia{}, err
	}
	if policy.imageBounds != nil {
		if err := validateReferenceImageBounds(
			policy.imageIndex,
			providerMedia{Bytes: int64(len(data)), Width: width, Height: height},
			policy.imageBounds.MinImageWidth, policy.imageBounds.MinImageHeight,
			policy.imageBounds.MaxImageWidth, policy.imageBounds.MaxImageHeight,
			policy.imageBounds.MinImageAspectRatio, policy.imageBounds.MaxImageAspectRatio,
		); err != nil {
			return officialReferenceMedia{}, err
		}
	}
	if policy.imageOnly {
		compressed := compressImageForTextModel(data, mimeType, policy.maxBytes)
		if compressed.Compressed {
			data, mimeType = compressed.Data, compressed.MIME
			width, height = compressed.Width, compressed.Height
		}
		if policy.maxBytes > 0 && int64(len(data)) > policy.maxBytes {
			return officialReferenceMedia{}, errors.New("官方远程参考素材超过当前模型大小限制")
		}
	}
	return officialReferenceMedia{
		dataURL:  dataURL(mimeType, data),
		mimeType: mimeType,
		bytes:    int64(len(data)),
		width:    width,
		height:   height,
	}, nil
}

func officialReferenceTaskBudgetError() error {
	return fmt.Errorf("本次官方参考图片总量超过 %dMB 限制，请减少参考图后重试", officialReferenceTaskBudget>>20)
}

func validateOfficialReferenceImage(data []byte) (string, int, int, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return "", 0, 0, errors.New("官方远程参考素材不是有效图片")
	}
	mimeType := map[string]string{
		"gif":  "image/gif",
		"jpeg": "image/jpeg",
		"png":  "image/png",
		"webp": "image/webp",
	}[format]
	if mimeType == "" {
		return "", 0, 0, errors.New("官方远程参考素材图片格式不受支持")
	}
	return mimeType, config.Width, config.Height, nil
}

func officialReferenceURLMimeType(target *url.URL) string {
	ext := strings.ToLower(path.Ext(target.Path))
	switch ext {
	case ".gif":
		return "image/gif"
	case ".jpeg", ".jpg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return ""
	}
}
