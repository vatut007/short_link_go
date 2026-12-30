package main

import (
	"log"
	"net/http"

	"github.com/vatut007/short_link_go/cmd/shortener/config"
	"github.com/vatut007/short_link_go/handlers"
	"github.com/vatut007/short_link_go/middleware"
)

func main() {
	config.ParseFlags()
	main_router := handlers.NewRouter()
	main_router.Use(middleware.GzipMiddleware)
	if err := http.ListenAndServe(config.ConfigApp.ServerAddress, main_router); err != nil {
		log.Fatal(err)
	}
}
