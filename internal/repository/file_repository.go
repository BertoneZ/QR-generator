package repository

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

// FileQRRepository persiste los QRs dinámicos en un archivo JSON local cuando Supabase no está configurado.
type FileQRRepository struct {
	mu       sync.RWMutex
	filePath string
	items    map[string]domain.DynamicQR
}

// NewFileQRRepository carga o inicializa el archivo JSON local de QRs dinámicos.
func NewFileQRRepository(filePath string) (*FileQRRepository, error) {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return nil, err
	}

	repo := &FileQRRepository{
		filePath: filePath,
		items:    make(map[string]domain.DynamicQR),
	}
	if err := repo.load(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *FileQRRepository) Create(_ context.Context, qr domain.DynamicQR) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[qr.Slug]; exists {
		return apperrors.Conflict("El identificador corto ya existe.")
	}
	r.items[qr.Slug] = qr
	return r.saveLocked()
}

func (r *FileQRRepository) GetBySlug(_ context.Context, slug string) (domain.DynamicQR, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	qr, exists := r.items[slug]
	if !exists {
		return domain.DynamicQR{}, apperrors.NotFound("")
	}
	return qr, nil
}

func (r *FileQRRepository) Update(_ context.Context, qr domain.DynamicQR) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[qr.Slug]; !exists {
		return apperrors.NotFound("")
	}
	r.items[qr.Slug] = qr
	return r.saveLocked()
}

func (r *FileQRRepository) Delete(_ context.Context, slug string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[slug]; !exists {
		return apperrors.NotFound("")
	}
	delete(r.items, slug)
	return r.saveLocked()
}

func (r *FileQRRepository) load() error {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var list []qrRow
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, row := range list {
		r.items[row.Slug] = fromRow(row)
	}
	return nil
}

func (r *FileQRRepository) saveLocked() error {
	list := make([]qrRow, 0, len(r.items))
	for _, item := range r.items {
		list = append(list, toRow(item))
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return apperrors.Internal(err)
	}
	tmpPath := r.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return apperrors.Internal(err)
	}
	if err := os.Rename(tmpPath, r.filePath); err != nil {
		return apperrors.Internal(err)
	}
	return nil
}
