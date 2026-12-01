package service_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
	"qr-generator/internal/repository"
	"qr-generator/internal/service"
)

type fakeStorage struct {
	mu         sync.Mutex
	configured bool
	counter    int
	objects    map[string][]byte
	deleted    []string
}

func newFakeStorage(configured bool) *fakeStorage {
	return &fakeStorage{
		configured: configured,
		objects:    make(map[string][]byte),
	}
}

func (f *fakeStorage) IsConfigured() bool { return f.configured }

func (f *fakeStorage) Upload(_ context.Context, filename string, content []byte) (domain.UploadedFile, error) {
	if !f.configured {
		return domain.UploadedFile{}, apperrors.ServiceUnavailable("")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counter++
	objName := fmt.Sprintf("obj-%d-%s", f.counter, filename)
	f.objects[objName] = append([]byte(nil), content...)
	return domain.UploadedFile{
		PublicURL:  "https://cdn.example.com/" + objName,
		ObjectName: objName,
	}, nil
}

func (f *fakeStorage) Delete(_ context.Context, objectName string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, objectName)
	f.deleted = append(f.deleted, objectName)
	return nil
}

func TestDynamicQRLinkLifecycleKeepsSameSlug(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryQRRepository()
	svc := service.NewDynamicQRService(repo, newFakeStorage(false), 15<<20)

	created, err := svc.CreateFromLink(ctx, "Menú Mediodía", "https://restaurante.com/menu-invierno")
	if err != nil {
		t.Fatalf("CreateFromLink() error = %v", err)
	}
	if created.EditToken == "" || created.QR.Slug == "" {
		t.Fatal("expected non-empty slug and editToken")
	}

	if _, err := svc.UpdateWithLink(ctx, created.QR.Slug, "ed_falsa", "Menú Verano", "https://restaurante.com/menu-verano"); !apperrors.IsCode(err, apperrors.CodeUnauthorized) {
		t.Fatalf("expected UNAUTHORIZED error, got %v", err)
	}

	updated, err := svc.UpdateWithLink(ctx, created.QR.Slug, created.EditToken, "Menú Verano", "https://restaurante.com/menu-verano")
	if err != nil {
		t.Fatalf("UpdateWithLink() error = %v", err)
	}
	if updated.Slug != created.QR.Slug {
		t.Fatalf("slug changed from %q to %q", created.QR.Slug, updated.Slug)
	}

	resolved, err := svc.Resolve(ctx, created.QR.Slug)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if resolved != "https://restaurante.com/menu-verano" {
		t.Fatalf("Resolve() = %q, want updated URL", resolved)
	}
}

func TestDynamicQRFileReplacementDeletesPreviousFile(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryQRRepository()
	store := newFakeStorage(true)
	svc := service.NewDynamicQRService(repo, store, 15<<20)

	created, err := svc.CreateFromFile(ctx, "Carta Principal", "menu-v1.pdf", []byte("%PDF-1.4 v1"))
	if err != nil {
		t.Fatalf("CreateFromFile() error = %v", err)
	}
	oldObject := created.QR.StorageObject

	updated, err := svc.UpdateWithFile(ctx, created.QR.Slug, created.EditToken, "", "menu-v2.pdf", []byte("%PDF-1.4 v2"))
	if err != nil {
		t.Fatalf("UpdateWithFile() error = %v", err)
	}
	if updated.Slug != created.QR.Slug {
		t.Fatal("slug changed after file replacement")
	}
	if len(store.deleted) != 1 || store.deleted[0] != oldObject {
		t.Fatalf("deleted = %v, want [%s]", store.deleted, oldObject)
	}
}

func TestDynamicQRRejectsUnsafeURLSchemes(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryQRRepository()
	svc := service.NewDynamicQRService(repo, nil, 15<<20)

	if _, err := svc.CreateFromLink(ctx, "XSS", "javascript:alert(1)"); !apperrors.IsCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected VALIDATION_ERROR, got %v", err)
	}
}
