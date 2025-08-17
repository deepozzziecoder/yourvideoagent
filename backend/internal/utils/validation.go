package utils

import (
	"fmt"
	"net/mail"
	"strings"
)

// ValidationError represents a validation error
type ValidationError string

func (e ValidationError) Error() string {
	return string(e)
}

// ValidateBotConfigRequest validates a bot configuration request
func ValidateBotConfigRequest(req interface{}) error {
	// Type assertion to get the actual request type
	// We'll use reflection or type assertion based on the actual request type
	// For now, let's create a generic validation interface

	if validator, ok := req.(BotConfigValidator); ok {
		return validator.Validate()
	}

	return nil
}

// BotConfigValidator interface for types that can validate themselves
type BotConfigValidator interface {
	Validate() error
}

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email format: %w", err)
	}

	return nil
}

// ValidateEmailProvider validates email provider settings
func ValidateEmailProvider(provider string, imapHost, smtpHost string, imapPort, smtpPort int) error {
	switch strings.ToLower(provider) {
	case "gmail":
		// Gmail has specific defaults
		if imapHost == "" {
			return fmt.Errorf("IMAP host is required for Gmail")
		}
		if smtpHost == "" {
			return fmt.Errorf("SMTP host is required for Gmail")
		}
	case "outlook":
		// Outlook has specific defaults
		if imapHost == "" {
			return fmt.Errorf("IMAP host is required for Outlook")
		}
	case "imap":
		// Generic IMAP requires host settings
		if imapHost == "" {
			return fmt.Errorf("IMAP host is required for generic IMAP")
		}
		if imapPort <= 0 || imapPort > 65535 {
			return fmt.Errorf("invalid IMAP port: %d", imapPort)
		}
	case "exchange":
		// Exchange requires specific configuration
		if imapHost == "" {
			return fmt.Errorf("IMAP host is required for Exchange")
		}
	default:
		return fmt.Errorf("unsupported email provider: %s", provider)
	}

	return nil
}

// ValidateBotPurpose validates bot purpose
func ValidateBotPurpose(purpose string) error {
	validPurposes := []string{"interview", "sales", "support", "training", "team_meeting", "general"}

	for _, valid := range validPurposes {
		if purpose == valid {
			return nil
		}
	}

	return fmt.Errorf("invalid bot purpose: %s. Must be one of: %s", purpose, strings.Join(validPurposes, ", "))
}

// ValidateStringLength validates string length constraints
func ValidateStringLength(value, fieldName string, min, max int) error {
	length := len(value)
	if length < min {
		return fmt.Errorf("%s must be at least %d characters", fieldName, min)
	}
	if length > max {
		return fmt.Errorf("%s must be at most %d characters", fieldName, max)
	}
	return nil
}
