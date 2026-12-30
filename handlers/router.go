package handlers

import (
	"github.com/go-chi/chi/v5"
	"github.com/vatut007/short_link_go/middleware"
)

func NewRouter() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.GzipMiddleware)
	r.Post("/", createShorten)
	r.Get("/{short_code}", getShorten)
	r.Route("/api", func(r chi.Router) {
		r.Post("/shorten", apiCreateShorten)
	})
	return r
}
