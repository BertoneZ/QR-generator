package service

import (
	"context"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

// UploadService gestiona la subida directa de archivos para códigos QR estáticos.
type UploadService struct {
	storage     domain.FileStorage
	maxFileSize int64
}

// NewUploadService crea un servicio de subida con límite de tamaño configurable.
func NewUploadService(storage domain.FileStorage, maxFileSize int64) *UploadService {
	return &UploadService{
		storage:     storage,
		maxFileSize: maxFileSize,
	}
}

func (s *UploadService) MaxFileSize() int64 {
	return s.maxFileSize
}

func (s *UploadService) IsConfigured() bool {
	return s.storage != nil && s.storage.IsConfigured()
}

// Upload valida el archivo y lo publica en el almacenamiento externo.
func (s *UploadService) Upload(ctx context.Context, filename string, content []byte) (string, error) {
	if !s.IsConfigured() {
		return "", apperrors.ServiceUnavailable("")
	}
	if len(content) == 0 {
		return "", apperrors.Validation("El archivo está vacío.")
	}
	if int64(len(content)) > s.maxFileSize {
		return "", apperrors.PayloadTooLarge("")
	}

	uploaded, err := s.storage.Upload(ctx, filename, content)
	if err != nil {
		return "", err
	}
	return uploaded.PublicURL, nil
}
