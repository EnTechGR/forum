// repositories/reaction_repository_test.go
package repositories

import (
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

func TestReactionRepository_TogglePostReaction(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)
	reactionRepo := NewReactionRepository(db)

	// Insert test categories
	err := insertTestCategories(db)
	if err != nil {
		t.Fatalf("Failed to insert test categories: %v", err)
	}

	// Create test users
	users := make([]*models.User, 2)
	usernames := []string{"user1", "user2"}

	for i, username := range usernames {
		reg := models.UserRegistration{
			Username: username,
			Email:    username + "@example.com",
			Password: "Password123!",
		}

		user, err := userRepo.Create(reg)
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}

		users[i] = user
	}

	// Get category ID
	categoryID, err := categoryRepo.GetCategoryID("Golang")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	// Create a test post
	postContent := "Test post for reactions"
	post, err := postRepo.Create(users[0].ID, users[0].Username, []string{categoryID}, postContent)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Test adding a like reaction
	err = reactionRepo.ToggleReaction(users[0].ID, post.ID, "", 1) // Like
	if err != nil {
		t.Fatalf("Failed to add like reaction: %v", err)
	}

	// Verify reaction was added
	var likeCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND post_id = ? AND reaction_type = 1",
		users[0].ID, post.ID,
	).Scan(&likeCount)
	if err != nil {
		t.Fatalf("Failed to query reactions: %v", err)
	}

	if likeCount != 1 {
		t.Errorf("Expected 1 like reaction, got %d", likeCount)
	}

	// Test toggling the same reaction (should remove it)
	err = reactionRepo.ToggleReaction(users[0].ID, post.ID, "", 1) // Like again
	if err != nil {
		t.Fatalf("Failed to toggle reaction: %v", err)
	}

	// Verify reaction was removed
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND post_id = ? AND reaction_type = 1",
		users[0].ID, post.ID,
	).Scan(&likeCount)
	if err != nil {
		t.Fatalf("Failed to query reactions: %v", err)
	}

	if likeCount != 0 {
		t.Errorf("Expected 0 like reactions after toggle, got %d", likeCount)
	}

	// Test adding a reaction, then changing to different type
	err = reactionRepo.ToggleReaction(users[0].ID, post.ID, "", 1) // Like
	if err != nil {
		t.Fatalf("Failed to add like reaction: %v", err)
	}

	err = reactionRepo.ToggleReaction(users[0].ID, post.ID, "", 2) // Change to dislike
	if err != nil {
		t.Fatalf("Failed to change reaction type: %v", err)
	}

	// Verify the reaction was changed, not duplicated
	var reactionCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND post_id = ?",
		users[0].ID, post.ID,
	).Scan(&reactionCount)
	if err != nil {
		t.Fatalf("Failed to query reactions: %v", err)
	}

	if reactionCount != 1 {
		t.Errorf("Expected 1 reaction total, got %d", reactionCount)
	}

	var dislikeCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND post_id = ? AND reaction_type = 2",
		users[0].ID, post.ID,
	).Scan(&dislikeCount)
	if err != nil {
		t.Fatalf("Failed to query dislike reactions: %v", err)
	}

	if dislikeCount != 1 {
		t.Errorf("Expected 1 dislike reaction, got %d", dislikeCount)
	}
}

func TestReactionRepository_ToggleCommentReaction(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)
	commentRepo := NewCommentRepository(db)
	reactionRepo := NewReactionRepository(db)

	// Insert test categories
	err := insertTestCategories(db)
	if err != nil {
		t.Fatalf("Failed to insert test categories: %v", err)
	}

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

	// Get category ID
	categoryID, err := categoryRepo.GetCategoryID("Golang")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	// Create a test post
	postContent := "Test post for comment reactions"
	post, err := postRepo.Create(user.ID, user.Username, []string{categoryID}, postContent)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Create a test comment
	commentContent := "Test comment for reactions"
	comment, err := commentRepo.Create(user.ID, user.Username, post.ID, commentContent)
	if err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}

	// Test adding a like reaction to the comment
	err = reactionRepo.ToggleReaction(user.ID, "", comment.ID, 1) // Like
	if err != nil {
		t.Fatalf("Failed to add like reaction to comment: %v", err)
	}

	// Verify reaction was added
	var likeCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND comment_id = ? AND reaction_type = 1",
		user.ID, comment.ID,
	).Scan(&likeCount)
	if err != nil {
		t.Fatalf("Failed to query reactions: %v", err)
	}

	if likeCount != 1 {
		t.Errorf("Expected 1 like reaction on comment, got %d", likeCount)
	}

	// Test toggling the same reaction (should remove it)
	err = reactionRepo.ToggleReaction(user.ID, "", comment.ID, 1) // Like again
	if err != nil {
		t.Fatalf("Failed to toggle reaction: %v", err)
	}

	// Verify reaction was removed
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND comment_id = ? AND reaction_type = 1",
		user.ID, comment.ID,
	).Scan(&likeCount)
	if err != nil {
		t.Fatalf("Failed to query reactions: %v", err)
	}

	if likeCount != 0 {
		t.Errorf("Expected 0 like reactions after toggle, got %d", likeCount)
	}

	// Test adding a dislike reaction
	err = reactionRepo.ToggleReaction(user.ID, "", comment.ID, 2) // Dislike
	if err != nil {
		t.Fatalf("Failed to add dislike reaction to comment: %v", err)
	}

	// Verify dislike was added
	var dislikeCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM reactions WHERE user_id = ? AND comment_id = ? AND reaction_type = 2",
		user.ID, comment.ID,
	).Scan(&dislikeCount)
	if err != nil {
		t.Fatalf("Failed to query dislike reactions: %v", err)
	}

	if dislikeCount != 1 {
		t.Errorf("Expected 1 dislike reaction on comment, got %d", dislikeCount)
	}
}
