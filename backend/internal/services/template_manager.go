package services

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"path/filepath"
	"strings"
	textTemplate "text/template"
)

//go:embed emails/templates/*
var templateFS embed.FS

// TemplateManager handles loading and rendering of email templates
type TemplateManager struct {
	htmlTemplates map[string]*template.Template
	textTemplates map[string]*textTemplate.Template
}

// NewTemplateManager creates a new template manager and loads all templates
func NewTemplateManager() (*TemplateManager, error) {
	tm := &TemplateManager{
		htmlTemplates: make(map[string]*template.Template),
		textTemplates: make(map[string]*textTemplate.Template),
	}

	// Load all template files
	if err := tm.loadTemplates(); err != nil {
		return nil, fmt.Errorf("failed to load templates: %w", err)
	}

	return tm, nil
}

// loadTemplates loads all HTML and text templates from the embedded filesystem
func (tm *TemplateManager) loadTemplates() error {
	// Read all files in the templates directory
	entries, err := templateFS.ReadDir("emails/templates")
	if err != nil {
		return fmt.Errorf("failed to read templates directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()
		ext := filepath.Ext(filename)
		baseName := strings.TrimSuffix(filename, ext)

		templatePath := filepath.Join("emails/templates", filename)
		content, err := templateFS.ReadFile(templatePath)
		if err != nil {
			return fmt.Errorf("failed to read template file %s: %w", filename, err)
		}

		switch ext {
		case ".html":
			tmpl, err := template.New(baseName).Parse(string(content))
			if err != nil {
				return fmt.Errorf("failed to parse HTML template %s: %w", filename, err)
			}
			tm.htmlTemplates[baseName] = tmpl

		case ".txt":
			tmpl, err := textTemplate.New(baseName).Parse(string(content))
			if err != nil {
				return fmt.Errorf("failed to parse text template %s: %w", filename, err)
			}
			tm.textTemplates[baseName] = tmpl
		}
	}

	return nil
}

// RenderTemplate renders both HTML and text versions of a template
func (tm *TemplateManager) RenderTemplate(templateName string, data interface{}) (*EmailTemplate, error) {
	htmlTemplate, htmlExists := tm.htmlTemplates[templateName]
	textTemplate, textExists := tm.textTemplates[templateName]

	if !htmlExists && !textExists {
		return nil, fmt.Errorf("template %s not found", templateName)
	}

	var htmlContent, textContent string
	var err error

	// Render HTML template
	if htmlExists {
		var htmlBuf bytes.Buffer
		if err = htmlTemplate.Execute(&htmlBuf, data); err != nil {
			return nil, fmt.Errorf("failed to render HTML template %s: %w", templateName, err)
		}
		htmlContent = htmlBuf.String()
	}

	// Render text template
	if textExists {
		var textBuf bytes.Buffer
		if err = textTemplate.Execute(&textBuf, data); err != nil {
			return nil, fmt.Errorf("failed to render text template %s: %w", templateName, err)
		}
		textContent = textBuf.String()
	}

	// Extract subject from HTML template if available (look for <title> tag)
	subject := tm.extractSubjectFromHTML(htmlContent)
	if subject == "" {
		subject = fmt.Sprintf("YourVideoAgent - %s", strings.Title(strings.ReplaceAll(templateName, "_", " ")))
	}

	return &EmailTemplate{
		Subject:     subject,
		HTMLContent: htmlContent,
		TextContent: textContent,
	}, nil
}

// extractSubjectFromHTML extracts the subject line from the HTML template's <title> tag
func (tm *TemplateManager) extractSubjectFromHTML(htmlContent string) string {
	// Simple extraction of title tag content
	start := strings.Index(htmlContent, "<title>")
	if start == -1 {
		return ""
	}
	start += 7 // length of "<title>"

	end := strings.Index(htmlContent[start:], "</title>")
	if end == -1 {
		return ""
	}

	return strings.TrimSpace(htmlContent[start : start+end])
}

// GetAvailableTemplates returns a list of all available template names
func (tm *TemplateManager) GetAvailableTemplates() []string {
	templates := make(map[string]bool)

	for name := range tm.htmlTemplates {
		templates[name] = true
	}

	for name := range tm.textTemplates {
		templates[name] = true
	}

	var result []string
	for name := range templates {
		result = append(result, name)
	}

	return result
}
