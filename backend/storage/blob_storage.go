package storage

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gocloud.dev/blob"
	_ "gocloud.dev/blob/s3blob" // Pastikan Anda mengimpor package s3blob
)

type BlobStorage interface {
	Upload(filename string, file []byte) error
	GetPresignedUrl(filename string, expire time.Duration) (string, error)
	Delete(filename string) error
}

func NewBlobStorage() BlobStorage {
	return &BlobStorageImpl{}
}

type BlobStorageImpl struct{}

func (b *BlobStorageImpl) getBucket(ctx context.Context) (*blob.Bucket, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	bucket := os.Getenv("AWS_BUCKET")
	endpoint := os.Getenv("AWS_ENDPOINT")
	bucketURL := "s3://" + bucket + "?endpoint=" + endpoint

	return blob.OpenBucket(ctx, bucketURL)
}

func (b *BlobStorageImpl) Upload(filename string, file []byte) error {
	ctx := context.Background()
	bucket, err := b.getBucket(ctx)
	if err != nil {
		return err
	}
	defer bucket.Close()

	err = bucket.WriteAll(ctx, filename, file, nil)
	if err != nil {
		return err
	}

	return nil
}

func (b *BlobStorageImpl) GetPresignedUrl(filename string, expire time.Duration) (string, error) {
	var url string
	bucket, err := b.getBucket(context.TODO()) // tipe data bucket adalah *blob.Bucket
	if err != nil {
		return url, err
	}
	defer bucket.Close()

	url, err = bucket.SignedURL(context.TODO(), filename, &blob.SignedURLOptions{
		Method: "GET",
		Expiry: expire,
	})

	if err != nil {
		return url, err
	}

	return url, nil
}

func (b *BlobStorageImpl) Delete(filename string) error {
	bucket, err := b.getBucket(context.TODO())
	if err != nil {
		return err
	}
	defer bucket.Close()
	return bucket.Delete(context.TODO(), filename)
}
