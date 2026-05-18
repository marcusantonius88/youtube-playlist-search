package ports

import "playlist-search/backend/internal/domain"

type YouTubeRepository interface {
	GetPlaylists(token string) ([]domain.Playlist, error)
	GetPlaylistVideos(token, playlistID, playlistName string) ([]domain.Video, error)
}

type TokenStore interface {
	Save(sessionID string, token string)
	Get(sessionID string) (string, bool)
	Delete(sessionID string)
}

type VideoIndex interface {
	Put(sessionID string, videos []domain.Video)
	Get(sessionID string) []domain.Video
	Clear(sessionID string)
}
