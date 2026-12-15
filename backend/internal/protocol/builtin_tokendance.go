package protocol

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const tokenDanceTaskSeparator = "::"

const tokenDanceImageDocumentation = `# TokenDance 图片协议

## 接口

- OpenAI 兼容模型：POST /v1/images/generations
- 参考图编辑：POST /v1/images/edits（multipart/form-data）
- Seedream、Doubao、Ark 模型：POST /ark/v3/images/generations
- 鉴权：Authorization: Bearer <API Key>
- 请求头：X-App-URL: https://infinite-canvas

## 模型

模型名包含 seedream、doubao 或 ark 时，宿主切换到方舟图片路径；其他模型使用
OpenAI Images 兼容路径。返回结果可以来自 data[].url，也可以来自
data[].b64_json 或 data[].data_url。

## 参数

| 参数 | 上游字段 | 说明 |
| --- | --- | --- |
| model | model | 模型 ID |
| prompt | prompt | 图片提示词 |
| images | image / images | 参考图，支持公网 URL、资源签名 URL 与 Data URL |
| aspectRatio | size | 画幅比例或像素尺寸 |
| quality | quality | 图片质量档 |
| imageCount | n | 每次请求生成数量 |
| outputFormat | output_format | png、jpeg、webp、gif、svg 等输出格式 |

普通请求的 n 至少为 1。带参考图时，适配器将图片放进 OpenAI multipart edits
的 image 字段；方舟线使用 image 字段并允许多图。临时 URL 由宿主立即下载并
持久化，避免上游链接过期。

## 官方

TokenDance 网关可从 https://tokendance.space 获取。渠道 Base URL 应填写
https://tokendance.space/gateway/v1。余额不足、Key 失效、额度耗尽或恢复动作
由统一任务日志和 TokenDance 响应头转换为中文错误。

## 宿主运行时合同

本协议由 Go 宿主内置 TokenDance 图片适配器执行，不包含可执行文件。插件包只
声明 Provider 元数据、模型可见范围和参数合同；运行期不执行网络脚本。图片结果
必须包含至少一个可用 URL 或 Data URL，否则任务判为失败并进入统一退款链路。
` + "\n\n参数名：`model`、`prompt`、`images`、`imageCount`、`aspectRatio`、`resolution`、`quality`、`outputFormat`。\n"

const tokenDanceVideoDocumentation = `# TokenDance 视频协议

## 接口

- 创建：POST /v1/videos
- 查询：GET /v1/videos/<taskId>（外观路径显示为 gateway task）
- 鉴权：Authorization: Bearer <API Key>
- 请求头：X-App-URL: https://infinite-canvas

## 模型

适配器按模型 ID 选择 TokenDance 对应网关路径：Seedance、Kling、Wan、
HappyHorse、MiniMax/H3。Kling 会根据图片、视频和音频引用进一步选择
text2video、image2video 或 omni-video。

## 参数

| 参数 | 上游字段 | 说明 |
| --- | --- | --- |
| model | model / model_name | 视频模型 ID |
| prompt | prompt / content | 视频提示词 |
| images | first_frame / last_frame / reference_image | 参考图和首尾帧 |
| videos | reference_video | 参考视频，必须为公网 URL |
| audios | reference_audio | 参考音频，必须为公网 URL |
| duration | duration / seconds | 视频时长秒数 |
| aspectRatio | ratio / aspect_ratio | 视频画幅 |
| resolution | resolution | 输出分辨率 |
| generateAudio | generate_audio / audio | 是否生成原生音频 |
| watermark | watermark | 是否添加水印 |

任务 ID 使用 <protocol>::<upstream-task-id> 编码协议类型，服务重启后仍按
原网关路径轮询。图片支持 Data URL，视频和音频要求公网 URL。轮询成功时必须
返回视频 URL，否则继续等待或按上游错误失败。

## 官方

TokenDance 网关可从 https://tokendance.space 获取。渠道 Base URL 应填写
https://tokendance.space/gateway/v1。异步任务由统一 worker 调度，不占用
浏览器请求或单个 HTTP 连接。

## 宿主运行时合同

本协议由 Go 宿主内置 TokenDance 视频适配器执行。插件包不携带可执行文件，
只声明 Provider、参数和能力范围。创建失败、查询失败、上游取消或结果丢失
进入统一任务终态与积分退款链路；临时视频 URL 由宿主立即下载并保存。
` + "\n\n参数名：`model`、`prompt`、`images`、`videos`、`audios`、`duration`、`aspectRatio`、`resolution`、`generateAudio`、`watermark`。\n"

