// repositories/comment_repository_test.go
package repositories

import (
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

func TestCommentRepository_Create(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)
	commentRepo := NewCommentRepository(db)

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
	postContent := "Test post for commenting"
	post, err := postRepo.Create(user.ID, user.Username, []string{categoryID}, postContent)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Test creating a comment
	commentContent := "This is a test comment."
	comment, err := commentRepo.Create(user.ID, user.Username, post.ID, commentContent)
	if err != nil {
		t.Fatalf("Failed to create comment: %v", err)
	}

	// Verify comment data
	if comment.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, comment.Username)
	}

	if comment.Content != commentContent {
		t.Errorf("Expected content %s, got %s", commentContent, comment.Content)
	}

	// Test creating a comment on a non-existent post
	_, err = commentRepo.Create(user.ID, user.Username, "non-existent-post-id", commentContent)
	if err == nil {
		t.Error("Expected error when creating comment on non-existent post, got nil")
	}
}

func TestCommentRepository_GetCommentsByPostID(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)
	commentRepo := NewCommentRepository(db)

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
	postContent := "Test post for multiple comments"
	post, err := postRepo.Create(users[0].ID, users[0].Username, []string{categoryID}, postContent)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Create test comments from different users
	commentContents := []string{
		"Comment from user 1",
		"Comment from user 2",
		"Another comment from user 1",
	}

	commentUserIndices := []int{0, 1, 0} // Which user makes each comment

	for i, content := range commentContents {
		userIndex := commentUserIndices[i]
		_, err := commentRepo.Create(
			users[userIndex].ID,
			users[userIndex].Username,
			post.ID,
			content,
		)
		if err != nil {
			t.Fatalf("Failed to create test comment: %v", err)
		}
	}

	// Test getting comments by post ID
	comments, err := commentRepo.GetCommentsByPostID(post.ID)
	if err != nil {
		t.Fatalf("Failed to get comments by post ID: %v", err)
	}

	// Verify we have the correct number of comments
	if len(comments) != len(commentContents) {
		t.Errorf("Expected %d comments, got %d", len(commentContents), len(comments))
	}

	// Create maps for verification
	foundContents := make(map[string]bool)
	userCommentCounts := make(map[string]int)

	for _, comment := range comments {
		foundContents[comment.Content] = true
		userCommentCounts[comment.Username]++

		// Verify comment has the correct attributes
		for i, content := range commentContents {
			if comment.Content == content {
				expectedUsername := users[commentUserIndices[i]].Username
				if comment.Username != expectedUsername {
					t.Errorf("Expected comment with content '%s' to have username %s, got %s",
						content, expectedUsername, comment.Username)
				}
			}
		}
	}

	// Verify all comments were found
	for _, content := range commentContents {
		if !foundContents[content] {
			t.Errorf("Comment with content '%s' not found", content)
		}
	}

	// Verify comment counts by user
	expectedUser1Comments := 2
	if userCommentCounts[users[0].Username] != expectedUser1Comments {
		t.Errorf("Expected %d comments from user1, got %d",
			expectedUser1Comments, userCommentCounts[users[0].Username])
	}

	expectedUser2Comments := 1
	if userCommentCounts[users[1].Username] != expectedUser2Comments {
		t.Errorf("Expected %d comments from user2, got %d",
			expectedUser2Comments, userCommentCounts[users[1].Username])
	}
}
