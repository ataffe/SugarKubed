package v1

type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e APIError) Error() string {
	return e.Message
}

var (
	ErrBadRequest           = &APIError{Status: 400, Code: "BAD_REQUEST", Message: "Invalid request."}
	ErrInternalServiceError = &APIError{Status: 500, Code: "INTERNAL_SERVICE_ERROR", Message: "An internal service error occurred."}
)
