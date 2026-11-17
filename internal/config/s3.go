package config

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Config struct {
	Endpoint                     string
	Region                       string
	AccessKeyId                  string
	SecretAccessKey              string
	UploadBucket                 string
	ProcessedBucket              string
	UploadUrlExpiryTimeInSeconds uint
}

func NewS3Client(cfg S3Config) *s3.Client {
	awsCfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				cfg.AccessKeyId,
				cfg.SecretAccessKey,
				"",
			),
		),
	)
	if err != nil {
		panic(err)
	}

	return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = true // required for MinIO
	})
}
