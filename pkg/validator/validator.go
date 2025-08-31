package validator

import (
	"fmt"
	"net/url"
	"regexp"
)

// Validator provides validation utilities for Kong plugin
type Validator struct{}

// New creates a new validator instance
func New() *Validator {
	return &Validator{}
}

// ValidateMessage validates plugin message configuration
func (v *Validator) ValidateMessage(message string) error {
	if len(message) > 255 {
		return fmt.Errorf("message too long: maximum 255 characters, got %d", len(message))
	}
	
	// Check for potentially harmful content
	if matched, _ := regexp.MatchString(`[<>\"'&]`, message); matched {
		return fmt.Errorf("message contains invalid characters: < > \" ' &")
	}
	
	return nil
}

// ValidateURL validates URL format
func (v *Validator) ValidateURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("URL cannot be empty")
	}
	
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}
	
	if parsedURL.Scheme == "" {
		return fmt.Errorf("URL must include scheme (http/https)")
	}
	
	if parsedURL.Host == "" {
		return fmt.Errorf("URL must include host")
	}
	
	return nil
}

// ValidateStatusCode validates HTTP status codes
func (v *Validator) ValidateStatusCode(code int) error {
	if code < 100 || code > 599 {
		return fmt.Errorf("invalid HTTP status code: %d (must be between 100-599)", code)
	}
	return nil
}

// ValidateHost validates hostname format
func (v *Validator) ValidateHost(host string) error {
	if host == "" {
		return fmt.Errorf("host cannot be empty")
	}
	
	// Basic hostname validation
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9.-]+$`, host); !matched {
		return fmt.Errorf("invalid host format: %s", host)
	}
	
	return nil
}
