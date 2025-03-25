package models

import "net/http"

// StandardResponse is a wrapper for all API responses
type StandardResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorData  `json:"error,omitempty"`
}

// ErrorData contains error information
type ErrorData struct {
	Code    int    `json:"code,omitempty"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(data interface{}) StandardResponse {
	return StandardResponse{
		Success: true,
		Data:    data,
	}
}

// NewErrorResponse creates a new error response
func NewErrorResponse(statuscode int, message string) StandardResponse {
	return StandardResponse{
		Success: false,
		Error: &ErrorData{
			Code:    statuscode,
			Error:   http.StatusText(statuscode),
			Message: message,
		},
	}
}

// LoginResponse is the data response after successful login
type LoginResponse struct {
	User      User   `json:"user"`
	SessionID string `json:"session_id"`
}
