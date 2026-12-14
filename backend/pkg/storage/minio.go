package storage

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIO struct {
	client *minio.Client
	bucket string
}

func NewMinIO(
	ctx context.Context,
	endpoint, accessKey, secretKey, bucket string,
	useSSL bool,	
) (*MinIO, error) {
	if strings.TrimSpace(endpoint) == "" {
		return nil, fmt.Errorf("minio endpoint is required")
	}

	if strings.TrimSpace(accessKey) == "" || strings.TrimSpace(secretKey) == "" {
		return nil, fmt.Errorf("minio credentials are required")
	}

	if strings.TrimSpace(bucket) == "" {
		return nil, fmt.Errorf("minio bucket is required")
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	storage := &MinIO{
		client: client,
		bucket: bucket,
	}

	if err := storage.ensureBucket(ctx); err != nil {
		return nil, err
	}

	return storage, nil
}

func (m *MinIO) ensureBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return fmt.Errorf("check minio bucket: %w", err)
	}

	if exists {
		return nil
	}

	if err := m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("create minio bucket: %w", err)
	}

	return nil
}

func (m *MinIO) Upload(
	ctx context.Context,
	objectKey string,
	reader io.Reader,
	size int64,
	contentType string,
) error {
	if strings.TrimSpace(objectKey) == "" {
		return fmt.Errorf("object key is required")
	}

	if reader == nil {
		return fmt.Errorf("file reader is required")
	}

	if size <= 0 {
		return fmt.Errorf("file size must be greater than zero")
	}

	if strings.TrimSpace(contentType) == "" {
		return fmt.Errorf("content type is required")
	}

	_, err := m.client.PutObject(
		ctx,
		m.bucket,
		objectKey,
		reader,
		size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)

	if err != nil {
		return fmt.Errorf("upload object to minio: %w", err)
	}

	return nil
}

// returns a temporary download link for the object.
func (m *MinIO) URL(
	ctx context.Context,
	objectKey string,
	ttl time.Duration,
) (string, error) {
	if strings.TrimSpace(objectKey) == "" {
		return "", fmt.Errorf("object key is required")
	}

	u, err := m.client.PresignedGetObject(ctx, m.bucket, objectKey, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("presign minio object: %w", err)
	}

	return u.String(), nil
}

func (m *MinIO) Delete(ctx context.Context, objectKey string) error {
	if strings.TrimSpace(objectKey) == "" {
		return fmt.Errorf("object key is required")
	}

	err := m.client.RemoveObject(
		ctx,
		m.bucket,
		objectKey,
		minio.RemoveObjectOptions{},
	)

	if err != nil {
		return fmt.Errorf("delete object from minio: %w", err)
	}

	return nil
}
