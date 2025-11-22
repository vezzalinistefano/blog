// ABOUTME: Post repository interface and file system implementation
// ABOUTME: Handles loading posts from markdown files with caching

package post

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/vezzalinistefano/blog/internal/logger"
)

// Repository defines the interface for post storage operations
type Repository interface {
	GetAll() ([]*Post, error)
	GetByID(id string) (*Post, error)
	GetPublished() ([]*Post, error)
	GetByTags(tags []string) ([]*Post, error)
}

// FileRepository implements Repository using the file system
type FileRepository struct {
	postsDir string
	logger   logger.Logger
	cache    map[string]*Post
	lastScan time.Time
}

// NewFileRepository creates a new file system repository
func NewFileRepository(postsDir string, l logger.Logger) *FileRepository {
	return &FileRepository{
		postsDir: postsDir,
		logger:   l,
		cache:    make(map[string]*Post),
	}
}

// GetAll returns all posts (including drafts and future posts)
func (r *FileRepository) GetAll() ([]*Post, error) {
	if err := r.loadPosts(); err != nil {
		return nil, err
	}
	
	var posts []*Post
	for _, post := range r.cache {
		posts = append(posts, post)
	}
	
	// Sort by publish date (newest first)
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].PublishedAt.After(posts[j].PublishedAt)
	})
	
	r.logger.Debug("retrieved all posts", "count", len(posts))
	return posts, nil
}

// GetByID returns a specific post by ID
func (r *FileRepository) GetByID(id string) (*Post, error) {
	if err := r.loadPosts(); err != nil {
		return nil, err
	}
	
	post, exists := r.cache[id]
	if !exists {
		return nil, nil // Post not found, return nil without error
	}
	
	r.logger.Debug("retrieved post by ID", "id", id, "title", post.Title)
	return post, nil
}

// GetPublished returns only published posts (not drafts, not future posts)
func (r *FileRepository) GetPublished() ([]*Post, error) {
	allPosts, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	
	var publishedPosts []*Post
	for _, post := range allPosts {
		if post.IsPublished() {
			publishedPosts = append(publishedPosts, post)
		}
	}
	
	r.logger.Debug("retrieved published posts", "count", len(publishedPosts))
	return publishedPosts, nil
}

// GetByTags returns posts that have any of the specified tags
func (r *FileRepository) GetByTags(tags []string) ([]*Post, error) {
	publishedPosts, err := r.GetPublished()
	if err != nil {
		return nil, err
	}
	
	var matchingPosts []*Post
	
	for _, post := range publishedPosts {
		for _, searchTag := range tags {
			for _, postTag := range post.Tags {
				if strings.EqualFold(searchTag, postTag) {
					matchingPosts = append(matchingPosts, post)
					goto nextPost // Found match, move to next post
				}
			}
		}
	nextPost:
	}
	
	r.logger.Debug("retrieved posts by tags", "tags", tags, "count", len(matchingPosts))
	return matchingPosts, nil
}

// loadPosts scans the posts directory and loads all posts into cache
func (r *FileRepository) loadPosts() error {
	// Check if we need to rescan (cache for 5 minutes)
	if time.Since(r.lastScan) < 5*time.Minute && len(r.cache) > 0 {
		return nil
	}
	
	// Clear cache
	r.cache = make(map[string]*Post)
	
	// Check if posts directory exists
	if _, err := os.Stat(r.postsDir); os.IsNotExist(err) {
		// Directory doesn't exist, that's fine - just have empty cache
		r.lastScan = time.Now()
		r.logger.Info("posts directory does not exist, starting with empty cache", "directory", r.postsDir)
		return nil
	}
	
	// Scan posts directory
	err := filepath.Walk(r.postsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		// Only process .md files
		if !strings.HasSuffix(strings.ToLower(path), ".md") {
			return nil
		}
		
		post, err := ParseMarkdownFile(path, r.logger)
		if err != nil {
			r.logger.Warn("failed to parse post file", "path", path, "error", err)
			return nil // Continue with other files
		}
		
		// Generate ID from filename if not set
		if post.ID == "" {
			filename := filepath.Base(path)
			post.ID = strings.TrimSuffix(filename, filepath.Ext(filename))
		}
		
		r.cache[post.ID] = post
		return nil
	})
	
	if err != nil {
		return fmt.Errorf("failed to scan posts directory %s: %w", r.postsDir, err)
	}
	
	r.lastScan = time.Now()
	r.logger.Info("loaded posts from filesystem", "count", len(r.cache), "directory", r.postsDir)
	
	return nil
}

// ParseMarkdownFile parses a markdown file with frontmatter into a Post
func ParseMarkdownFile(filePath string, l logger.Logger) (*Post, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}
	
	fileContent := string(content)
	
	// Check for frontmatter
	if !strings.HasPrefix(fileContent, "---") {
		return nil, fmt.Errorf("file %s does not have frontmatter", filePath)
	}
	
	// Find the end of frontmatter
	lines := strings.Split(fileContent, "\n")
	var frontmatterEnd int
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			frontmatterEnd = i
			break
		}
	}
	
	if frontmatterEnd == 0 {
		return nil, fmt.Errorf("file %s has invalid frontmatter", filePath)
	}
	
	// Extract frontmatter and content
	frontmatter := strings.Join(lines[1:frontmatterEnd], "\n")
	postContent := strings.Join(lines[frontmatterEnd+1:], "\n")
	postContent = strings.TrimSpace(postContent)
	
	// Parse metadata
	metadata, err := ParseMetadata(frontmatter)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metadata from %s: %w", filePath, err)
	}
	
	// Create post
	post := &Post{
		Title:       metadata.Title,
		Content:     postContent,
		Summary:     metadata.Summary,
		Tags:        metadata.Tags,
		Author:      metadata.Author,
		PublishedAt: metadata.PublishedAt,
		UpdatedAt:   metadata.UpdatedAt,
		Draft:       metadata.Draft,
		Slug:        metadata.Slug,
	}
	
	// Generate ID from slug or title if not set
	if post.Slug != "" {
		post.ID = post.Slug
	} else if post.Title != "" {
		post.ID = GenerateID(post.Title)
	}
	
	// Validate the post
	if err := post.Validate(); err != nil {
		return nil, fmt.Errorf("invalid post in file %s: %w", filePath, err)
	}
	
	l.Debug("parsed markdown file", "path", filePath, "id", post.ID, "title", post.Title)
	
	return post, nil
}