func tokenDanceImageAdapter() Adapter {
	info := metadata("tokendance-image", "TokenDance 图片", "TokenDance", CapabilityImage, "POST /v1/images/generations", "", "application/json")
	info.Description = "TokenDance 图片协议，按模型目录选择 OpenAI Images 或方舟 Seedream 线。"
	info.Documentation = tokenDanceImageDocumentation
	info.Parameters = mediaParams()
	return builtinAdapter{info: info, create: buildTokenDanceImage, parseCreate: parseTokenDanceImage}
}

func tokenDanceVideoAdapter() Adapter {
	info := metadata("tokendance-video", "TokenDance 视频", "TokenDance", CapabilityVideo, "POST /v1/videos", "GET gateway task", "application/json")
	info.Description = "TokenDance 视频协议，覆盖 Seedance、Kling、Wan、HappyHorse 与 MiniMax。"
	info.Documentation = tokenDanceVideoDocumentation
	info.RequiresPublicMediaURLs = true
	info.DetachedPolling = true
	info.Parameters = videoParams()
	return builtinAdapter{info: info, create: buildTokenDanceVideo, parseCreateWithRequest: parseTokenDanceVideoCreate, poll: buildTokenDanceVideoPoll, parsePoll: parseTokenDanceVideoPoll}
}

func buildTokenDanceImage(r GenerationRequest) (RequestSpec, error) {
	model := strings.TrimSpace(r.Model)
	if model == "" {
		return RequestSpec{}, fmt.Errorf("请填写 TokenDance 图片模型")
	}
	headers := map[string]string{"X-App-URL": "https://infinite-canvas"}
	if tokenDanceUsesArkImage(model) {
		body := map[string]any{
			"model": model, "prompt": strings.TrimSpace(r.Prompt), "response_format": "url",
		}
		copyNonEmpty(body, "size", defaultValue(r.AspectRatio, r.Output.AspectRatio))
		copyNonEmpty(body, "output_format", firstString(r.ImageParameters, "outputFormat"))
		if image := tokenDanceImageValue(r.Images); image != nil {
			body["image"] = image
		}
		spec := jsonSpec(http.MethodPost, "/ark/v3/images/generations", body)
		spec.Headers = headers
		return spec, nil
	}
	if len(r.Images) == 0 {
		body := map[string]any{"model": model, "prompt": strings.TrimSpace(r.Prompt), "n": max(1, r.ImageCount), "response_format": "url"}
		copyNonEmpty(body, "size", defaultValue(r.AspectRatio, r.Output.AspectRatio))
		copyNonEmpty(body, "quality", defaultValue(r.Quality, r.Output.Quality))
		copyNonEmpty(body, "output_format", firstString(r.ImageParameters, "outputFormat"))
		spec := jsonSpec(http.MethodPost, "/v1/images/generations", body)
		spec.Headers = headers
		return spec, nil
	}
	body := map[string]any{"model": model, "prompt": strings.TrimSpace(r.Prompt), "n": max(1, r.ImageCount), "response_format": "url"}
	copyNonEmpty(body, "size", defaultValue(r.AspectRatio, r.Output.AspectRatio))
	copyNonEmpty(body, "quality", defaultValue(r.Quality, r.Output.Quality))
	copyNonEmpty(body, "output_format", firstString(r.ImageParameters, "outputFormat"))
	files := make([]RequestFilePart, 0, len(r.Images))
	for index, image := range r.Images {
		files = append(files, RequestFilePart{Name: "image", Filename: fmt.Sprintf("image-%d", index+1), MIMEType: image.MIMEType, Reference: image})
	}
	return RequestSpec{Method: http.MethodPost, Path: "/v1/images/edits", ContentType: "multipart/form-data", Headers: headers, Body: body, Files: files}, nil
}

