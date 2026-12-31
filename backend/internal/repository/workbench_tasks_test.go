package repository

import (
	"errors"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"yingce/backend/internal/model"
)

func newWorkbenchTaskRepository(t *testing.T) (*Repository, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.Task{}, &model.TaskResourceReference{}, &model.Result{}, &model.TaskLog{}, &model.TaskTextDelta{}, &model.BillingOrder{}, &model.Resource{}); err != nil {
		t.Fatal(err)
	}
	return New(db), db
}

func seedWorkbenchTask(t *testing.T, db *gorm.DB, task model.Task) {
	t.Helper()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
}

func TestDeleteWorkbenchTasksRemovesSelectedHistoryAndArtifactsOnly(t *testing.T) {
	repo, db := newWorkbenchTaskRepository(t)
	settled := model.BillingOrder{ID: "order-settled", UserID: "owner", TaskID: "image-1", IdempotencyKey: "settled", Status: model.BillingStatusSettled, AmountMicrocredits: 100}
	reserved := model.BillingOrder{ID: "order-reserved", UserID: "owner", TaskID: "unsettled", IdempotencyKey: "reserved", Status: model.BillingStatusReserved, AmountMicrocredits: 100}
	if err := db.Create(&[]model.BillingOrder{settled, reserved}).Error; err != nil {
		t.Fatal(err)
	}
	seedWorkbenchTask(t, db, model.Task{ID: "image-1", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded, BillingOrderID: settled.ID, ResultJSON: `{"images":[{"resourceId":"output-1"}]}`})
	seedWorkbenchTask(t, db, model.Task{ID: "image-2", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusFailed})
	seedWorkbenchTask(t, db, model.Task{ID: "other-user", UserID: "other", WorkbenchKind: "image", Status: model.TaskStatusSucceeded})
	seedWorkbenchTask(t, db, model.Task{ID: "video-1", UserID: "owner", WorkbenchKind: "video", Status: model.TaskStatusSucceeded})
	seedWorkbenchTask(t, db, model.Task{ID: "active", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusRunning})
	seedWorkbenchTask(t, db, model.Task{ID: "unsettled", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded, BillingOrderID: reserved.ID})
	for _, record := range []any{
		&model.Resource{ID: "output-1", UserID: "owner", Provider: "local", ObjectKey: "output-1.png", Status: model.ResourceStatusReady},
		&model.TaskResourceReference{TaskID: "image-1", ResourceID: "output-1", Role: model.TaskResourceResult},
		&model.Result{ID: "result-1", UserID: "owner", TaskID: "image-1", Kind: "image", URL: "/api/resources/output-1/file"},
		&model.TaskLog{ID: "log-1", UserID: "owner", TaskID: "image-1", Message: "done"},
		&model.TaskTextDelta{ID: "delta-1", UserID: "owner", TaskID: "image-1", Sequence: 1, Content: "done", ExpiresAt: time.Now().Add(time.Hour)},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := repo.DeleteWorkbenchTasks("owner", "image", []string{"image-1", "image-2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 2 {
		t.Fatalf("deleted task count = %d, want 2", len(deleted))
	}
	for _, check := range []struct {
		name  string
		model any
		where string
		args  []any
		want  int64
	}{
		{"tasks", &model.Task{}, "id IN ?", []any{[]string{"image-1", "image-2"}}, 0},
		{"references", &model.TaskResourceReference{}, "task_id = ?", []any{"image-1"}, 0},
		{"results", &model.Result{}, "task_id = ?", []any{"image-1"}, 0},
		{"logs", &model.TaskLog{}, "task_id = ?", []any{"image-1"}, 0},
		{"deltas", &model.TaskTextDelta{}, "task_id = ?", []any{"image-1"}, 0},
		{"resources", &model.Resource{}, "id = ?", []any{"output-1"}, 1},
		{"billing", &model.BillingOrder{}, "id = ?", []any{settled.ID}, 1},
		{"other user", &model.Task{}, "id = ?", []any{"other-user"}, 1},
		{"other kind", &model.Task{}, "id = ?", []any{"video-1"}, 1},
		{"active", &model.Task{}, "id = ?", []any{"active"}, 1},
		{"unsettled", &model.Task{}, "id = ?", []any{"unsettled"}, 1},
	} {
		var count int64
		if err := db.Model(check.model).Where(check.where, check.args...).Count(&count).Error; err != nil || count != check.want {
			t.Fatalf("%s count=%d want=%d err=%v", check.name, count, check.want, err)
		}
	}
}

func TestDeleteWorkbenchTasksRejectsActiveUnsettledForeignAndKindMismatchAtomically(t *testing.T) {
	repo, db := newWorkbenchTaskRepository(t)
	order := model.BillingOrder{ID: "order-running", UserID: "owner", TaskID: "unsettled", IdempotencyKey: "unsettled", Status: model.BillingStatusRunning, AmountMicrocredits: 100}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	seedWorkbenchTask(t, db, model.Task{ID: "ready", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded})
	seedWorkbenchTask(t, db, model.Task{ID: "active", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusQueued})
	seedWorkbenchTask(t, db, model.Task{ID: "unsettled", UserID: "owner", WorkbenchKind: "image", Status: model.TaskStatusSucceeded, BillingOrderID: order.ID})
	seedWorkbenchTask(t, db, model.Task{ID: "foreign", UserID: "other", WorkbenchKind: "image", Status: model.TaskStatusSucceeded})
	seedWorkbenchTask(t, db, model.Task{ID: "video", UserID: "owner", WorkbenchKind: "video", Status: model.TaskStatusSucceeded})
	for _, tc := range []struct {
		name string
		ids  []string
		want error
	}{
		{"active", []string{"ready", "active"}, ErrWorkbenchTasksActive},
		{"unsettled", []string{"ready", "unsettled"}, ErrWorkbenchTasksUnsettledBilling},
		{"foreign", []string{"ready", "foreign"}, ErrWorkbenchTaskNotFound},
		{"missing", []string{"ready", "missing"}, ErrWorkbenchTaskNotFound},
		{"kind", []string{"ready", "video"}, ErrWorkbenchTaskNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := repo.DeleteWorkbenchTasks("owner", "image", tc.ids); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			var ready int64
			if err := db.Model(&model.Task{}).Where("id = ?", "ready").Count(&ready).Error; err != nil || ready != 1 {
				t.Fatalf("atomic rollback failed: ready=%d err=%v", ready, err)
			}
		})
	}
}
