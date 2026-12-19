package storage

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/s3blob"
)

type BlobStorage interface {
	Upload(ctx context.Context, filename string, file []byte) error
	GetPresignedUrl(ctx context.Context, filename string, expire time.Duration) (string, error)
	Delete(ctx context.Context, filename string) error
	Close() error
}

type S3BlobStorage struct {
	bucketName string
	endpoint   string

	mu     sync.Mutex
	bucket *blob.Bucket
}

func NewBlobStorage(bucket, endpoint string) BlobStorage {
	return &S3BlobStorage{
		bucketName: bucket,
		endpoint:   endpoint,
	}
}

func (b *S3BlobStorage) getBucket(ctx context.Context) (*blob.Bucket, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.bucket != nil {
		return b.bucket, nil
	}

	if b.bucketName == "" {
		return nil, errors.New("storage: AWS_BUCKET is not configured")
	}

	bucketURL := fmt.Sprintf("s3://%s", b.bucketName)
	if b.endpoint != "" {
		bucketURL += "?endpoint=" + url.QueryEscape(b.endpoint)
	}

	opened, err := blob.OpenBucket(ctx, bucketURL)
	if err != nil {
		return nil, err
	}

	b.bucket = opened
	return b.bucket, nil
}

func (b *S3BlobStorage) Upload(ctx context.Context, filename string, file []byte) error {
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return err
	}

	return bucket.WriteAll(ctx, filename, file, nil)
}

func (b *S3BlobStorage) GetPresignedUrl(ctx context.Context, filename string, expire time.Duration) (string, error) {
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return "", err
	}

	return bucket.SignedURL(ctx, filename, &blob.SignedURLOptions{
		Method: "GET",
		Expiry: expire,
	})
}

func (b *S3BlobStorage) Delete(ctx context.Context, filename string) error {
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return err
	}

	return bucket.Delete(ctx, filename)
}

func (b *S3BlobStorage) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.bucket == nil {
		return nil
	}

	err := b.bucket.Close()
	b.bucket = nil
	return err
}
