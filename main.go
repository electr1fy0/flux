package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	uploadDir      = "./uploads"
	maxUploadSize  = 50 << 20
	requestTimeout = 30 * time.Second
)

var (
	validCodes = map[string]bool{
		"123": true,
		"456": true,
		"789": true,
	}
	codeMu sync.Mutex
)

func consumeCode(code string) error {
	codeMu.Lock()
	defer codeMu.Unlock()

	if !validCodes[code] {
		return errors.New("invalid or used code")
	}

	delete(validCodes, code)
	return nil
}

func OneTimeCodeAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := r.Header.Get("X-Upload-Code")
		if code == "" {
			http.Error(w, "missing upload code", http.StatusUnauthorized)
			return
		}

		if err := consumeCode(code); err != nil {
			http.Error(w, "invalid upload code", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// POST /upload
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "file too large", http.StatusUnauthorized)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}

	destPath := filepath.Join(uploadDir, filepath.Base(header.Filename))
	dest, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "failed to save file", http.StatusInternalServerError)
		return
	}
	defer dest.Close()

	if _, err = io.Copy(dest, file); err != nil {
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"body": "file successfully uploaded",
	})
}

// GET /files/{filename}
func downloadHandler(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	if filename == "" {
		http.Error(w, "missing filename", http.StatusBadRequest)
		return
	}

	path := filepath.Join(uploadDir, filepath.Base(filename))

	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Type", "application/octet-stream")

	io.Copy(w, f)
}

func LogWithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := middleware.GetReqID(r.Context())
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("req=%s method=%s path=%s duration=%s\n", reqID, r.Method, r.URL.Path, time.Since(start).String())
	})
}

func listFilesHandler(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		http.Error(w, "cannot read files", http.StatusInternalServerError)
	}

	for _, e := range entries {
		fmt.Fprintln(w, e.Name())
	}
}

func main() {
	os.MkdirAll(uploadDir, 0755)

	r := chi.NewRouter()

	r.Use(OneTimeCodeAuth)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(requestTimeout))
	r.Use(LogWithRequestID)

	r.Post("/upload", uploadHandler)
	r.Get("/files", listFilesHandler)
	r.Get("/files/{filename}", downloadHandler)

	fmt.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Println("error starting server:", err)
	}

}
