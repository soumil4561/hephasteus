package images

import (
	"hephaestus/internal/utils"
	"net/http"
)

var (
	ErrUploadingImage = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "IMAGE_UPLOAD_ERROR",
		Message:    "error uploading image",
	}
)
