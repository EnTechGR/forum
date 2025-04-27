// repositories/category_repository_test.go
package repositories

import (
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
)

func TestCategoryRepository_GetAllCategories(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test categories
	err := insertTestCategories(db)
	if err != nil {
		t.Fatalf("Failed to insert test categories: %v", err)
	}

	// Create repository
	repo := NewCategoryRepository(db)

	// Test getting all categories
	categories, err := repo.GetAllCategories()
	if err != nil {
		t.Fatalf("Failed to get categories: %v", err)
	}

	// Verify we have the right number of categories
	expectedCount := 3
	if len(categories) != expectedCount {
		t.Errorf("Expected %d categories, got %d", expectedCount, len(categories))
	}

	// Verify category names
	expectedNames := map[string]bool{
		"General Discussion": true,
		"Programming":        true,
		"Golang":             true,
	}

	for _, cat := range categories {
		if !expectedNames[cat.Name] {
			t.Errorf("Unexpected category name: %s", cat.Name)
		}
	}
}

func TestCategoryRepository_GetCategoryID(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test categories
	err := insertTestCategories(db)
	if err != nil {
		t.Fatalf("Failed to insert test categories: %v", err)
	}

	// Create repository
	repo := NewCategoryRepository(db)

	// Test getting category ID
	id, err := repo.GetCategoryID("Golang")
	if err != nil {
		t.Fatalf("Failed to get category ID: %v", err)
	}

	if id != "cat3" {
		t.Errorf("Expected category ID 'cat3', got '%s'", id)
	}

	// Test non-existent category
	_, err = repo.GetCategoryID("NonExistentCategory")
	if err != errors.ErrCategoryNotFound {
		t.Errorf("Expected category not found error, got: %v", err)
	}
}

func TestCategoryRepository_GetCategoryName(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test categories
	err := insertTestCategories(db)
	if err != nil {
		t.Fatalf("Failed to insert test categories: %v", err)
	}

	// Create repository
	repo := NewCategoryRepository(db)

	// Test getting category name
	name, err := repo.GetCategoryName("cat2")
	if err != nil {
		t.Fatalf("Failed to get category name: %v", err)
	}

	if name != "Programming" {
		t.Errorf("Expected category name 'Programming', got '%s'", name)
	}

	// Test non-existent category
	_, err = repo.GetCategoryName("non-existent-id")
	if err != errors.ErrCategoryNotFound {
		t.Errorf("Expected category not found error, got: %v", err)
	}
}
