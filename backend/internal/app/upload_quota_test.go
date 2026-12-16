package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"yingce/backend/internal/model"
)

func TestReserveUserUploadQuotaRejectsSingleFileAtLimit(t *testing.T) {
	svc := newResourceTestService(t)
	_, err := svc.reserveUserUploadQuota("user-1", megabytes(defaultRuntimePolicy().Resource.ResourceUploadMB))
	if err == nil || !strings.Contains(err.Error(), "小于 50MB") {
		t.Fatalf("reserveUserUploadQuota() error = %v", err)
	}
}

func TestReserveUserUploadQuotaRejectsDailyTotalAtLimit(t *testing.T) {
	svc := newResourceTestService(t)
	daily := megabytes(defaultRuntimePolicy().Resource.DailyUploadMB)
	chunk := int64(49 << 20)
	for used := int64(0); used+chunk <= daily; used += chunk {
		if _, err := svc.reserveUserUploadQuota("user-1", chunk); err != nil {
			t.Fatal(err)
		}
	}
	// 单文件限(50MB)未命中、今日额度已满 → 拒绝并提示每日上限。
	if _, err := svc.reserveUserUploadQuota("user-1", chunk); err == nil || !strings.Contains(err.Error(), "小于 2GB") {
		t.Fatalf("reserveUserUploadQuota() error = %v", err)
	}
}

func TestReleaseUserUploadQuotaRestoresCapacity(t *testing.T) {
	svc := newResourceTestService(t)
	day, err := svc.reserveUserUploadQuota("user-1", 49<<20)
	if err != nil {
		t.Fatal(err)
	}
	svc.releaseUserUploadQuota("user-1", day, 49<<20)
	if _, err := svc.reserveUserUploadQuota("user-1", 49<<20); err != nil {
		t.Fatal(err)
	}
}

func TestCommitUserUploadQuotaKeepsDailyUsageWithoutPendingStorage(t *testing.T) {
	svc := newResourceTestService(t)
	day, err := svc.reserveUserUploadQuota("user-1", 49<<20)
	if err != nil {
		t.Fatal(err)
	}
	svc.commitUserUploadQuota("user-1", 49<<20)
	if svc.pendingStorage["user-1"] != 0 {
		t.Fatalf("pending storage = %d", svc.pendingStorage["user-1"])
	}
	usage, err := svc.repo.DailyUploadBytes("user-1", day)
	if err != nil {
		t.Fatal(err)
	}
	if usage != 49<<20 {
		t.Fatalf("daily usage = %d", usage)
	}
}

