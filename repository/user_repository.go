package repository

import (
	"database/sql"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// UserRepository handles user-related database operations
type UserRepository struct {
	DB *sql.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// Create registers a new user
func (r *UserRepository) Create(reg models.UserRegistration) (*models.User, error) {
	// Check if email already exists
	var count int
	err := r.DB.QueryRow("SELECT COUNT(*) FROM user WHERE email = ?", reg.Email).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, config.ErrEmailTaken
	}

	// Check if username already exists
	err = r.DB.QueryRow("SELECT COUNT(*) FROM user WHERE username = ?", reg.Username).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, config.ErrUsernameTaken
	}

	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Insert into user table
	userID := utils.GenerateUUID()
	now := time.Now()

	_, err = tx.Exec(
		"INSERT INTO user (user_id, username, email, created_at) VALUES (?, ?, ?, ?)",
		userID, reg.Username, reg.Email, now,
	)
	if err != nil {
		return nil, err
	}

	// Hash password and insert into user_auth table
	passwordHash, err := utils.HashPassword(reg.Password)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(
		"INSERT INTO user_auth (user_id, password_hash) VALUES (?, ?)",
		userID, passwordHash,
	)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Return the newly created user
	return &models.User{
		ID:        userID,
		Username:  reg.Username,
		Email:     reg.Email,
		CreatedAt: now,
	}, nil
}

// GetByID fetches a user by ID
func (r *UserRepository) GetByID(userID string) (*models.User, error) {
	user := &models.User{}
	err := r.DB.QueryRow(
		"SELECT user_id, username, email, created_at FROM user WHERE user_id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, config.ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

// Authenticate verifies user credentials and returns the user if valid
func (r *UserRepository) Authenticate(login models.UserLogin) (*models.User, error) {
	// Find user by email
	user := &models.User{}
	var passwordHash string

	err := r.DB.QueryRow(
		`SELECT u.user_id, u.username, u.email, u.created_at, ua.password_hash 
        FROM user u 
        JOIN user_auth ua ON u.user_id = ua.user_id 
        WHERE u.email = ?`,
		login.Email,
	).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &passwordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, config.ErrUserNotFound
		}
		return nil, err
	}

	// Verify password
	if !utils.CheckPasswordHash(login.Password, passwordHash) {
		return nil, config.ErrInvalidCredentials
	}

	return user, nil
}
