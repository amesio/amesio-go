// Copyright (c) Amesio <support@amesio.com>

// Package amesio provides typed error types for the Amesio API.
package amesio

import "fmt"

// AmesioError is the base error for all Amesio API errors.
type AmesioError struct {
	Message    string
	StatusCode int
	Body       interface{}
}

func (e *AmesioError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("AmesioError [%d]: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("AmesioError [%d]", e.StatusCode)
}

// ValidationError is raised when the request input is invalid (400).
type ValidationError struct {
	AmesioError
}

// UnauthorizedError is raised when authentication fails (401).
type UnauthorizedError struct {
	AmesioError
}

// ForbiddenError is raised when the user lacks permission (403).
type ForbiddenError struct {
	AmesioError
}

// NotFoundError is raised when the resource is not found (404).
type NotFoundError struct {
	AmesioError
}

// ConflictError is raised when a resource conflict occurs (409).
type ConflictError struct {
	AmesioError
}

// RateLimitError is raised when the rate limit is exceeded (429).
type RateLimitError struct {
	AmesioError
}

// ServerError is raised when the server encounters an error (5xx).
type ServerError struct {
	AmesioError
}

// NewErrorFromStatus creates a typed error based on the HTTP status code.
func NewErrorFromStatus(statusCode int, message string, body interface{}) error {
	base := AmesioError{
		Message:    message,
		StatusCode: statusCode,
		Body:       body,
	}

	switch {
	case statusCode == 400:
		return &ValidationError{AmesioError: base}
	case statusCode == 401:
		return &UnauthorizedError{AmesioError: base}
	case statusCode == 403:
		return &ForbiddenError{AmesioError: base}
	case statusCode == 404:
		return &NotFoundError{AmesioError: base}
	case statusCode == 409:
		return &ConflictError{AmesioError: base}
	case statusCode == 429:
		return &RateLimitError{AmesioError: base}
	case statusCode >= 500:
		return &ServerError{AmesioError: base}
	default:
		return &base
	}
}
