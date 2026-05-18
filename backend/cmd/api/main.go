package main

import (
	"log"
	"playlist-search/backend/internal/adapters/http"
	"playlist-search/backend/internal/adapters/search"
	"playlist-search/backend/internal/adapters/storage"
	"playlist-search/backend/internal/adapters/youtube"
	"playlist-search/backend/internal/application"
	"playlist-search/backend/internal/platform"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := platform.LoadConfig()

	tokenStore := storage.NewMemoryTokenStore()
	videoIndex := storage.NewMemoryVideoIndex()
	yt := youtube.NewClient()
	searchEngine := search.NewInMemorySearch()

	authSvc := application.NewAuthService(tokenStore)
	playlistSvc := application.NewPlaylistService(yt, videoIndex)
	searchSvc := application.NewSearchService(searchEngine, videoIndex)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	h := http.NewHandler(authSvc, playlistSvc, searchSvc, cfg)
	h.Register(r)

	log.Printf("api listening on %s", cfg.Addr())
	if err := r.Run(cfg.Addr()); err != nil {
		log.Fatal(err)
	}
}