func parseTokenDanceImage(payload map[string]any) (CreateResult, error) {
	result := Result{}
	for _, item := range arrayValue(pathValue(payload, "data")) {
		object, _ := item.(map[string]any)
		format := firstPathValue(object, "output_format", "mime_type", "mimeType")
		media := MediaReference{Kind: "image", MIMEType: manifestInlineMediaMIME("image", format), Ephemeral: true}
		media.URL = firstPathValue(object, "url", "image_url", "file_url")
		if media.URL == "" {
			media.DataURL = normalizeManifestInlineDataURL(firstPathValue(object, "b64_json", "data_url"), "image", firstPathValue(object, "output_format"))
		}
		if media.URL != "" || media.DataURL != "" {
			result.Images = append(result.Images, media)
		}
	}
	for _, raw := range mediaPathValues(payload, "images") {
		if isHTTPURL(raw) {
			result.Images = append(result.Images, MediaReference{Kind: "image", URL: raw, Ephemeral: true})
		}
	}
	if len(result.Images) == 0 {
		return CreateResult{}, fmt.Errorf("TokenDance 没有返回图片")
	}
	return CreateResult{Status: StatusSucceeded, Result: &result}, nil
}

func buildTokenDanceVideo(r GenerationRequest) (RequestSpec, error) {
	model := strings.TrimSpace(r.Model)
	if model == "" {
		return RequestSpec{}, fmt.Errorf("请填写 TokenDance 视频模型")
	}
	protocol := tokenDanceVideoProtocol(model, r)
	body, err := tokenDanceVideoBody(protocol, model, r)
	if err != nil {
		return RequestSpec{}, err
	}
	spec := jsonSpec(http.MethodPost, tokenDanceVideoCreatePath(protocol), body)
	spec.Headers = map[string]string{"X-App-URL": "https://infinite-canvas"}
	return spec, nil
}

func parseTokenDanceVideoCreate(request GenerationRequest, payload map[string]any) (CreateResult, error) {
	if video := tokenDanceVideoURL(payload); video != "" {
		return CreateResult{Status: StatusSucceeded, Result: &Result{Videos: []MediaReference{{Kind: "video", URL: video, Ephemeral: true}}}}, nil
	}
	id := tokenDanceTaskID(payload)
	if id == "" {
		return CreateResult{}, fmt.Errorf("TokenDance 创建响应没有任务 ID")
	}
	return CreateResult{TaskID: tokenDanceJoinTaskID(tokenDanceVideoProtocol(request.Model, request), id), Status: tokenDanceStatus(payload)}, nil
}

func buildTokenDanceVideoPoll(c PollContext) (RequestSpec, error) {
	protocol, id, ok := tokenDanceSplitTaskID(c.TaskID)
	if !ok {
		return RequestSpec{}, fmt.Errorf("TokenDance 任务 ID 无效")
	}
	return RequestSpec{Method: http.MethodGet, Path: tokenDanceVideoPollPath(protocol, id), Headers: map[string]string{"X-App-URL": "https://infinite-canvas"}}, nil
}

func parseTokenDanceVideoPoll(_ PollContext, payload map[string]any) (PollResult, error) {
	status := tokenDanceStatus(payload)
	result := &Result{}
	if video := tokenDanceVideoURL(payload); video != "" {
		status = StatusSucceeded
		result.Videos = []MediaReference{{Kind: "video", URL: video, Ephemeral: true}}
	}
	return PollResult{Status: status, Result: result, Message: tokenDanceError(payload)}, nil
}

