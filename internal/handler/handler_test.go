package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"qr-generator/internal/apperrors"
	"qr-generator/internal/domain"
	"qr-generator/internal/handler"
	"qr-generator/internal/middleware"
	"qr-generator/internal/repository"
	"qr-generator/internal/router"
	"qr-generator/internal/service"
	"qr-generator/internal/storage"
)

const testMaxFileSize = 15 << 20

type stubStorage struct {
	configured bool
}

func (s stubStorage) IsConfigured() bool { return s.configured }
func (s stubStorage) Upload(_ context.Context, filename string, _ []byte) (domain.UploadedFile, error) {
	if !s.configured {
		return domain.UploadedFile{}, apperrors.ServiceUnavailable("")
	}
	return domain.UploadedFile{
		PublicURL:  "https://storage.example.com/" + filename,
		ObjectName: filename,
	}, nil
}
func (s stubStorage) Delete(_ context.Context, _ string) error { return nil }

func newTestApp(storageConfigured bool) http.Handler {
	encoder := storage.NewQREncoder()
	fileStore := stubStorage{configured: storageConfigured}
	repo := repository.NewMemoryQRRepository()

	qrSvc := service.NewQRService(encoder)
	uploadSvc := service.NewUploadService(fileStore, testMaxFileSize)
	dynamicSvc := service.NewDynamicQRService(repo, fileStore, testMaxFileSize)

	return router.New(router.Params{
		QRHandler:        handler.NewQRHandler(qrSvc),
		UploadHandler:    handler.NewUploadHandler(uploadSvc),
		DynamicQRHandler: handler.NewDynamicQRHandler(dynamicSvc, "https://qrstudio.example.com"),
		RateLimiter:      middleware.NewRateLimiter(10, 15*time.Minute),
		PublicDir:        "../../public",
	})
}

func TestHealthEndpoint(t *testing.T) {
	app := newTestApp(false)

	getReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	getResp := httptest.NewRecorder()
	app.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", getResp.Code, http.StatusOK)
	}

	headReq := httptest.NewRequest(http.MethodHead, "/health", nil)
	headResp := httptest.NewRecorder()
	app.ServeHTTP(headResp, headReq)
	if headResp.Code != http.StatusOK {
		t.Fatalf("HEAD /health status = %d, want %d", headResp.Code, http.StatusOK)
	}
}

func TestUploadEndpointRequiresPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/upload", nil)
	resp := httptest.NewRecorder()

	newTestApp(false).ServeHTTP(resp, req)

	if resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusMethodNotAllowed)
	}
}

func TestQRReturnsPNG(t *testing.T) {
	payload, err := json.Marshal(map[string]string{"value": "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/qr", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	newTestApp(false).ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", resp.Code, http.StatusOK, resp.Body.String())
	}
	if got, want := resp.Header().Get("Content-Type"), "image/png"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if _, err := png.Decode(resp.Body); err != nil {
		t.Fatalf("response is not a valid PNG: %v", err)
	}
}

func TestQRRejectsEmptyContent(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/qr", bytes.NewBufferString(`{"value":"   "}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	newTestApp(false).ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusBadRequest)
	}
}

func TestUploadRequiresSupabaseConfiguration(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/upload", nil)
	resp := httptest.NewRecorder()

	newTestApp(false).ServeHTTP(resp, req)

	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusServiceUnavailable)
	}
}

