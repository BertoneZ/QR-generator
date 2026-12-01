package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"qr-generator/internal/apperrors"
)

// WriteJSON envía una respuesta HTTP con cuerpo JSON.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Error al escribir respuesta JSON: %v", err)
	}
}

func parseMultipartUpload(w http.ResponseWriter, r *http.Request, maxFileSize int64) (filename string, content []byte, title string, err error) {
	maxBodySize := maxFileSize + (1 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	if parseErr := r.ParseMultipartForm(maxFileSize); parseErr != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(parseErr, &maxBytesError) {
			return "", nil, "", apperrors.PayloadTooLarge("")
		}
		return "", nil, "", apperrors.Validation("No se pudo procesar el archivo.")
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	title = r.FormValue("title")
	file, header, formErr := r.FormFile("file")
	if formErr != nil {
		return "", nil, "", apperrors.Validation("Selecciona un archivo para subir.")
	}
	defer file.Close()

	if header.Size > maxFileSize {
		return "", nil, "", apperrors.PayloadTooLarge("")
	}

	data, readErr := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if readErr != nil {
		return "", nil, "", apperrors.Validation("No se pudo leer el archivo.")
	}
	if int64(len(data)) > maxFileSize {
		return "", nil, "", apperrors.PayloadTooLarge("")
	}
	return header.Filename, data, title, nil
}
