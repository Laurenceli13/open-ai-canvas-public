package database

import (
	"fmt"
	"testing"

	"yingce/backend/internal/model"
)

type legacyContentRatingOfficialAsset struct {
	ID                string `gorm:"primaryKey;size:36"`
	SourceName        string `gorm:"column:source_name;size:240"`
	PrimaryCategory   string `gorm:"column:primary_category;size:80"`
	SecondaryCategory string `gorm:"column:secondary_category;size:120"`
	ContentRating     string `gorm:"column:content_rating;size:16"`
}

func (legacyContentRatingOfficialAsset) TableName() string { return "official_assets" }

type legacyContentRatingPoseItem struct {
	ID            string `gorm:"primaryKey;size:36"`
	SourceKey     string `gorm:"column:source_key;size:64"`
	Category      string `gorm:"column:category;size:80"`
	ContentRating string `gorm:"column:content_rating;size:16"`
}

func (legacyContentRatingPoseItem) TableName() string { return "pose_library_items" }

func TestContentRatingMigrationsBackfillSelectedCategories(t *testing.T) {
	db, err := Open(Config{Driver: "sqlite", DSN: "file:content-rating-migration?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&legacyContentRatingOfficialAsset{}, &legacyContentRatingPoseItem{}); err != nil {
		t.Fatal(err)
	}

	deeyuCounts := map[string]int{
		"后入位": 35, "性感・大胆系": 150, "挤胸・强调事业线系": 125, "正常位（传教士）": 55,
		"特殊": 75, "立位贴身": 20, "背向坐位": 35, "贴脸系": 30, "贴身": 5,
		"趴卧": 150, "跪立": 50, "跪立・四肢着地": 75, "骑乘位": 30,
	}
	openPoseCounts := map[string]int{
		"侧坐与 W 坐姿": 40, "双人仰卧构图": 55, "双人侧卧": 15, "双人坐姿": 10,
		"双人站姿": 20, "双人重叠构图": 30, "坐姿相拥": 5, "特殊姿势": 75,
		"站姿相拥": 20, "背向互动": 35, "背向坐姿": 35, "靠近与互动": 30,
	}
	officialRows := make([]legacyContentRatingOfficialAsset, 0, 13796)
	sequence := 0
	addRows := func(count int, source, primary, secondary string) {
		for index := 0; index < count; index++ {
			sequence++
			officialRows = append(officialRows, legacyContentRatingOfficialAsset{
				ID: fmt.Sprintf("official-%05d", sequence), SourceName: source,
				PrimaryCategory: primary, SecondaryCategory: secondary, ContentRating: model.ContentRatingGeneral,
			})
		}
	}
	for category, count := range deeyuCounts {
		addRows(count, "Deeyu AI 参考图库 · 人物姿势", "人物姿势", category)
		addRows(count, "Deeyu AI 参考图库 · 姿势深度图", "姿势深度图", category)
	}
	for category, count := range openPoseCounts {
		addRows(count, "Open Pose & Costume · Open Pose · 姿势", "人物姿势", category)
	}
	addRows(11756, "其他来源", "其他素材", "普通")
	if err := db.CreateInBatches(officialRows, 500).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateOfficialAssetContentRating(db); err != nil {
		t.Fatal(err)
	}
	var officialCounts []struct {
		ContentRating string
		Count         int64
	}
	if err := db.Model(&legacyContentRatingOfficialAsset{}).Select("content_rating, COUNT(*) AS count").Group("content_rating").Scan(&officialCounts).Error; err != nil {
		t.Fatal(err)
	}
	gotOfficial := map[string]int64{}
	for _, row := range officialCounts {
		gotOfficial[row.ContentRating] = row.Count
	}
	if gotOfficial[model.ContentRatingAdult] != 2040 || gotOfficial[model.ContentRatingGeneral] != 11756 {
		t.Fatalf("official content ratings = %#v", gotOfficial)
	}

	poseRows := make([]legacyContentRatingPoseItem, 0, 1439)
	sequence = 0
	for category, count := range deeyuCounts {
		for index := 0; index < count; index++ {
			sequence++
			poseRows = append(poseRows, legacyContentRatingPoseItem{
				ID: fmt.Sprintf("pose-%05d", sequence), SourceKey: "ai-pose-gallery-zh",
				Category: category, ContentRating: model.ContentRatingGeneral,
			})
		}
	}
	for index := 0; index < 604; index++ {
		sequence++
		poseRows = append(poseRows, legacyContentRatingPoseItem{
			ID: fmt.Sprintf("pose-%05d", sequence), SourceKey: "ai-pose-gallery-zh",
			Category: "站姿", ContentRating: model.ContentRatingGeneral,
		})
	}
	if err := db.CreateInBatches(poseRows, 500).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateContentRatingAndAdultSession(db); err != nil {
		t.Fatal(err)
	}
	var poseCounts []struct {
		ContentRating string
		Count         int64
	}
	if err := db.Model(&legacyContentRatingPoseItem{}).Select("content_rating, COUNT(*) AS count").Group("content_rating").Scan(&poseCounts).Error; err != nil {
		t.Fatal(err)
	}
	gotPose := map[string]int64{}
	for _, row := range poseCounts {
		gotPose[row.ContentRating] = row.Count
	}
	if gotPose[model.ContentRatingAdult] != 835 || gotPose[model.ContentRatingGeneral] != 604 {
		t.Fatalf("pose library content ratings = %#v", gotPose)
	}
	if !db.Migrator().HasColumn(&model.AuthSession{}, "AdultConfirmedAt") || !db.Migrator().HasColumn(&model.AuthSession{}, "AdultConsentVersion") {
		t.Fatal("adult confirmation session columns were not created")
	}
}
