package handler

import (
	"net/http"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/service"
)

// UploadHandler atiende la subida directa de archivos para códigos QR estáticos.
type UploadHandler struct {
	uploadService *service.UploadService
}

// NewUploadHandler crea un controlador de subida de archivos.
func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{uploadService: uploadService}
}

// Upload procesa POST /api/upload.
func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if !h.uploadService.IsConfigured() {
		apperrors.WriteHTTP(w, apperrors.ServiceUnavailable(""))
		return
	}

	filename, content, _, err := parseMultipartUpload(w, r, h.uploadService.MaxFileSize())
	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}

	publicURL, err := h.uploadService.Upload(r.Context(), filename, content)
	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]string{"url": publicURL})
}
