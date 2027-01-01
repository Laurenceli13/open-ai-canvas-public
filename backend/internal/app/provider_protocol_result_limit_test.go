package app

import (
	"context"
	"testing"

	"yingce/backend/internal/protocol"
)

func TestLimitDeclarativeProtocolImageResults(t *testing.T) {
	images := func(count int) []protocol.MediaReference {
		result := make([]protocol.MediaReference, count)
		for index := range result {
			result[index] = protocol.MediaReference{DataURL: "data:image/png;base64,aW1n"}
		}
		return result
	}
	tests := []struct {
		name      string
		adapterID string
		request   protocol.GenerationRequest
		count     int
		want      int
	}{
		{name: "single image drops upstream extra", adapterID: "chatgpt2api-image", request: protocol.GenerationRequest{Capability: protocol.CapabilityImage, ImageCount: 1}, count: 2, want: 1},
		{name: "multiple images keep requested count", adapterID: "chatgpt2api-image", request: protocol.GenerationRequest{Capability: protocol.CapabilityImage, ImageCount: 2}, count: 4, want: 2},
		{name: "omitted count defaults to one", adapterID: "chatgpt2api-image", request: protocol.GenerationRequest{Capability: protocol.CapabilityImage}, count: 2, want: 1},
		{name: "other protocol keeps its results", adapterID: "midjourney", request: protocol.GenerationRequest{Capability: protocol.CapabilityImage, ImageCount: 1}, count: 4, want: 4},
		{name: "layered generation keeps layers", adapterID: "chatgpt2api-image", request: protocol.GenerationRequest{Capability: protocol.CapabilityImage, ImageCount: 1, Operation: ImageOperationLayeredGeneration}, count: 3, want: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			adapter := protocol.UnavailableAdapter{Info: protocol.Metadata{ID: test.adapterID}}
			result := &protocol.Result{Images: images(test.count)}
			limitDeclarativeProtocolImageResults(adapter, test.request, result)
			if len(result.Images) != test.want {
				t.Fatalf("images=%d, want %d", len(result.Images), test.want)
			}
		})
	}
}

func TestFinishProtocolAdapterResultCapsChatGPT2APIImage(t *testing.T) {
	adapter := protocol.UnavailableAdapter{Info: protocol.Metadata{ID: "chatgpt2api-image"}}
	request := protocol.GenerationRequest{Capability: protocol.CapabilityImage, ImageCount: 1}
	result := &protocol.Result{Images: []protocol.MediaReference{
		{DataURL: "data:image/png;base64,aW1nMQ=="},
		{DataURL: "data:image/png;base64,aW1nMg=="},
	}}
	output, err := finishProtocolAdapterResult(context.Background(), canvasGenerationInput{Mode: "image"}, adapter, request, "", result, videoPollPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	items, ok := output["images"].([]interface{})
	if !ok || len(items) != 1 || len(result.Images) != 1 {
		t.Fatalf("output=%#v result=%#v", output, result)
	}
}
