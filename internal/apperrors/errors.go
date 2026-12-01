package apperrors

import "errors"

// Code identifica la categoría semántica de un error de la aplicación.
type Code string

const (
	CodeValidation         Code = "VALIDATION_ERROR"
	CodeMethodNotAllowed   Code = "METHOD_NOT_ALLOWED"
	CodeUnauthorized       Code = "UNAUTHORIZED"
	CodeNotFound           Code = "NOT_FOUND"
	CodeConflict           Code = "CONFLICT"
	CodePayloadTooLarge    Code = "PAYLOAD_TOO_LARGE"
	CodeRateLimited        Code = "RATE_LIMITED"
	CodeServiceUnavailable Code = "SERVICE_UNAVAILABLE"
	CodeUpstreamFailure    Code = "UPSTREAM_FAILURE"
	CodeInternal           Code = "INTERNAL_ERROR"
)

// AppError representa un error estructurado de la aplicación desacoplado del transporte.
type AppError struct {
	Code    Code
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return string(e.Code)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

// IsCode comprueba si un error (o alguno en su cadena) pertenece al código indicado.
func IsCode(err error, code Code) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}

func Validation(message string) error {
	return &AppError{Code: CodeValidation, Message: message}
}

func MethodNotAllowed() error {
	return &AppError{Code: CodeMethodNotAllowed, Message: "Método no permitido."}
}

func Unauthorized(message string) error {
	if message == "" {
		message = "La clave de edición no es válida o no coincide con este código QR."
	}
	return &AppError{Code: CodeUnauthorized, Message: message}
}

func NotFound(message string) error {
	if message == "" {
		message = "No encontramos ese código QR dinámico."
	}
	return &AppError{Code: CodeNotFound, Message: message}
}

func Conflict(message string) error {
	if message == "" {
		message = "Conflicto con un identificador existente."
	}
	return &AppError{Code: CodeConflict, Message: message}
}

func PayloadTooLarge(message string) error {
	if message == "" {
		message = "El archivo supera el límite de 15 MB."
	}
	return &AppError{Code: CodePayloadTooLarge, Message: message}
}

func RateLimited(message string) error {
	if message == "" {
		message = "Se alcanzó el límite de solicitudes. Inténtalo de nuevo más tarde."
	}
	return &AppError{Code: CodeRateLimited, Message: message}
}

func ServiceUnavailable(message string) error {
	if message == "" {
		message = "La subida de archivos no está configurada."
	}
	return &AppError{Code: CodeServiceUnavailable, Message: message}
}

func UpstreamFailure(message string, cause error) error {
	if message == "" {
		message = "No se pudo completar la operación en Supabase. Verifica la configuración."
	}
	return &AppError{Code: CodeUpstreamFailure, Message: message, Cause: cause}
}

func Internal(cause error) error {
	return &AppError{
		Code:    CodeInternal,
		Message: "Ocurrió un error interno al procesar la solicitud.",
		Cause:   cause,
	}
}
