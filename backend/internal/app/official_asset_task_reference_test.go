package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestApplyStoredReferenceMediaMetadataValidatesOfficialAssets(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	official := model.OfficialAsset{
		ID: "official-remote-task", ExternalURL: "http://127.0.0.1/pose.png",
		Title: "官方姿势", MediaType: model.OfficialAssetMediaTypeImage,
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
		Status:                model.OfficialAssetStatusPublished,
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	input := map[string]any{
		"mode": "image",
		"referenceImages": []any{map[string]any{
			"officialAssetId": official.ID,
			"bytes":           1, "width": 99999, "height": 99999, "mimeType": "text/html",
		}},
	}
	if err := svc.applyStoredReferenceMediaMetadata("user", input); err != nil {
		t.Fatalf("published official reference rejected: %v", err)
	}
	media := input["referenceImages"].([]any)[0].(map[string]any)
	if media["officialAssetId"] != official.ID || media["kind"] != "image" {
		t.Fatalf("official reference identity lost: %#v", media)
	}
	for _, key := range []string{"bytes", "width", "height", "mimeType"} {
		if _, exists := media[key]; exists {
			t.Fatalf("client metadata %s survived official validation: %#v", key, media)
		}
	}

	for _, forged := range []map[string]any{
		{"officialAssetId": official.ID, "kind": "image", "resourceId": "forged"},
		{"officialAssetId": official.ID, "kind": "image", "storageKey": "resource:forged"},
		{"officialAssetId": official.ID, "kind": "image", "url": "https://evil.example/image.png"},
		{"officialAssetId": official.ID, "kind": "image", "dataUrl": "data:image/png;base64,AA=="},
	} {
		if err := svc.applyStoredReferenceMediaMetadata("user", map[string]any{"mode": "image", "referenceImages": []any{forged}}); err == nil {
			t.Fatalf("forged official reference accepted: %#v", forged)
		}
	}
	if err := db.Model(&official).Update("status", model.OfficialAssetStatusUnpublished).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.applyStoredReferenceMediaMetadata("user", map[string]any{"mode": "image", "referenceImages": []any{map[string]any{"officialAssetId": official.ID, "kind": "image"}}}); err == nil || !strings.Contains(err.Error(), "不存在、已下架") {
		t.Fatalf("unpublished official asset error = %v", err)
	}
	if err := db.Model(&official).Update("status", model.OfficialAssetStatusPublished).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.applyStoredReferenceMediaMetadata("user", map[string]any{"mode": "text", "referenceImages": []any{map[string]any{"officialAssetId": official.ID}}}); err == nil || !strings.Contains(err.Error(), "图片任务") {
		t.Fatalf("official asset outside image mode error = %v", err)
	}
}

func TestApplyStoredReferenceMediaMetadataRequiresAdultConfirmation(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	official := model.OfficialAsset{
		ID: "official-adult-task", ExternalURL: "http://127.0.0.1/adult.png",
		Title: "成人姿势", MediaType: model.OfficialAssetMediaTypeImage,
		ContentRating: model.ContentRatingAdult, Status: model.OfficialAssetStatusPublished,
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	input := map[string]any{
		"mode": "image",
		"referenceImages": []any{map[string]any{
			"officialAssetId": official.ID,
		}},
	}
	if err := svc.applyStoredReferenceMediaMetadataWithAdult("user", input, false); err == nil || !strings.Contains(err.Error(), "18周岁") {
		t.Fatalf("locked adult reference error = %v", err)
	}
	if err := svc.applyStoredReferenceMediaMetadataWithAdult("user", input, true); err != nil {
		t.Fatalf("confirmed adult reference rejected: %v", err)
	}
}

func TestApplyStoredReferenceMediaMetadataUsesSharedOfficialResourceMetadata(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	resource := model.Resource{
		ID: "official-shared", UserID: "admin", Kind: model.OfficialAssetMediaTypeImage,
		Status: model.ResourceStatusReady, Size: 2048, Width: 720, Height: 1280, MimeType: "image/png",
	}
	official := model.OfficialAsset{
		ID: "official-shared-asset", ResourceID: resource.ID, Title: "共享官方图",
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
	}
	if err := db.Create(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	input := map[string]any{"mode": "image", "referenceImages": []any{map[string]any{"officialAssetId": official.ID, "kind": "image", "bytes": 1, "width": 1, "height": 1}}}
	if err := svc.applyStoredReferenceMediaMetadata("user", input); err != nil {
		t.Fatal(err)
	}
	media := input["referenceImages"].([]any)[0].(map[string]any)
	if media["bytes"] != resource.Size || media["width"] != resource.Width || media["height"] != resource.Height || media["mimeType"] != resource.MimeType {
		t.Fatalf("shared official metadata = %#v", media)
	}
}

func TestPublicWorkbenchReferencesPreservesOfficialAssetID(t *testing.T) {
	items := publicWorkbenchReferences([]any{map[string]any{"officialAssetId": "official-1", "kind": "image", "role": "reference", "slotKey": "pose"}}, nil)
	if len(items) != 1 || items[0]["officialAssetId"] != "official-1" || items[0]["kind"] != "image" || items[0]["role"] != "reference" || items[0]["slotKey"] != "pose" {
		t.Fatalf("official public references = %#v", items)
	}
	if _, exists := items[0]["resourceId"]; exists {
		t.Fatalf("official public reference contains resourceId: %#v", items[0])
	}
}

func TestOfficialAssetRemoteReferencePolicyValidation(t *testing.T) {
	svc, db, _ := newResourceDeletionTestService(t)
	admin := &model.User{ID: "admin-policy", Role: model.UserRoleAdmin}
	resource := model.Resource{ID: "policy-image", UserID: admin.ID, Kind: model.OfficialAssetMediaTypeImage, Status: model.ResourceStatusReady}
	if err := db.Create(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateOfficialAsset(admin, CreateOfficialAssetRequest{
		ResourceID: resource.ID, Title: "错误策略", MediaType: model.OfficialAssetMediaTypeImage, RemoteReferencePolicy: "unsafe",
	}); err == nil {
		t.Fatal("invalid remote reference policy accepted")
	}
	detail, err := svc.CreateOfficialAsset(admin, CreateOfficialAssetRequest{
		ResourceID: resource.ID, Title: "默认策略", MediaType: model.OfficialAssetMediaTypeImage,
	})
	if err != nil {
		t.Fatal(err)
	}
	if detail.RemoteReferencePolicy != model.OfficialAssetRemoteReferencePolicyURLOnly {
		t.Fatalf("default remote reference policy = %q", detail.RemoteReferencePolicy)
	}
	policy := model.OfficialAssetRemoteReferencePolicyOnDemand
	updated, err := svc.UpdateOfficialAsset(admin, detail.ID, UpdateOfficialAssetRequest{RemoteReferencePolicy: &policy})
	if err != nil {
		t.Fatal(err)
	}
	if updated.RemoteReferencePolicy != policy {
		t.Fatalf("updated remote reference policy = %q", updated.RemoteReferencePolicy)
	}
}
