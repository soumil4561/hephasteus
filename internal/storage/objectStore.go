package storage

import (
	"context"
	"io"
	"time"
)

type ObjectStorage interface {
	GetUploadURL(ctx context.Context, bucket, key string) (string, error)
	PutObject(ctx context.Context, bucket, key string, body io.Reader, expires *time.Time) error
	GetObject(ctx context.Context, bucket, key string) (io.Reader, error)
	GetDownloadURL(ctx context.Context, bucket, key string) (string, error)
	CheckObjectExistence(ctx context.Context, bucket, key string) (bool, error)
}
