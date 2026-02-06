package errors

import (
	"fmt"
)

// AppError represents an application error with localization support
type AppError struct {
	Code    ErrorCode              // Error code for localization
	Message string                 // Fallback message (should not be exposed to users in production)
	Details map[string]interface{} // Additional error details
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return string(e.Code)
}

// New creates a new application error
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: nil,
	}
}

// WithDetails creates a new error with additional details
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Details: details,
	}
}

// Wrap wraps an error with an error code
func Wrap(code ErrorCode, err error) *AppError {
	if err == nil {
		return nil
	}
	return &AppError{
		Code:    code,
		Message: err.Error(),
		Details: nil,
	}
}

// Wrapf wraps an error with formatting
func Wrapf(code ErrorCode, err error, format string, args ...interface{}) *AppError {
	if err == nil {
		return nil
	}
	return &AppError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Details: nil,
	}
}

// Is checks if an error is of a specific type
func Is(err error, code ErrorCode) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == code
	}
	return false
}

// GetCode extracts the error code from an error
func GetCode(err error) ErrorCode {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code
	}
	return InternalError
}

// Err returns an error from ErrorCode without message (uses localized message)
func (c ErrorCode) Err() error {
	return &AppError{Code: c}
}

// Msg returns an error from ErrorCode with fallback message
func (c ErrorCode) Msg(message string) error {
	return &AppError{Code: c, Message: message}
}

// With returns an error from ErrorCode with details
func (c ErrorCode) With(details map[string]interface{}) error {
	return &AppError{Code: c, Details: details}
}
