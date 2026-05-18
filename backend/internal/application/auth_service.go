package application

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"playlist-search/backend/internal/ports"
)

type AuthService struct {
	tokens ports.TokenStore
}

func NewAuthService(tokens ports.TokenStore) *AuthService {
	return &AuthService{tokens: tokens}
}

func (s *AuthService) SaveToken(sessionID, token string) {
	s.tokens.Save(sessionID, token)
}

func (s *AuthService) SessionToken(sessionID string) (string, error) {
	token, ok := s.tokens.Get(sessionID)
	if !ok || token == "" {
		return "", errors.New("unauthorized")
	}
	return token, nil
}

func (s *AuthService) Logout(sessionID string) {
	s.tokens.Delete(sessionID)
}

func (s *AuthService) NewSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
