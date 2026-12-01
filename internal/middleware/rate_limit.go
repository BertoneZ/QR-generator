package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"qr-generator/internal/apperrors"
)

type uploadWindow struct {
	start time.Time
	count int
}

// RateLimiter limita la cantidad de solicitudes permitidas por dirección IP en una ventana fija.
type RateLimiter struct {
	mu             sync.Mutex
	clients        map[string]uploadWindow
	maxRequests    int
	windowDuration time.Duration
	lastCleanup    time.Time
	cleanupCounter int
}

// NewRateLimiter crea un nuevo limitador de solicitudes por IP.
func NewRateLimiter(maxRequests int, windowDuration time.Duration) *RateLimiter {
	if maxRequests <= 0 {
		maxRequests = 10
	}
	if windowDuration <= 0 {
		windowDuration = 15 * time.Minute
	}
	return &RateLimiter{
		clients:        make(map[string]uploadWindow),
		maxRequests:    maxRequests,
		windowDuration: windowDuration,
	}
}

// Allow devuelve true si la dirección IP aún no superó el máximo permitido en la ventana.
func (l *RateLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	window, exists := l.clients[ip]
	if !exists || now.Sub(window.start) >= l.windowDuration {
		l.clients[ip] = uploadWindow{start: now, count: 1}
		l.cleanupCounter++
		if l.cleanupCounter >= 256 || now.Sub(l.lastCleanup) >= l.windowDuration {
			for client, entry := range l.clients {
				if now.Sub(entry.start) >= l.windowDuration {
					delete(l.clients, client)
				}
			}
			l.cleanupCounter = 0
			l.lastCleanup = now
		}
		return true
	}
	if window.count >= l.maxRequests {
		return false
	}
	window.count++
	l.clients[ip] = window
	return true
}

// Limit envuelve un http.Handler aplicando el límite de solicitudes por IP.
func (l *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow(ClientIP(r)) {
			apperrors.WriteHTTP(w, apperrors.RateLimited("Se alcanzó el límite de subidas. Inténtalo de nuevo más tarde."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LimitMultipart aplica el límite por IP únicamente cuando la solicitud sube un archivo multipart/form-data.
func (l *RateLimiter) LimitMultipart(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			if !l.Allow(ClientIP(r)) {
				apperrors.WriteHTTP(w, apperrors.RateLimited("Se alcanzó el límite de subidas. Inténtalo de nuevo más tarde."))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ClientIP extrae la IP del cliente priorizando la última dirección confiable de X-Forwarded-For.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		addresses := strings.Split(forwarded, ",")
		if ip := net.ParseIP(strings.TrimSpace(addresses[len(addresses)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
