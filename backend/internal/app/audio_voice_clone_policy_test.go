package app

import (
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func TestAudioVoiceClonePolicyNormalization(t *testing.T) {
	policy := defaultAudioVoiceClonePolicy()
	policy.Providers["tencent"] = AudioVoiceCloneProviderPolicy{Enabled: true, MaxVoicesPerUser: 3}
	normalized, err := normalizeAudioVoiceClonePolicy(policy)
	if err != nil {
		t.Fatal(err)
	}
	if !normalized.Providers["aliyun"].Enabled || !normalized.Providers["tencent"].Enabled || normalized.Providers["doubao"].Enabled {
		t.Fatalf("normalized = %#v", normalized)
	}
	if normalized.Providers["tencent"].MaxVoicesPerUser != 3 {
		t.Fatalf("tencent max = %d", normalized.Providers["tencent"].MaxVoicesPerUser)
	}
	tencent := policy.Providers["tencent"]
	tencent.MaxVoicesPerUser = 1001
	policy.Providers["tencent"] = tencent
	if _, err := normalizeAudioVoiceClonePolicy(policy); err == nil {
		t.Fatal("expected max voices validation error")
	}
}

func TestAudioVoiceClonePolicyRequiresAdmin(t *testing.T) {
	service := &Service{repo: repository.New(newSQLiteTestDB(t))}
	user := &model.User{ID: "user", Role: model.UserRoleUser}
	if _, err := service.UpdateAudioVoiceClonePolicy(user, defaultAudioVoiceClonePolicy()); err == nil {
		t.Fatal("ordinary user changed voice clone policy")
	}
}
