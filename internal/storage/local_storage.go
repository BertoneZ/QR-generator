package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

var ValidObjectName = regexp.MustCompile(`^[a-f0-9]{32}(\.[a-z0-9]{1,10})?$`)

// LocalStorage implementa domain.FileStorage guardando los archivos en una carpeta local del servidor.
// Se utiliza automáticamente en entorno local cuando Supabase aún no fue configurado.
type LocalStorage struct {
	dir     string
	baseURL string
}

// NewLocalStorage inicializa el almacenamiento local asegurando que el directorio exista.
func NewLocalStorage(dir, baseURL string) (*LocalStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &LocalStorage{
		dir:     dir,
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
	}, nil
}

func (s *LocalStorage) IsConfigured() bool {
	return s != nil && s.dir != ""
}

func (s *LocalStorage) Upload(_ context.Context, filename string, content []byte) (domain.UploadedFile, error) {
	if !s.IsConfigured() {
		return domain.UploadedFile{}, apperrors.ServiceUnavailable("")
	}

	objectID := make([]byte, 16)
	if _, err := rand.Read(objectID); err != nil {
		return domain.UploadedFile{}, apperrors.Internal(err)
	}
	objectName := hex.EncodeToString(objectID)
	extension := strings.ToLower(filepath.Ext(filepath.Base(filename)))
	if safeExtension.MatchString(extension) {
		objectName += extension
	}

	targetPath := filepath.Join(s.dir, objectName)
	if err := os.WriteFile(targetPath, content, 0o644); err != nil {
		return domain.UploadedFile{}, apperrors.Internal(err)
	}

	return domain.UploadedFile{
		PublicURL:  s.baseURL + "/uploads/" + objectName,
		ObjectName: objectName,
	}, nil
}

func (s *LocalStorage) Delete(_ context.Context, objectName string) error {
	if !s.IsConfigured() || !ValidObjectName.MatchString(objectName) {
		return nil
	}
	err := os.Remove(filepath.Join(s.dir, filepath.Base(objectName)))
	if err != nil && !os.IsNotExist(err) {
		return apperrors.Internal(err)
	}
	return nil
}