func tokenDanceVideoProtocol(model string, r GenerationRequest) string {
	value := strings.ToLower(strings.TrimSpace(model))
	switch {
	case strings.Contains(value, "happyhorse"):
		return "happyhorse:video-synthesis"
	case strings.Contains(value, "minimax"), strings.Contains(value, "h3"):
		return "minimax:video_generation_v2"
	case strings.Contains(value, "wan"):
		return "wan3:video-synthesis"
	case strings.Contains(value, "kling"):
		if len(r.Videos) > 0 || len(r.Audios) > 0 {
			return "kling:omni-video"
		}
		frames, images, _ := splitVideoImages(r.Images)
		if len(frames) > 0 || len(images) > 0 {
			return "kling:image2video"
		}
		return "kling:text2video"
	default:
		return "seedance:generations"
	}
}

func tokenDanceVideoBody(protocol, model string, r GenerationRequest) (map[string]any, error) {
	frames, images, _ := splitVideoImages(r.Images)
	first, last := "", ""
	for _, frame := range frames {
		switch frame.Role {
		case "last_frame":
			last = mediaValue(frame)
		default:
			first = mediaValue(frame)
		}
	}
	imageURLs := mediaURLs(images, true)
	videoURLs := mediaURLs(r.Videos, false)
	audioURLs := mediaURLs(r.Audios, false)
	seconds := r.Duration
	if seconds <= 0 {
		seconds = r.Output.Duration
	}
	if seconds <= 0 {
		seconds = 5
	}
	ratio := defaultValue(r.AspectRatio, r.Output.AspectRatio)
	resolution := strings.ToLower(defaultValue(r.Resolution, r.Output.Resolution))
	switch protocol {
	case "seedance:generations":
		content := []any{map[string]any{"type": "text", "text": strings.TrimSpace(r.Prompt)}}
		for _, image := range imageURLs {
			content = append(content, tokenDanceRef("image", image, "reference_image"))
		}
		for _, video := range videoURLs {
			content = append(content, tokenDanceRef("video", video, "reference_video"))
		}
		for _, audio := range audioURLs {
			content = append(content, tokenDanceRef("audio", audio, "reference_audio"))
		}
		if first != "" {
			content = append(content, tokenDanceRef("image", first, "first_frame"))
		}
		if last != "" {
			content = append(content, tokenDanceRef("image", last, "last_frame"))
		}
		body := map[string]any{"model": model, "content": content, "duration": seconds}
		if ratio != "" {
			body["ratio"] = ratio
		}
		if resolution != "" {
			body["resolution"] = resolution
		}
		return body, nil
	case "kling:text2video", "kling:image2video", "kling:motion-control", "kling:omni-video":
		settings := map[string]any{"resolution": resolution, "duration": seconds, "aspect_ratio": tokenDanceRatio(ratio)}
		if r.GenerateAudio {
			settings["audio"] = "on"
		}
		body := map[string]any{"model_name": model, "settings": settings}
		if protocol == "kling:text2video" {
			body["prompt"] = strings.TrimSpace(r.Prompt)
			return body, nil
		}
		contents := []any{map[string]any{"type": "prompt", "text": strings.TrimSpace(r.Prompt)}}
		for _, value := range imageURLs {
			contents = append(contents, map[string]any{"type": "image", "url": value})
		}
		for _, value := range videoURLs {
			contents = append(contents, map[string]any{"type": "video", "url": value})
		}
		for _, value := range audioURLs {
			contents = append(contents, map[string]any{"type": "audio", "url": value})
		}
		if first != "" {
			contents = append(contents, map[string]any{"type": "first_frame", "url": first})
		}
		if last != "" {
			contents = append(contents, map[string]any{"type": "last_frame", "url": last})
		}
		body["contents"] = contents
		return body, nil
	case "wan3:video-synthesis":
		media := tokenDanceMedia(imageURLs, videoURLs, audioURLs, "reference_image", "reference_video", "reference_audio")
		input := map[string]any{"prompt": strings.TrimSpace(r.Prompt)}
		if len(media) > 0 {
			input["media"] = media
		}
		return map[string]any{"model": model, "input": input, "parameters": map[string]any{"resolution": strings.ToUpper(resolution), "ratio": tokenDanceRatio(ratio), "duration": seconds, "audio": r.GenerateAudio, "watermark": r.Watermark}}, nil
	case "happyhorse:video-synthesis":
		input := map[string]any{"prompt": strings.TrimSpace(r.Prompt)}
		if len(videoURLs) > 0 {
			input["video_url"] = videoURLs[0]
		} else if strings.Contains(strings.ToLower(model), "r2v") {
			input["media"] = tokenDanceMedia(imageURLs, nil, nil, "reference_image", "", "")
		} else if first != "" {
			input["media"] = []any{map[string]any{"type": "first_frame", "url": first}}
		}
		return map[string]any{"model": model, "input": input, "parameters": map[string]any{"resolution": strings.ToUpper(resolution), "duration": seconds, "watermark": r.Watermark, "ratio": tokenDanceRatio(ratio)}}, nil
	default:
		content := []any{map[string]any{"type": "text", "text": strings.TrimSpace(r.Prompt)}}
		for _, value := range imageURLs {
			content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": value}, "role": "reference_image"})
		}
		for _, value := range videoURLs {
			content = append(content, map[string]any{"type": "video_url", "video_url": map[string]any{"url": value}, "role": "reference_video"})
		}
		for _, value := range audioURLs {
			content = append(content, map[string]any{"type": "audio_url", "audio_url": map[string]any{"url": value}, "role": "reference_audio"})
		}
		if first != "" {
			content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": first}, "role": "first_frame"})
		}
		if last != "" {
			content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": last}, "role": "last_frame"})
		}
		body := map[string]any{"model": model, "duration": seconds, "content": content}
		if ratio != "" && first == "" && last == "" {
			body["ratio"] = tokenDanceRatio(ratio)
		}
		if strings.Contains(strings.ToLower(model), "minimax") || strings.Contains(strings.ToLower(model), "h3") {
			body["resolution"] = strings.ToUpper(strings.ReplaceAll(resolution, "720p", "768P"))
		}
		return body, nil
	}
}

