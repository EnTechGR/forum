package services

import (
	"platform.zone01.gr/git/ychaniot/forum/internal/api/repositories"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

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

// GetSessionByCookie retrieves a session by its cookie value
func (as *AuthService) GetSessionByCookie(cookieValue string) (*models.Session, error) {
	return as.SessionRepo.GetBySessionID(cookieValue)
}

// GetUserFromSession retrieves a user from a session id
func (as *AuthService) GetUserFromSession(sessionID string) (*models.User, error) {
	return as.UserRepo.GetBySessionID(sessionID)
}

// CreateUser creates a new user
func (as *AuthService) CreateUser(reg models.UserRegistration) (*models.User, error) {
	return as.UserRepo.Create(reg)
}

// AuthenticateUser authenticates a user
func (as *AuthService) AuthenticateUser(login models.UserLogin) (*models.User, error) {
	return as.UserRepo.Authenticate(login)
}

// CreateSession creates a new session for a user
func (as *AuthService) CreateSession(userID, ipAddress string) (*models.Session, error) {
	return as.SessionRepo.Create(userID, ipAddress)
}

// DeleteSession deletes a session by sessionID (cookie.Value)
func (as *AuthService) DeleteSession(sessionID string) error {
	return as.SessionRepo.Delete(sessionID)
}
