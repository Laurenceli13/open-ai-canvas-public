package handler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"yingce/backend/internal/auth"
	"yingce/backend/internal/database"
	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestDeleteWorkbenchTasksHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := database.MigrateSchema(db); err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "workbench-user", Username: "workbench-user", Email: "workbench@example.invalid", Role: model.UserRoleUser, Status: model.UserStatusActive}
	session := model.AuthSession{ID: "workbench-session", UserID: user.ID, TokenHash: auth.HashToken("workbench-token"), ExpiresAt: time.Now().Add(time.Hour)}
	keepTask := model.Task{ID: "keep-task", UserID: user.ID, WorkbenchKind: "image", Status: model.TaskStatusSucceeded, ResultJSON: `{"images":[{"resourceId":"keep-resource"}]}`}
	deleteTask := model.Task{ID: "delete-task", UserID: user.ID, WorkbenchKind: "video", Status: model.TaskStatusSucceeded, ResultJSON: `{"video":{"resourceId":"delete-resource"}}`}
	activeTask := model.Task{ID: "active-task", UserID: user.ID, WorkbenchKind: "image", Status: model.TaskStatusRunning}
	unsettledOrder := model.BillingOrder{ID: "unsettled-order", UserID: user.ID, TaskID: "unsettled-task", IdempotencyKey: "unsettled", Status: model.BillingStatusReserved, AmountMicrocredits: 100}
	unsettledTask := model.Task{ID: "unsettled-task", UserID: user.ID, WorkbenchKind: "image", Status: model.TaskStatusSucceeded, BillingOrderID: unsettledOrder.ID}
	foreignTask := model.Task{ID: "foreign-task", UserID: "other", WorkbenchKind: "image", Status: model.TaskStatusSucceeded}
	for _, record := range []any{
		&user, &session, &keepTask, &deleteTask, &activeTask, &unsettledOrder, &unsettledTask, &foreignTask,
		&model.Resource{ID: "keep-resource", UserID: user.ID, Provider: "local", ObjectKey: "keep.png", Status: model.ResourceStatusReady},
		&model.Resource{ID: "delete-resource", UserID: user.ID, Provider: "local", ObjectKey: "delete.png", Status: model.ResourceStatusReady},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	keepAssetID := generationAssetIDForTest(keepTask.ID, 0)
	deleteAssetID := generationAssetIDForTest(deleteTask.ID, 0)
	for _, record := range []any{
		&model.Asset{ID: keepAssetID, UserID: user.ID, Kind: "image", Category: model.AssetCategoryMaterial, Status: model.AssetVersionStatusConfirmed, PayloadJSON: `{"data":{"storageKey":"resource:keep-resource"},"metadata":{"source":"generation-task","taskId":"keep-task"}}`},
		&model.Asset{ID: deleteAssetID, UserID: user.ID, Kind: "video", Category: model.AssetCategoryMaterial, Status: model.AssetVersionStatusConfirmed, PayloadJSON: `{"data":{"storageKey":"resource:delete-resource"},"metadata":{"source":"generation-task","taskId":"delete-task"}}`},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}

	svc := service.New(repository.New(db), t.TempDir())
	t.Cleanup(func() { _ = svc.Close() })
	router := gin.New()
	RegisterWorkbenchRoutes(router.Group("/api"), svc)
	call := func(body any, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodDelete, "/api/workbench/tasks", bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if authenticated {
			r.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: "workbench-session.workbench-token"})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	valid := map[string]any{"kind": "image", "ids": []string{keepTask.ID}, "assetAction": "keep"}
	if w := call(valid, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: %d %s", w.Code, w.Body.String())
	}
	for _, body := range []map[string]any{
		{"kind": "audio", "ids": []string{keepTask.ID}, "assetAction": "keep"},
		{"kind": "image", "ids": []string{}, "assetAction": "keep"},
		{"kind": "image", "ids": []string{keepTask.ID}, "assetAction": "unknown"},
		{"kind": "image", "ids": []string{keepTask.ID}, "assetAction": "keep", "extra": true},
	} {
		if w := call(body, true); w.Code != http.StatusBadRequest {
			t.Fatalf("invalid body %+v: %d %s", body, w.Code, w.Body.String())
		}
	}
	if w := call(map[string]any{"kind": "image", "ids": []string{foreignTask.ID}, "assetAction": "keep"}, true); w.Code != http.StatusNotFound {
		t.Fatalf("foreign: %d %s", w.Code, w.Body.String())
	}
	if w := call(map[string]any{"kind": "image", "ids": []string{activeTask.ID}, "assetAction": "keep"}, true); w.Code != http.StatusConflict {
		t.Fatalf("active: %d %s", w.Code, w.Body.String())
	}
	if w := call(map[string]any{"kind": "image", "ids": []string{unsettledTask.ID}, "assetAction": "keep"}, true); w.Code != http.StatusConflict {
		t.Fatalf("unsettled: %d %s", w.Code, w.Body.String())
	}

	parse := func(w *httptest.ResponseRecorder) service.WorkbenchTaskDeletionResult {
		t.Helper()
		var response struct {
			Code int                                 `json:"code"`
			Data service.WorkbenchTaskDeletionResult `json:"data"`
			Msg  string                              `json:"msg"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusOK || response.Code != 0 {
			t.Fatalf("response: %d %s err=%v", w.Code, w.Body.String(), err)
		}
		return response.Data
	}
	kept := parse(call(valid, true))
	if len(kept.DeletedTaskIDs) != 1 || kept.DeletedTaskIDs[0] != keepTask.ID || len(kept.DeletedAssetIDs) != 0 || len(kept.RetainedAssetIDs) != 1 || kept.RetainedAssetIDs[0] != keepAssetID {
		t.Fatalf("keep result: %+v", kept)
	}
	deleted := parse(call(map[string]any{"kind": "video", "ids": []string{deleteTask.ID}, "assetAction": "delete"}, true))
	if len(deleted.DeletedTaskIDs) != 1 || deleted.DeletedTaskIDs[0] != deleteTask.ID || len(deleted.DeletedAssetIDs) != 1 || deleted.DeletedAssetIDs[0] != deleteAssetID || len(deleted.RetainedAssetIDs) != 0 {
		t.Fatalf("delete result: %+v", deleted)
	}
	for _, check := range []struct {
		name  string
		model any
		id    string
		want  int64
	}{
		{"kept task", &model.Task{}, keepTask.ID, 0},
		{"kept asset", &model.Asset{}, keepAssetID, 1},
		{"deleted task", &model.Task{}, deleteTask.ID, 0},
		{"deleted asset", &model.Asset{}, deleteAssetID, 0},
		{"deleted resource", &model.Resource{}, "delete-resource", 0},
	} {
		var count int64
		if err := db.Model(check.model).Where("id = ?", check.id).Count(&count).Error; err != nil || count != check.want {
			t.Fatalf("%s count=%d want=%d err=%v", check.name, count, check.want, err)
		}
	}
}

func generationAssetIDForTest(taskID string, index int) string {
	// Keep this helper independent of the app package so the handler test checks
	// the same public ID contract used by browser and backend materializers.
	sum := sha256.Sum256([]byte(fmt.Sprintf("materialize:%s:%d", taskID, index)))
	return "generation_" + hex.EncodeToString(sum[:])
}
