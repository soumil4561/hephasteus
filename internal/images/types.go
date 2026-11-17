package images

import (
	"time"

	"github.com/google/uuid"
)

type UploadStatusRequest struct {
	FileId string `json:"file_id" validate:"required,uuid"`
	Status bool   `json:"status"`
}

type ImageResponseDTO struct {
	Id        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type FetchUserImagesResponse struct {
	Images *[]ImageResponseDTO `json:"images"`
}

type GetSignedUrlResponse struct {
	FileId    string `json:"file_id"`
	SignedUrl string `json:"signed_url"`
}
