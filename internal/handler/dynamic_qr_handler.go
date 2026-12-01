package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
	"qr-generator/internal/service"
)

const editTokenHeader = "X-Edit-Token"

// DynamicQRHandler atiende el CRUD y la redirección pública de los códigos QR dinámicos.
type DynamicQRHandler struct {
	dynamicService *service.DynamicQRService
	publicBaseURL  string
}

type dynamicQRResponse struct {
	Slug        string             `json:"slug"`
	Title       string             `json:"title"`
	ContentType domain.ContentType `json:"contentType"`
	ShortURL    string             `json:"shortUrl"`
	TargetURL   string             `json:"targetUrl"`
	EditToken   string             `json:"editToken,omitempty"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
}

// NewDynamicQRHandler crea el controlador de códigos QR dinámicos.
func NewDynamicQRHandler(dynamicService *service.DynamicQRService, publicBaseURL string) *DynamicQRHandler {
	return &DynamicQRHandler{
		dynamicService: dynamicService,
		publicBaseURL:  strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"),
	}
}

// Create procesa POST /api/links para crear un QR dinámico desde enlace o archivo.
func (h *DynamicQRHandler) Create(w http.ResponseWriter, r *http.Request) {
	var (
		created service.CreatedDynamicQR
		err     error
	)

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		filename, content, title, parseErr := parseMultipartUpload(w, r, h.dynamicService.MaxFileSize())
		if parseErr != nil {
			apperrors.WriteHTTP(w, parseErr)
			return
		}
		created, err = h.dynamicService.CreateFromFile(r.Context(), title, filename, content)
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		var req struct {
			Title     string `json:"title"`
			TargetURL string `json:"targetUrl"`
		}
		if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
			apperrors.WriteHTTP(w, apperrors.Validation("No se pudieron leer los datos del código QR dinámico."))
			return
		}
		created, err = h.dynamicService.CreateFromLink(r.Context(), req.Title, req.TargetURL)
	}

	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, h.toResponse(r, created.QR, created.EditToken))
}

// Get procesa GET /api/links/{slug} verificando la clave de edición.
func (h *DynamicQRHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	qr, err := h.dynamicService.GetAuthenticated(r.Context(), slug, extractEditToken(r))
	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, h.toResponse(r, qr, ""))
}

// Update procesa PUT /api/links/{slug} para reemplazar el enlace o el archivo de destino sin cambiar el QR.
func (h *DynamicQRHandler) Update(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	editToken := extractEditToken(r)

	var (
		updated domain.DynamicQR
		err     error
	)

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		filename, content, title, parseErr := parseMultipartUpload(w, r, h.dynamicService.MaxFileSize())
		if parseErr != nil {
			apperrors.WriteHTTP(w, parseErr)
			return
		}
		updated, err = h.dynamicService.UpdateWithFile(r.Context(), slug, editToken, title, filename, content)
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		var req struct {
			Title     string `json:"title"`
			TargetURL string `json:"targetUrl"`
		}
		if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
			apperrors.WriteHTTP(w, apperrors.Validation("No se pudieron leer los datos de actualización."))
			return
		}
		updated, err = h.dynamicService.UpdateWithLink(r.Context(), slug, editToken, req.Title, req.TargetURL)
	}

	if err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, h.toResponse(r, updated, ""))
}

// Delete procesa DELETE /api/links/{slug}.
func (h *DynamicQRHandler) Delete(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := h.dynamicService.Delete(r.Context(), slug, extractEditToken(r)); err != nil {
		apperrors.WriteHTTP(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Redirect procesa GET /r/{slug} redirigiendo sin caché hacia el contenido vigente.
func (h *DynamicQRHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	targetURL, err := h.dynamicService.Resolve(r.Context(), slug)
	if err != nil {
		if apperrors.IsCode(err, apperrors.CodeNotFound) {
			apperrors.WriteQRNotFoundHTML(w)
			return
		}
		apperrors.WriteHTTP(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.Redirect(w, r, targetURL, http.StatusFound)
}

func (h *DynamicQRHandler) toResponse(r *http.Request, qr domain.DynamicQR, editToken string) dynamicQRResponse {
	return dynamicQRResponse{
		Slug:        qr.Slug,
		Title:       qr.Title,
		ContentType: qr.ContentType,
		ShortURL:    h.resolveBaseURL(r) + "/r/" + qr.Slug,
		TargetURL:   qr.TargetURL,
		EditToken:   editToken,
		CreatedAt:   qr.CreatedAt,
		UpdatedAt:   qr.UpdatedAt,
	}
}

func (h *DynamicQRHandler) resolveBaseURL(r *http.Request) string {
	if h.publicBaseURL != "" {
		return h.publicBaseURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwardedProto := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]); forwardedProto == "https" || forwardedProto == "http" {
		scheme = forwardedProto
	}
	host := r.Host
	if host == "" {
		host = "localhost:3000"
	}
	return scheme + "://" + host
}

func extractEditToken(r *http.Request) string {
	if token := strings.TrimSpace(r.Header.Get(editTokenHeader)); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}