func tokenDanceVideoCreatePath(protocol string) string {
	switch protocol {
	case "seedance:generations":
		return "/ark/v3/generations/tasks"
	case "kling:text2video":
		return "/kling/v1/text2video"
	case "kling:image2video":
		return "/kling/v1/image2video"
	case "kling:motion-control":
		return "/kling/v1/motion-control"
	case "kling:omni-video":
		return "/kling/v1/omni-video"
	case "wan3:video-synthesis":
		return "/alibaba/wan3/v1/video-synthesis"
	case "happyhorse:video-synthesis":
		return "/alibaba/happyhorse/v1/video-synthesis"
	case "minimax:video_generation_v2":
		return "/minimax/v2/video_generation"
	default:
		return "/v1/videos"
	}
}

func tokenDanceVideoPollPath(protocol, taskID string) string {
	id := url.PathEscape(strings.TrimSpace(taskID))
	switch protocol {
	case "seedance:generations":
		return "/ark/v3/generations/tasks/" + id
	case "kling:text2video":
		return "/kling/v1/text2video/" + id
	case "kling:image2video":
		return "/kling/v1/image2video/" + id
	case "kling:motion-control":
		return "/kling/v1/motion-control/" + id
	case "kling:omni-video":
		return "/kling/v1/omni-video/" + id
	case "wan3:video-synthesis":
		return "/alibaba/wan3/v1/tasks/" + id
	case "happyhorse:video-synthesis":
		return "/alibaba/happyhorse/v1/tasks/" + id
	case "minimax:video_generation_v2":
		return "/minimax/v2/query/video_generation/" + id
	default:
		return "/v1/videos/" + id
	}
}

func tokenDanceJoinTaskID(protocol, id string) string {
	if strings.TrimSpace(protocol) == "" {
		return strings.TrimSpace(id)
	}
	return strings.TrimSpace(protocol) + tokenDanceTaskSeparator + strings.TrimSpace(id)
}

