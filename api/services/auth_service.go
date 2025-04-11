package services

import "platform.zone01.gr/git/ychaniot/forum/api/repositories"

// AuthService handles authentication-related requests
type AuthService struct {
	UserRepo    *repositories.UserRepository
	SessionRepo *repositories.SessionRepository
}

// AuthService creates a new AuthService
func NewAuthService(userRepo *repositories.UserRepository, sessionRepo *repositories.SessionRepository) *AuthService {
	return &AuthService{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}
}
