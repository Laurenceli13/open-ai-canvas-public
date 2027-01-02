package model

import "testing"

func TestDeeyuAdultPoseCategories(t *testing.T) {
	for _, category := range DeeyuAdultPoseCategories() {
		if got := OfficialAssetContentRating("Deeyu AI 参考图库 · 人物姿势", "人物姿势", category); got != ContentRatingAdult {
			t.Fatalf("DEEYU pose %q rating = %q", category, got)
		}
		if got := OfficialAssetContentRating("Deeyu AI 参考图库 · 姿势深度图", "姿势深度图", category); got != ContentRatingAdult {
			t.Fatalf("DEEYU depth %q rating = %q", category, got)
		}
		if got := PoseLibraryContentRating("ai-pose-gallery-zh", category); got != ContentRatingAdult {
			t.Fatalf("pose library %q rating = %q", category, got)
		}
	}
}

func TestOpenPoseAdultPoseCategoriesOnlyApplyToOpenPose(t *testing.T) {
	for _, category := range OpenPoseAdultPoseCategories() {
		if got := OfficialAssetContentRating("Open Pose & Costume · Open Pose · 姿势", "人物姿势", category); got != ContentRatingAdult {
			t.Fatalf("OpenPose pose %q rating = %q", category, got)
		}
		if got := OfficialAssetContentRating("Deeyu AI 参考图库 · 人物姿势", "人物姿势", category); got == ContentRatingAdult {
			t.Fatalf("OpenPose category %q leaked into DEEYU", category)
		}
	}
}

func TestContentRatingKeepsUnselectedAndSameNameCrossSourceCategoriesGeneral(t *testing.T) {
	cases := []struct {
		source, primary, secondary string
	}{
		{"Deeyu AI 参考图库 · 人物姿势", "人物姿势", "侧坐・女孩坐"},
		{"Deeyu AI 参考图库 · 姿势深度图", "姿势深度图", "侧坐・女孩坐"},
		{"Open Pose & Costume · Open Pose · 姿势", "人物姿势", "跪立"},
		{"Open Pose & Costume · Open Pose · 姿势", "人物姿势", "卧姿"},
	}
	for _, item := range cases {
		if got := OfficialAssetContentRating(item.source, item.primary, item.secondary); got != ContentRatingGeneral {
			t.Fatalf("%s / %s / %s rating = %q", item.source, item.primary, item.secondary, got)
		}
	}
	if got := PoseLibraryContentRating("custom", "后入位"); got != ContentRatingGeneral {
		t.Fatalf("custom pose library rating = %q", got)
	}
}
