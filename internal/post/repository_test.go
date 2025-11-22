// ABOUTME: Tests for post repository interface and implementations
// ABOUTME: Ensures proper post loading, filtering, and caching

package post

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vezzalinistefano/blog/internal/logger"
)

func TestFileRepository_GetAll(t *testing.T) {
	// Create temporary directory with test posts
	tempDir := t.TempDir()
	createTestPosts(t, tempDir)
	
	logger := logger.NewDevelopment()
	repo := NewFileRepository(tempDir, logger)
	
	posts, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll() failed: %v", err)
	}
	
	if len(posts) != 4 { // We expect 4 total posts (including drafts and future)
		t.Errorf("Expected 4 posts, got %d", len(posts))
	}
	
	// Check that posts are sorted by publish date (newest first)
	if len(posts) >= 2 && posts[0].PublishedAt.Before(posts[1].PublishedAt) {
		t.Error("Posts should be sorted by publish date (newest first)")
	}
}

func TestFileRepository_GetByID(t *testing.T) {
	tempDir := t.TempDir()
	createTestPosts(t, tempDir)
	
	logger := logger.NewDevelopment()
	repo := NewFileRepository(tempDir, logger)
	
	post, err := repo.GetByID("test-post-1")
	if err != nil {
		t.Fatalf("GetByID() failed: %v", err)
	}
	
	if post == nil {
		t.Fatal("Expected post, got nil")
	}
	
	if post.ID != "test-post-1" {
		t.Errorf("Expected ID 'test-post-1', got %q", post.ID)
	}
	
	if post.Title != "Test Post 1" {
		t.Errorf("Expected title 'Test Post 1', got %q", post.Title)
	}
}

func TestFileRepository_GetByID_NotFound(t *testing.T) {
	tempDir := t.TempDir()
	logger := logger.NewDevelopment()
	repo := NewFileRepository(tempDir, logger)
	
	post, err := repo.GetByID("nonexistent")
	if err != nil {
		t.Errorf("Expected no error for nonexistent post, got: %v", err)
	}
	
	if post != nil {
		t.Error("Expected nil post for nonexistent ID")
	}
}

func TestFileRepository_GetPublished(t *testing.T) {
	tempDir := t.TempDir()
	createTestPosts(t, tempDir)
	
	logger := logger.NewDevelopment()
	repo := NewFileRepository(tempDir, logger)
	
	posts, err := repo.GetPublished()
	if err != nil {
		t.Fatalf("GetPublished() failed: %v", err)
	}
	
	// Should only return published posts (not drafts or future posts)
	for _, post := range posts {
		if !post.IsPublished() {
			t.Errorf("Found unpublished post in GetPublished(): %s", post.ID)
		}
	}
}

func TestFileRepository_GetByTags(t *testing.T) {
	tempDir := t.TempDir()
	createTestPosts(t, tempDir)
	
	logger := logger.NewDevelopment()
	repo := NewFileRepository(tempDir, logger)
	
	posts, err := repo.GetByTags([]string{"go"})
	if err != nil {
		t.Fatalf("GetByTags() failed: %v", err)
	}
	
	// Should return posts that have the "go" tag
	for _, post := range posts {
		found := false
		for _, tag := range post.Tags {
			if tag == "go" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Post %s returned by GetByTags(['go']) but doesn't have 'go' tag", post.ID)
		}
	}
}

