package storage

import (
	goqrcode "github.com/skip2/go-qrcode"
)

// QREncoder implementa domain.QREncoder utilizando la librería skip2/go-qrcode.
type QREncoder struct{}

// NewQREncoder devuelve una nueva instancia del codificador PNG de códigos QR.
func NewQREncoder() *QREncoder {
	return &QREncoder{}
}

// EncodePNG genera los bytes de una imagen PNG con nivel de corrección medio.
func (e *QREncoder) EncodePNG(content string, size int) ([]byte, error) {
	return goqrcode.Encode(content, goqrcode.Medium, size)
}
