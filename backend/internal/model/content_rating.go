package model

import "strings"

const (
	ContentRatingGeneral = "general"
	ContentRatingAdult   = "adult"
)

var deeyuAdultPoseCategories = map[string]struct{}{
	"后入位":       {},
	"性感・大胆系":    {},
	"挤胸・强调事业线系": {},
	"正常位（传教士）":  {},
	"特殊":        {},
	"立位贴身":      {},
	"背向坐位":      {},
	"贴脸系":       {},
	"贴身":        {},
	"趴卧":        {},
	"跪立":        {},
	"跪立・四肢着地":   {},
	"骑乘位":       {},
}

var openPoseAdultPoseCategories = map[string]struct{}{
	"侧坐与 W 坐姿": {},
	"双人仰卧构图":   {},
	"双人侧卧":     {},
	"双人坐姿":     {},
	"双人站姿":     {},
	"双人重叠构图":   {},
	"坐姿相拥":     {},
	"特殊姿势":     {},
	"站姿相拥":     {},
	"背向互动":     {},
	"背向坐姿":     {},
	"靠近与互动":    {},
}

func DeeyuAdultPoseCategories() []string {
	return []string{
		"后入位", "性感・大胆系", "挤胸・强调事业线系", "正常位（传教士）",
		"特殊", "立位贴身", "背向坐位", "贴脸系", "贴身", "趴卧",
		"跪立", "跪立・四肢着地", "骑乘位",
	}
}

func OpenPoseAdultPoseCategories() []string {
	return []string{
		"侧坐与 W 坐姿", "双人仰卧构图", "双人侧卧", "双人坐姿", "双人站姿",
		"双人重叠构图", "坐姿相拥", "特殊姿势", "站姿相拥", "背向互动",
		"背向坐姿", "靠近与互动",
	}
}

func NormalizeContentRating(value string) string {
	if strings.TrimSpace(value) == ContentRatingAdult {
		return ContentRatingAdult
	}
	return ContentRatingGeneral
}

// OfficialAssetContentRating 按官方素材来源和二级分类计算评级。
// A 组只用于 DEEYU 人物姿势与深度图，B 组只用于 OpenPose 人物姿势。
func OfficialAssetContentRating(sourceName, primaryCategory, secondaryCategory string) string {
	sourceName = strings.TrimSpace(sourceName)
	primaryCategory = strings.TrimSpace(primaryCategory)
	secondaryCategory = strings.TrimSpace(secondaryCategory)
	if strings.HasPrefix(sourceName, "Deeyu AI 参考图库") && (primaryCategory == "人物姿势" || primaryCategory == "姿势深度图") {
		if _, ok := deeyuAdultPoseCategories[secondaryCategory]; ok {
			return ContentRatingAdult
		}
	}
	if strings.HasPrefix(sourceName, "Open Pose & Costume") && strings.Contains(sourceName, "Open Pose · 姿势") {
		if _, ok := openPoseAdultPoseCategories[secondaryCategory]; ok {
			return ContentRatingAdult
		}
	}
	return ContentRatingGeneral
}

func PoseLibraryContentRating(sourceKey, category string) string {
	if strings.TrimSpace(sourceKey) == "ai-pose-gallery-zh" {
		if _, ok := deeyuAdultPoseCategories[strings.TrimSpace(category)]; ok {
			return ContentRatingAdult
		}
	}
	return ContentRatingGeneral
}
