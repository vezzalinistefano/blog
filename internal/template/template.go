// ABOUTME: HTML template rendering system with caching and error handling
// ABOUTME: Provides clean interface for rendering templates with data

package template

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/vezzalinistefano/blog/internal/logger"
)

// PageData represents the common data structure for all templates
type PageData struct {
	Title       string
	Description string
	PageTitle   string
	Content     string
	Data        interface{} // Additional page-specific data
}

// Renderer handles template parsing and execution
type Renderer struct {
	templates map[string]*template.Template
	logger    logger.Logger
}

// New creates a new template renderer
func New(templatesDir string, l logger.Logger) (*Renderer, error) {
	templates := make(map[string]*template.Template)
	
	// Define template names to parse
	templateNames := []string{"home", "posts", "post"}
	
	// Parse base template first
	basePattern := filepath.Join(templatesDir, "base.html")
	
	for _, name := range templateNames {
		// Parse base template and the specific page template together
		templateFiles := []string{
			basePattern,
			filepath.Join(templatesDir, name+".html"),
		}
		
		tmpl, err := template.ParseFiles(templateFiles...)
		if err != nil {
			return nil, fmt.Errorf("failed to parse template %s: %w", name, err)
		}
		
		templates[name] = tmpl
	}
	
	return &Renderer{
		templates: templates,
		logger:    l,
	}, nil
}

// Render executes a template with the given data
func (r *Renderer) Render(w http.ResponseWriter, templateName string, data PageData) error {
	// Set default description if empty
	if data.Description == "" {
		data.Description = "ZZave Blog - A modern blog powered by Go and HTMX"
	}
	
	// Get the specific template
	tmpl, exists := r.templates[templateName]
	if !exists {
		return fmt.Errorf("template not found: %s", templateName)
	}
	
	// Execute the base template which will include the content block
	err := tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		r.logger.Error("template rendering failed", 
			"template", templateName, 
			"error", err.Error())
		return fmt.Errorf("failed to render template %s: %w", templateName, err)
	}
	
	r.logger.Debug("template rendered successfully", 
		"template", templateName,
		"title", data.Title)
	
	return nil
}

// TestRenderer is a test helper for unit testing
type TestRenderer struct {
	templates map[string]string
}

// NewTestRenderer creates a renderer for testing with in-memory templates
func NewTestRenderer(templates map[string]string) *TestRenderer {
	return &TestRenderer{
		templates: templates,
	}
}

// Render executes a test template
func (tr *TestRenderer) Render(w http.ResponseWriter, templateName string, data PageData) error {
	// Build template from test data
	var tmpl *template.Template
	var err error
	
	// Find the base template and the specific template
	baseContent, hasBase := tr.templates["base.html"]
	templateFile := templateName + ".html"
	templateContent, hasTemplate := tr.templates[templateFile]
	
	if !hasTemplate {
		return fmt.Errorf("template not found: %s", templateName)
	}
	
	if hasBase {
		// Parse base template first
		tmpl, err = template.New("base.html").Parse(baseContent)
		if err != nil {
			return fmt.Errorf("failed to parse base template: %w", err)
		}
		
		// Parse the specific template
		_, err = tmpl.New(templateFile).Parse(templateContent)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", templateFile, err)
		}
		
		// Execute base template
		return tmpl.Execute(w, data)
	} else {
		// Parse and execute single template
		tmpl, err = template.New(templateFile).Parse(templateContent)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", templateFile, err)
		}
		
		return tmpl.Execute(w, data)
	}
}

// Helper function to get template name from file path
func getTemplateName(filePath string) string {
	base := filepath.Base(filePath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}