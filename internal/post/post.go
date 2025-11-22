// ABOUTME: Blog post domain model with metadata and validation
// ABOUTME: Handles post parsing, validation, and business logic

package post

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"gopkg.in/yaml.v3"
)

// Post represents a blog post with metadata
type Post struct {
	ID          string    `yaml:"id" json:"id"`
	Title       string    `yaml:"title" json:"title"`
	Content     string    `yaml:"-" json:"content"`
	Summary     string    `yaml:"summary" json:"summary"`
	Tags        []string  `yaml:"tags" json:"tags"`
	Author      string    `yaml:"author" json:"author"`
	PublishedAt time.Time `yaml:"published_at" json:"published_at"`
	UpdatedAt   time.Time `yaml:"updated_at" json:"updated_at"`
	Draft       bool      `yaml:"draft" json:"draft"`
	Slug        string    `yaml:"slug" json:"slug"`
}

// Metadata represents the frontmatter metadata
type Metadata struct {
	Title       string    `yaml:"title"`
	Summary     string    `yaml:"summary"`
	Tags        []string  `yaml:"tags"`
	Author      string    `yaml:"author"`
	PublishedAt time.Time `yaml:"published_at"`
	UpdatedAt   time.Time `yaml:"updated_at"`
	Draft       bool      `yaml:"draft"`
	Slug        string    `yaml:"slug"`
}

// Validate checks if the post has required fields and valid data
func (p *Post) Validate() error {
	if strings.TrimSpace(p.Title) == "" {
		return fmt.Errorf("post title is required")
	}
	
	if strings.TrimSpace(p.Content) == "" {
		return fmt.Errorf("post content is required")
	}
	
	if p.ID == "" {
		return fmt.Errorf("post ID is required")
	}
	
	// Validate ID format (only lowercase letters, numbers, hyphens)
	validID := regexp.MustCompile(`^[a-z0-9-]+$`)
	if !validID.MatchString(p.ID) {
		return fmt.Errorf("post ID must contain only lowercase letters, numbers, and hyphens")
	}
	
	return nil
}

// IsPublished returns true if the post is published and not in the future
func (p *Post) IsPublished() bool {
	if p.Draft {
		return false
	}
	
	if p.PublishedAt.IsZero() {
		return false
	}
	
	return p.PublishedAt.Before(time.Now()) || p.PublishedAt.Equal(time.Now())
}

// Excerpt returns a truncated version of the content
func (p *Post) Excerpt(maxLength int) string {
	if len(p.Content) <= maxLength {
		return p.Content
	}
	
	// Find the last space before maxLength to avoid cutting words
	truncated := p.Content[:maxLength]
	if lastSpace := strings.LastIndex(truncated, " "); lastSpace > 0 {
		truncated = truncated[:lastSpace]
	}
	
	return truncated + "..."
}

// RenderHTML converts the post's markdown content to HTML
func (p *Post) RenderHTML() template.HTML {
	// Create markdown parser with extensions
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock
	parser := parser.NewWithExtensions(extensions)
	
	// Create HTML renderer with options
	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)
	
	// Convert markdown to HTML
	htmlBytes := markdown.ToHTML([]byte(p.Content), parser, renderer)
	
	// Return as template.HTML to prevent escaping in templates
	return template.HTML(htmlBytes)
}

// ParseMetadata parses YAML frontmatter into metadata
func ParseMetadata(frontmatter string) (*Metadata, error) {
	// Remove YAML delimiters
	content := strings.TrimPrefix(frontmatter, "---")
	content = strings.TrimSuffix(content, "---")
	content = strings.TrimSpace(content)
	
	var metadata Metadata
	if err := yaml.Unmarshal([]byte(content), &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}
	
	return &metadata, nil
}

// GenerateID creates a URL-friendly ID from a title
func GenerateID(title string) string {
	// Convert to lowercase
	id := strings.ToLower(title)
	
	// Remove special characters and replace spaces with hyphens
	reg := regexp.MustCompile(`[^a-z0-9\s-]`)
	id = reg.ReplaceAllString(id, "")
	
	// Replace multiple spaces/hyphens with single hyphen
	reg = regexp.MustCompile(`[\s-]+`)
	id = reg.ReplaceAllString(id, "-")
	
	// Trim leading and trailing hyphens
	id = strings.Trim(id, "-")
	
	return id
}