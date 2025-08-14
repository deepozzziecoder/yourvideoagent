package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateManager(t *testing.T) {
	tm, err := NewTemplateManager()
	require.NoError(t, err, "Should create template manager without error")

	t.Run("LoadTemplates", func(t *testing.T) {
		templates := tm.GetAvailableTemplates()
		expectedTemplates := []string{
			"welcome",
			"email_verification",
			"payment_receipt",
			"low_credits",
			"credits_purchased",
			"admin_new_user",
			"admin_new_subscription",
			"password_reset",
		}

		for _, expected := range expectedTemplates {
			assert.Contains(t, templates, expected, "Should have template: %s", expected)
		}
	})

	t.Run("RenderWelcomeTemplate", func(t *testing.T) {
		data := map[string]interface{}{
			"Name":             "John Doe",
			"OrganizationName": "Test Corp",
		}

		template, err := tm.RenderTemplate("welcome", data)
		require.NoError(t, err, "Should render welcome template without error")
		assert.NotEmpty(t, template.HTMLContent, "HTML content should not be empty")
		assert.NotEmpty(t, template.TextContent, "Text content should not be empty")
		assert.Contains(t, template.HTMLContent, "John Doe", "Should contain user name")
		assert.Contains(t, template.HTMLContent, "Test Corp", "Should contain organization name")
		assert.Contains(t, template.TextContent, "John Doe", "Text should contain user name")
		assert.Contains(t, template.TextContent, "Test Corp", "Text should contain organization name")
	})

	t.Run("RenderEmailVerificationTemplate", func(t *testing.T) {
		data := map[string]interface{}{
			"Name":             "Jane Smith",
			"VerificationLink": "https://example.com/verify/abc123",
		}

		template, err := tm.RenderTemplate("email_verification", data)
		require.NoError(t, err, "Should render email verification template without error")
		assert.Contains(t, template.HTMLContent, "Jane Smith", "Should contain user name")
		assert.Contains(t, template.HTMLContent, "https://example.com/verify/abc123", "Should contain verification link")
		assert.Contains(t, template.TextContent, "Jane Smith", "Text should contain user name")
		assert.Contains(t, template.TextContent, "https://example.com/verify/abc123", "Text should contain verification link")
	})

	t.Run("RenderPaymentReceiptTemplate", func(t *testing.T) {
		data := map[string]interface{}{
			"Name":          "Bob Johnson",
			"Amount":        "$99.00",
			"PlanName":      "Pro Plan",
			"Credits":       "100",
			"InvoiceNumber": "INV-2023-001",
			"Date":          "January 15, 2023",
		}

		template, err := tm.RenderTemplate("payment_receipt", data)
		require.NoError(t, err, "Should render payment receipt template without error")
		assert.Contains(t, template.HTMLContent, "Bob Johnson", "Should contain customer name")
		assert.Contains(t, template.HTMLContent, "$99.00", "Should contain amount")
		assert.Contains(t, template.HTMLContent, "Pro Plan", "Should contain plan name")
		assert.Contains(t, template.HTMLContent, "100", "Should contain credits")
		assert.Contains(t, template.HTMLContent, "INV-2023-001", "Should contain invoice number")
	})

	t.Run("RenderNonExistentTemplate", func(t *testing.T) {
		_, err := tm.RenderTemplate("non_existent", map[string]interface{}{})
		assert.Error(t, err, "Should return error for non-existent template")
		assert.Contains(t, err.Error(), "template non_existent not found", "Should specify template not found")
	})

	t.Run("ExtractSubjectFromHTML", func(t *testing.T) {
		htmlWithTitle := `<html><head><title>Test Subject</title></head><body>Content</body></html>`
		subject := tm.extractSubjectFromHTML(htmlWithTitle)
		assert.Equal(t, "Test Subject", subject, "Should extract subject from title tag")

		htmlWithoutTitle := `<html><head></head><body>Content</body></html>`
		subject = tm.extractSubjectFromHTML(htmlWithoutTitle)
		assert.Empty(t, subject, "Should return empty string when no title tag")
	})
}
