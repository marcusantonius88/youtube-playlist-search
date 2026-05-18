package ports

import "playlist-search/backend/internal/domain"

type SearchEngine interface {
	Search(videos []domain.Video, term string) []domain.Video
}
