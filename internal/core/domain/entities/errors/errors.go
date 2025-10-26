package k_errors

import "errors"

var (
	ErrNotFound           = errors.New("NOT_FOUND")
	ErrRateLimited        = errors.New("RATE_LIMITED")
	ErrAlreadyExists      = errors.New("ALREADY_EXISTS")
	ErrUserExists         = errors.New("USER_ALREADY_EXISTS")
	ErrInvalidCredentials = errors.New("INVALID_CREDENTIALS")
	ErrTokenInvalid       = errors.New("TOKEN_INVALID")
	ErrTokenExpired       = errors.New("TOKEN_EXPIRED")
)
