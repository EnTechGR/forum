// repositories/post_repository_test.go
package repositories

import (
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

func TestPostRepository_Create(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)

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

	// Get category IDs
	categoryID1, err := categoryRepo.GetCategoryID("Golang")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	categoryID2, err := categoryRepo.GetCategoryID("Programming")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	// Test creating a post with multiple categories
	content := "This is a test post about Go programming."
	categoryIDs := []string{categoryID1, categoryID2}

	post, err := postRepo.Create(user.ID, user.Username, categoryIDs, content)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// Verify post data
	if post.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, post.Username)
	}

	if post.Content != content {
		t.Errorf("Expected content %s, got %s", content, post.Content)
	}

	if len(post.Categories) != len(categoryIDs) {
		t.Errorf("Expected %d categories, got %d", len(categoryIDs), len(post.Categories))
	}

	// Verify post has the correct categories
	categoryNames := make(map[string]bool)
	for _, cat := range post.Categories {
		categoryNames[cat.Name] = true
	}

	if !categoryNames["Golang"] || !categoryNames["Programming"] {
		t.Errorf("Post does not have the expected categories, got: %v", categoryNames)
	}
}

func TestPostRepository_GetAllPosts(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create repositories
	userRepo := NewUserRepository(db)
	categoryRepo := NewCategoryRepository(db)
	postRepo := NewPostRepository(db)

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

	// Get category IDs
	categoryID1, err := categoryRepo.GetCategoryID("Golang")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	categoryID2, err := categoryRepo.GetCategoryID("Programming")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	// Create test posts
	postContents := []string{
		"First test post about Go",
		"Second test post about Programming",
	}

	for i, content := range postContents {
		var categoryIDs []string

		if i == 0 {
			categoryIDs = []string{categoryID1}
		} else {
			categoryIDs = []string{categoryID2}
		}

		_, err := postRepo.Create(users[i].ID, users[i].Username, categoryIDs, content)
		if err != nil {
			t.Fatalf("Failed to create test post: %v", err)
		}
	}

	// Test getting all posts
	posts, err := postRepo.GetAllPosts()
	if err != nil {
		t.Fatalf("Failed to get all posts: %v", err)
	}

	// Verify we have the correct number of posts
	if len(posts) != len(postContents) {
		t.Errorf("Expected %d posts, got %d", len(postContents), len(posts))
	}

	// Create a map of post contents for verification
	foundContents := make(map[string]bool)

	for _, post := range posts {
		foundContents[post.Content] = true

		// Verify posts have the correct user and categories
		if post.Content == postContents[0] {
			if post.Username != usernames[0] {
				t.Errorf("Expected username %s, got %s", usernames[0], post.Username)
			}

			if len(post.Categories) != 1 || post.Categories[0].Name != "Golang" {
				t.Errorf("Post has incorrect categories: %v", post.Categories)
			}
		} else if post.Content == postContents[1] {
			if post.Username != usernames[1] {
				t.Errorf("Expected username %s, got %s", usernames[1], post.Username)
			}

			if len(post.Categories) != 1 || post.Categories[0].Name != "Programming" {
				t.Errorf("Post has incorrect categories: %v", post.Categories)
			}
		}
	}

	// Verify all posts were found
	for _, content := range postContents {
		if !foundContents[content] {
			t.Errorf("Post with content '%s' not found", content)
		}
	}
}

func TestPostRepository_GetPostWithComments(t *testing.T) {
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
	postContent := "Test post for comments"
	post, err := postRepo.Create(user.ID, user.Username, []string{categoryID}, postContent)
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}

	// Create test comments
	commentContents := []string{
		"First comment on the test post",
		"Second comment on the test post",
	}

	for _, content := range commentContents {
		_, err := commentRepo.Create(user.ID, user.Username, post.ID, content)
		if err != nil {
			t.Fatalf("Failed to create test comment: %v", err)
		}
	}

	// Test getting the post with comments
	postWithComments, err := postRepo.GetPostWithComments(post.ID)
	if err != nil {
		t.Fatalf("Failed to get post with comments: %v", err)
	}

	// Verify post data
	if postWithComments.Content != postContent {
		t.Errorf("Expected content %s, got %s", postContent, postWithComments.Content)
	}

	// Verify comments
	if len(postWithComments.Comments) != len(commentContents) {
		t.Errorf("Expected %d comments, got %d", len(commentContents), len(postWithComments.Comments))
	}

	// Create a map of comment contents for verification
	foundComments := make(map[string]bool)

	for _, comment := range postWithComments.Comments {
		foundComments[comment.Content] = true

		// Verify comment has the correct user
		if comment.Username != user.Username {
			t.Errorf("Expected username %s, got %s", user.Username, comment.Username)
		}
	}

	// Verify all comments were found
	for _, content := range commentContents {
		if !foundComments[content] {
			t.Errorf("Comment with content '%s' not found", content)
		}
	}
}
