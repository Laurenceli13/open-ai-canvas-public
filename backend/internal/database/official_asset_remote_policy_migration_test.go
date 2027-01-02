package database

import (
	"testing"

	"yingce/backend/internal/model"
)

type legacyOfficialAssetPolicyRow struct {
	ID         string `gorm:"primaryKey;size:36"`
	SourceName string `gorm:"column:source_name;size:240"`
	UsageNote  string `gorm:"column:usage_note;type:text"`
}

func (legacyOfficialAssetPolicyRow) TableName() string { return "official_assets" }

func TestOfficialAssetRemoteReferencePolicyMigrationBackfillsPoliciesBySource(t *testing.T) {
	if last := yingceSchemaMigrations[len(yingceSchemaMigrations)-1]; last.version != 10 || last.name != "official_asset_remote_reference_policy_openpose" {
		t.Fatalf("yingce migration registration = %#v", last)
	}
	db, err := Open(Config{Driver: "sqlite", DSN: "file:official-remote-policy-migration?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&legacyOfficialAssetPolicyRow{}); err != nil {
		t.Fatal(err)
	}
	rows := []legacyOfficialAssetPolicyRow{
		{ID: "deeyu", SourceName: "Deeyu AI 参考图库 · 人物姿势", UsageNote: "远程按需引用，仅供创作参考；请勿批量下载、镜像、打包或转售原始图片。"},
		{ID: "openpose", SourceName: "Open Pose & Costume · Open Pose · 姿势", UsageNote: "仅同步非自建上游元数据并按需远程加载原站图片；不下载、不转存、不批量缓存或再分发。"},
		{ID: "manual", SourceName: "手工素材"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateOfficialAssetRemoteReferencePolicy(db); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"deeyu":    model.OfficialAssetRemoteReferencePolicyOnDemand,
		"openpose": model.OfficialAssetRemoteReferencePolicyURLOnly,
		"manual":   model.OfficialAssetRemoteReferencePolicyURLOnly,
	} {
		var asset struct {
			ID                    string
			RemoteReferencePolicy string
		}
		if err := db.Model(&model.OfficialAsset{}).Select("id, remote_reference_policy").Where("id = ?", id).Take(&asset).Error; err != nil {
			t.Fatal(err)
		}
		if asset.RemoteReferencePolicy != want {
			t.Fatalf("%s policy = %q, want %q", id, asset.RemoteReferencePolicy, want)
		}
	}
	if err := migrateOfficialAssetRemoteReferencePolicyOpenPose(db); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"deeyu":    model.OfficialAssetRemoteReferencePolicyOnDemand,
		"openpose": model.OfficialAssetRemoteReferencePolicyOnDemand,
		"manual":   model.OfficialAssetRemoteReferencePolicyURLOnly,
	} {
		var asset struct {
			ID                    string
			RemoteReferencePolicy string
		}
		if err := db.Model(&model.OfficialAsset{}).Select("id, remote_reference_policy").Where("id = ?", id).Take(&asset).Error; err != nil {
			t.Fatal(err)
		}
		if asset.RemoteReferencePolicy != want {
			t.Fatalf("%s policy after v10 = %q, want %q", id, asset.RemoteReferencePolicy, want)
		}
	}
}
