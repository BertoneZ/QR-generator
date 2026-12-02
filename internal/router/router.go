package router

import (
	"net/http"

	"qr-generator/internal/handler"
	"qr-generator/internal/middleware"
)

// Params agrupa los controladores y middlewares que componen el enrutador HTTP.
type Params struct {
	HealthHandler    *handler.HealthHandler
	QRHandler        *handler.QRHandler
	UploadHandler    *handler.UploadHandler
	DynamicQRHandler *handler.DynamicQRHandler
	LocalFileHandler *handler.LocalFileHandler
	RateLimiter      *middleware.RateLimiter
	PublicDir        string
}

// New construye el http.Handler principal conectando rutas, middlewares y archivos estáticos.
func New(p Params) http.Handler {
	mux := http.NewServeMux()
	publicDir := p.PublicDir
	if publicDir == "" {
		publicDir = "public"
	}
	healthHandler := p.HealthHandler
	if healthHandler == nil {
		healthHandler = handler.NewHealthHandler()
	}

	healthRoute := middleware.RequireMethod(
		http.HandlerFunc(healthHandler.Check),
		http.MethodGet,
		http.MethodHead,
	)
	mux.Handle("/health", healthRoute)
	mux.Handle("/api/health", healthRoute)

	mux.Handle("/api/qr", middleware.RequireMethod(
		http.HandlerFunc(p.QRHandler.Generate),
		http.MethodPost,
	))

	mux.Handle("/api/upload", middleware.RequireMethod(
		p.RateLimiter.Limit(http.HandlerFunc(p.UploadHandler.Upload)),
		http.MethodPost,
	))

	mux.Handle("/api/links", middleware.RequireMethod(
		p.RateLimiter.Limit(http.HandlerFunc(p.DynamicQRHandler.Create)),
		http.MethodPost,
	))

	mux.Handle("/api/links/{slug}", middleware.MethodRoutes(map[string]http.Handler{
		http.MethodGet:    http.HandlerFunc(p.DynamicQRHandler.Get),
		http.MethodPut:    p.RateLimiter.LimitMultipart(http.HandlerFunc(p.DynamicQRHandler.Update)),
		http.MethodDelete: http.HandlerFunc(p.DynamicQRHandler.Delete),
	}))

	mux.Handle("/r/{slug}", middleware.RequireMethod(
		http.HandlerFunc(p.DynamicQRHandler.Redirect),
		http.MethodGet,
		http.MethodHead,
	))

	if p.LocalFileHandler != nil {
		mux.Handle("/uploads/{object}", middleware.RequireMethod(
			http.HandlerFunc(p.LocalFileHandler.Serve),
			http.MethodGet,
			http.MethodHead,
		))
	}

	mux.Handle("/", http.FileServer(http.Dir(publicDir)))

	return middleware.SecurityHeaders(mux)
}
