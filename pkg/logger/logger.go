package logger

import (
	"fmt"
	"log"
	"os"
)

// Logger provides structured logging for the Kong plugin
type Logger struct {
	prefix string
}

// New creates a new logger instance
func New(prefix string) *Logger {
	return &Logger{
		prefix: prefix,
	}
}

// Info logs an informational message
func (l *Logger) Info(message string) {
	log.Printf("[%s] INFO: %s", l.prefix, message)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	log.Printf("[%s] ERROR: %s", l.prefix, message)
}

// Debug logs a debug message (only if DEBUG env var is set)
func (l *Logger) Debug(message string) {
	if os.Getenv("DEBUG") != "" {
		log.Printf("[%s] DEBUG: %s", l.prefix, message)
	}
}

// Fatal logs a fatal error and exits
func (l *Logger) Fatal(message string) {
	log.Fatalf("[%s] FATAL: %s", l.prefix, message)
}

// Infof logs a formatted informational message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.Info(fmt.Sprintf(format, args...))
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.Error(fmt.Sprintf(format, args...))
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.Debug(fmt.Sprintf(format, args...))
}

// Fatalf logs a formatted fatal error and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.Fatal(fmt.Sprintf(format, args...))
}
