package domain

import "time"

// ContentType distingue qué clase de recurso respalda un código QR dinámico.
type ContentType string

const (
	ContentTypeLink ContentType = "link"
	ContentTypeFile ContentType = "file"
)

// DynamicQR representa un código QR reutilizable cuyo destino puede actualizarse sin cambiar la imagen impresa.
type DynamicQR struct {
	Slug          string      `json:"slug"`
	Title         string      `json:"title"`
	ContentType   ContentType `json:"contentType"`
	TargetURL     string      `json:"targetUrl"`
	StorageObject string      `json:"-"`
	EditTokenHash string      `json:"-"`
	CreatedAt     time.Time   `json:"createdAt"`
	UpdatedAt     time.Time   `json:"updatedAt"`
}

// UploadedFile representa el resultado de guardar un archivo en el almacenamiento público.
type UploadedFile struct {
	PublicURL  string
	ObjectName string
}
