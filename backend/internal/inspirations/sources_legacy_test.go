package inspirations

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func legacyFetch(responses map[string]string) fetchFunc {
	return func(_ context.Context, rawURL string, _ int64) ([]byte, error) {
		value, ok := responses[rawURL]
		if !ok {
			return nil, errors.New("not found: " + rawURL)
		}
		return []byte(value), nil
	}
}

func TestLegacyPromptLoaders(t *testing.T) {
	raw := func(repo, file string) string {
		return githubRaw + repo + "/main/" + file
	}
	tests := []struct {
		name      string
		sourceID  string
		loader    func(context.Context, fetchFunc) (batch, error)
		responses map[string]string
	}{
		{
			name: "gpt-image-2-prompts", sourceID: "gpt-image-2-prompts", loader: loadGPTImage2Prompts,
			responses: map[string]string{
				raw(gptImage2PromptsRepo, "data/ingested_tweets.json"): `{"records":[{"tweet_url":"https://x.com/a/status/1","author_handle":"@a","title":"霓虹人像","category":"Portrait","image_dir":"images/portrait_case1","added_at":"2026-01-02T03:04:05Z"}]}`,
				raw(gptImage2PromptsRepo, "README.md"):                 "### Case 1: [霓虹人像](https://x.com/a/status/1)\n<img src=\"images/portrait_case1/output.jpg\">\n**提示词:**\n```text\n电影感霓虹人像提示词\n```",
			},
		},
		{
			name: "awesome-gpt-image", sourceID: "awesome-gpt-image", loader: loadAwesomeGPTImage,
			responses: map[string]string{
				raw(awesomeGPTImageRepo, "README.md"):       "## 分类\n### 标题\n<img src=\"assets/a.jpg\">\n**Prompt:**\n```text\nsample prompt\n```",
				raw(awesomeGPTImageRepo, "README.zh-CN.md"): "## 分类\n### 中文标题\n<img src=\"assets/a.jpg\">\n**提示词:**\n```text\n中文提示词\n```",
			},
		},
		{
			name: "awesome-gpt4o-image-prompts", sourceID: "awesome-gpt4o-image-prompts", loader: loadAwesomeGPT4oPrompts,
			responses: map[string]string{
				raw(awesomeGPT4oPromptsRepo, "README.zh-CN.md"): "### 标题\n- **提示词文本：** `提示词内容`\n<img src=\"https://example.com/a.jpg\">\n- **作者：** [作者](https://x.com/a/status/1)\n",
			},
		},
		{
			name: "xianyu-awesome-gptimage2", sourceID: "xianyu-awesome-gptimage2", loader: loadXianyuGPTImage2,
			responses: map[string]string{
				raw(xianyuGPTImage2Repo, "README.md"):                "## 提示词合集\n### 一、电商与产品\n#### 1.1 海报\n```text\n生成一张海报\n```\n![海报](https://example.com/a.jpg)\n## 高级技巧",
				raw(xianyuGPTImage2Repo, "data/latest-prompts.json"): `{"dates":[],"items":[{"x_url":"https://x.com/b/status/2","author":"@b","created_at":"Mon, 02 Jan 2026 03:04:05 GMT","prompt":"最新提示词","reason":"最新案例","primary_image_url":"https://example.com/b.jpg"}]}`,
			},
		},
		{
			name: "davidwu-gpt-image2-prompts", sourceID: "davidwu-gpt-image2-prompts", loader: loadDavidWuGPTImage2Prompts,
			responses: map[string]string{
				raw(davidWuGPTImage2PromptsRepo, "prompts.json"): `[{"id":1,"title_cn":"创意广告","category_cn":"广告设计","prompt":"生成创意广告","note":"说明","author":"@a","needs_ref":true,"image":"images/1.png"}]`,
			},
		},
		{
			name: "banana-prompt-quicker", sourceID: "banana-prompt-quicker", loader: loadBananaPromptQuicker,
			responses: map[string]string{
				bananaPromptQuickerDataURL: `[{"title":"苹果风格海报","preview":"https://example.com/apple.png","prompt":"生成苹果风格海报","category":"工作","sub_category":"海报","created":"2026-01-06T14:40:05+08:00"}]`,
			},
		},
		{
			name: "freestylefly-gpt-image-2", sourceID: "freestylefly-gpt-image-2", loader: loadFreestyleflyGPTImage2,
			responses: map[string]string{
				freestyleflyCasesURL: `{"cases":[{"id":550,"title":"动漫分镜板","image":"/images/case550.jpg","sourceLabel":"@Strength04_X","sourceUrl":"https://x.com/a/status/3","prompt":"Create a storyboard","category":"Illustration & Art"}]}`,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.loader(context.Background(), legacyFetch(test.responses))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if got.upstream == 0 || len(got.entries) == 0 {
				t.Fatalf("no entries: %#v", got)
			}
			entry := got.entries[0]
			if entry.SourceID != test.sourceID || entry.Mode != "image" || entry.Prompt == "" || entry.Image == "" || !strings.HasPrefix(entry.Image, "https://") {
				t.Fatalf("entry = %#v", entry)
			}
			if entry.ID == "" || entry.ContentHash == "" || entry.Category == "" {
				t.Fatalf("entry identity/category = %#v", entry)
			}
			if len(got.categories) == 0 {
				t.Fatalf("categories = %#v", got.categories)
			}
			if test.sourceID == "banana-prompt-quicker" {
				categoryLabel := got.categories[entry.Category]
				if !strings.Contains(categoryLabel, "工作") || !strings.Contains(categoryLabel, "海报") {
					t.Fatalf("banana category should preserve category and subcategory: %q", categoryLabel)
				}
			}
		})
	}

	// 中文条目应与英文条目按图片键合并，保留中文正文而不是重复出现。
	got, err := loadAwesomeGPTImage(context.Background(), legacyFetch(map[string]string{
		raw(awesomeGPTImageRepo, "README.md"):       "## 分类\n### English\n<img src=\"assets/a.jpg\">\n**Prompt:**\n```text\nEnglish prompt\n```",
		raw(awesomeGPTImageRepo, "README.zh-CN.md"): "## 分类\n### 中文\n<img src=\"assets/a.jpg\">\n**提示词:**\n```text\n中文提示词\n```",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.entries) != 1 || got.entries[0].Prompt != "中文提示词" {
		t.Fatalf("localized merge = %#v", got.entries)
	}

}

func TestBananaPromptQuickerSharedLinksKeepEveryEntry(t *testing.T) {
	shared := "https://mp.weixin.qq.com/s/shared"
	payload := `[
		{"title":"商务照","preview":"https://example.com/business.jpg","prompt":"商务照提示词","link":"` + shared + `"},
		{"title":"胶片写真","preview":"https://example.com/film.jpg","prompt":"胶片写真提示词","link":"` + shared + `"},
		{"title":"电商模特","preview":"https://example.com/model.jpg","prompt":"电商模特提示词","link":"` + shared + `"},
		{"title":"独立案例","preview":"https://example.com/unique.jpg","prompt":"独立案例提示词","link":"https://example.com/unique"}
	]`
	load := func() batch {
		t.Helper()
		got, err := loadBananaPromptQuicker(context.Background(), legacyFetch(map[string]string{
			bananaPromptQuickerDataURL: payload,
		}))
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		return got
	}

	first := load()
	if len(first.entries) != 4 {
		t.Fatalf("entries = %d, want 4", len(first.entries))
	}
	ids := map[string]bool{}
	for _, entry := range first.entries {
		if ids[entry.ID] {
			t.Fatalf("duplicate id %q", entry.ID)
		}
		ids[entry.ID] = true
	}
	if first.entries[0].ID != legacyID("banana-prompt-quicker", shared) {
		t.Fatalf("first shared-link id changed: %q", first.entries[0].ID)
	}
	if first.entries[3].ID != legacyID("banana-prompt-quicker", "https://example.com/unique") {
		t.Fatalf("unique-link id changed: %q", first.entries[3].ID)
	}

	second := load()
	for index := range first.entries {
		if first.entries[index].ID != second.entries[index].ID {
			t.Fatalf("entry %d id is not stable: %q != %q", index, first.entries[index].ID, second.entries[index].ID)
		}
	}
}
