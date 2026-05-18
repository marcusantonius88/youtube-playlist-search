package application

import (
	"playlist-search/backend/internal/domain"
	"playlist-search/backend/internal/ports"
)

type SearchService struct {
	engine ports.SearchEngine
	index  ports.VideoIndex
}

func NewSearchService(engine ports.SearchEngine, index ports.VideoIndex) *SearchService {
	return &SearchService{engine: engine, index: index}
}

func (s *SearchService) Search(sessionID, query string) []domain.Video {
	videos := s.index.Get(sessionID)
	return s.engine.Search(videos, query)
}
