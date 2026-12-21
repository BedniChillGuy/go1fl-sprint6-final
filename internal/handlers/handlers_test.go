package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpload(t *testing.T) {
	cases := []struct {
		name, input, want string
	}{
		{"text to Morse", "Привет", ".--. .-. .. .-- . -"},
		{"Morse to text", ".--. .-. .. .-- . -", "ПРИВЕТ"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			part, err := writer.CreateFormFile("myFile", "input.txt")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = io.WriteString(part, tc.input); err != nil {
				t.Fatal(err)
			}
			if err = writer.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/upload", &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			res := httptest.NewRecorder()
			Upload(res, req)
			if res.Code != http.StatusOK || res.Body.String() != tc.want {
				t.Fatalf("got %d %q, want 200 %q", res.Code, res.Body.String(), tc.want)
			}
			files, err := filepath.Glob("*.txt")
			if err != nil || len(files) != 1 {
				t.Fatalf("expected one output file, got %v (%v)", files, err)
			}
			data, err := os.ReadFile(files[0])
			if err != nil || string(data) != tc.want {
				t.Fatalf("output file: %q, %v", data, err)
			}
		})
	}
}

func TestUploadWithoutFile(t *testing.T) {
	res := httptest.NewRecorder()
	Upload(res, httptest.NewRequest(http.MethodPost, "/upload", nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", res.Code)
	}
}

func TestIndex(t *testing.T) {
	t.Chdir(t.TempDir())
	const form = `<form><input type="file" name="myFile"></form>`
	if err := os.WriteFile("index.html", []byte(form), 0600); err != nil {
		t.Fatal(err)
	}
	res := httptest.NewRecorder()
	Index(res, httptest.NewRequest(http.MethodGet, "/", nil))
	if res.Code != http.StatusOK || res.Body.String() != form {
		t.Fatalf("unexpected response: %d %q", res.Code, res.Body.String())
	}
}