func TestReserveUserUploadQuotaRejectsTotalStoredFilesAtLimit(t *testing.T) {
	svc := newResourceTestService(t)
	if err := svc.repo.Create(&model.Resource{ID: "resource-1", UserID: "user-1", Status: model.ResourceStatusReady, Size: gigabytes(defaultRuntimePolicy().Resource.StoredFileGB) - 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.reserveUserUploadQuota("user-1", 1); err == nil || !strings.Contains(err.Error(), "20GB 上限") {
		t.Fatalf("reserveUserUploadQuota() error = %v", err)
	}
}

func TestAccountFileStorageUsageUsesStoredFilePolicy(t *testing.T) {
	svc := newResourceTestService(t)
	if err := svc.repo.Create(&model.Resource{ID: "resource-1", UserID: "user-1", Status: model.ResourceStatusReady, Provider: "local", ObjectKey: "ready.png", Size: 3 << 20}); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.Create(&model.Resource{ID: "resource-duplicate", UserID: "user-1", Status: model.ResourceStatusReady, Provider: "", ObjectKey: "ready.png", Size: 3 << 20}); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.Create(&model.Resource{ID: "resource-failed", UserID: "user-1", Status: model.ResourceStatusFailed, Provider: "local", ObjectKey: "failed.png", Size: 7 << 20}); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.Create(&model.Resource{ID: "resource-pending", UserID: "user-1", Status: model.ResourceStatusPending, Provider: "local", ObjectKey: "pending.png", Size: 11 << 20}); err != nil {
		t.Fatal(err)
	}
	usage, err := svc.AccountFileStorageUsage("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.UsedBytes != 3<<20 || usage.TotalBytes != gigabytes(defaultRuntimePolicy().Resource.StoredFileGB) {
		t.Fatalf("AccountFileStorageUsage() = %#v", usage)
	}
}

func TestStorageLimitSwitchSuspendsAccountCapacityOnly(t *testing.T) {
	svc := newResourceTestService(t)
	if err := svc.repo.Create(&model.Resource{ID: "resource-full", UserID: "user-1", Status: model.ResourceStatusReady, Provider: "local", ObjectKey: "full.bin", Size: gigabytes(defaultRuntimePolicy().Resource.StoredFileGB)}); err != nil {
		t.Fatal(err)
	}
	policy := defaultRuntimePolicy()
	policy.Resource.StorageLimitEnabled = false
	encoded, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.SaveSystemSetting(&model.SystemSetting{Key: runtimePolicySettingKey, ValueJSON: string(encoded)}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.reserveUserUploadQuota("user-1", 1); err != nil {
		t.Fatalf("capacity switch disabled should allow upload: %v", err)
	}
	usage, err := svc.AccountFileStorageUsage("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.LimitEnabled || usage.TotalBytes != 0 || usage.OverLimit || usage.ReadOnly {
		t.Fatalf("unlimited storage usage = %#v", usage)
	}
}

func TestUserStorageLimitCapsBaseAndGrants(t *testing.T) {
	svc := newResourceTestService(t)
	now := time.Now()
	if err := svc.repo.CreateUserStorageGrant(&model.UserStorageGrant{
		ID: "grant-20g", UserID: "user-1", Source: model.UserStorageGrantSourceAdmin,
		Bytes: 20 << 30, StartsAt: now.Add(-time.Hour), CreatedAt: now.Add(-time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.SetUserStorageLimit("user-1", 25<<30, "团队上限", "admin", now); err != nil {
		t.Fatal(err)
	}
	usage, err := svc.AccountFileStorageUsage("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.BaseBytes != 20<<30 || usage.PurchasedBytes != 20<<30 || usage.CustomLimitBytes != 25<<30 || usage.TotalBytes != 25<<30 {
		t.Fatalf("capped storage usage = %#v", usage)
	}
	if err := svc.repo.SetUserStorageLimit("user-1", 0, "", "admin", now); err != nil {
		t.Fatal(err)
	}
	usage, err = svc.AccountFileStorageUsage("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.CustomLimitBytes != 0 || usage.TotalBytes != 40<<30 {
		t.Fatalf("restored storage usage = %#v", usage)
	}
}

func TestAdminStorageLimitValidationAndReset(t *testing.T) {
	svc := newResourceTestService(t)
	admin := model.User{ID: "admin", Username: "admin", DisplayName: "Admin", Role: model.UserRoleAdmin, Status: model.UserStatusActive}
	member := model.User{ID: "member", Username: "member", DisplayName: "Member", Role: model.UserRoleUser, Status: model.UserStatusActive}
	if err := svc.repo.Create(&admin); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.Create(&member); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdminSetUserStorageLimit(&admin, member.ID, AdminStorageLimitRequest{Bytes: 15 << 30, Note: "测试"}); err != nil {
		t.Fatal(err)
	}
	storage, err := svc.AdminUserStorage(&admin, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storage.Limit == nil || storage.Limit.Bytes != 15<<30 || storage.Usage.TotalBytes != 15<<30 {
		t.Fatalf("admin storage limit = %#v", storage)
	}
	if _, err := svc.AdminSetUserStorageLimit(&admin, member.ID, AdminStorageLimitRequest{Bytes: 1<<30 + 1}); err == nil {
		t.Fatal("non-GB storage limit was accepted")
	}
	if err := svc.AdminClearUserStorageLimit(&admin, member.ID); err != nil {
		t.Fatal(err)
	}
	storage, err = svc.AdminUserStorage(&admin, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storage.Limit != nil || storage.Usage.TotalBytes != 20<<30 {
		t.Fatalf("cleared storage limit = %#v", storage)
	}
}