func tokenDanceSplitTaskID(value string) (string, string, bool) {
	parts := strings.SplitN(strings.TrimSpace(value), tokenDanceTaskSeparator, 2)
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func tokenDanceStatus(payload map[string]any) Status {
	value := strings.ToLower(firstPathValue(payload, "status", "state", "data.status", "data.0.status", "output.task_status", "task.status"))
	switch value {
	case "succeed", "succeeded", "completed", "done", "success":
		return StatusSucceeded
	case "failed", "error", "expired", "violation", "unknown":
		return StatusFailed
	case "cancelled", "canceled":
		return StatusCancelled
	case "running", "processing", "generating":
		return StatusProcessing
	default:
		return StatusPending
	}
}

func tokenDanceTaskID(payload map[string]any) string {
	return firstPathValue(payload, "id", "task_id", "data.id", "data.task_id", "data.0.id", "output.task_id", "task.id")
}

func tokenDanceVideoURL(payload map[string]any) string {
	if value := firstPathValue(payload, "content.video_url", "output.video_url", "task.content.url", "video_url", "url", "data.video_url"); value != "" {
		return value
	}
	for _, item := range arrayValue(pathValue(payload, "data.0.outputs")) {
		object, _ := item.(map[string]any)
		if strings.EqualFold(firstPathValue(object, "type"), "video") {
			if value := firstPathValue(object, "url"); value != "" {
				return value
			}
		}
	}
	return ""
}

func tokenDanceError(payload map[string]any) string {
	return firstPathValue(payload, "error.message", "error", "data.0.error.message", "data.0.message", "output.message", "task.error.message", "message", "msg")
}

func tokenDanceUsesArkImage(model string) bool {
	value := strings.ToLower(model)
	return strings.Contains(value, "seedream") || strings.Contains(value, "doubao") || strings.Contains(value, "ark")
}

func tokenDanceImageValue(images []MediaReference) any {
	values := mediaURLs(images, true)
	if len(values) == 0 {
		return nil
	}
	if len(values) == 1 {
		return values[0]
	}
	return values
}

func mediaURLs(values []MediaReference, allowInline bool) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		text := defaultValue(value.URL, value.DataURL)
		if text == "" {
			continue
		}
		if !allowInline && !isHTTPURL(text) {
			continue
		}
		result = append(result, text)
	}
	return result
}

func tokenDanceRef(kind, value, role string) map[string]any {
	field := kind + "_url"
	return map[string]any{"type": field, field: map[string]any{"url": value}, "role": role}
}

func tokenDanceMedia(images, videos, audios []string, imageRole, videoRole, audioRole string) []any {
	result := make([]any, 0, len(images)+len(videos)+len(audios))
	for _, value := range images {
		result = append(result, map[string]any{"type": imageRole, "url": value})
	}
	for _, value := range videos {
		result = append(result, map[string]any{"type": videoRole, "url": value})
	}
	for _, value := range audios {
		result = append(result, map[string]any{"type": audioRole, "url": value})
	}
	return result
}

func tokenDanceRatio(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "adaptive", "21:9", "16:9", "9:16", "4:3", "3:4", "1:1":
		return value
	}
	parts := strings.Split(value, "x")
	if len(parts) != 2 {
		return "16:9"
	}
	width, _ := strconv.Atoi(parts[0])
	height, _ := strconv.Atoi(parts[1])
	if width <= 0 || height <= 0 {
		return "16:9"
	}
	switch {
	case width == height:
		return "1:1"
	case width*9 == height*16:
		return "16:9"
	case width*16 == height*9:
		return "9:16"
	case width*3 == height*4:
		return "4:3"
	case width*4 == height*3:
		return "3:4"
	default:
		return "16:9"
	}
}

func copyNonEmpty(target map[string]any, key, value string) {
	if strings.TrimSpace(value) != "" {
		target[key] = strings.TrimSpace(value)
	}
}

func isHTTPURL(value string) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
