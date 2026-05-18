package search

import (
	"playlist-search/backend/internal/domain"
	"strings"
)

type InMemorySearch struct{}

func NewInMemorySearch() *InMemorySearch {
	return &InMemorySearch{}
}

func (s *InMemorySearch) Search(videos []domain.Video, term string) []domain.Video {
	q := strings.TrimSpace(strings.ToLower(term))
	if q == "" {
		return videos
	}

	res := make([]domain.Video, 0)
	for _, v := range videos {
		t := strings.ToLower(v.Title)
		d := strings.ToLower(v.Description)
		if strings.Contains(t, q) || strings.Contains(d, q) {
			res = append(res, v)
		}
	}
	return res
}
