package application

import (
	"playlist-search/backend/internal/domain"
	"playlist-search/backend/internal/ports"
)

type PlaylistService struct {
	youtube ports.YouTubeRepository
	index   ports.VideoIndex
}

func NewPlaylistService(youtube ports.YouTubeRepository, index ports.VideoIndex) *PlaylistService {
	return &PlaylistService{youtube: youtube, index: index}
}

func (s *PlaylistService) GetPlaylists(token string) ([]domain.Playlist, error) {
	return s.youtube.GetPlaylists(token)
}

func (s *PlaylistService) EnsureIndexed(sessionID, token string) error {
	existing := s.index.Get(sessionID)
	if len(existing) > 0 {
		return nil
	}

	playlists, err := s.youtube.GetPlaylists(token)
	if err != nil {
		return err
	}

	all := make([]domain.Video, 0)
	for _, p := range playlists {
		videos, err := s.youtube.GetPlaylistVideos(token, p.ID, p.Title)
		if err != nil {
			return err
		}
		all = append(all, videos...)
	}
	s.index.Put(sessionID, all)
	return nil
}

func (s *PlaylistService) GetPlaylistVideos(sessionID, token, playlistID, playlistName string) ([]domain.Video, error) {
	videos, err := s.youtube.GetPlaylistVideos(token, playlistID, playlistName)
	if err != nil {
		return nil, err
	}

	existing := s.index.Get(sessionID)
	merged := mergeVideos(existing, videos)
	s.index.Put(sessionID, merged)

	return videos, nil
}

func mergeVideos(existing, incoming []domain.Video) []domain.Video {
	byID := make(map[string]domain.Video, len(existing)+len(incoming))
	for _, v := range existing {
		byID[v.ID+"_"+v.PlaylistID] = v
	}
	for _, v := range incoming {
		byID[v.ID+"_"+v.PlaylistID] = v
	}

	result := make([]domain.Video, 0, len(byID))
	for _, v := range byID {
		result = append(result, v)
	}
	return result
}
