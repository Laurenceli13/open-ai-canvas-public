package app

import (
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestCanvasAgentTokenIssueAuthenticateAndRevoke(t *testing.T) {
	db, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", DSN: "file:" + newID() + "?mode=memory&cache=shared"}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.SystemSetting{}); err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "user-1", Username: "canvas-owner", Status: model.UserStatusActive}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	view, err := svc.IssueCanvasAgentToken(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if view.TokenID == "" || view.Token == "" {
		t.Fatalf("token view = %#v", view)
	}
	tokens, err := svc.ListCanvasAgentTokens(user.ID)
	if err != nil || len(tokens) != 1 || tokens[0].TokenID != view.TokenID {
		t.Fatalf("list tokens = %#v, %v", tokens, err)
	}
	gotUser, err := svc.AuthenticateCanvasAgentToken(view.Token)
	if err != nil || gotUser != user.ID {
		t.Fatalf("authenticate = %q, %v", gotUser, err)
	}
	other := model.User{ID: "user-2", Username: "canvas-other", Status: model.UserStatusActive}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.IssueCanvasAgentToken(other.ID); err != nil {
		t.Fatal(err)
	}
	tokens, err = svc.ListCanvasAgentTokens(user.ID)
	if err != nil || len(tokens) != 1 || tokens[0].TokenID != view.TokenID {
		t.Fatalf("tenant-scoped tokens = %#v, %v", tokens, err)
	}
	if _, err := svc.AuthenticateCanvasAgentToken(view.Token + "x"); err == nil {
		t.Fatal("tampered token must be rejected")
	}
	if err := svc.RevokeCanvasAgentToken("other", view.TokenID); err == nil {
		t.Fatal("another user must not revoke the token")
	}
	if err := svc.RevokeCanvasAgentToken(user.ID, view.TokenID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthenticateCanvasAgentToken(view.Token); err == nil {
		t.Fatal("revoked token must be rejected")
	}
}

func TestCanvasAgentTokenLimitIsPerUser(t *testing.T) {
	db, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", DSN: "file:" + newID() + "?mode=memory&cache=shared"}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.SystemSetting{}); err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "limited-user", Username: "limited", Status: model.UserStatusActive}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	for index := 0; index < maxCanvasAgentTokens; index++ {
		if _, err := svc.IssueCanvasAgentToken(user.ID); err != nil {
			t.Fatalf("issue token %d: %v", index+1, err)
		}
	}
	if _, err := svc.IssueCanvasAgentToken(user.ID); err == nil {
		t.Fatal("token limit was not enforced")
	}
}

func TestCanvasAgentImageTaskNodeKeepsTaskIdentity(t *testing.T) {
	task := &model.Task{ID: "task-1", Status: model.TaskStatusQueued, Stage: "等待队列调度", Model: "gpt-image-test"}
	node := canvasAgentImageTaskNode(task, "node-1", "商品图", "draw a product", 12, 34)
	if node["id"] != "node-1" || node["type"] != "image" || node["title"] != "商品图" {
		t.Fatalf("node = %#v", node)
	}
	metadata, _ := node["metadata"].(map[string]any)
	if metadata["taskId"] != task.ID || metadata["status"] != "loading" || metadata["generationMode"] != "image" {
		t.Fatalf("node metadata = %#v", metadata)
	}
}
