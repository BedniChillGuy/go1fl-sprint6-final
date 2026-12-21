package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const maxUploadSize = 10 << 20

// Index serves the upload form.
func Index(w http.ResponseWriter, r *http.Request) {
	path := "index.html"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = filepath.Join("..", "index.html")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "could not read upload form", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

// Upload reads the selected file, converts its contents and saves the result.
func Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "could not parse upload", http.StatusInternalServerError)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "could not open uploaded file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "could not read uploaded file", http.StatusInternalServerError)
		return
	}
	result, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	name := time.Now().UTC().Format("20060102T150405.000000000Z") + filepath.Ext(header.Filename)
	if err := os.WriteFile(name, []byte(result), 0600); err != nil {
		http.Error(w, "could not save converted file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, result)
}
