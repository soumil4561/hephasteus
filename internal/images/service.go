package images

import (
	"context"
	"fmt"
)

type Service struct {
	repository *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repository: repo,
	}
}

func (svc *Service) GetSignedUrl(ctx context.Context, userId int, filename string) (string, error) {
	key := fmt.Sprintf("uploads/%v/%v", userId, filename)
	url, err := svc.repository.GetSignedUrl(ctx, key)
	if err != nil {
		//log error
		return "", ErrUploadingImage
	}
	return url, nil
}

func (svc *Service) UploadImage(ctx context.Context, userId uint, imageUrl string) error {

	//but lets say we have the url somehow
	image := &Image{
		UserId: userId,
	}

	err := svc.repository.UploadImage(ctx, image)
	if err != nil {
		//log the actual error
		return ErrUploadingImage
	}
	return nil
}
