package middleware

import (
	"net/http"

	"qr-generator/internal/apperrors"
)

// RequireMethod restringe un endpoint a los métodos HTTP indicados y responde 405 en caso contrario.
func RequireMethod(next http.Handler, allowedMethods ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, m := range allowedMethods {
			if r.Method == m {
				next.ServeHTTP(w, r)
				return
			}
		}
		apperrors.WriteHTTP(w, apperrors.MethodNotAllowed())
	})
}

// MethodRoutes despacha una misma ruta hacia distintos handlers según el método HTTP.
func MethodRoutes(routes map[string]http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target, ok := routes[r.Method]
		if !ok {
			apperrors.WriteHTTP(w, apperrors.MethodNotAllowed())
			return
		}
		target.ServeHTTP(w, r)
	})
}
