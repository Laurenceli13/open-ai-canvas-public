package inspirations

import "testing"

func TestDefaultSourcesAreExplicitAndManuallySyncable(t *testing.T) {
	sources := defaultSources()
	if len(sources) != 2 {
		t.Fatalf("default sources = %d, want 2", len(sources))
	}
	ids := map[string]bool{}
	for _, source := range sources {
		ids[source.id] = true
		if source.name == "" || source.load == nil {
			t.Fatalf("source is incomplete: %#v", source)
		}
	}
	if !ids["youmind"] || !ids["seedance"] || ids["prompts_chat"] {
		t.Fatalf("source ids = %#v", ids)
	}
	if len(youmindRepos) != 2 || seedanceRepo != "LearnPrompt/awesome-seedance" {
		t.Fatalf("upstream repositories = %#v, %q", youmindRepos, seedanceRepo)
	}
}
