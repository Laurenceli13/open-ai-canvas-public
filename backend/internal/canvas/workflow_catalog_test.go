package canvas

import (
	"encoding/json"
	"strings"
	"testing"

	"yingce/backend/builtin"
	"yingce/backend/internal/kernel"
)

func TestWorkflowTemplateCatalogRendersAndStaysSanitized(t *testing.T) {
	data, err := builtin.FS.ReadFile("omniboard/discover_catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Items []struct {
			ID                  string `json:"id"`
			NodeCount           int    `json:"nodeCount"`
			SnapshotPayloadJSON string `json:"snapshotPayloadJson"`
			ExecutableTemplate  bool   `json:"executableTemplate"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Items) != 100 {
		t.Fatalf("workflow template count = %d, want 100", len(catalog.Items))
	}
	for _, item := range catalog.Items {
		project, _, err := RenderDiscoverSnapshotForPreview(item.ID, item.SnapshotPayloadJSON)
		if err != nil {
			t.Fatalf("template %s render: %v", item.ID, err)
		}
		if !item.ExecutableTemplate {
			t.Fatalf("template %s is not executable", item.ID)
		}
		nodes, _ := project["nodes"].([]any)
		if len(nodes) < 3 || len(nodes) > 6 || len(nodes) != item.NodeCount {
			t.Fatalf("template %s nodes = %d, declared = %d", item.ID, len(nodes), item.NodeCount)
		}
		nodeIDs := make(map[string]bool, len(nodes))
		hasTextInput := false
		hasGeneration := false
		hasOptionalReference := false
		for _, raw := range nodes {
			node, _ := raw.(map[string]any)
			nodeIDs[strings.TrimSpace(kernel.StringValue(node["id"]))] = true
			metadata, _ := node["metadata"].(map[string]any)
			if kernel.StringValue(node["type"]) == "text" && strings.TrimSpace(kernel.StringValue(metadata["content"])) != "" {
				hasTextInput = true
			}
			if metadata["executableTemplate"] == true && kernel.StringValue(metadata["generationMode"]) != "" {
				hasGeneration = true
			}
			if metadata["optionalReference"] == true {
				hasOptionalReference = true
			}
		}
		if !hasTextInput || !hasGeneration || !hasOptionalReference {
			t.Fatalf("template %s missing executable input or generation node", item.ID)
		}
		connections, _ := project["connections"].([]any)
		if len(connections) < 2 {
			t.Fatalf("template %s connections = %d", item.ID, len(connections))
		}
		for _, raw := range connections {
			connection, _ := raw.(map[string]any)
			if !nodeIDs[kernel.StringValue(connection["fromNodeId"])] || !nodeIDs[kernel.StringValue(connection["toNodeId"])] {
				t.Fatalf("template %s has dangling connection: %#v", item.ID, connection)
			}
		}
		encoded, _ := json.Marshal(project)
		lower := strings.ToLower(string(encoded))
		for _, forbidden := range []string{"omniboard", "aimerfeng", "github.com", "mit license", "omniboard.tv"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("template %s leaks %q", item.ID, forbidden)
			}
		}
	}
}