func TestParseMarkdownFile(t *testing.T) {
	content := `---
title: Test Post
summary: This is a test
tags: [go, programming]
published_at: 2024-01-15T10:30:00Z
author: Test Author
---

# Hello World

This is the content of the post.

- Item 1
- Item 2`

	tempFile := filepath.Join(t.TempDir(), "test.md")
	err := os.WriteFile(tempFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	
	logger := logger.NewDevelopment()
	post, err := ParseMarkdownFile(tempFile, logger)
	if err != nil {
		t.Fatalf("ParseMarkdownFile() failed: %v", err)
	}
	
	if post.Title != "Test Post" {
		t.Errorf("Expected title 'Test Post', got %q", post.Title)
	}
	
	if !strings.Contains(post.Content, "Hello World") {
		t.Error("Expected content to contain 'Hello World'")
	}
	
	if len(post.Tags) != 2 || post.Tags[0] != "go" || post.Tags[1] != "programming" {
		t.Errorf("Expected tags [go, programming], got %v", post.Tags)
	}
}

// Helper function to create test posts
func createTestPosts(t *testing.T, dir string) {
	posts := []struct {
		filename string
		content  string
	}{
		{
			filename: "test-post-1.md",
			content: `---
title: Test Post 1
summary: First test post
tags: [go, programming]
published_at: 2024-01-15T10:30:00Z
author: Test Author
---

# Test Post 1

This is the content of the first test post.`,
		},
		{
			filename: "test-post-2.md",
			content: `---
title: Test Post 2
summary: Second test post
tags: [web, htmx]
published_at: 2024-01-14T09:00:00Z
author: Test Author
---

# Test Post 2

This is the content of the second test post.`,
		},
		{
			filename: "draft-post.md",
			content: `---
title: Draft Post
summary: This is a draft
tags: [draft]
published_at: 2024-01-16T10:00:00Z
author: Test Author
draft: true
---

# Draft Post

This post is still a draft.`,
		},
		{
			filename: "future-post.md",
			content: `---
title: Future Post
summary: This will be published in the future
tags: [future]
published_at: 2025-01-01T00:00:00Z
author: Test Author
---

# Future Post

This post is scheduled for the future.`,
		},
	}
	
	for _, post := range posts {
		path := filepath.Join(dir, post.filename)
		err := os.WriteFile(path, []byte(post.content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", post.filename, err)
		}
	}
}

func TestFileRepository_EmptyStorage(t *testing.T) {
	l := logger.NewDevelopment()
	
	// Create a temporary directory that doesn't exist
	tempDir := t.TempDir()
	nonExistentDir := filepath.Join(tempDir, "nonexistent")
	
	// Create repository with non-existent directory
	repo := NewFileRepository(nonExistentDir, l)
	
	t.Run("GetAll with empty storage", func(t *testing.T) {
		posts, err := repo.GetAll()
		if err != nil {
			t.Errorf("GetAll() should not error with empty storage, got: %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetAll() should return empty slice, got %d posts", len(posts))
		}
	})
	
	t.Run("GetPublished with empty storage", func(t *testing.T) {
		posts, err := repo.GetPublished()
		if err != nil {
			t.Errorf("GetPublished() should not error with empty storage, got: %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetPublished() should return empty slice, got %d posts", len(posts))
		}
	})
	
	t.Run("GetByID with empty storage", func(t *testing.T) {
		post, err := repo.GetByID("any-id")
		if err != nil {
			t.Errorf("GetByID() should not error with empty storage, got: %v", err)
		}
		if post != nil {
			t.Errorf("GetByID() should return nil for non-existent post, got: %v", post)
		}
	})
	
	t.Run("GetByTags with empty storage", func(t *testing.T) {
		posts, err := repo.GetByTags([]string{"golang", "web"})
		if err != nil {
			t.Errorf("GetByTags() should not error with empty storage, got: %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetByTags() should return empty slice, got %d posts", len(posts))
		}
	})
}

func TestFileRepository_EmptyDirectory(t *testing.T) {
	l := logger.NewDevelopment()
	
	// Create an empty directory
	emptyDir := t.TempDir()
	
	// Create repository with empty directory
	repo := NewFileRepository(emptyDir, l)
	
	t.Run("GetAll with empty directory", func(t *testing.T) {
		posts, err := repo.GetAll()
		if err != nil {
			t.Errorf("GetAll() should not error with empty directory, got: %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetAll() should return empty slice, got %d posts", len(posts))
		}
	})
	
	t.Run("GetByID with empty directory", func(t *testing.T) {
		post, err := repo.GetByID("any-id")
		if err != nil {
			t.Errorf("GetByID() should not error with empty directory, got: %v", err)
		}
		if post != nil {
			t.Errorf("GetByID() should return nil for non-existent post, got: %v", post)
		}
	})
}