package inspirations

import "testing"

func TestDefaultSourcesAreExplicitAndManuallySyncable(t *testing.T) {
	sources := defaultSources()
	if len(sources) != 9 {
		t.Fatalf("default sources = %d, want 9", len(sources))
	}
	ids := map[string]bool{}
	for _, source := range sources {
		ids[source.id] = true
		if source.name == "" || source.load == nil {
			t.Fatalf("source is incomplete: %#v", source)
		}
	}
	for _, id := range []string{
		"youmind", "seedance", "gpt-image-2-prompts", "awesome-gpt-image",
		"awesome-gpt4o-image-prompts", "xianyu-awesome-gptimage2",
		"davidwu-gpt-image2-prompts", "banana-prompt-quicker", "freestylefly-gpt-image-2",
	} {
		if !ids[id] {
			t.Fatalf("missing source %q in %#v", id, ids)
		}
	}
	if ids["prompts_chat"] {
		t.Fatalf("source ids = %#v", ids)
	}
	if len(youmindRepos) != 2 || seedanceRepo != "LearnPrompt/awesome-seedance" {
		t.Fatalf("upstream repositories = %#v, %q", youmindRepos, seedanceRepo)
	}
}
