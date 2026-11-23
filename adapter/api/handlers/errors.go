package handlers

type ErrorResponse struct {
	Message string `json:"message"`
}

var (
	ErrInvalidRequest = ErrorResponse{Message: "Invalid request"}
	ErrLoginFailed    = ErrorResponse{Message: "Login failed"}
	ErrServerError    = ErrorResponse{Message: "Server internal error"}
)

func FromDomainErr(err error) ErrorResponse {
	return ErrorResponse{Message: err.Error()}
}
