package normalize

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sets JSON content type and writes the status code and marshaled JSON data.
func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}
