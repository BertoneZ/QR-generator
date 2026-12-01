package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/storage"
)

// LocalFileHandler sirve de forma segura los archivos subidos localmente cuando no se usa Supabase.
type LocalFileHandler struct {
	uploadsDir string
}

// NewLocalFileHandler crea un controlador para servir objetos almacenados en disco local.
func NewLocalFileHandler(uploadsDir string) *LocalFileHandler {
	return &LocalFileHandler{uploadsDir: uploadsDir}
}

// Serve entrega GET /uploads/{object} bloqueando path traversal y scripts embebidos.
func (h *LocalFileHandler) Serve(w http.ResponseWriter, r *http.Request) {
	objectName := r.PathValue("object")
	if !storage.ValidObjectName.MatchString(objectName) {
		apperrors.WriteHTTP(w, apperrors.NotFound("El archivo solicitado no existe."))
		return
	}

	fullPath := filepath.Join(h.uploadsDir, filepath.Base(objectName))
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		apperrors.WriteHTTP(w, apperrors.NotFound("El archivo solicitado no existe."))
		return
	}

	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, fullPath)
}
