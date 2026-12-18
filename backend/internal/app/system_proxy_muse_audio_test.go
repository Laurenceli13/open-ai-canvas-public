package app

import (
	"testing"

	"yingce/backend/internal/protocol"
)

func TestMuseAudioDeclaredGetPathsCoverPollAndContent(t *testing.T) {
	contract := SystemProxyContract{metadata: protocol.Metadata{
		Execution: "declarative",
		Poll:      "GET /v1/audio/{task_id}",
		Result:    "GET /v1/audio/{task_id}/content",
	}}
	for _, requestPath := range []string{"/v1/audio/audio-task-1", "/api/v1/audio/audio-task-1/content"} {
		if !contract.DeclaredGetPathMatches(requestPath) {
			t.Fatalf("declared GET paths do not match %q: %#v", requestPath, contract.DeclaredGetPaths())
		}
	}
	if contract.DeclaredGetPathMatches("/v1/audio/audio-task-1/other") {
		t.Fatal("declared GET paths matched an undeclared endpoint")
	}
}
