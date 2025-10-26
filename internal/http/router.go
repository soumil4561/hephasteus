package http

import (
	"image-processor/internal/auth"
	"image-processor/internal/user"

	"github.com/go-chi/chi/v5"
)

func ApiRouter(api chi.Router) {
	api.Route("/auth", auth.AuthHandler)
	api.Route("/user", user.UserHandler)
}
