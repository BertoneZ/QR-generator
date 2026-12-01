package repository

import (
	"context"
	"sync"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

// MemoryQRRepository implementa domain.DynamicQRRepository en memoria.
type MemoryQRRepository struct {
	mu    sync.RWMutex
	items map[string]domain.DynamicQR
}

// NewMemoryQRRepository crea un repositorio en memoria concurrentemente seguro.
func NewMemoryQRRepository() *MemoryQRRepository {
	return &MemoryQRRepository{
		items: make(map[string]domain.DynamicQR),
	}
}

func (r *MemoryQRRepository) Create(_ context.Context, qr domain.DynamicQR) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[qr.Slug]; exists {
		return apperrors.Conflict("El identificador corto ya existe.")
	}
	r.items[qr.Slug] = qr
	return nil
}

func (r *MemoryQRRepository) GetBySlug(_ context.Context, slug string) (domain.DynamicQR, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	qr, exists := r.items[slug]
	if !exists {
		return domain.DynamicQR{}, apperrors.NotFound("")
	}
	return qr, nil
}

func (r *MemoryQRRepository) Update(_ context.Context, qr domain.DynamicQR) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[qr.Slug]; !exists {
		return apperrors.NotFound("")
	}
	r.items[qr.Slug] = qr
	return nil
}

func (r *MemoryQRRepository) Delete(_ context.Context, slug string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[slug]; !exists {
		return apperrors.NotFound("")
	}
	delete(r.items, slug)
	return nil
}
