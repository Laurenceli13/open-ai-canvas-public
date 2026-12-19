package handler

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
)

func TestTranscodeImageToJPEGSupportsWebP(t *testing.T) {
	const tinyWebP = "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"
	raw, err := base64.StdEncoding.DecodeString(tinyWebP)
	if err != nil {
		t.Fatal(err)
	}
	converted, err := transcodeImageToJPEG(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("WebP transcode failed: %v", err)
	}
	if len(converted) < 2 || converted[0] != 0xff || converted[1] != 0xd8 {
		t.Fatalf("converted image is not JPEG: %x", converted[:min(len(converted), 8)])
	}
}

func TestTranscodeImageToJPEGRejectsOversizedPixels(t *testing.T) {
	var raw bytes.Buffer
	if err := png.Encode(&raw, image.NewGray(image.Rect(0, 0, 4001, 4000))); err != nil {
		t.Fatal(err)
	}
	if _, err := transcodeImageToJPEG(&raw); err == nil {
		t.Fatal("oversized image was accepted")
	}
}
