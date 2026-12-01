package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"log"
	"net/url"
	"regexp"
	"strings"
	"time"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
)

const (
	slugAlphabet   = "abcdefghjkmnpqrstuvwxyz23456789"
	slugLength     = 8
	maxSlugRetries = 4
	maxTitleRunes  = 80
	maxURLChars    = 2048
)

var validSlugPattern = regexp.MustCompile(`^[a-z0-9_-]{4,32}$`)

// CreatedDynamicQR agrupa el QR dinámico recién creado junto a su clave secreta en texto plano.
type CreatedDynamicQR struct {
	QR        domain.DynamicQR
	EditToken string
}

// DynamicQRService orquesta la creación, resolución, actualización y borrado de códigos QR dinámicos.
type DynamicQRService struct {
	repo        domain.DynamicQRRepository
	storage     domain.FileStorage
	maxFileSize int64
}

// NewDynamicQRService crea el servicio de códigos QR dinámicos.
func NewDynamicQRService(repo domain.DynamicQRRepository, storage domain.FileStorage, maxFileSize int64) *DynamicQRService {
	return &DynamicQRService{
		repo:        repo,
		storage:     storage,
		maxFileSize: maxFileSize,
	}
}

func (s *DynamicQRService) MaxFileSize() int64 {
	return s.maxFileSize
}

func (s *DynamicQRService) CreateFromLink(ctx context.Context, title, rawURL string) (CreatedDynamicQR, error) {
	if s.repo == nil {
		return CreatedDynamicQR{}, apperrors.ServiceUnavailable("")
	}

	cleanTitle, err := normalizeTitle(title)
	if err != nil {
		return CreatedDynamicQR{}, err
	}
	targetURL, err := validateHTTPURL(rawURL)
	if err != nil {
		return CreatedDynamicQR{}, err
	}

	return s.persistNew(ctx, cleanTitle, domain.ContentTypeLink, targetURL, "")
}

func (s *DynamicQRService) CreateFromFile(ctx context.Context, title, filename string, content []byte) (CreatedDynamicQR, error) {
	if s.repo == nil || s.storage == nil || !s.storage.IsConfigured() {
		return CreatedDynamicQR{}, apperrors.ServiceUnavailable("")
	}

	cleanTitle, err := normalizeTitle(title)
	if err != nil {
		return CreatedDynamicQR{}, err
	}
	if cleanTitle == "" {
		cleanTitle = fallbackTitleFromFilename(filename)
	}
	if len(content) == 0 {
		return CreatedDynamicQR{}, apperrors.Validation("Selecciona un archivo válido para subir.")
	}
	if int64(len(content)) > s.maxFileSize {
		return CreatedDynamicQR{}, apperrors.PayloadTooLarge("")
	}

	uploaded, err := s.storage.Upload(ctx, filename, content)
	if err != nil {
		return CreatedDynamicQR{}, err
	}

	created, err := s.persistNew(ctx, cleanTitle, domain.ContentTypeFile, uploaded.PublicURL, uploaded.ObjectName)
	if err != nil {
		s.cleanupObject(ctx, uploaded.ObjectName)
		return CreatedDynamicQR{}, err
	}
	return created, nil
}

func (s *DynamicQRService) Resolve(ctx context.Context, slug string) (string, error) {
	if s.repo == nil {
		return "", apperrors.ServiceUnavailable("")
	}
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if !validSlugPattern.MatchString(cleanSlug) {
		return "", apperrors.NotFound("")
	}

	qr, err := s.repo.GetBySlug(ctx, cleanSlug)
	if err != nil {
		return "", err
	}

	safeURL, err := validateHTTPURL(qr.TargetURL)
	if err != nil {
		return "", apperrors.NotFound("")
	}
	return safeURL, nil
}

func (s *DynamicQRService) GetAuthenticated(ctx context.Context, slug, editToken string) (domain.DynamicQR, error) {
	return s.loadAndAuthorize(ctx, slug, editToken)
}

func (s *DynamicQRService) UpdateWithLink(ctx context.Context, slug, editToken, title, rawURL string) (domain.DynamicQR, error) {
	existing, err := s.loadAndAuthorize(ctx, slug, editToken)
	if err != nil {
		return domain.DynamicQR{}, err
	}

	targetURL, err := validateHTTPURL(rawURL)
	if err != nil {
		return domain.DynamicQR{}, err
	}

	cleanTitle, err := normalizeTitle(title)
	if err != nil {
		return domain.DynamicQR{}, err
	}
	if cleanTitle == "" {
		cleanTitle = existing.Title
	}

	previousObject := existing.StorageObject
	existing.Title = cleanTitle
	existing.ContentType = domain.ContentTypeLink
	existing.TargetURL = targetURL
	existing.StorageObject = ""
	existing.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, existing); err != nil {
		return domain.DynamicQR{}, err
	}

	if previousObject != "" {
		s.cleanupObject(ctx, previousObject)
	}
	return existing, nil
}

