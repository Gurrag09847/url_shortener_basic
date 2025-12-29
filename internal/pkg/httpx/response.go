package httpx

import (
	"encoding/json"
	"net/http"
)

type M map[string]any

func JSON(w http.ResponseWriter, status int, v any) error {

	w.WriteHeader(status)
	w.Header().Add("Content-Type", "application/json")

	return json.NewEncoder(w).Encode(&v)
}
