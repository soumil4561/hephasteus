package images

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"gorm.io/gorm"
)

type Repository struct {
	db     *gorm.DB
	s3     *s3.Client
	bucket string
}

func NewRepository(db *gorm.DB, s3 *s3.Client, bucket string) *Repository {
	return &Repository{db: db, s3: s3, bucket: bucket}
}

func (repo *Repository) GetImage(ctx context.Context, imageId int) (Image, error) {
	return gorm.G[Image](repo.db).Where("id=?", imageId).First(ctx)
}

func (repo *Repository) GetUserImages(ctx context.Context, userId int, images *[]Image) error {
	result := repo.db.Select("id", "url", "created_at").Find(images)
	return result.Error
}

func (repo *Repository) UploadImage(ctx context.Context, image *Image) error {
	return gorm.G[Image](repo.db).Create(ctx, image)
}

func (repo *Repository) DeleteImage(ctx context.Context, imageId int) error {
	_, err := gorm.G[Image](repo.db).Where("id=?", imageId).Delete(ctx)
	return err
}

func (repo *Repository) GetSignedUrl(ctx context.Context, key string) (string, error) {
	presignClient := s3.NewPresignClient(repo.s3)
	req, err := presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(repo.bucket),
		Key:         aws.String(key),
		ContentType: aws.String("image/jpeg"),
	})
	return req.URL, err
}
