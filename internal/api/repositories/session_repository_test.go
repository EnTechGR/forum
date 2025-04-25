// repositories/session_repository_test.go
package repositories

import (
	"testing"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

func init() {
	// Initialize configuration for tests
	config.Config.MinPasswordLen = 8
	config.Config.MaxPasswordLen = 100
	config.Config.MinUsernameLen = 3
	config.Config.MaxUsernameLen = 15
	config.Config.SessionDuration = 24 * time.Hour
}

func TestSessionRepository_CreateAndGet(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	// Create a test user first
	reg := models.UserRegistration{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	user, err := userRepo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Create a second user for expired session testing
	expiredUserReg := models.UserRegistration{
		Username: "expireduser",
		Email:    "expired@example.com",
		Password: "Password123!",
	}

	expiredUser, err := userRepo.Create(expiredUserReg)
	if err != nil {
		t.Fatalf("Failed to create expired test user: %v", err)
	}

	// Test creating a session
	ipAddress := "127.0.0.1"
	session, err := sessionRepo.Create(user.ID, ipAddress)
	if err != nil {
		t.Fatalf("Failed to create session: %v", err)
	}

	if session.UserID != user.ID {
		t.Errorf("Expected user ID %s, got %s", user.ID, session.UserID)
	}

	if session.IPAddress != ipAddress {
		t.Errorf("Expected IP address %s, got %s", ipAddress, session.IPAddress)
	}

	if session.SessionID == "" {
		t.Error("Expected session ID to be set")
	}

	// Check expiry time is in the future
	now := time.Now()
	if !session.ExpiresAt.After(now) {
		t.Errorf("Expected expiry time (%v) to be after current time (%v)",
			session.ExpiresAt, now)
	}

	// Test getting the session
	fetchedSession, err := sessionRepo.GetBySessionID(session.SessionID)
	if err != nil {
		t.Fatalf("Failed to get session: %v", err)
	}

	if fetchedSession.UserID != user.ID {
		t.Errorf("Expected user ID %s, got %s", user.ID, fetchedSession.UserID)
	}

	// Test non-existent session
	_, err = sessionRepo.GetBySessionID("non-existent-session")
	if err != errors.ErrSessionNotFound {
		t.Errorf("Expected session not found error, got: %v", err)
	}

	// Test expired session (create an explicitly expired session manually)
	expiredTime := time.Now().Add(-1 * time.Hour)
	_, err = db.Exec(
		"INSERT INTO sessions (user_id, session_id, ip_address, created_at, expires_at) VALUES (?, ?, ?, ?, ?)",
		expiredUser.ID, "expired-session", ipAddress, expiredTime, expiredTime,
	)
	if err != nil {
		t.Fatalf("Failed to insert expired session: %v", err)
	}

	_, err = sessionRepo.GetBySessionID("expired-session")
	if err != errors.ErrSessionExpired {
		t.Errorf("Expected session expired error, got: %v", err)
	}
}

func TestSessionRepository_Delete(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	// Create a test user
	reg := models.UserRegistration{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}

	user, err := userRepo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Create a session
	session, err := sessionRepo.Create(user.ID, "127.0.0.1")
	if err != nil {
		t.Fatalf("Failed to create session: %v", err)
	}

	// Test deleting the session
	err = sessionRepo.Delete(session.SessionID)
	if err != nil {
		t.Fatalf("Failed to delete session: %v", err)
	}

	// Verify session is gone
	_, err = sessionRepo.GetBySessionID(session.SessionID)
	if err != errors.ErrSessionNotFound {
		t.Errorf("Expected session not found error, got: %v", err)
	}
}

// TestSessionRepository_ExpiredSession tests handling of expired sessions
func TestSessionRepository_ExpiredSession(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	// Create a test user first for the expired session
	reg := models.UserRegistration{
		Username: "expireduser",
		Email:    "expired@example.com",
		Password: "Password123!",
	}

	expiredUser, err := userRepo.Create(reg)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Insert an expired session directly into the database
	expiredTime := time.Now().Add(-1 * time.Hour)

	// Generate a session ID for the expired session
	expiredSessionID := "test-expired-session-id"

	stmt := `INSERT INTO sessions (user_id, session_id, ip_address, created_at, expires_at) 
             VALUES (?, ?, ?, ?, ?)`

	_, err = db.Exec(stmt, expiredUser.ID, expiredSessionID, "127.0.0.1",
		expiredTime, expiredTime)
	if err != nil {
		t.Fatalf("Failed to insert expired session: %v", err)
	}

	// Attempt to get the expired session
	_, err = sessionRepo.GetBySessionID(expiredSessionID)

	// Should get an expired session error
	if err != errors.ErrSessionExpired {
		t.Errorf("Expected ErrSessionExpired, got: %v", err)
	}

	// Verify the expired session was deleted
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sessions WHERE session_id = ?",
		expiredSessionID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query sessions: %v", err)
	}

	if count != 0 {
		t.Errorf("Expected expired session to be deleted, but it still exists")
	}
}
