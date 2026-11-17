package images

import (
	"bytes"
	"context"
	"fmt"
	"hephaestus/internal/storage"
	"hephaestus/internal/transforms"
	"hephaestus/internal/utils"
	"image"
	"io"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	uploadBucket    string
	processedBucket string
	repository      *Repository
	storageSvc      storage.ObjectStorage
	transformer     *transforms.Transformer
}

type ImageMeta struct {
	Id        uuid.UUID
	Key       string
	CreatedAt time.Time
}

func NewService(uploadBucket, processedBucket string, repo *Repository, storageSvc storage.ObjectStorage, transformer *transforms.Transformer) *Service {
	return &Service{
		uploadBucket:    uploadBucket,
		processedBucket: processedBucket,
		repository:      repo,
		storageSvc:      storageSvc,
		transformer:     transformer,
	}
}

func (svc *Service) GetSignedUrl(ctx context.Context, userId int) (string, string, error) {
	fileId := uuid.New()
	key := fmt.Sprintf("%v/%v", userId, fileId.String())
	url, err := svc.storageSvc.GetUploadURL(ctx, svc.uploadBucket, key)
	if err != nil {
		fmt.Print(err.Error())
		return fileId.String(), "", ErrUploadingImage
	}

	imageObj := &Image{
		Id:     fileId,
		Key:    key,
		UserId: uint(userId),
	}
	err = svc.repository.UploadImage(ctx, imageObj)
	if err != nil {
		fmt.Print(err.Error())
		return fileId.String(), "", ErrUploadingImage
	}

	return fileId.String(), url, nil
}

func (svc *Service) UpdateImageUploadStatus(ctx context.Context, userId int, fileId string, status bool) error {
	// check file ownership
	_, err := svc.checkImageOwnership(ctx, uint(userId), fileId)
	if err != nil {
		return err
	}
	if status {
		image := Image{
			Status: "COMPLETED",
		}
		return svc.repository.UpdateImage(ctx, fileId, image)
	} else {
		//delete the image
		return svc.repository.DeleteImage(ctx, fileId)
	}
}

func (svc *Service) FetchUserImages(ctx context.Context, userId int, page, limit int, images *[]ImageResponseDTO) (int64, error) {
	offset := (page - 1) * limit
	imageMeta := &[]ImageMeta{}
	totalRecords, err := svc.repository.GetUserImages(ctx, imageMeta, userId, limit, offset)
	if err != nil {
		return 0, ErrFetchingImages
	}

	for _, img := range *imageMeta {
		url, err := svc.storageSvc.GetDownloadURL(ctx, svc.uploadBucket, img.Key)
		if err != nil {
			continue
		}
		*images = append(*images, ImageResponseDTO{
			Id:        img.Id,
			URL:       url,
			CreatedAt: img.CreatedAt,
		})
	}

	return totalRecords, err
}

func (svc *Service) UploadImage(ctx context.Context, userId uint, image io.ReadCloser) error {
	//but lets say we have the url somehow
	// image := &Image{
	// 	UserId: userId,
	// }
	data, _ := io.ReadAll(image)
	body := bytes.NewReader(data)
	fileId := uuid.New()
	key := fmt.Sprintf("%v/%v", userId, fileId.String())
	//first put image in s3
	err := svc.storageSvc.PutObject(ctx, svc.uploadBucket, key, body, nil)
	if err != nil {
		//log the actual error
		fmt.Print(err.Error())
		return ErrUploadingImage
	}

	imageObj := &Image{
		Id:     fileId,
		Key:    key,
		UserId: userId,
		Status: "COMPLETED",
	}

	err = svc.repository.UploadImage(ctx, imageObj)
	if err != nil {
		return ErrUploadingImage
	}
	return nil
}

func (svc *Service) checkImageOwnership(ctx context.Context, userId uint, fileId string) (*Image, error) {
	img, err := svc.repository.GetImage(ctx, fileId)
	if err != nil {
		return nil, ErrImageNotFound
	}
	if img.UserId != uint(userId) {
		return nil, ErrNotImageOwner
	}
	return &img, nil
}

func (svc *Service) PreviewImage(ctx context.Context, userId uint, imageId string, spec *transforms.TransformSpec) (string, error) {
	//1. compute hash
	hash := utils.HashString(spec.String())
	//2. search s3 for derived image
	key := fmt.Sprintf("%v/%v/%v", userId, imageId, hash)

	//perfect example for having a logger for logger.DEBUG
	// fmt.Println("SPEC STRING:", spec.String())
	// fmt.Println("HASH:", hash)

	_, err := svc.checkImageOwnership(ctx, userId, imageId)
	if err != nil {
		return "", err
	}

	ok, err := svc.storageSvc.CheckObjectExistence(ctx, svc.processedBucket, key)
	if ok {
		//3. generate the presign url and send back
		// fmt.Print("cache hit")
		return svc.storageSvc.GetDownloadURL(ctx, svc.processedBucket, key)
	}
	//4. get image from s3
	originalKey := fmt.Sprintf("%v/%v", userId, imageId)

	reader, err := svc.storageSvc.GetObject(ctx, svc.uploadBucket, originalKey)
	if err != nil {
		fmt.Print(err)
		return "", ErrGeneratingImagePreview
	}

	img, _, err := image.Decode(reader)
	if err != nil {
		fmt.Print(err)
		return "", ErrGeneratingImagePreview
	}

	//5. run the transformer
	if !spec.Empty() {
		img, err = svc.transformer.Start(img, spec)
		if err != nil {
			fmt.Print(err)
			return "", ErrGeneratingImagePreview
		}
	}
	body := svc.transformer.ConvertToReader(img, &transforms.FormatSpec{
		Format:  "png",
		Quality: 75,
	})

	expiry := time.Now().Add(20 * time.Second)
	err = svc.storageSvc.PutObject(ctx, svc.processedBucket, key, body, &expiry)
	if err != nil {
		fmt.Print(err)
		return "", ErrGeneratingImagePreview
	}
	//7. generate the presign url
	return svc.storageSvc.GetDownloadURL(ctx, svc.processedBucket, key)
}

func (svc *Service) DeleteImage(ctx context.Context, userId uint, imageId string) error {
	_, err := svc.checkImageOwnership(ctx, userId, imageId)
	if err != nil {
		return err
	}
	return svc.repository.DeleteImage(ctx, imageId)
}

func (svc *Service) GetImage(ctx context.Context, userId uint, imageId string) (*ImageResponseDTO, error) {
	img, err := svc.checkImageOwnership(ctx, userId, imageId)
	if err != nil {
		return nil, err
	}
	url, err := svc.storageSvc.GetDownloadURL(ctx, svc.uploadBucket, img.Key)
	if err != nil {
		return nil, err
	}
	return &ImageResponseDTO{
		Id:        img.Id,
		URL:       url,
		CreatedAt: img.CreatedAt,
	}, nil
}
