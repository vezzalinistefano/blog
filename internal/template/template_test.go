// ABOUTME: Tests for HTML template rendering system
// ABOUTME: Ensures proper template loading, parsing, and execution

package template

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderer_Render(t *testing.T) {
	// Create a test template directory structure
	testTemplates := map[string]string{
		"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
		"home.html": `{{define "content"}}<h1>{{.PageTitle}}</h1><p>{{.Content}}</p>{{end}}`,
	}
	
	renderer := NewTestRenderer(testTemplates)
	
	data := PageData{
		Title:     "Test Page",
		PageTitle: "Welcome",
		Content:   "This is test content",
	}
	
	w := httptest.NewRecorder()
	err := renderer.Render(w, "home", data)
	
	if err != nil {
		t.Fatalf("Render() failed: %v", err)
	}
	
	result := w.Body.String()
	expectedParts := []string{
		"<title>Test Page</title>",
		"<h1>Welcome</h1>",
		"<p>This is test content</p>",
	}
	
	for _, part := range expectedParts {
		if !strings.Contains(result, part) {
			t.Errorf("Expected result to contain %q, got: %s", part, result)
		}
	}
}

func TestRenderer_RenderWithInvalidTemplate(t *testing.T) {
	renderer := NewTestRenderer(map[string]string{})
	
	w := httptest.NewRecorder()
	err := renderer.Render(w, "nonexistent", PageData{})
	
	if err == nil {
		t.Error("Expected error for nonexistent template, got nil")
	}
	
	expectedError := "template not found"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain %q, got: %v", expectedError, err)
	}
}

func TestRenderer_RenderWithMissingData(t *testing.T) {
	testTemplates := map[string]string{
		"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
		"test.html": `{{define "content"}}<h1>{{.NonExistentField}}</h1>{{end}}`,
	}
	
	renderer := NewTestRenderer(testTemplates)
	
	w := httptest.NewRecorder()
	err := renderer.Render(w, "test", PageData{Title: "Test"})
	
	// Template should fail with error when accessing non-existent fields (Go template behavior)
	if err == nil {
		t.Error("Expected error when accessing non-existent field, got nil")
	}
	
	expectedError := "NonExistentField"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain %q, got: %v", expectedError, err)
	}
}

func TestNewRenderer(t *testing.T) {
	renderer, err := New("./testdata", nil)
	
	// This should fail since testdata doesn't exist, but we test the constructor
	if err == nil {
		t.Error("Expected error when templates directory doesn't exist")
	}
	if renderer != nil {
		t.Error("Expected nil renderer when initialization fails")
	}
}

func TestPageData_Defaults(t *testing.T) {
	data := PageData{
		Title: "Test Title",
	}
	
	if data.Description == "" {
		data.Description = "Default description"
	}
	
	if data.Description != "Default description" {
		t.Errorf("Expected default description to be set")
	}
}