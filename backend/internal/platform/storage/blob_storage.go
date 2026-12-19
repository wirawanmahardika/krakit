package storage

import (
	"context"
	"time"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/s3blob"
)

type BlobStorage interface {
	Upload(filename string, file []byte) error
	GetPresignedUrl(filename string, expire time.Duration) (string, error)
	Delete(filename string) error
}

type S3BlobStorage struct {
	bucket   string
	endpoint string
}

func NewBlobStorage(bucket, endpoint string) BlobStorage {
	return &S3BlobStorage{
		bucket:   bucket,
		endpoint: endpoint,
	}
}

func (b *S3BlobStorage) getBucket(ctx context.Context) (*blob.Bucket, error) {
	bucketURL := "s3://" + b.bucket + "?endpoint=" + b.endpoint
	return blob.OpenBucket(ctx, bucketURL)
}

func (b *S3BlobStorage) Upload(filename string, file []byte) error {
	ctx := context.Background()
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return err
	}
	defer bucket.Close()

	return bucket.WriteAll(ctx, filename, file, nil)
}

func (b *S3BlobStorage) GetPresignedUrl(filename string, expire time.Duration) (string, error) {
	ctx := context.Background()
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return "", err
	}
	defer bucket.Close()

	return bucket.SignedURL(ctx, filename, &blob.SignedURLOptions{
		Method: "GET",
		Expiry: expire,
	})
}

func (b *S3BlobStorage) Delete(filename string) error {
	ctx := context.Background()
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return err
	}
	defer bucket.Close()

	return bucket.Delete(ctx, filename)
}
