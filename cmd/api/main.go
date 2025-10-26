package main

import (
	"log"
	stdhttp "net/http"

	"image-processor/internal/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const PORT string = ":8080"

func main() {
	log.Println("Application starting")
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Route("/api", http.ApiRouter)
	log.Fatal(stdhttp.ListenAndServe(PORT, router))
}
