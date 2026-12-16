package framework

import (
	"encoding/json"
	"net/http"

	"demogo/src/RESTObjects"
)

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func WriteError(w http.ResponseWriter, status, code int, details, description string) {
	WriteJSON(w, status, restobjects.ErrorResponse{
		Code:        code,
		Details:     details,
		Description: description,
	})
}
