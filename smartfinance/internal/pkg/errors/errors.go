package errors

import "errors"

type AppError struct {
	Code     int
	Message  string
	HttpCode int
	Err      error
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

var (
	ErrNotFound       = &AppError{Code: 10004, HttpCode: 404, Message: "resource not found"}
	ErrInvalidInput   = &AppError{Code: 10001, HttpCode: 400, Message: "invalid input"}
	ErrUnauthorized   = &AppError{Code: 10002, HttpCode: 401, Message: "unauthorized"}
	ErrDuplicateEntry = &AppError{Code: 10005, HttpCode: 409, Message: "resource already exists"}
	ErrInternal       = &AppError{Code: 10006, HttpCode: 500, Message: "internal server error"}
	ErrLLMError       = &AppError{Code: 20001, HttpCode: 502, Message: "LLM API error"}
	ErrRateLimited    = &AppError{Code: 20002, HttpCode: 429, Message: "rate limited"}
)

func NewAppError(httpCode int, code int, message string) *AppError {
	return &AppError{Code: code, HttpCode: httpCode, Message: message}
}

func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

func GetAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}
