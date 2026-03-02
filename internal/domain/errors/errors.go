package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents a domain error with HTTP metadata.
type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	Details    map[string]any
}

func (e *AppError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.Details) == 0 {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Details)
}

func Validation(details map[string]any) *AppError {
	return &AppError{Code: "validation.invalid_argument", Message: "invalid argument", HTTPStatus: http.StatusBadRequest, Details: details}
}

func InternalUnexpected(msg string) *AppError {
	return &AppError{Code: "internal.unexpected", Message: msg, HTTPStatus: http.StatusInternalServerError}
}

func HTTPStatus(err error) int {
	var ae *AppError
	if errors.As(err, &ae) && ae.HTTPStatus != 0 {
		return ae.HTTPStatus
	}
	return http.StatusInternalServerError
}

func Code(err error) string {
	if err == nil {
		return "internal.unexpected"
	}
	var ae *AppError
	if errors.As(err, &ae) && ae.Code != "" {
		return ae.Code
	}
	return "internal.unexpected"
}

func Details(err error) map[string]any {
	if err == nil {
		return nil
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Details
	}
	return nil
}

func Message(err error) string {
	var ae *AppError
	if errors.As(err, &ae) && ae.Message != "" {
		return ae.Message
	}
	return "internal error"
}
