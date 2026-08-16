package response

const (
	CodeInvalidRequest             = "INVALID_REQUEST"
	CodeValidationError            = "VALIDATION_ERROR"
	CodeUnauthorized               = "UNAUTHORIZED"
	CodeInvalidCredentials         = "INVALID_CREDENTIALS"
	CodeUserAlreadyExists          = "USER_ALREADY_EXISTS"
	CodeUserNotFound               = "USER_NOT_FOUND"
	CodeInternalError              = "INTERNAL_ERROR"
	CodeAuthorizationRequired      = "AUTHORIZATION_REQUIRED"
	CodeInvalidAuthorizationHeader = "INVALID_AUTHORIZATION_HEADER"
	CodeInvalidToken               = "INVALID_TOKEN"
	CodeRouteNotFound              = "ROUTE_NOT_FOUND"
	CodeMethodNotAllowed           = "METHOD_NOT_ALLOWED"
)

// Error
type Error struct {
	Error ErrorContent `json:"error"`
} // @name v1.Error

// ErrorContent
type ErrorContent struct {
	Code    string        `json:"code"              examples:"INVALID_REQUEST"`
	Message string        `json:"message"           examples:"invalid request body"`
	Details []ErrorDetail `json:"details,omitempty"`
} // @name v1.ErrorContent

// ErrorDetail
type ErrorDetail struct {
	Field   string `json:"field"   examples:"email"`
	Message string `json:"message" examples:"email must be a valid email address"`
} // @name v1.ErrorDetail

// NewError
func NewError(code, message string) Error {
	return Error{
		Error: ErrorContent{
			Code:    code,
			Message: message,
		},
	}
}

// NewErrorWithDetails
func NewErrorWithDetails(code, message string, details []ErrorDetail) Error {
	return Error{
		Error: ErrorContent{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}
