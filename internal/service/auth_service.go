package service

import "auth-service/internal/models"

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Register(req models.RegisterRequest) error {
	// business logic will go here
	return nil
}