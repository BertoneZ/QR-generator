package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/config"
	"qr-generator/internal/domain"
)

// SupabaseQRRepository implementa domain.DynamicQRRepository usando la API PostgREST de Supabase.
type SupabaseQRRepository struct {
	baseURL        string
	serviceRoleKey string
	table          string
	client         *http.Client
}

type qrRow struct {
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	ContentType   string    `json:"content_type"`
	TargetURL     string    `json:"target_url"`
	StorageObject string    `json:"storage_object"`
	EditTokenHash string    `json:"edit_token_hash"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func toRow(qr domain.DynamicQR) qrRow {
	return qrRow{
		Slug:          qr.Slug,
		Title:         qr.Title,
		ContentType:   string(qr.ContentType),
		TargetURL:     qr.TargetURL,
		StorageObject: qr.StorageObject,
		EditTokenHash: qr.EditTokenHash,
		CreatedAt:     qr.CreatedAt,
		UpdatedAt:     qr.UpdatedAt,
	}
}

func fromRow(r qrRow) domain.DynamicQR {
	return domain.DynamicQR{
		Slug:          r.Slug,
		Title:         r.Title,
		ContentType:   domain.ContentType(r.ContentType),
		TargetURL:     r.TargetURL,
		StorageObject: r.StorageObject,
		EditTokenHash: r.EditTokenHash,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

// NewSupabaseQRRepository crea un repositorio conectado a la tabla configurada en Supabase.
func NewSupabaseQRRepository(cfg config.SupabaseConfig, httpClient *http.Client) (*SupabaseQRRepository, error) {
	parsed, err := url.Parse(cfg.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return nil, fmt.Errorf("SUPABASE_URL inválida")
	}
	if strings.TrimSpace(cfg.ServiceRoleKey) == "" {
		return nil, fmt.Errorf("SUPABASE_SERVICE_ROLE_KEY no configurada")
	}
	table := cfg.Table
	if table == "" {
		table = config.DefaultSupabaseTable
	}
	if strings.ContainsAny(table, `/\?# `) {
		return nil, fmt.Errorf("SUPABASE_TABLE inválida")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	return &SupabaseQRRepository{
		baseURL:        strings.TrimRight(cfg.URL, "/"),
		serviceRoleKey: cfg.ServiceRoleKey,
		table:          table,
		client:         httpClient,
	}, nil
}

func (r *SupabaseQRRepository) Create(ctx context.Context, qr domain.DynamicQR) error {
	payload, err := json.Marshal(toRow(qr))
	if err != nil {
		return apperrors.Internal(err)
	}

	endpoint := r.baseURL + "/rest/v1/" + url.PathEscape(r.table)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return apperrors.Internal(err)
	}
	r.setHeaders(req)
	req.Header.Set("Prefer", "return=minimal")

	resp, err := r.client.Do(req)
	if err != nil {
		return apperrors.UpstreamFailure("No se pudo guardar en Supabase. Verifica las credenciales y la tabla dynamic_qrs.", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return apperrors.Conflict("El identificador corto ya existe.")
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return apperrors.UpstreamFailure(
			"No se pudo guardar en Supabase. Verifica que la tabla dynamic_qrs exista.",
			fmt.Errorf("estado %d: %s", resp.StatusCode, strings.TrimSpace(string(body))),
		)
	}
	return nil
}

func (r *SupabaseQRRepository) GetBySlug(ctx context.Context, slug string) (domain.DynamicQR, error) {
	query := url.Values{}
	query.Set("slug", "eq."+slug)
	query.Set("select", "slug,title,content_type,target_url,storage_object,edit_token_hash,created_at,updated_at")
	query.Set("limit", "1")

	endpoint := r.baseURL + "/rest/v1/" + url.PathEscape(r.table) + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return domain.DynamicQR{}, apperrors.Internal(err)
	}
	r.setHeaders(req)

	resp, err := r.client.Do(req)
	if err != nil {
		return domain.DynamicQR{}, apperrors.UpstreamFailure("", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return domain.DynamicQR{}, apperrors.UpstreamFailure("", fmt.Errorf("estado %d al consultar", resp.StatusCode))
	}

	var rows []qrRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return domain.DynamicQR{}, apperrors.UpstreamFailure("", err)
	}
	if len(rows) == 0 {
		return domain.DynamicQR{}, apperrors.NotFound("")
	}
	return fromRow(rows[0]), nil
}

func (r *SupabaseQRRepository) Update(ctx context.Context, qr domain.DynamicQR) error {
	updateBody := map[string]any{
		"title":          qr.Title,
		"content_type":   string(qr.ContentType),
		"target_url":     qr.TargetURL,
		"storage_object": qr.StorageObject,
		"updated_at":     qr.UpdatedAt,
	}
	payload, err := json.Marshal(updateBody)
	if err != nil {
		return apperrors.Internal(err)
	}

	query := url.Values{}
	query.Set("slug", "eq."+qr.Slug)
	endpoint := r.baseURL + "/rest/v1/" + url.PathEscape(r.table) + "?" + query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(payload))
	if err != nil {
		return apperrors.Internal(err)
	}
	r.setHeaders(req)
	req.Header.Set("Prefer", "return=representation")

	resp, err := r.client.Do(req)
	if err != nil {
		return apperrors.UpstreamFailure("", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apperrors.UpstreamFailure("", fmt.Errorf("estado %d al actualizar", resp.StatusCode))
	}

	var rows []qrRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return apperrors.UpstreamFailure("", err)
	}
	if len(rows) == 0 {
		return apperrors.NotFound("")
	}
	return nil
}

func (r *SupabaseQRRepository) Delete(ctx context.Context, slug string) error {
	query := url.Values{}
	query.Set("slug", "eq."+slug)
	endpoint := r.baseURL + "/rest/v1/" + url.PathEscape(r.table) + "?" + query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return apperrors.Internal(err)
	}
	r.setHeaders(req)
	req.Header.Set("Prefer", "return=representation")

	resp, err := r.client.Do(req)
	if err != nil {
		return apperrors.UpstreamFailure("", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apperrors.UpstreamFailure("", fmt.Errorf("estado %d al eliminar", resp.StatusCode))
	}

	var rows []qrRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return apperrors.UpstreamFailure("", err)
	}
	if len(rows) == 0 {
		return apperrors.NotFound("")
	}
	return nil
}

func (r *SupabaseQRRepository) setHeaders(req *http.Request) {
	req.Header.Set("apikey", r.serviceRoleKey)
	if !strings.HasPrefix(r.serviceRoleKey, "sb_") {
		req.Header.Set("Authorization", "Bearer "+r.serviceRoleKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
}
