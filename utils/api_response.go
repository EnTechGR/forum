package utils

import (
	"encoding/json"
	"forum/models"
	"net/http"
)

// RespondWithJSON sends a JSON response with the given status code
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"success":false,"error":{"code":500,"error":"Internal Server Error","message":"Failed to encode response"}}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// RespondWithError sends an error response with the given status code
func RespondWithError(w http.ResponseWriter, code int, message string) {
	errorResponse := models.NewErrorResponse(code, message)
	RespondWithJSON(w, code, errorResponse)
}

// RespondWithSuccess sends a success response with the given data
func RespondWithSuccess(w http.ResponseWriter, code int, data interface{}) {
	successResponse := models.NewSuccessResponse(data)
	RespondWithJSON(w, code, successResponse)
}
