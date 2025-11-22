// ABOUTME: Tests for blog post domain model and business logic
// ABOUTME: Ensures proper post metadata parsing and validation

package post

import (
	"testing"
	"time"
)

func TestPost_Validate(t *testing.T) {
	tests := []struct {
		name    string
		post    Post
		wantErr bool
	}{
		{
			name: "valid post",
			post: Post{
				ID:          "hello-world",
				Title:       "Hello World",
				Content:     "This is content",
				Summary:     "A summary",
				Tags:        []string{"go", "blog"},
				PublishedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "missing title",
			post: Post{
				ID:      "hello-world",
				Content: "This is content",
			},
			wantErr: true,
		},
		{
			name: "missing content",
			post: Post{
				ID:    "hello-world",
				Title: "Hello World",
			},
			wantErr: true,
		},
		{
			name: "invalid ID format",
			post: Post{
				ID:      "Hello World!",
				Title:   "Hello World",
				Content: "This is content",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.post.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Post.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPost_IsPublished(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name string
		post Post
		want bool
	}{
		{
			name: "published post",
			post: Post{PublishedAt: now.Add(-time.Hour)},
			want: true,
		},
		{
			name: "future post",
			post: Post{PublishedAt: now.Add(time.Hour)},
			want: false,
		},
		{
			name: "zero time",
			post: Post{PublishedAt: time.Time{}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.post.IsPublished()
			if got != tt.want {
				t.Errorf("Post.IsPublished() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPost_Excerpt(t *testing.T) {
	tests := []struct {
		name    string
		content string
		maxLen  int
		want    string
	}{
		{
			name:    "short content",
			content: "Short text",
			maxLen:  50,
			want:    "Short text",
		},
		{
			name:    "long content",
			content: "This is a very long piece of content that should be truncated at some point",
			maxLen:  20,
			want:    "This is a very long...",
		},
		{
			name:    "exact length",
			content: "Exactly twenty chars",
			maxLen:  20,
			want:    "Exactly twenty chars",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := Post{Content: tt.content}
			got := post.Excerpt(tt.maxLen)
			if got != tt.want {
				t.Errorf("Post.Excerpt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseMetadata(t *testing.T) {
	frontmatter := `---
title: Test Post
tags: [go, programming, web]
published_at: 2024-01-15T10:30:00Z
summary: This is a test post
author: Stefano Vezzalini
---`

	metadata, err := ParseMetadata(frontmatter)
	if err != nil {
		t.Fatalf("ParseMetadata() failed: %v", err)
	}

	if metadata.Title != "Test Post" {
		t.Errorf("Expected title 'Test Post', got %q", metadata.Title)
	}

	expectedTags := []string{"go", "programming", "web"}
	if len(metadata.Tags) != len(expectedTags) {
		t.Errorf("Expected %d tags, got %d", len(expectedTags), len(metadata.Tags))
	}

	for i, tag := range expectedTags {
		if metadata.Tags[i] != tag {
			t.Errorf("Expected tag %q at index %d, got %q", tag, i, metadata.Tags[i])
		}
	}

	if metadata.Author != "Stefano Vezzalini" {
		t.Errorf("Expected author 'Stefano Vezzalini', got %q", metadata.Author)
	}
}

func TestParseMetadata_InvalidYAML(t *testing.T) {
	invalidFrontmatter := `---
title: Test Post
invalid yaml: [unclosed
---`

	_, err := ParseMetadata(invalidFrontmatter)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestGenerateID(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{
			title: "Hello World",
			want:  "hello-world",
		},
		{
			title: "Go Programming Tips & Tricks",
			want:  "go-programming-tips-tricks",
		},
		{
			title: "   Multiple   Spaces   ",
			want:  "multiple-spaces",
		},
		{
			title: "Special!@#$%^&*()Characters",
			want:  "specialcharacters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			got := GenerateID(tt.title)
			if got != tt.want {
				t.Errorf("GenerateID() = %v, want %v", got, tt.want)
			}
		})
	}
}