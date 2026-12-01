package domain

import "context"

// QREncoder define el contrato para generar imágenes PNG de códigos QR.
type QREncoder interface {
	EncodePNG(content string, size int) ([]byte, error)
}

// FileStorage define el contrato para almacenar y eliminar archivos públicos.
type FileStorage interface {
	IsConfigured() bool
	Upload(ctx context.Context, filename string, content []byte) (UploadedFile, error)
	Delete(ctx context.Context, objectName string) error
}

// DynamicQRRepository define el contrato de persistencia para los códigos QR dinámicos.
type DynamicQRRepository interface {
	Create(ctx context.Context, qr DynamicQR) error
	GetBySlug(ctx context.Context, slug string) (DynamicQR, error)
	Update(ctx context.Context, qr DynamicQR) error
	Delete(ctx context.Context, slug string) error
}
