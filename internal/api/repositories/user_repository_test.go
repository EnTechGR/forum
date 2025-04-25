// repositories/user_repository_test.go
package repositories

import (
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

func init() {
	// Initialize configuration for tests
	config.Config.MinPasswordLen = 8
	config.Config.MaxPasswordLen = 19
	config.Config.MinUsernameLen = 3
	config.Config.MaxUsernameLen = 15
}

func TestUserRepository_Create(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repository
	repo := NewUserRepository(db)

	// Test data
	reg := models.UserRegistration{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	// Test user creation
	user, err := repo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Verify user data
	if user.Username != reg.Username {
		t.Errorf("Expected username %s, got %s", reg.Username, user.Username)
	}

	if user.Email != reg.Email {
		t.Errorf("Expected email %s, got %s", reg.Email, user.Email)
	}

	if user.ID == "" {
		t.Error("Expected user ID to be set")
	}

	// Test duplicate username
	dupReg := models.UserRegistration{
		Username: "testuser",
		Email:    "another@example.com",
		Password: "Password123!",
	}

	_, err = repo.Create(dupReg)
	if err != errors.ErrUsernameTaken {
		t.Errorf("Expected username taken error, got: %v", err)
	}

	// Test duplicate email
	dupReg = models.UserRegistration{
		Username: "anotheruser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	_, err = repo.Create(dupReg)
	if err != errors.ErrEmailTaken {
		t.Errorf("Expected email taken error, got: %v", err)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repository
	repo := NewUserRepository(db)

	// Insert test user
	reg := models.UserRegistration{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	_, err := repo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test getting by email
	user, err := repo.GetByEmail(reg.Email)
	if err != nil {
		t.Fatalf("Failed to get user by email: %v", err)
	}

	if user.Username != reg.Username {
		t.Errorf("Expected username %s, got %s", reg.Username, user.Username)
	}

	// Test case insensitivity
	user, err = repo.GetByEmail("TEST@example.com")
	if err != nil {
		t.Fatalf("Failed to get user by email with different case: %v", err)
	}

	// Test non-existent email
	_, err = repo.GetByEmail("nonexistent@example.com")
	if err != errors.ErrUserNotFound {
		t.Errorf("Expected user not found error, got: %v", err)
	}
}

func TestUserRepository_Authenticate(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repository
	repo := NewUserRepository(db)

	// Insert test user
	reg := models.UserRegistration{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	_, err := repo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test successful authentication
	login := models.UserLogin{
		Email:    reg.Email,
		Password: reg.Password,
	}

	user, err := repo.Authenticate(login)
	if err != nil {
		t.Errorf("Authentication failed: %v", err)
	}

	if user == nil {
		t.Fatal("Expected user to be returned, got nil")
	}

	if user.Username != reg.Username {
		t.Errorf("Expected username %s, got %s", reg.Username, user.Username)
	}

	// Test wrong password
	login.Password = "WrongPassword123!"
	_, err = repo.Authenticate(login)
	if err != errors.ErrInvalidCredentials {
		t.Errorf("Expected invalid credentials error, got: %v", err)
	}

	// Test non-existent email
	login.Email = "nonexistent@example.com"
	login.Password = reg.Password
	_, err = repo.Authenticate(login)
	if err != errors.ErrInvalidCredentials {
		t.Errorf("Expected invalid credentials error, got: %v", err)
	}
}
