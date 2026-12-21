package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"yingce/backend/internal/kernel"
	"yingce/backend/internal/outbound"
)

func webDAVEndpoint(value Settings) (*url.URL, error) {
	value = NormalizeSettings(value)
	parsed, err := outbound.ValidateOutboundURL(value.Endpoint)
	if err != nil {
		return nil, err
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed, nil
}

func webDAVObjectURL(value Settings, objectKey string) (*url.URL, error) {
	endpoint, err := webDAVEndpoint(value)
	if err != nil {
		return nil, err
	}
	endpoint.Path = path.Join(endpoint.Path, strings.TrimLeft(objectKey, "/"))
	if strings.HasSuffix(objectKey, "/") && !strings.HasSuffix(endpoint.Path, "/") {
		endpoint.Path += "/"
	}
	return endpoint, nil
}

func newWebDAVRequest(ctx context.Context, value Settings, method string, objectURL *url.URL, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, objectURL.String(), body)
	if err != nil {
		return nil, err
	}
	request.SetBasicAuth(value.Username, value.Password)
	outbound.ApplyDefaultOutboundHeaders(request)
	return request, nil
}

func ensureWebDAVCollections(ctx context.Context, value Settings, objectKey string) error {
	endpoint, err := webDAVEndpoint(value)
	if err != nil {
		return err
	}
	basePath := strings.Trim(endpoint.Path, "/")
	segments := strings.Split(strings.Trim(objectKey, "/"), "/")
	if len(segments) <= 1 {
		return nil
	}
	current := *endpoint
	for _, segment := range segments[:len(segments)-1] {
		if segment == "" {
			continue
		}
		basePath = path.Join(basePath, segment)
		current.Path = "/" + basePath
		request, err := newWebDAVRequest(ctx, value, "MKCOL", &current, nil)
		if err != nil {
			return err
		}
		response, err := outbound.OutboundHTTPClient(transferTimeout(value)).Do(request)
		if err != nil {
			return fmt.Errorf("WebDAV 创建目录失败：%w", err)
		}
		detail, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit(value)))
		_ = response.Body.Close()
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			continue
		}
		// MKCOL returns 405 when the collection already exists. Some servers use
		// 301/423 for the same condition, so verify the collection before failing.
		if response.StatusCode == http.StatusMethodNotAllowed || response.StatusCode == http.StatusLocked || response.StatusCode == http.StatusMovedPermanently {
			exists, probeErr := webDAVCollectionExists(ctx, value, &current)
			if probeErr == nil && exists {
				continue
			}
		}
		return newHTTPStatusError("WebDAV", response, detail)
	}
	return nil
}

func webDAVCollectionExists(ctx context.Context, value Settings, collectionURL *url.URL) (bool, error) {
	request, err := newWebDAVRequest(ctx, value, "PROPFIND", collectionURL, nil)
	if err != nil {
		return false, err
	}
	request.Header.Set("Depth", "0")
	response, err := outbound.OutboundHTTPClient(transferTimeout(value)).Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	return response.StatusCode >= 200 && response.StatusCode < 300, nil
}

