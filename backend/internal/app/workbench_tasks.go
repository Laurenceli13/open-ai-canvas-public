package app

import (
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"yingce/backend/internal/assets"
	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

const (
	WorkbenchAssetActionKeep   = "keep"
	WorkbenchAssetActionDelete = "delete"

	maxWorkbenchTaskDeleteIDs   = 100
	maxWorkbenchGeneratedAssets = 32
	workbenchAssetQueryChunk    = 500
)

type WorkbenchTaskDeleteRequest struct {
	Kind        string   `json:"kind"`
	IDs         []string `json:"ids"`
	AssetAction string   `json:"assetAction"`
}

type WorkbenchTaskDeletionResult struct {
	DeletedTaskIDs   []string `json:"deletedTaskIds"`
	DeletedAssetIDs  []string `json:"deletedAssetIds"`
	RetainedAssetIDs []string `json:"retainedAssetIds"`
}

func normalizeWorkbenchTaskDeleteIDs(ids []string) ([]string, error) {
	if len(ids) == 0 || len(ids) > maxWorkbenchTaskDeleteIDs {
		return nil, BadAuthRequest("每次删除须提供 1–100 个作品任务 ID")
	}
	normalized := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, BadAuthRequest("作品任务 ID 不能为空")
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized, nil
}

func workbenchGeneratedAssetIDs(taskIDs []string) []string {
	ids := make([]string, 0, len(taskIDs)*maxWorkbenchGeneratedAssets)
	for _, taskID := range taskIDs {
		for index := 0; index < maxWorkbenchGeneratedAssets; index++ {
			ids = append(ids, generationMediaAssetID(taskID, index))
		}
	}
	return ids
}

func workbenchTaskOutputResourceIDs(task model.Task) []string {
	raw := strings.TrimSpace(task.ResultJSON)
	if raw == "" {
		return nil
	}
	found, err := assets.CollectDocumentResourceReferences(raw)
	if err != nil {
		if id := assets.ResourceID(raw); id != "" {
			return []string{id}
		}
		return nil
	}
	seen := make(map[string]struct{}, len(found))
	ids := make([]string, 0, len(found))
	for _, reference := range found {
		if reference.ResourceID == "" {
			continue
		}
		if _, exists := seen[reference.ResourceID]; exists {
			continue
		}
		seen[reference.ResourceID] = struct{}{}
		ids = append(ids, reference.ResourceID)
	}
	return ids
}

// DeleteWorkbenchTasks deletes one workbench history batch. The asset action
// keeps generated assets in the library or attempts to purge only the assets
// deterministically created by these tasks. Billing and request audit remain.
func (s *Service) DeleteWorkbenchTasks(userID string, req WorkbenchTaskDeleteRequest) (*WorkbenchTaskDeletionResult, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, Unauthorized("请先登录")
	}
	if req.Kind != WorkbenchKindImage && req.Kind != WorkbenchKindVideo {
		return nil, BadAuthRequest("工作台类型无效")
	}
	req.AssetAction = strings.TrimSpace(req.AssetAction)
	if req.AssetAction != WorkbenchAssetActionKeep && req.AssetAction != WorkbenchAssetActionDelete {
		return nil, BadAuthRequest("请选择删除素材或保留素材")
	}
	taskIDs, err := normalizeWorkbenchTaskDeleteIDs(req.IDs)
	if err != nil {
		return nil, err
	}

	candidateAssetIDs := workbenchGeneratedAssetIDs(taskIDs)
	foundAssets := make([]model.Asset, 0, len(candidateAssetIDs))
	for start := 0; start < len(candidateAssetIDs); start += workbenchAssetQueryChunk {
		end := min(start+workbenchAssetQueryChunk, len(candidateAssetIDs))
		items, err := s.repo.AssetsForUserIDs(userID, candidateAssetIDs[start:end])
		if err != nil {
			return nil, err
		}
		foundAssets = append(foundAssets, items...)
	}
	byID := make(map[string]model.Asset, len(foundAssets))
	for _, asset := range foundAssets {
		byID[asset.ID] = asset
	}
	generatedAssetIDs := make([]string, 0, len(foundAssets))
	for _, id := range candidateAssetIDs {
		if _, exists := byID[id]; !exists {
			continue
		}
		generatedAssetIDs = append(generatedAssetIDs, id)
	}

	tasks, err := s.repo.DeleteWorkbenchTasks(userID, req.Kind, taskIDs)
	if errors.Is(err, repository.ErrWorkbenchTaskNotFound) {
		return nil, NotFound("作品不存在或无权删除")
	}
	if errors.Is(err, repository.ErrWorkbenchTasksActive) {
		return nil, NewAppError(http.StatusConflict, "作品仍在生成中，请等待完成或取消后再删除")
	}
	if errors.Is(err, repository.ErrWorkbenchTasksUnsettledBilling) {
		return nil, NewAppError(http.StatusConflict, "作品包含尚未结算的订单，请等待结算完成后再删除")
	}
	if err != nil {
		return nil, err
	}

	result := &WorkbenchTaskDeletionResult{
		DeletedTaskIDs:   taskIDs,
		DeletedAssetIDs:  []string{},
		RetainedAssetIDs: generatedAssetIDs,
	}
	if req.AssetAction == WorkbenchAssetActionKeep {
		return result, nil
	}

	result.RetainedAssetIDs = []string{}
	for _, assetID := range generatedAssetIDs {
		if err := s.deleteUserAssetsWithResources(userID, []string{assetID}, true); err != nil {
			result.RetainedAssetIDs = append(result.RetainedAssetIDs, assetID)
			continue
		}
		result.DeletedAssetIDs = append(result.DeletedAssetIDs, assetID)
	}

	resourceSet := map[string]struct{}{}
	for _, task := range tasks {
		for _, resourceID := range workbenchTaskOutputResourceIDs(task) {
			resourceSet[resourceID] = struct{}{}
		}
	}
	resourceIDs := make([]string, 0, len(resourceSet))
	for resourceID := range resourceSet {
		resourceIDs = append(resourceIDs, resourceID)
	}
	sort.Strings(resourceIDs)
	if len(resourceIDs) > 0 {
		resources, err := s.repo.ResourcesForUserIDs(userID, resourceIDs)
		if err != nil {
			slog.Warn("workbench task output resource lookup failed", "error", err)
		} else if len(resources) > 0 {
			if err := s.cleanupDetachedUserResources(userID, resources); err != nil {
				slog.Warn("workbench task output resource cleanup failed", "error", err)
			}
		}
	}
	return result, nil
}
