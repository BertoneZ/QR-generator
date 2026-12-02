package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/config"
	"qr-generator/internal/domain"
)

var safeExtension = regexp.MustCompile(`^\.[a-zA-Z0-9]{1,10}$`)

// SupabaseStorage implementa domain.FileStorage contra la API HTTP de Supabase Storage.
type SupabaseStorage struct {
	baseURL        string
	serviceRoleKey string
	bucket         string
	configured     bool
	client         *http.Client
}

// NewSupabaseStorage crea un adaptador de Supabase Storage a partir de la configuración.
func NewSupabaseStorage(cfg config.SupabaseConfig, httpClient *http.Client) *SupabaseStorage {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 2 * time.Minute}
	}

	parsed, err := url.Parse(cfg.URL)
	validURL := err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
	validBucket := cfg.Bucket != "" && !strings.ContainsAny(cfg.Bucket, `/\?#`)
	configured := cfg.IsConfigured() && validURL && validBucket

	return &SupabaseStorage{
		baseURL:        strings.TrimRight(cfg.URL, "/"),
		serviceRoleKey: cfg.ServiceRoleKey,
		bucket:         cfg.Bucket,
		configured:     configured,
		client:         httpClient,
	}
}

func (s *SupabaseStorage) IsConfigured() bool {
	return s != nil && s.configured
}

func (s *SupabaseStorage) Upload(ctx context.Context, filename string, content []byte) (domain.UploadedFile, error) {
	if !s.IsConfigured() {
		return domain.UploadedFile{}, apperrors.ServiceUnavailable("")
	}

	objectID := make([]byte, 16)
	if _, err := rand.Read(objectID); err != nil {
		return domain.UploadedFile{}, apperrors.Internal(err)
	}
	objectName := hex.EncodeToString(objectID)
	extension := filepath.Ext(filepath.Base(filename))
	if safeExtension.MatchString(extension) {
		objectName += strings.ToLower(extension)
	}

	contentType := http.DetectContentType(content)
	if detected, _, err := mime.ParseMediaType(contentType); err == nil {
		contentType = detected
	}

	objectPath := "/storage/v1/object/" + url.PathEscape(s.bucket) + "/" + url.PathEscape(objectName)
	uploadURL := s.baseURL + objectPath

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(content))
	if err != nil {
		return domain.UploadedFile{}, apperrors.Internal(err)
	}
	req.Header.Set("apikey", s.serviceRoleKey)
	if !strings.HasPrefix(s.serviceRoleKey, "sb_") {
		req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Disposition", dispositionForMIME(contentType))
	req.Header.Set("x-upsert", "false")

	resp, err := s.client.Do(req)
	if err != nil {
		return domain.UploadedFile{}, apperrors.UpstreamFailure("No se pudo subir el archivo. Revisa la configuración de Supabase.", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return domain.UploadedFile{}, apperrors.UpstreamFailure(
			"No se pudo subir el archivo. Revisa el bucket público en Supabase.",
			fmt.Errorf("Supabase Storage respondió con estado %d", resp.StatusCode),
		)
	}

	publicURL := s.baseURL + "/storage/v1/object/public/" + url.PathEscape(s.bucket) + "/" + url.PathEscape(objectName)
	return domain.UploadedFile{
		PublicURL:  publicURL,
		ObjectName: objectName,
	}, nil
}

func (s *SupabaseStorage) Delete(ctx context.Context, objectName string) error {
	if !s.IsConfigured() || strings.TrimSpace(objectName) == "" {
		return nil
	}

	deleteURL := s.baseURL + "/storage/v1/object/" + url.PathEscape(s.bucket) + "/" + url.PathEscape(objectName)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return apperrors.Internal(err)
	}
	req.Header.Set("apikey", s.serviceRoleKey)
	if !strings.HasPrefix(s.serviceRoleKey, "sb_") {
		req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return apperrors.UpstreamFailure("", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apperrors.UpstreamFailure("", fmt.Errorf("estado %d al borrar objeto", resp.StatusCode))
	}
	return nil
}

func dispositionForMIME(contentType string) string {
	switch contentType {
	case "application/pdf", "image/jpeg", "image/png", "image/webp", "image/gif":
		return "inline"
	default:
		return "attachment"
	}
}

