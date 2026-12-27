package inspirations

import "testing"

func TestDefaultSourcesAreExplicitAndManuallySyncable(t *testing.T) {
	sources := defaultSources()
	if len(sources) != 11 {
		t.Fatalf("default sources = %d, want 11", len(sources))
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
		"muse-video-prompts", "museaigen",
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

func TestSourceSetChangedTriggersRefreshForNewSources(t *testing.T) {
	sources := defaultSources()
	if !sourceSetChanged(sources, SyncState{}) {
		t.Fatal("a legacy state without per-source results should force one sync")
	}
	state := SyncState{Sources: make([]SourceResult, 0, len(sources)-1)}
	for _, item := range sources[:len(sources)-1] {
		state.Sources = append(state.Sources, SourceResult{SourceID: item.id})
	}
	if !sourceSetChanged(sources, state) {
		t.Fatal("a missing source should force the next sync to run")
	}
	state.Sources = append(state.Sources, SourceResult{SourceID: sources[len(sources)-1].id})
	if sourceSetChanged(sources, state) {
		t.Fatal("a complete source set should keep the normal sync interval")
	}
}
