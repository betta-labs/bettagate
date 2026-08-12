package server

import (
	"net/http"

	"github.com/betta-labs/bettagate/internal/server/handler"
)

func NewRouter(h *handler.AdminHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.HealthCheck)
	return mux
}
