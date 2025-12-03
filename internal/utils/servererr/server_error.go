package servererr

type ServerError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func NewError(code ErrorCode, message string) *ServerError {
	return &ServerError{
		Code:    code,
		Message: message,
	}
}

func (e *ServerError) Error() string {
	return e.Message
}

func NewBadRequest(message string) *ServerError {
	return &ServerError{
		Code:    ErrorCodeBadRequest,
		Message: message,
	}
}

func NewNotFound(message string) *ServerError {
	return &ServerError{
		Code:    ErrorCodeNotFound,
		Message: message,
	}
}

func NewInternalServer(message string) *ServerError {
	return &ServerError{
		Code:    ErrorCodeInternalServerError,
		Message: message,
	}
}
