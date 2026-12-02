package handler

import (
	"net/http"
	"time"
)

// HealthHandler responde a comprobaciones de estado para mantener despierto el servicio o monitorearlo.
type HealthHandler struct{}

// NewHealthHandler crea un nuevo controlador de estado del servidor.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Check procesa GET/HEAD /health y responde 200 OK.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