func putWebDAVObject(ctx context.Context, setting Settings, objectKey string, mimeType string, size int64, body io.Reader) (string, error) {
	setting = NormalizeSettings(setting)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	if err := ensureWebDAVCollections(ctx, setting, objectKey); err != nil {
		return "", err
	}
	objectURL, err := webDAVObjectURL(setting, objectKey)
	if err != nil {
		return "", err
	}
	request, err := newWebDAVRequest(ctx, setting, http.MethodPut, objectURL, body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", mimeType)
	if size >= 0 {
		request.ContentLength = size
	}
	response, err := outbound.OutboundHTTPClient(transferTimeout(setting)).Do(request)
	if err != nil {
		return "", fmt.Errorf("WebDAV 上传失败：%w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit(setting)))
		_ = response.Body.Close()
		return "", newHTTPStatusError("WebDAV", response, detail)
	}
	etag := strings.Trim(response.Header.Get("ETag"), `"`)
	_ = response.Body.Close()
	if size < 0 {
		return etag, nil
	}
	remoteSize, known, err := headWebDAVObjectSize(ctx, setting, objectURL)
	if err == nil && known && remoteSize != size {
		err = fmt.Errorf("WebDAV 上传后文件大小不一致：期望 %d 字节，远端 %d 字节", size, remoteSize)
	}
	if err != nil {
		if cleanupErr := deleteWebDAVObject(setting, objectKey); cleanupErr != nil {
			return "", errors.Join(err, fmt.Errorf("WebDAV 清理不一致对象失败：%w", cleanupErr))
		}
		return "", err
	}
	return etag, nil
}

func headWebDAVObjectSize(ctx context.Context, setting Settings, objectURL *url.URL) (int64, bool, error) {
	request, err := newWebDAVRequest(ctx, setting, http.MethodHead, objectURL, nil)
	if err != nil {
		return 0, false, err
	}
	response, err := outbound.OutboundHTTPClient(transferTimeout(setting)).Do(request)
	if err != nil {
		return 0, false, fmt.Errorf("WebDAV 上传后校验失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusMethodNotAllowed || response.StatusCode == http.StatusNotImplemented {
		return 0, false, nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit(setting)))
		return 0, false, fmt.Errorf("WebDAV 上传后校验失败：%s %s", response.Status, strings.TrimSpace(string(detail)))
	}
	if response.ContentLength >= 0 {
		return response.ContentLength, true, nil
	}
	value := strings.TrimSpace(response.Header.Get("Content-Length"))
	if value == "" {
		return 0, false, nil
	}
	remoteSize, parseErr := strconv.ParseInt(value, 10, 64)
	if parseErr != nil || remoteSize < 0 {
		return 0, false, nil
	}
	return remoteSize, true, nil
}

func getWebDAVObjectRange(setting Settings, objectKey string, rangeHeader string) (*ObjectStream, error) {
	setting = NormalizeSettings(setting)
	objectURL, err := webDAVObjectURL(setting, objectKey)
	if err != nil {
		return nil, err
	}
	request, err := newWebDAVRequest(context.Background(), setting, http.MethodGet, objectURL, nil)
	if err != nil {
		return nil, err
	}
	if rangeHeader != "" {
		request.Header.Set("Range", rangeHeader)
	}
	response, err := outbound.OutboundHTTPClient(transferTimeout(setting)).Do(request)
	if err != nil {
		return nil, fmt.Errorf("WebDAV 读取失败：%w", err)
	}
	if (response.StatusCode < 200 || response.StatusCode >= 300) && response.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit(setting)))
		_ = response.Body.Close()
		return nil, newHTTPStatusError("WebDAV", response, detail)
	}
	return &ObjectStream{
		Body:          response.Body,
		StatusCode:    response.StatusCode,
		ETag:          strings.Trim(response.Header.Get("ETag"), `"`),
		ContentLength: response.ContentLength,
		ContentRange:  response.Header.Get("Content-Range"),
		AcceptRanges:  kernel.FirstNonEmpty(response.Header.Get("Accept-Ranges"), "bytes"),
	}, nil
}

func deleteWebDAVObject(setting Settings, objectKey string) error {
	setting = NormalizeSettings(setting)
	objectURL, err := webDAVObjectURL(setting, objectKey)
	if err != nil {
		return err
	}
	request, err := newWebDAVRequest(context.Background(), setting, http.MethodDelete, objectURL, nil)
	if err != nil {
		return err
	}
	response, err := outbound.OutboundHTTPClient(transferTimeout(setting)).Do(request)
	if err != nil {
		return fmt.Errorf("WebDAV 删除失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit(setting)))
		return newHTTPStatusError("WebDAV", response, detail)
	}
	return nil
}

func DeleteWebDAVObject(setting Settings, objectKey string) error {
	return deleteWebDAVObject(setting, objectKey)
}

func ValidateWebDAVEndpoint(raw string) (*url.URL, error) {
	value, err := outbound.ValidateOutboundURL(raw)
	if err != nil {
		return nil, err
	}
	if value.User != nil {
		return nil, errors.New("WebDAV Endpoint 不能包含认证信息")
	}
	if value.RawQuery != "" || value.Fragment != "" {
		return nil, errors.New("WebDAV Endpoint 不能包含查询参数或片段")
	}
	return value, nil
}
