package storage

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type S3Storage struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	logger        *slog.Logger
}

func NewS3Storage(client *s3.Client, logger *slog.Logger) *S3Storage {
	return &S3Storage{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		logger:        logger,
	}
}

func (s *S3Storage) GetUploadURL(ctx context.Context, bucket, key string, uploadUrlExpiryTime time.Duration) (string, error) {
	req, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:  aws.String(bucket),
		Key:     aws.String(key),
		Expires: aws.Time(time.Now().Add(uploadUrlExpiryTime)),
	})
	return req.URL, err
}

func (s *S3Storage) PutObject(ctx context.Context, bucket, key string, body io.Reader, contentType string, expires *time.Time) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		Expires:     expires,
		ContentType: aws.String(contentType),
	})
	return err
}

func (s *S3Storage) GetDownloadURL(ctx context.Context, bucket, key string) (string, error) {
	req, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return req.URL, err
}

func (s *S3Storage) CheckObjectExistence(ctx context.Context, bucket, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) {
			if apiErr.ErrorCode() == "NotFound" {
				return false, nil
			}
		}
		return false, err
	}
	return true, nil
}

func (s *S3Storage) GetObject(ctx context.Context, bucket, key string) (io.Reader, error) {
	object, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		s.logger.Error("GetObject failed:", slog.String("key", key), slog.Any("error", err))
		return nil, err
	}

	if object == nil || object.Body == nil {
		return nil, err
	}

	return object.Body, nil
}

func (s *S3Storage) DeleteObject(ctx context.Context, bucket, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}
