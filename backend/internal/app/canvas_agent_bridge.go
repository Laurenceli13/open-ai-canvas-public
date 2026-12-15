package app

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"yingce/backend/internal/model"
)

const (
	canvasAgentTokenPrefix = "canvas_agent_token:"
	maxCanvasAgentTokens   = 10
)

type canvasAgentTokenRecord struct {
	UserID    string    `json:"userId"`
	Hash      string    `json:"hash"`
	CreatedAt time.Time `json:"createdAt"`
}

type CanvasAgentTokenView struct {
	Token     string    `json:"token"`
	TokenID   string    `json:"tokenId"`
	CreatedAt time.Time `json:"createdAt"`
}

type CanvasAgentTokenSummary struct {
	TokenID   string    `json:"tokenId"`
	CreatedAt time.Time `json:"createdAt"`
}

func randomURLToken(bytes int) (string, error) {
	data := make([]byte, bytes)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func tokenDigest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (s *Service) IssueCanvasAgentToken(userID string) (*CanvasAgentTokenView, error) {
	user, err := s.repo.User(userID)
	if err != nil || user.Status != model.UserStatusActive {
		return nil, Unauthorized("当前账号不可用")
	}
	s.canvasAgentTokenMu.Lock()
	defer s.canvasAgentTokenMu.Unlock()
	tokens, err := s.listCanvasAgentTokens(userID)
	if err != nil {
		return nil, err
	}
	if len(tokens) >= maxCanvasAgentTokens {
		return nil, BadAuthRequest(fmt.Sprintf("最多保留 %d 个外部 Agent 连接密钥，请先删除不再使用的密钥", maxCanvasAgentTokens))
	}
	randomID, err := randomURLToken(12)
	if err != nil {
		return nil, err
	}
	secret, err := randomURLToken(32)
	if err != nil {
		return nil, err
	}
	tokenID := userID + ":" + randomID
	record := canvasAgentTokenRecord{UserID: userID, Hash: tokenDigest(secret), CreatedAt: time.Now().UTC()}
	encoded, _ := json.Marshal(record)
	if err := s.repo.SaveSystemSetting(&model.SystemSetting{Key: canvasAgentTokenPrefix + tokenID, ValueJSON: string(encoded), UpdatedBy: userID}); err != nil {
		return nil, err
	}
	return &CanvasAgentTokenView{Token: tokenID + "." + secret, TokenID: tokenID, CreatedAt: record.CreatedAt}, nil
}

func (s *Service) ListCanvasAgentTokens(userID string) ([]CanvasAgentTokenSummary, error) {
	return s.listCanvasAgentTokens(userID)
}

func (s *Service) listCanvasAgentTokens(userID string) ([]CanvasAgentTokenSummary, error) {
	prefix := canvasAgentTokenPrefix + userID + ":"
	rows, err := s.repo.SystemSettingsWithPrefix(prefix, 100)
	if err != nil {
		return nil, err
	}
	result := make([]CanvasAgentTokenSummary, 0, len(rows))
	for _, row := range rows {
		var record canvasAgentTokenRecord
		if json.Unmarshal([]byte(row.ValueJSON), &record) != nil || record.UserID != userID || record.Hash == "" {
			continue
		}
		tokenID := trimSystemSettingPrefix(row.Key, canvasAgentTokenPrefix)
		if tokenID == "" {
			continue
		}
		result = append(result, CanvasAgentTokenSummary{
			TokenID:   tokenID,
			CreatedAt: record.CreatedAt,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

func (s *Service) RevokeCanvasAgentToken(userID, tokenID string) error {
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" || len(tokenID) > 64 {
		return BadAuthRequest("连接密钥 ID 无效")
	}
	key := canvasAgentTokenPrefix + tokenID
	setting, err := s.repo.SystemSettingOptional(key)
	if err != nil {
		return err
	}
	if setting == nil {
		return nil
	}
	var record canvasAgentTokenRecord
	if json.Unmarshal([]byte(setting.ValueJSON), &record) != nil || record.UserID != userID {
		return Forbidden("连接密钥不存在或无权删除")
	}
	return s.repo.DeleteSystemSetting(key)
}

func trimSystemSettingPrefix(key, prefix string) string {
	if len(key) <= len(prefix) {
		return ""
	}
	return key[len(prefix):]
}

func (s *Service) AuthenticateCanvasAgentToken(raw string) (string, error) {
	separator := strings.LastIndexByte(raw, '.')
	tokenID, secret := "", ""
	if separator > 0 {
		tokenID, secret = raw[:separator], raw[separator+1:]
	}
	if tokenID == "" || secret == "" || len(tokenID) > 64 || len(secret) > 128 {
		return "", Unauthorized("连接密钥无效")
	}
	setting, err := s.repo.SystemSettingOptional(canvasAgentTokenPrefix + tokenID)
	if err != nil || setting == nil {
		return "", Unauthorized("连接密钥无效")
	}
	var record canvasAgentTokenRecord
	if json.Unmarshal([]byte(setting.ValueJSON), &record) != nil || record.UserID == "" {
		return "", Unauthorized("连接密钥无效")
	}
	expected := tokenDigest(secret)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(record.Hash)) != 1 {
		return "", Unauthorized("连接密钥无效")
	}
	user, err := s.repo.User(record.UserID)
	if err != nil || user.Status != model.UserStatusActive {
		return "", Unauthorized("当前账号不可用")
	}
	return record.UserID, nil
}

func (s *Service) ExecuteCanvasAgentAction(userID, action string, args map[string]any) (any, error) {
	switch action {
	case "canvas_list":
		return s.UserCanvasProjectSummaries(userID)
	case "canvas_read":
		canvasID := stringValue(args["canvasId"])
		if canvasID == "" {
			return nil, BadAuthRequest("canvasId 不能为空")
		}
		raw, err := s.UserCanvasProject(userID, canvasID)
		if err != nil {
			return nil, err
		}
		var canvas any
		if err := json.Unmarshal(raw, &canvas); err != nil {
			return nil, err
		}
		return canvas, nil
	case "canvas_append_text":
		return s.appendCanvasAgentNode(userID, args, "text")
	case "canvas_append_image":
		return s.appendCanvasAgentNode(userID, args, "image")
	case "canvas_generate_image":
		return s.createCanvasAgentImageTask(userID, args)
	case "canvas_task":
		taskID := stringValue(args["taskId"])
		if taskID == "" {
			return nil, BadAuthRequest("taskId 不能为空")
		}
		return s.Task(userID, taskID)
	default:
		return nil, BadAuthRequest("不支持的 Canvas Agent 操作")
	}
}

func (s *Service) appendCanvasAgentNode(userID string, args map[string]any, kind string) (any, error) {
	canvasID := stringValue(args["canvasId"])
	if canvasID == "" {
		return nil, BadAuthRequest("canvasId 不能为空")
	}
	raw, err := s.UserCanvasProject(userID, canvasID)
	if err != nil {
		return nil, err
	}
	var project map[string]any
	if err := json.Unmarshal(raw, &project); err != nil {
		return nil, err
	}
	nodes, _ := project["nodes"].([]any)
	x := floatValue(args["x"])
	y := floatValue(args["y"])
	if x == 0 {
		x = 120 + float64(len(nodes)%4)*360
	}
	if y == 0 {
		y = 120 + float64(len(nodes)/4)*260
	}
	id := newID()
	title := defaultString(stringValue(args["title"]), "Agent 节点")
	metadata := map[string]any{"status": "success"}
	node := map[string]any{"id": id, "type": kind, "title": title, "position": map[string]any{"x": x, "y": y}, "width": 360, "height": 240, "metadata": metadata}
	if kind == "text" {
		content := stringValue(args["content"])
		if content == "" {
			return nil, BadAuthRequest("content 不能为空")
		}
		metadata["content"], metadata["prompt"] = content, content
		node["width"], node["height"] = 360, 220
	} else {
		url := stringValue(args["url"])
		if !isHTTPURLValue(url) {
			return nil, BadAuthRequest("url 必须是公网 HTTP(S) 地址")
		}
		metadata["content"] = url
		metadata["prompt"] = stringValue(args["prompt"])
		metadata["mimeType"] = defaultString(stringValue(args["mimeType"]), "image/png")
	}
	persisted, err := s.appendCanvasAgentProjectNode(userID, canvasID, node)
	if err != nil {
		return nil, err
	}
	return persisted, nil
}

func (s *Service) createCanvasAgentImageTask(userID string, args map[string]any) (map[string]any, error) {
	canvasID := stringValue(args["canvasId"])
	prompt := stringValue(args["prompt"])
	if canvasID == "" || prompt == "" {
		return nil, BadAuthRequest("canvasId 和 prompt 不能为空")
	}
	model := stringValue(args["model"])
	logicalModelID := stringValue(args["logicalModelId"])
	if model == "" && logicalModelID == "" {
		return nil, BadAuthRequest("model 和 logicalModelId 至少提供一个")
	}
	raw, err := s.UserCanvasProject(userID, canvasID)
	if err != nil {
		return nil, err
	}
	var project map[string]any
	if err := json.Unmarshal(raw, &project); err != nil {
		return nil, err
	}
	nodes, _ := project["nodes"].([]any)
	nodeID := newID()
	x, y := canvasAgentNodePosition(nodes, args)
	config := map[string]any{"model": model}
	for _, key := range []string{"size", "imageResolution", "quality", "count"} {
		if value := args[key]; value != nil && value != "" {
			config[key] = value
		}
	}
	input := map[string]any{
		"mode":   "image",
		"prompt": prompt,
		"config": config,
		"metadata": map[string]any{
			"nodeId":   nodeID,
			"canvasId": canvasID,
			"source":   "external-agent",
		},
	}
	task, err := s.CreateTask(userID, CreateTaskRequest{
		ProjectID:      canvasID,
		Type:           "canvas_image",
		Operation:      "text_to_image",
		Prompt:         prompt,
		Model:          model,
		LogicalModelID: logicalModelID,
		IdempotencyKey: stringValue(args["idempotencyKey"]),
		Input:          input,
	})
	if err != nil {
		return nil, err
	}
	node := canvasAgentImageTaskNode(task, nodeID, defaultString(stringValue(args["title"]), "Agent 图片"), prompt, x, y)
	persisted, persistErr := s.appendCanvasAgentProjectNode(userID, canvasID, node)
	if persistErr != nil {
		return map[string]any{
			"task":          task,
			"node":          node,
			"nodePersisted": false,
			"warning":       "生成任务已创建并可能已扣费，但画布节点写入失败；请用 taskId 查询结果，并在画布打开后检查是否已恢复",
		}, nil
	}
	return map[string]any{"task": task, "node": persisted, "nodePersisted": true}, nil
}

func canvasAgentNodePosition(nodes []any, args map[string]any) (float64, float64) {
	x := floatValue(args["x"])
	y := floatValue(args["y"])
	if x == 0 {
		x = 120 + float64(len(nodes)%4)*360
	}
	if y == 0 {
		y = 120 + float64(len(nodes)/4)*300
	}
	return x, y
}

func canvasAgentImageTaskNode(task *model.Task, nodeID, title, prompt string, x, y float64) map[string]any {
	return map[string]any{
		"id":       nodeID,
		"type":     "image",
		"title":    title,
		"position": map[string]any{"x": x, "y": y},
		"width":    360,
		"height":   360,
		"metadata": map[string]any{
			"content":        "",
			"prompt":         prompt,
			"status":         "loading",
			"taskId":         task.ID,
			"taskStatus":     string(task.Status),
			"taskStage":      task.Stage,
			"generationMode": "image",
			"model":          task.Model,
			"source":         "external-agent",
			"createdAt":      time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
}

func (s *Service) appendCanvasAgentProjectNode(userID, canvasID string, node map[string]any) (map[string]any, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		raw, err := s.UserCanvasProject(userID, canvasID)
		if err != nil {
			return nil, err
		}
		var project map[string]any
		if err := json.Unmarshal(raw, &project); err != nil {
			return nil, err
		}
		nodes, _ := project["nodes"].([]any)
		nodeID := stringValue(node["id"])
		for _, existing := range nodes {
			if item, ok := existing.(map[string]any); ok && stringValue(item["id"]) == nodeID {
				return item, nil
			}
		}
		project["nodes"] = append(nodes, node)
		encoded, err := json.Marshal(project)
		if err != nil {
			return nil, err
		}
		if _, err = s.UpsertUserCanvasProject(userID, encoded); err == nil {
			return node, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func isHTTPURLValue(value string) bool {
	return len(value) >= 8 && (value[:7] == "http://" || (len(value) >= 8 && value[:8] == "https://"))
}

func floatValue(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case json.Number:
		number, _ := typed.Float64()
		return number
	default:
		return 0
	}
}
