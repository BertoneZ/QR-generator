package service

import (
	"strings"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

const defaultQRSize = 480

// QRService encapsula las reglas de negocio para generar imágenes de códigos QR.
type QRService struct {
	encoder domain.QREncoder
}

// NewQRService construye un nuevo servicio de generación de códigos QR.
func NewQRService(encoder domain.QREncoder) *QRService {
	return &QRService{encoder: encoder}
}

// Generate valida el contenido y devuelve la imagen PNG del código QR.
func (s *QRService) Generate(value string) ([]byte, error) {
	if strings.TrimSpace(value) == "" {
		return nil, apperrors.Validation("El contenido del código QR no puede estar vacío.")
	}

	pngBytes, err := s.encoder.EncodePNG(value, defaultQRSize)
	if err != nil {
		return nil, apperrors.Validation("El contenido es demasiado largo para un código QR.")
	}
	return pngBytes, nil
}
