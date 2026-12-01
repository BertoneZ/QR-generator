package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/service"
)

// QRHandler atiende las peticiones HTTP de generación de imágenes QR.
type QRHandler struct {
	qrService *service.QRService
}

// NewQRHandler crea un controlador para códigos QR.
func NewQRHandler(qrService *service.QRService) *QRHandler {
	return &QRHandler{qrService: qrService}
}

// Generate procesa POST /api/qr y escribe la imagen PNG resultante.
func (h *QRHandler) Generate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperrors.WriteHTTP(w, apperrors.Validation("No se pudo leer el contenido para el código QR."))
		return
	}

	pngBytes, err := h.qrService.Generate(req.Value)
	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(pngBytes); err != nil {
		log.Printf("Error al enviar el código QR: %v", err)
	}
}
