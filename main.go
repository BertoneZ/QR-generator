package main

import (
	"log"
	"net/http"
	"path/filepath"

	"qr-generator/internal/config"
	"qr-generator/internal/domain"
	"qr-generator/internal/handler"
	"qr-generator/internal/middleware"
	"qr-generator/internal/repository"
	"qr-generator/internal/router"
	"qr-generator/internal/service"
	"qr-generator/internal/storage"
)

func main() {
	cfg := config.Load()

	// 1. Capa de almacenamiento y persistencia
	qrEncoder := storage.NewQREncoder()

	var (
		fileStorage      domain.FileStorage
		qrRepo           domain.DynamicQRRepository
		localFileHandler *handler.LocalFileHandler
	)

	if cfg.Supabase.IsConfigured() {
		fileStorage = storage.NewSupabaseStorage(cfg.Supabase, nil)
		repo, err := repository.NewSupabaseQRRepository(cfg.Supabase, nil)
		if err != nil {
			log.Fatalf("Configuración inválida de Supabase: %v", err)
		}
		qrRepo = repo
		log.Printf("Modo producción activo: usando Supabase Storage (bucket %q) y tabla %q.", cfg.Supabase.Bucket, cfg.Supabase.Table)
	} else {
		localBaseURL := cfg.PublicBaseURL
		if localBaseURL == "" {
			localBaseURL = "http://localhost:" + cfg.Port
		}
		localStore, err := storage.NewLocalStorage(cfg.UploadsDir, localBaseURL)
		if err != nil {
			log.Fatalf("No se pudo inicializar la carpeta local de subidas %q: %v", cfg.UploadsDir, err)
		}
		localRepo, err := repository.NewFileQRRepository(filepath.Join(cfg.UploadsDir, "_dynamic_qrs.json"))
		if err != nil {
			log.Fatalf("No se pudo inicializar el repositorio local de QRs: %v", err)
		}
		fileStorage = localStore
		qrRepo = localRepo
		localFileHandler = handler.NewLocalFileHandler(cfg.UploadsDir)
		log.Printf("Modo local activo (sin Supabase configurado): guardando archivos y QRs dinámicos en ./%s", cfg.UploadsDir)
	}

	// 2. Capa de servicios (lógica de negocio)
	qrService := service.NewQRService(qrEncoder)
	uploadService := service.NewUploadService(fileStorage, cfg.MaxFileSize)
	dynamicQRService := service.NewDynamicQRService(qrRepo, fileStorage, cfg.MaxFileSize)

	// 3. Capa de middlewares y handlers HTTP
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitMax, cfg.RateLimitWindow)
	healthHandler := handler.NewHealthHandler()
	qrHandler := handler.NewQRHandler(qrService)
	uploadHandler := handler.NewUploadHandler(uploadService)
	dynamicQRHandler := handler.NewDynamicQRHandler(dynamicQRService, cfg.PublicBaseURL)

	// 4. Enrutador principal
	httpRouter := router.New(router.Params{
		HealthHandler:    healthHandler,
		QRHandler:        qrHandler,
		UploadHandler:    uploadHandler,
		DynamicQRHandler: dynamicQRHandler,
		LocalFileHandler: localFileHandler,
		RateLimiter:      rateLimiter,
		PublicDir:        cfg.PublicDir,
	})

	log.Printf("QR Studio disponible en http://localhost:%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, httpRouter))
}
