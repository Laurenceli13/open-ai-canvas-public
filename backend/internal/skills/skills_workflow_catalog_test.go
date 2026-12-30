package skills

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWorkflowSkillCatalogIsSanitizedAndComplete(t *testing.T) {
	packages, err := loadBuiltinSkillPackages(nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, item := range packages {
		if !strings.HasPrefix(item.skill.ID, "wf-") {
			continue
		}
		count++
		if item.skill.SourceType != "builtin" || item.skill.Source != 3 || item.skill.AuthorName != "平台精选" || item.skill.OwnerID != "yingce-system" {
			t.Fatalf("unexpected workflow skill metadata: %+v", item.skill)
		}
		if !strings.HasPrefix(item.skill.MarkdownURL, "workflows/") || item.skill.SourceURL != "" || item.skill.SourceRef != "" || item.skill.SourceCommit != "" {
			t.Fatalf("workflow skill exposes source metadata: %+v", item.skill)
		}
		combined := strings.ToLower(item.skill.Name + "\n" + item.skill.Description + "\n" + item.skill.Instruction + "\n" + item.skill.MarkdownURL)
		for _, forbidden := range []string{"omniboard", "aimerfeng", "github.com", "mit license", "omniboard.tv"} {
			if strings.Contains(combined, forbidden) {
				t.Fatalf("workflow skill %s leaks %q", item.skill.ID, forbidden)
			}
		}
		var media []SkillShowcaseMedia
		if err := json.Unmarshal([]byte(item.skill.ShowcaseMediaJSON), &media); err != nil {
			t.Fatalf("workflow skill %s has invalid showcase media: %v", item.skill.ID, err)
		}
		if len(media) != 1 || !strings.HasPrefix(media[0].ShowcaseURL, "/discover/workflows/") {
			t.Fatalf("workflow skill %s cover = %+v", item.skill.ID, media)
		}
		if _, ok := item.archive.Files["SKILL.md"]; !ok || len(item.archive.Files) != 1 {
			t.Fatalf("workflow skill %s package files = %d", item.skill.ID, len(item.archive.Files))
		}
	}
	if count != 100 {
		t.Fatalf("workflow skill count = %d, want 100", count)
	}
}

func TestWorkflowLicenseNoticeIsEmbedded(t *testing.T) {
	data, err := builtinSkillFiles.ReadFile("omniboard/THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	notice := string(data)
	if !strings.Contains(notice, "MIT License") || strings.Count(notice, "https://github.com/aimerfeng/") != 100 {
		t.Fatalf("embedded workflow notice is incomplete: %d bytes", len(notice))
	}
}