func (s *DynamicQRService) UpdateWithFile(ctx context.Context, slug, editToken, title, filename string, content []byte) (domain.DynamicQR, error) {
	if s.storage == nil || !s.storage.IsConfigured() {
		return domain.DynamicQR{}, apperrors.ServiceUnavailable("")
	}

	existing, err := s.loadAndAuthorize(ctx, slug, editToken)
	if err != nil {
		return domain.DynamicQR{}, err
	}

	cleanTitle, err := normalizeTitle(title)
	if err != nil {
		return domain.DynamicQR{}, err
	}
	if cleanTitle == "" {
		cleanTitle = existing.Title
	}
	if cleanTitle == "" {
		cleanTitle = fallbackTitleFromFilename(filename)
	}

	if len(content) == 0 {
		return domain.DynamicQR{}, apperrors.Validation("Selecciona un archivo válido para actualizar el código QR.")
	}
	if int64(len(content)) > s.maxFileSize {
		return domain.DynamicQR{}, apperrors.PayloadTooLarge("")
	}

	uploaded, err := s.storage.Upload(ctx, filename, content)
	if err != nil {
		return domain.DynamicQR{}, err
	}

	previousObject := existing.StorageObject
	existing.Title = cleanTitle
	existing.ContentType = domain.ContentTypeFile
	existing.TargetURL = uploaded.PublicURL
	existing.StorageObject = uploaded.ObjectName
	existing.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, existing); err != nil {
		s.cleanupObject(ctx, uploaded.ObjectName)
		return domain.DynamicQR{}, err
	}

	if previousObject != "" && previousObject != uploaded.ObjectName {
		s.cleanupObject(ctx, previousObject)
	}
	return existing, nil
}

func (s *DynamicQRService) Delete(ctx context.Context, slug, editToken string) error {
	existing, err := s.loadAndAuthorize(ctx, slug, editToken)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, existing.Slug); err != nil {
		return err
	}

	if existing.StorageObject != "" {
		s.cleanupObject(ctx, existing.StorageObject)
	}
	return nil
}

func (s *DynamicQRService) persistNew(ctx context.Context, title string, contentType domain.ContentType, targetURL, storageObject string) (CreatedDynamicQR, error) {
	editToken, tokenHash, err := generateEditToken()
	if err != nil {
		return CreatedDynamicQR{}, apperrors.Internal(err)
	}

	now := time.Now().UTC()
	for attempt := 0; attempt < maxSlugRetries; attempt++ {
		slug, err := generateSlug()
		if err != nil {
			return CreatedDynamicQR{}, apperrors.Internal(err)
		}

		qr := domain.DynamicQR{
			Slug:          slug,
			Title:         title,
			ContentType:   contentType,
			TargetURL:     targetURL,
			StorageObject: storageObject,
			EditTokenHash: tokenHash,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		err = s.repo.Create(ctx, qr)
		if err == nil {
			return CreatedDynamicQR{QR: qr, EditToken: editToken}, nil
		}
		if !apperrors.IsCode(err, apperrors.CodeConflict) {
			return CreatedDynamicQR{}, err
		}
	}

	return CreatedDynamicQR{}, apperrors.Conflict("No se pudo generar un identificador único.")
}

func (s *DynamicQRService) loadAndAuthorize(ctx context.Context, slug, editToken string) (domain.DynamicQR, error) {
	if s.repo == nil {
		return domain.DynamicQR{}, apperrors.ServiceUnavailable("")
	}

	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if !validSlugPattern.MatchString(cleanSlug) {
		return domain.DynamicQR{}, apperrors.NotFound("")
	}

	token := strings.TrimSpace(editToken)
	if token == "" {
		return domain.DynamicQR{}, apperrors.Unauthorized("")
	}

	qr, err := s.repo.GetBySlug(ctx, cleanSlug)
	if err != nil {
		return domain.DynamicQR{}, err
	}

	if !verifyToken(token, qr.EditTokenHash) {
		return domain.DynamicQR{}, apperrors.Unauthorized("")
	}
	return qr, nil
}

func (s *DynamicQRService) cleanupObject(ctx context.Context, objectName string) {
	if s.storage == nil || !s.storage.IsConfigured() || objectName == "" {
		return
	}
	if err := s.storage.Delete(ctx, objectName); err != nil {
		log.Printf("Aviso: no se pudo borrar el objeto antiguo %q de Storage: %v", objectName, err)
	}
}

func generateSlug() (string, error) {
	randomBytes := make([]byte, slugLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	out := make([]byte, slugLength)
	for i, b := range randomBytes {
		out[i] = slugAlphabet[int(b)%len(slugAlphabet)]
	}
	return string(out), nil
}

func generateEditToken() (plain string, hashHex string, err error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	plain = "ed_" + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}

func verifyToken(plainToken, expectedHashHex string) bool {
	sum := sha256.Sum256([]byte(plainToken))
	candidate := hex.EncodeToString(sum[:])
	if len(candidate) != len(expectedHashHex) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(expectedHashHex)) == 1
}

func validateHTTPURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", apperrors.Validation("Escribe un enlace de destino válido.")
	}
	if len(trimmed) > maxURLChars {
		return "", apperrors.Validation("El enlace supera la longitud máxima permitida.")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", apperrors.Validation("El enlace debe comenzar con https:// o http://.")
	}
	return parsed.String(), nil
}

func normalizeTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if len([]rune(trimmed)) > maxTitleRunes {
		return "", apperrors.Validation("El nombre identificativo no puede superar los 80 caracteres.")
	}
	return trimmed, nil
}

func fallbackTitleFromFilename(filename string) string {
	trimmed := strings.TrimSpace(filename)
	runes := []rune(trimmed)
	if len(runes) > maxTitleRunes {
		return string(runes[:maxTitleRunes])
	}
	return trimmed
}