func TestUploadRejectsFilesOverMaxSize(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "large.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(make([]byte, testMaxFileSize+1)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()

	newTestApp(true).ServeHTTP(resp, req)

	if resp.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestDynamicQREndToEndRedirectAndUpdate(t *testing.T) {
	app := newTestApp(true)

	createReq := httptest.NewRequest(http.MethodPost, "/api/links", bytes.NewBufferString(`{"title":"Menú Bar","targetUrl":"https://bar.example.com/menu-1.pdf"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	app.ServeHTTP(createResp, createReq)

	if createResp.Code != http.StatusCreated {
		t.Fatalf("POST /api/links status = %d, want %d", createResp.Code, http.StatusCreated)
	}

	var created struct {
		Slug      string `json:"slug"`
		ShortURL  string `json:"shortUrl"`
		EditToken string `json:"editToken"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	scanReq := httptest.NewRequest(http.MethodGet, "/r/"+created.Slug, nil)
	scanResp := httptest.NewRecorder()
	app.ServeHTTP(scanResp, scanReq)
	if scanResp.Code != http.StatusFound || scanResp.Header().Get("Location") != "https://bar.example.com/menu-1.pdf" {
		t.Fatalf("initial redirect failed: code=%d loc=%q", scanResp.Code, scanResp.Header().Get("Location"))
	}

	updateReq := httptest.NewRequest(http.MethodPut, "/api/links/"+created.Slug, bytes.NewBufferString(`{"title":"Menú Bar 2027","targetUrl":"https://bar.example.com/menu-2.pdf"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateReq.Header.Set("X-Edit-Token", created.EditToken)
	updateResp := httptest.NewRecorder()
	app.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want %d", updateResp.Code, http.StatusOK)
	}

	scanAfterReq := httptest.NewRequest(http.MethodGet, "/r/"+created.Slug, nil)
	scanAfterResp := httptest.NewRecorder()
	app.ServeHTTP(scanAfterResp, scanAfterReq)
	if scanAfterResp.Header().Get("Location") != "https://bar.example.com/menu-2.pdf" {
		t.Fatalf("Location after update = %q, want updated menu", scanAfterResp.Header().Get("Location"))
	}
}

func TestLocalFileDynamicQRUploadServeAndReplace(t *testing.T) {
	tempDir := t.TempDir()
	localStore, err := storage.NewLocalStorage(tempDir, "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	fileRepo, err := repository.NewFileQRRepository(filepath.Join(tempDir, "_dynamic_qrs.json"))
	if err != nil {
		t.Fatal(err)
	}

	app := router.New(router.Params{
		QRHandler:        handler.NewQRHandler(service.NewQRService(storage.NewQREncoder())),
		UploadHandler:    handler.NewUploadHandler(service.NewUploadService(localStore, testMaxFileSize)),
		DynamicQRHandler: handler.NewDynamicQRHandler(service.NewDynamicQRService(fileRepo, localStore, testMaxFileSize), "http://localhost:3000"),
		LocalFileHandler: handler.NewLocalFileHandler(tempDir),
		RateLimiter:      middleware.NewRateLimiter(10, 15*time.Minute),
		PublicDir:        "../../public",
	})

	buildMultipart := func(filename, content string) (*bytes.Buffer, string) {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		_ = w.WriteField("title", "Menú PDF")
		part, _ := w.CreateFormFile("file", filename)
		_, _ = part.Write([]byte(content))
		_ = w.Close()
		return &body, w.FormDataContentType()
	}

	// 1. Subir archivo inicial (menu-v1.pdf)
	bodyV1, ctV1 := buildMultipart("menu-v1.pdf", "contenido menu v1")
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/links", bodyV1)
	reqCreate.Header.Set("Content-Type", ctV1)
	respCreate := httptest.NewRecorder()
	app.ServeHTTP(respCreate, reqCreate)
	if respCreate.Code != http.StatusCreated {
		t.Fatalf("create file QR status = %d: %s", respCreate.Code, respCreate.Body.String())
	}

	var created struct {
		Slug      string `json:"slug"`
		TargetURL string `json:"targetUrl"`
		EditToken string `json:"editToken"`
	}
	_ = json.NewDecoder(respCreate.Body).Decode(&created)

	parsedV1, _ := url.Parse(created.TargetURL)
	reqServeV1 := httptest.NewRequest(http.MethodGet, parsedV1.Path, nil)
	respServeV1 := httptest.NewRecorder()
	app.ServeHTTP(respServeV1, reqServeV1)
	if respServeV1.Code != http.StatusOK {
		t.Fatalf("serve v1 status = %d", respServeV1.Code)
	}
	gotBytesV1, _ := io.ReadAll(respServeV1.Body)
	if string(gotBytesV1) != "contenido menu v1" {
		t.Fatalf("got body %q", string(gotBytesV1))
	}

	// 2. Verificar que _dynamic_qrs.json nunca sea accesible por HTTP
	reqInternal := httptest.NewRequest(http.MethodGet, "/uploads/_dynamic_qrs.json", nil)
	respInternal := httptest.NewRecorder()
	app.ServeHTTP(respInternal, reqInternal)
	if respInternal.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for internal metadata file, got %d", respInternal.Code)
	}

	// 3. Reemplazar el archivo con menu-v2.pdf sobre el mismo QR
	bodyV2, ctV2 := buildMultipart("menu-v2.pdf", "contenido menu v2 actualizado")
	reqUpdate := httptest.NewRequest(http.MethodPut, "/api/links/"+created.Slug, bodyV2)
	reqUpdate.Header.Set("Content-Type", ctV2)
	reqUpdate.Header.Set("X-Edit-Token", created.EditToken)
	respUpdate := httptest.NewRecorder()
	app.ServeHTTP(respUpdate, reqUpdate)
	if respUpdate.Code != http.StatusOK {
		t.Fatalf("update file QR status = %d: %s", respUpdate.Code, respUpdate.Body.String())
	}

	// 4. El archivo v1 fue borrado automáticamente y /r/{slug} redirige al v2
	reqOld := httptest.NewRequest(http.MethodGet, parsedV1.Path, nil)
	respOld := httptest.NewRecorder()
	app.ServeHTTP(respOld, reqOld)
	if respOld.Code != http.StatusNotFound {
		t.Fatalf("expected deleted v1 file to return 404, got %d", respOld.Code)
	}

	reqScan := httptest.NewRequest(http.MethodGet, "/r/"+created.Slug, nil)
	respScan := httptest.NewRecorder()
	app.ServeHTTP(respScan, reqScan)
	parsedV2, _ := url.Parse(respScan.Header().Get("Location"))
	reqServeV2 := httptest.NewRequest(http.MethodGet, parsedV2.Path, nil)
	respServeV2 := httptest.NewRecorder()
	app.ServeHTTP(respServeV2, reqServeV2)
	gotBytesV2, _ := io.ReadAll(respServeV2.Body)
	if string(gotBytesV2) != "contenido menu v2 actualizado" {
		t.Fatalf("got v2 body %q", string(gotBytesV2))
	}
}

