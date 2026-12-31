package app

import (
	"encoding/json"
	"testing"

	"yingce/backend/internal/model"
)

func workbenchGeneratedAssetFixture(task model.Task, resourceID string) model.Asset {
	assetID := generationMediaAssetID(task.ID, 0)
	payload, _ := json.Marshal(map[string]any{
		"id": assetID, "kind": "image", "category": model.AssetCategoryMaterial, "status": model.AssetVersionStatusConfirmed,
		"title": "生成图片", "source": "生成任务", "coverUrl": "/api/resources/" + resourceID + "/file",
		"data":     map[string]any{"storageKey": "resource:" + resourceID, "dataUrl": "/api/resources/" + resourceID + "/file"},
		"metadata": map[string]any{"source": "generation-task", "taskId": task.ID, "outputIndex": 0, "generationEffectKey": "materialize:" + task.ID + ":0"},
	})
	return model.Asset{
		ID: assetID, UserID: task.UserID, Kind: "image", Category: model.AssetCategoryMaterial,
		Status: model.AssetVersionStatusConfirmed, Title: "生成图片", PayloadJSON: string(payload),
	}
}

func TestDeleteWorkbenchTasksCanKeepGeneratedAssets(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	task := model.Task{
		ID: "keep-task", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded,
		ResultJSON: `{"images":[{"resourceId":"keep-resource"}]}`,
	}
	resource := model.Resource{ID: "keep-resource", UserID: "owner", Provider: "local", ObjectKey: "keep.png", Status: model.ResourceStatusReady}
	asset := workbenchGeneratedAssetFixture(task, resource.ID)
	for _, record := range []any{&task, &resource, &asset} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}

	result, err := svc.DeleteWorkbenchTasks("owner", WorkbenchTaskDeleteRequest{
		Kind: WorkbenchKindImage, IDs: []string{task.ID}, AssetAction: WorkbenchAssetActionKeep,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.DeletedTaskIDs) != 1 || result.DeletedTaskIDs[0] != task.ID || len(result.DeletedAssetIDs) != 0 || len(result.RetainedAssetIDs) != 1 || result.RetainedAssetIDs[0] != asset.ID {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, check := range []struct {
		name  string
		model any
		want  int64
	}{
		{"task", &model.Task{}, 0},
		{"asset", &model.Asset{}, 1},
		{"resource", &model.Resource{}, 1},
	} {
		var count int64
		if err := db.Model(check.model).Count(&count).Error; err != nil || count != check.want {
			t.Fatalf("%s count=%d want=%d err=%v", check.name, count, check.want, err)
		}
	}
}

func TestDeleteWorkbenchTasksWithAssetsPurgesGeneratedFilesAndBillingAuditRemains(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	order := model.BillingOrder{ID: "settled-order", UserID: "owner", TaskID: "asset-task", IdempotencyKey: "asset-task", Status: model.BillingStatusSettled, AmountMicrocredits: 100}
	task := model.Task{
		ID: "asset-task", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded,
		BillingOrderID: order.ID, ResultJSON: `{"images":[{"resourceId":"asset-resource"}]}`,
	}
	orphanTask := model.Task{
		ID: "orphan-task", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusFailed,
		ResultJSON: `{"images":[{"resourceId":"orphan-resource"}]}`,
	}
	asset := workbenchGeneratedAssetFixture(task, "asset-resource")
	for _, record := range []any{
		&order, &task, &orphanTask,
		&model.Resource{ID: "asset-resource", UserID: "owner", Provider: "local", ObjectKey: "asset.png", Status: model.ResourceStatusReady},
		&model.Resource{ID: "orphan-resource", UserID: "owner", Provider: "local", ObjectKey: "orphan.png", Status: model.ResourceStatusReady},
		&asset,
		&model.TaskLog{ID: "asset-log", UserID: "owner", TaskID: task.ID, Message: "done"},
		&model.Result{ID: "asset-result", UserID: "owner", TaskID: task.ID, Kind: "image", URL: "/api/resources/asset-resource/file"},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}

	result, err := svc.DeleteWorkbenchTasks("owner", WorkbenchTaskDeleteRequest{
		Kind: WorkbenchKindImage, IDs: []string{task.ID, orphanTask.ID}, AssetAction: WorkbenchAssetActionDelete,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.DeletedTaskIDs) != 2 || len(result.DeletedAssetIDs) != 1 || result.DeletedAssetIDs[0] != asset.ID || len(result.RetainedAssetIDs) != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, check := range []struct {
		name  string
		model any
		want  int64
	}{
		{"tasks", &model.Task{}, 0},
		{"assets", &model.Asset{}, 0},
		{"resources", &model.Resource{}, 0},
		{"logs", &model.TaskLog{}, 0},
		{"results", &model.Result{}, 0},
		{"billing", &model.BillingOrder{}, 1},
	} {
		var count int64
		if err := db.Model(check.model).Count(&count).Error; err != nil || count != check.want {
			t.Fatalf("%s count=%d want=%d err=%v", check.name, count, check.want, err)
		}
	}
}

func TestDeleteWorkbenchTasksRetainsGeneratedAssetsStillUsedElsewhere(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	task := model.Task{
		ID: "referenced-task", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded,
		ResultJSON: `{"images":[{"resourceId":"referenced-resource"}]}`,
	}
	resource := model.Resource{ID: "referenced-resource", UserID: "owner", Provider: "local", ObjectKey: "referenced.png", Status: model.ResourceStatusReady}
	asset := workbenchGeneratedAssetFixture(task, resource.ID)
	canvas := model.CanvasProject{
		ID: "canvas", UserID: "owner", Title: "使用中的画布", Revision: 1,
		PayloadJSON: `{"nodes":[{"id":"node","metadata":{"storageKey":"resource:referenced-resource"}}]}`,
	}
	for _, record := range []any{&task, &resource, &asset, &canvas} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}

	result, err := svc.DeleteWorkbenchTasks("owner", WorkbenchTaskDeleteRequest{
		Kind: WorkbenchKindImage, IDs: []string{task.ID}, AssetAction: WorkbenchAssetActionDelete,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.DeletedTaskIDs) != 1 || len(result.DeletedAssetIDs) != 0 || len(result.RetainedAssetIDs) != 1 || result.RetainedAssetIDs[0] != asset.ID {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, check := range []struct {
		name  string
		model any
		want  int64
	}{
		{"task", &model.Task{}, 0},
		{"asset", &model.Asset{}, 1},
		{"resource", &model.Resource{}, 1},
		{"canvas", &model.CanvasProject{}, 1},
	} {
		var count int64
		if err := db.Model(check.model).Count(&count).Error; err != nil || count != check.want {
			t.Fatalf("%s count=%d want=%d err=%v", check.name, count, check.want, err)
		}
	}
}
