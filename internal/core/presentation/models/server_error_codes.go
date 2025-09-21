package presentation_models

type ServerErrorCode string

const (
	ErrInternal       ServerErrorCode = "internal_error"
	ErrInvalidRequest ServerErrorCode = "invalid_request"
	ErrUnauthorized   ServerErrorCode = "unauthorized"
	ErrForbidden      ServerErrorCode = "forbidden"
	ErrNotFound       ServerErrorCode = "not_found"
	ErrRateLimit      ServerErrorCode = "rate_limit_exceeded"
	ErrServiceUnavail ServerErrorCode = "service_unavailable"
)

type ServerErrorResponse struct {
	Code    ServerErrorCode `json:"error_code"`
	Message string          `json:"error_msg"`
}
