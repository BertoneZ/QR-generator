package config

import (
	"os"
	"strings"
	"time"
)

const (
	DefaultPort           = "3000"
	DefaultPublicDir      = "public"
	DefaultUploadsDir     = "uploads"
	DefaultSupabaseBucket = "qr-uploads"
	DefaultSupabaseTable  = "dynamic_qrs"
	DefaultMaxFileSize    = 15 << 20 // 15 MB
)

// Config agrupa toda la configuración de la aplicación cargada al inicio.
type Config struct {
	Port            string
	PublicBaseURL   string
	PublicDir       string
	UploadsDir      string
	MaxFileSize     int64
	RateLimitMax    int
	RateLimitWindow time.Duration
	Supabase        SupabaseConfig
}

// SupabaseConfig contiene las credenciales y nombres de recursos en Supabase.
type SupabaseConfig struct {
	URL            string
	ServiceRoleKey string
	Bucket         string
	Table          string
}

// IsConfigured indica si las credenciales mínimas de Supabase están presentes.
func (s SupabaseConfig) IsConfigured() bool {
	url := strings.TrimSpace(s.URL)
	key := strings.TrimSpace(s.ServiceRoleKey)
	if url == "" || key == "" {
		return false
	}
	// Ignorar los valores de plantilla de .env.example si el usuario lo copió sin editar
	if strings.Contains(url, "tu-proyecto.supabase.co") || key == "tu-service-role-key" {
		return false
	}
	return true
}

// Load carga opcionalmente .env y construye la configuración con valores por defecto seguros.
func Load() Config {
	loadDotEnv(".env")

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = DefaultPort
	}

	publicDir := strings.TrimSpace(os.Getenv("PUBLIC_DIR"))
	if publicDir == "" {
		publicDir = DefaultPublicDir
	}

	uploadsDir := strings.TrimSpace(os.Getenv("UPLOADS_DIR"))
	if uploadsDir == "" {
		uploadsDir = DefaultUploadsDir
	}

	bucket := strings.TrimSpace(os.Getenv("SUPABASE_BUCKET"))
	if bucket == "" {
		bucket = DefaultSupabaseBucket
	}

	table := strings.TrimSpace(os.Getenv("SUPABASE_TABLE"))
	if table == "" {
		table = DefaultSupabaseTable
	}

	return Config{
		Port:            port,
		PublicBaseURL:   strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		PublicDir:       publicDir,
		UploadsDir:      uploadsDir,
		MaxFileSize:     DefaultMaxFileSize,
		RateLimitMax:    10,
		RateLimitWindow: 15 * time.Minute,
		Supabase: SupabaseConfig{
			URL:            normalizeSupabaseURL(os.Getenv("SUPABASE_URL")),
			ServiceRoleKey: cleanEnv(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
			Bucket:         bucket,
			Table:          table,
		},
	}
}

func cleanEnv(val string) string {
	return strings.Trim(strings.TrimSpace(val), `"'`)
}

func normalizeSupabaseURL(val string) string {
	u := strings.TrimRight(cleanEnv(val), "/")
	u = strings.TrimSuffix(u, "/rest/v1")
	u = strings.TrimSuffix(u, "/storage/v1")
	return strings.TrimRight(u, "/")
}
