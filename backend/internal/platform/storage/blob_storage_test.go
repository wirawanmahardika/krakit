package storage_test

import (
	"context"
	"testing"

	"krakit-backend/internal/platform/storage"
)

func TestS3BlobStorageUnconfiguredBucketReturnsError(t *testing.T) {
	s := storage.NewBlobStorage("", "")
	defer s.Close()

	if err := s.Upload(context.Background(), "test.txt", []byte("hi")); err == nil {
		t.Fatal("expected error when AWS_BUCKET is empty")
	}
}
