package request_test

import (
	"testing"

	"krakit-backend/internal/server/request"
)

func TestValidateFileBytesThumbnailAndVideo(t *testing.T) {
	pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	if f, err := request.ValidateFileBytes(pngMagic, "thumbnail", request.ThumbnailFileRules); err != nil {
		t.Fatalf("expected PNG to pass thumbnail validation, got %v", err)
	} else if f.Ext != ".png" || f.ContentType != "image/png" {
		t.Fatalf("unexpected PNG metadata: %+v", f)
	}

	htmlPayload := []byte("<!DOCTYPE html><html><body><script>alert(1)</script></body></html>")
	if _, err := request.ValidateFileBytes(htmlPayload, "thumbnail", request.ThumbnailFileRules); err == nil {
		t.Fatal("expected HTML payload to be rejected for thumbnail")
	}

	mp4Magic := []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}
	if f, err := request.ValidateFileBytes(mp4Magic, "video", request.VideoFileRules); err != nil {
		t.Fatalf("expected MP4 to pass video validation, got %v", err)
	} else if f.Ext != ".mp4" || f.ContentType != "video/mp4" {
		t.Fatalf("unexpected MP4 metadata: %+v", f)
	}

	if _, err := request.ValidateFileBytes(pngMagic, "video", request.VideoFileRules); err == nil {
		t.Fatal("expected PNG to be rejected for video")
	}

	tinyRules := request.FileRules{
		MaxBytes:     4,
		AllowedTypes: request.ThumbnailFileRules.AllowedTypes,
	}
	if _, err := request.ValidateFileBytes(pngMagic, "thumbnail", tinyRules); err == nil {
		t.Fatal("expected oversized payload to be rejected")
	}
}
