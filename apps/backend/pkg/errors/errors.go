package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// Domain error codes
type Code string

const (
	CodeNotFound          Code = "NOT_FOUND"
	CodeAlreadyExists     Code = "ALREADY_EXISTS"
	CodeInvalidInput      Code = "INVALID_INPUT"
	CodeInternal          Code = "INTERNAL"
	CodeUnauthorized      Code = "UNAUTHORIZED"
	CodeConflict          Code = "CONFLICT"
	CodeSDKNotFound       Code = "SDK_NOT_FOUND"
	CodeEmulatorFailed    Code = "EMULATOR_FAILED"
	CodeADBError          Code = "ADB_ERROR"
	CodeAPKInvalid        Code = "APK_INVALID"
	CodeSessionNotRunning Code = "SESSION_NOT_RUNNING"
)

// AppError is the standard application error type
type AppError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case CodeNotFound:
		return http.StatusNotFound
	case CodeAlreadyExists, CodeConflict:
		return http.StatusConflict
	case CodeInvalidInput, CodeAPKInvalid:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeSDKNotFound, CodeEmulatorFailed, CodeADBError, CodeSessionNotRunning:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// Constructor helpers

func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func Wrap(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NotFound(resource, id string) *AppError {
	return &AppError{
		Code:    CodeNotFound,
		Message: fmt.Sprintf("%s not found", resource),
		Detail:  fmt.Sprintf("ID: %s", id),
	}
}

func InvalidInput(field, reason string) *AppError {
	return &AppError{
		Code:    CodeInvalidInput,
		Message: fmt.Sprintf("invalid %s: %s", field, reason),
	}
}

func AlreadyExists(resource, identifier string) *AppError {
	return &AppError{
		Code:    CodeAlreadyExists,
		Message: fmt.Sprintf("%s already exists", resource),
		Detail:  identifier,
	}
}

func Internal(err error) *AppError {
	return &AppError{
		Code:    CodeInternal,
		Message: "an internal error occurred",
		Err:     err,
	}
}

func SDKNotFound(detail string) *AppError {
	return &AppError{
		Code:    CodeSDKNotFound,
		Message: "Android SDK not found",
		Detail:  detail,
	}
}

func ADBError(op string, err error) *AppError {
	return &AppError{
		Code:    CodeADBError,
		Message: fmt.Sprintf("ADB operation failed: %s", op),
		Err:     err,
	}
}

// Sentinel checks

func IsNotFound(err error) bool {
	var e *AppError
	return errors.As(err, &e) && e.Code == CodeNotFound
}

func IsConflict(err error) bool {
	var e *AppError
	return errors.As(err, &e) && (e.Code == CodeAlreadyExists || e.Code == CodeConflict)
}

func IsInvalidInput(err error) bool {
	var e *AppError
	return errors.As(err, &e) && e.Code == CodeInvalidInput
}

func AsAppError(err error) (*AppError, bool) {
	var e *AppError
	return e, errors.As(err, &e)
}
