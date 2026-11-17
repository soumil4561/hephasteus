package images

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (repo *Repository) GetImage(ctx context.Context, imageId string) (Image, error) {
	return gorm.G[Image](repo.db).Where("id=?", imageId).First(ctx)
}

func (repo *Repository) GetUserImages(ctx context.Context, images *[]ImageMeta, userId int, limit, offset int) (int64, error) {
	// 1. Fetch the paginated records
	result := repo.db.
		WithContext(ctx).
		Model(&Image{}).
		Select("id, key, created_at").
		Where("user_id=? AND status=?", userId, "COMPLETED").
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Scan(images)

	if result.Error != nil {
		return 0, result.Error
	}

	// 2. Fetch the total count of matching records for pagination metadata
	var imageCount int64
	countResult := repo.db.
		WithContext(ctx).
		Model(&Image{}).
		Where("user_id=? AND status=?", userId, "COMPLETED").
		Count(&imageCount)

	if countResult.Error != nil {
		return 0, countResult.Error
	}

	return imageCount, nil
}

func (repo *Repository) UploadImage(ctx context.Context, image *Image) error {
	return gorm.G[Image](repo.db).Create(ctx, image)
}

func (repo *Repository) DeleteImage(ctx context.Context, imageId string) error {
	_, err := gorm.G[Image](repo.db).Where("id=?", imageId).Delete(ctx)
	return err
}

func (repo *Repository) UpdateImage(ctx context.Context, imageId string, image Image) error {
	_, err := gorm.G[Image](repo.db).Where("id=?", imageId).Updates(ctx, image)
	return err
}
