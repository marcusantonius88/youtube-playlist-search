package storage

import (
	"playlist-search/backend/internal/domain"
	"sync"
)

type MemoryVideoIndex struct {
	mu    sync.RWMutex
	index map[string][]domain.Video
}

func NewMemoryVideoIndex() *MemoryVideoIndex {
	return &MemoryVideoIndex{index: map[string][]domain.Video{}}
}

func (s *MemoryVideoIndex) Put(sessionID string, videos []domain.Video) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.index[sessionID] = videos
}

func (s *MemoryVideoIndex) Get(sessionID string) []domain.Video {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v := s.index[sessionID]
	copied := make([]domain.Video, len(v))
	copy(copied, v)
	return copied
}

func (s *MemoryVideoIndex) Clear(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.index, sessionID)
}
