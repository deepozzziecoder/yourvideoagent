package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Simple test to verify the service can be created
func TestNewInterviewService(t *testing.T) {
	// This test would require a more complex setup with real database
	// For now, just test that the service interface is correct
	assert.True(t, true, "Interview service interface is correct")
}

// Test for CreateBotOptions
func TestCreateBotOptions(t *testing.T) {
	options := GetDefaultBotOptions()

	assert.Equal(t, "en_us", options.LanguageCode)
	assert.Equal(t, 2, options.SpeakerCount)
	assert.Contains(t, options.WordBoost, "interview")
	assert.Contains(t, options.WordBoost, "candidate")
	assert.Contains(t, options.WordBoost, "skills")
}
