package storage_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"krakit-backend/internal/platform/storage"
)

func TestS3BlobStorageUnconfiguredBucketReturnsError(t *testing.T) {
	s := storage.NewBlobStorage(storage.Config{})
	defer s.Close()

	if err := s.Upload(context.Background(), "test.txt", []byte("hi")); err == nil {
		t.Fatal("expected error when AWS_BUCKET is empty")
	}
	if _, err := s.GetPresignedUrl(context.Background(), "test.txt", time.Minute); err == nil {
		t.Fatal("expected error when AWS_BUCKET is empty")
	}
	if err := s.Delete(context.Background(), "test.txt"); err == nil {
		t.Fatal("expected error when AWS_BUCKET is empty")
	}
}

func TestS3ConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     storage.Config
		wantErr bool
	}{
		{
			name: "valid minimal bucket",
			cfg: storage.Config{
				Bucket: "media-bucket",
			},
			wantErr: false,
		},
		{
			name: "valid full S3 compatible config",
			cfg: storage.Config{
				Bucket:          "media-bucket",
				Region:          "auto",
				AccessKeyID:     "test-access",
				SecretAccessKey: "test-secret",
				Endpoint:        "http://minio:9000",
				PublicEndpoint:  "https://s3.example.com",
				UsePathStyle:    true,
			},
			wantErr: false,
		},
		{
			name: "missing secret key when access key set",
			cfg: storage.Config{
				Bucket:      "media-bucket",
				AccessKeyID: "only-access",
			},
			wantErr: true,
		},
		{
			name: "missing access key when secret key set",
			cfg: storage.Config{
				Bucket:          "media-bucket",
				SecretAccessKey: "only-secret",
			},
			wantErr: true,
		},
		{
			name: "invalid endpoint without scheme",
			cfg: storage.Config{
				Bucket:   "media-bucket",
				Endpoint: "localhost:9000",
			},
			wantErr: true,
		},
		{
			name: "invalid public endpoint without scheme",
			cfg: storage.Config{
				Bucket:         "media-bucket",
				PublicEndpoint: "s3.example.com",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestS3BlobStorageInputValidation(t *testing.T) {
	s := storage.NewBlobStorage(storage.Config{
		Bucket:          "media-bucket",
		Region:          "us-east-1",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
	})
	defer s.Close()

	if err := s.Upload(context.Background(), "   ", []byte("hi")); err == nil {
		t.Fatal("expected error for empty filename on Upload")
	}
	if err := s.Delete(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty filename on Delete")
	}
	if _, err := s.GetPresignedUrl(context.Background(), "", time.Minute); err == nil {
		t.Fatal("expected error for empty filename on GetPresignedUrl")
	}
	if _, err := s.GetPresignedUrl(context.Background(), "file.png", 0); err == nil {
		t.Fatal("expected error for non-positive expiry on GetPresignedUrl")
	}
}

func TestS3BlobStorageUploadDeleteAndPresign(t *testing.T) {
	var (
		gotMethod      string
		gotPath        string
		gotContentType string
		gotBody        []byte
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		gotBody = body

		switch r.Method {
		case http.MethodPut:
			w.Header().Set("ETag", `"mock-etag"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	s := storage.NewBlobStorage(storage.Config{
		Bucket:          "krakit-media",
		Region:          "ap-southeast-1",
		AccessKeyID:     "test-access-key",
		SecretAccessKey: "test-secret-key",
		Endpoint:        srv.URL,
		PublicEndpoint:  "https://cdn-s3.example.com",
		UsePathStyle:    true,
	})
	defer s.Close()

	payload := []byte("fake-png-bytes")
	if err := s.Upload(context.Background(), "thumbnail/demo.png", payload); err != nil {
		t.Fatalf("Upload failed: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Fatalf("expected PUT, got %s", gotMethod)
	}
	if gotPath != "/krakit-media/thumbnail/demo.png" {
		t.Fatalf("expected path-style /krakit-media/thumbnail/demo.png, got %s", gotPath)
	}
	if !strings.HasPrefix(gotContentType, "image/png") {
		t.Fatalf("expected image/png Content-Type, got %q", gotContentType)
	}
	if string(gotBody) != string(payload) {
		t.Fatalf("expected body %q, got %q", string(payload), string(gotBody))
	}

	presigned, err := s.GetPresignedUrl(context.Background(), "thumbnail/demo.png", 5*time.Minute)
	if err != nil {
		t.Fatalf("GetPresignedUrl failed: %v", err)
	}
	parsed, err := url.Parse(presigned)
	if err != nil {
		t.Fatalf("invalid presigned URL %q: %v", presigned, err)
	}
	if parsed.Scheme != "https" || parsed.Host != "cdn-s3.example.com" {
		t.Fatalf("expected presigned URL to use PublicEndpoint https://cdn-s3.example.com, got %s://%s", parsed.Scheme, parsed.Host)
	}
	if parsed.Path != "/krakit-media/thumbnail/demo.png" {
		t.Fatalf("expected path /krakit-media/thumbnail/demo.png, got %s", parsed.Path)
	}
	q := parsed.Query()
	if q.Get("X-Amz-Signature") == "" {
		t.Fatalf("expected X-Amz-Signature in presigned URL: %s", presigned)
	}
	if q.Get("X-Amz-Expires") != "300" {
		t.Fatalf("expected X-Amz-Expires=300, got %q", q.Get("X-Amz-Expires"))
	}

	if err := s.Delete(context.Background(), "thumbnail/demo.png"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Fatalf("expected DELETE, got %s", gotMethod)
	}
	if gotPath != "/krakit-media/thumbnail/demo.png" {
		t.Fatalf("expected path /krakit-media/thumbnail/demo.png, got %s", gotPath)
	}
}
