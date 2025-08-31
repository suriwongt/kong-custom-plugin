package utils

import (
	"fmt"
	"strings"
	"time"
)

// Utils provides common utility functions for the Kong plugin
type Utils struct{}

// New creates a new Utils instance
func New() *Utils {
	return &Utils{}
}

// SanitizeString removes potentially harmful characters from input
func (u *Utils) SanitizeString(input string) string {
	// Remove control characters and normalize whitespace
	cleaned := strings.ReplaceAll(input, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")
	
	// Trim and collapse multiple spaces
	cleaned = strings.TrimSpace(cleaned)
	return strings.Join(strings.Fields(cleaned), " ")
}

// FormatHeader creates a properly formatted HTTP header value
func (u *Utils) FormatHeader(key, value string) string {
	return fmt.Sprintf("%s: %s", strings.Title(key), u.SanitizeString(value))
}

// GetTimestamp returns current timestamp in RFC3339 format
func (u *Utils) GetTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// TruncateString truncates a string to specified length with ellipsis
func (u *Utils) TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// IsValidMethod checks if HTTP method is valid
func (u *Utils) IsValidMethod(method string) bool {
	validMethods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}
	method = strings.ToUpper(method)
	for _, valid := range validMethods {
		if method == valid {
			return true
		}
	}
	return false
}

// ExtractHostFromURL extracts hostname from URL string
func (u *Utils) ExtractHostFromURL(urlStr string) string {
	// Simple host extraction - remove protocol and path
	if strings.HasPrefix(urlStr, "http://") {
		urlStr = urlStr[7:]
	} else if strings.HasPrefix(urlStr, "https://") {
		urlStr = urlStr[8:]
	}
	
	// Remove path if present
	if idx := strings.Index(urlStr, "/"); idx != -1 {
		urlStr = urlStr[:idx]
	}
	
	// Remove port if present
	if idx := strings.Index(urlStr, ":"); idx != -1 {
		urlStr = urlStr[:idx]
	}
	
	return urlStr
}
