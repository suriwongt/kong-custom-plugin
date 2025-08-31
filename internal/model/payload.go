package model

import "time"

// Payload represents the standard response payload structure
type Payload struct {
	Plugin    string    `json:"plugin"`
	Timestamp time.Time `json:"timestamp"`
	Processed bool      `json:"processed"`
	Status    string    `json:"status,omitempty"`
}

// NewPayload creates a new payload with default values
func NewPayload(message string) *Payload {
	return &Payload{
		Plugin:    "myplugin",
		Timestamp: time.Now().UTC(),
		Processed: true,
		Status:    "success",
	}
}

// ErrorPayload creates an error payload
func ErrorPayload(message, errorMsg string) *Payload {
	return &Payload{
		Plugin:    "myplugin",
		Timestamp: time.Now().UTC(),
		Processed: false,
		Status:    "error: " + errorMsg,
	}
}
