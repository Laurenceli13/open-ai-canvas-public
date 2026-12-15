package app

import "testing"

func TestProtocolVideoDraftTaskIDRejectsClientSuppliedID(t *testing.T) {
	metadata := map[string]any{
		"providerOptions": map[string]any{
			"volcengine-ark-seedance-25": map[string]any{
				"draft_task_id": "draft-from-client",
			},
		},
	}
	if _, err := protocolVideoDraftTaskID(metadata); err == nil {
		t.Fatal("client-supplied draft_task_id must be rejected")
	}
}

func TestProtocolVideoDraftTaskIDUsesServerResolvedID(t *testing.T) {
	metadata := map[string]any{
		"videoDraftProviderTaskId": "draft-from-source-task",
		"providerOptions": map[string]any{
			"volcengine-ark-seedance-25": map[string]any{
				"draft_task_id": "draft-from-client",
			},
		},
	}
	if _, err := protocolVideoDraftTaskID(metadata); err == nil {
		t.Fatal("client-supplied draft_task_id must not be accepted even with a trusted source ID")
	}

	metadata["providerOptions"] = map[string]any{}
	got, err := protocolVideoDraftTaskID(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if got != "draft-from-source-task" {
		t.Fatalf("protocolVideoDraftTaskID() = %q", got)
	}
}
