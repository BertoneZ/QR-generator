package apperrors

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// StatusCode traduce un Code de aplicación al código de estado HTTP correspondiente.
func StatusCode(code Code) int {
	switch code {
	case CodeValidation:
		return http.StatusBadRequest
	case CodeMethodNotAllowed:
		return http.StatusMethodNotAllowed
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodePayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case CodeRateLimited:
		return http.StatusTooManyRequests
	case CodeServiceUnavailable:
		return http.StatusServiceUnavailable
	case CodeUpstreamFailure:
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

// WriteHTTP convierte cualquier error en una respuesta JSON uniforme y registra fallos internos/externos.
func WriteHTTP(w http.ResponseWriter, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		log.Printf("Error no controlado: %v", err)
		appErr = &AppError{
			Code:    CodeInternal,
			Message: "Ocurrió un error interno al procesar la solicitud.",
			Cause:   err,
		}
	} else if appErr.Code == CodeUpstreamFailure || appErr.Code == CodeInternal {
		log.Printf("[%s] %v (causa: %v)", appErr.Code, appErr.Message, appErr.Cause)
	}

	status := StatusCode(appErr.Code)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if encodeErr := json.NewEncoder(w).Encode(map[string]string{"error": appErr.Message}); encodeErr != nil {
		log.Printf("Error al serializar respuesta de error JSON: %v", encodeErr)
	}
}

// WriteQRNotFoundHTML responde con una página HTML amigable cuando se escanea un QR inexistente.
func WriteQRNotFoundHTML(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Código QR no disponible — QR Studio</title>
  <style>
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 24px; background: #f6f7fb; color: #20233a; font-family: system-ui, -apple-system, sans-serif; text-align: center; }
    .box { max-width: 400px; padding: 32px 28px; border-radius: 16px; background: #fff; border: 1px solid #e9e9f1; box-shadow: 0 10px 35px rgba(36, 39, 73, .05); }
    h1 { margin: 0 0 10px; font-size: 20px; }
    p { margin: 0 0 20px; color: #777b90; font-size: 14px; line-height: 1.5; }
    a { display: inline-block; padding: 10px 18px; border-radius: 9px; background: #6554e8; color: #fff; text-decoration: none; font-size: 13px; font-weight: 600; }
  </style>
</head>
<body>
  <div class="box">
    <h1>Este código QR ya no está activo</h1>
    <p>El enlace asociado no existe o fue eliminado por su creador.</p>
    <a href="/">Ir a QR Studio</a>
  </div>
</body>
</html>`))
}
