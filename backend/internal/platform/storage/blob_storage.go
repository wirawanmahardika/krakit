package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const DefaultRegion = "us-east-1"

type BlobStorage interface {
	Upload(ctx context.Context, filename string, file []byte) error
	GetPresignedUrl(ctx context.Context, filename string, expire time.Duration) (string, error)
	Delete(ctx context.Context, filename string) error
	Close() error
}

// Config holds configuration for S3 and S3-compatible object storage
// (AWS S3, MinIO, Cloudflare R2, DigitalOcean Spaces, Garage, etc.).
type Config struct {
	Bucket          string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Endpoint        string
	PublicEndpoint  string
	UsePathStyle    bool
}

func (c Config) normalized() Config {
	c.Bucket = strings.TrimSpace(c.Bucket)
	c.Region = strings.TrimSpace(c.Region)
	if c.Region == "" {
		c.Region = DefaultRegion
	}
	c.AccessKeyID = strings.TrimSpace(c.AccessKeyID)
	c.SecretAccessKey = strings.TrimSpace(c.SecretAccessKey)
	c.SessionToken = strings.TrimSpace(c.SessionToken)
	c.Endpoint = strings.TrimSpace(c.Endpoint)
	c.PublicEndpoint = strings.TrimSpace(c.PublicEndpoint)
	return c
}

// ValidateCredentialsAndEndpoints validates optional S3 fields without requiring AWS_BUCKET to be set.
func (c Config) ValidateCredentialsAndEndpoints() error {
	norm := c.normalized()

	hasAccessKey := norm.AccessKeyID != ""
	hasSecretKey := norm.SecretAccessKey != ""
	if hasAccessKey != hasSecretKey {
		return errors.New("storage: AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY must both be set")
	}

	if norm.Endpoint != "" {
		if err := validateEndpointURL("AWS_ENDPOINT", norm.Endpoint); err != nil {
			return err
		}
	}

	if norm.PublicEndpoint != "" {
		if err := validateEndpointURL("AWS_PUBLIC_ENDPOINT", norm.PublicEndpoint); err != nil {
			return err
		}
	}

	return nil
}

// Validate ensures the S3 configuration is complete and valid for performing storage operations.
func (c Config) Validate() error {
	norm := c.normalized()
	if norm.Bucket == "" {
		return errors.New("storage: AWS_BUCKET is not configured")
	}
	return norm.ValidateCredentialsAndEndpoints()
}

func validateEndpointURL(envName, raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("storage: %s must be a valid http:// or https:// URL", envName)
	}
	return nil
}

type S3BlobStorage struct {
	cfg Config

	mu            sync.RWMutex
	client        *s3.Client
	presignClient *s3.PresignClient
}

func NewBlobStorage(cfg Config) BlobStorage {
	return &S3BlobStorage{
		cfg: cfg.normalized(),
	}
}

func (b *S3BlobStorage) ensureClients(ctx context.Context) (*s3.Client, *s3.PresignClient, error) {
	b.mu.RLock()
	if b.client != nil && b.presignClient != nil {
		client, presignClient := b.client, b.presignClient
		b.mu.RUnlock()
		return client, presignClient, nil
	}
	b.mu.RUnlock()

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.client != nil && b.presignClient != nil {
		return b.client, b.presignClient, nil
	}

	if err := b.cfg.Validate(); err != nil {
		return nil, nil, err
	}

	loadOpts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(b.cfg.Region),
	}
	if b.cfg.AccessKeyID != "" && b.cfg.SecretAccessKey != "" {
		loadOpts = append(loadOpts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				b.cfg.AccessKeyID,
				b.cfg.SecretAccessKey,
				b.cfg.SessionToken,
			),
		))
	}

	initCtx := context.WithoutCancel(ctx)
	awsCfg, err := awsconfig.LoadDefaultConfig(initCtx, loadOpts...)
	if err != nil {
		return nil, nil, fmt.Errorf("storage: failed to load AWS config: %w", err)
	}

	newS3Client := func(endpoint string) *s3.Client {
		return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			if endpoint != "" {
				o.BaseEndpoint = aws.String(endpoint)
			}
			o.UsePathStyle = b.cfg.UsePathStyle
			// Use WhenRequired checksums for compatibility with S3-compatible providers
			// (MinIO, Cloudflare R2, Backblaze B2, Garage, DigitalOcean Spaces).
			o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
			o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		})
	}

	client := newS3Client(b.cfg.Endpoint)

	presignBase := client
	if b.cfg.PublicEndpoint != "" && b.cfg.PublicEndpoint != b.cfg.Endpoint {
		presignBase = newS3Client(b.cfg.PublicEndpoint)
	}
	presignClient := s3.NewPresignClient(presignBase)

	b.client = client
	b.presignClient = presignClient
	return b.client, b.presignClient, nil
}

func (b *S3BlobStorage) Upload(ctx context.Context, filename string, file []byte) error {
	key := strings.TrimSpace(filename)
	if key == "" {
		return errors.New("storage: filename must not be empty")
	}

	client, _, err := b.ensureClients(ctx)
	if err != nil {
		return err
	}

	contentType := detectContentType(key, file)
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(b.cfg.Bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(file),
		ContentLength: aws.Int64(int64(len(file))),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("storage: upload %q failed: %w", key, err)
	}

	return nil
}

func (b *S3BlobStorage) GetPresignedUrl(ctx context.Context, filename string, expire time.Duration) (string, error) {
	key := strings.TrimSpace(filename)
	if key == "" {
		return "", errors.New("storage: filename must not be empty")
	}
	if expire <= 0 {
		return "", errors.New("storage: presigned URL expiry must be positive")
	}

	_, presignClient, err := b.ensureClients(ctx)
	if err != nil {
		return "", err
	}

	req, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(b.cfg.Bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expire))
	if err != nil {
		return "", fmt.Errorf("storage: presign %q failed: %w", key, err)
	}

	return req.URL, nil
}

func (b *S3BlobStorage) Delete(ctx context.Context, filename string) error {
	key := strings.TrimSpace(filename)
	if key == "" {
		return errors.New("storage: filename must not be empty")
	}

	client, _, err := b.ensureClients(ctx)
	if err != nil {
		return err
	}

	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(b.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("storage: delete %q failed: %w", key, err)
	}

	return nil
}

func (b *S3BlobStorage) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.client = nil
	b.presignClient = nil
	return nil
}

func detectContentType(filename string, data []byte) string {
	if ext := filepath.Ext(filename); ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ct
		}
	}
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}
