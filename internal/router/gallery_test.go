package router

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"project/internal/storage"
)

func testGalleryImages(t *testing.T, r *gin.Engine, admin, worker *http.Cookie) {
	dir := t.TempDir()
	if err := storage.UpdateGalleryDirectory(dir); err != nil {
		t.Fatal(err)
	}
	request := func(method, path string, form url.Values, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	page := request("GET", "/gallery", nil, admin)
	csrf := regexp.MustCompile(`name="_csrf_token" value="([^"]+)"`).FindStringSubmatch(page.Body.String())[1]
	for _, tc := range []struct {
		cookie *http.Cookie
		token  string
		code   int
	}{{nil, "", 302}, {worker, "", 403}, {admin, "", 403}} {
		w := request("POST", "/gallery/edit", url.Values{"_csrf_token": {tc.token}, "turns": {"1"}}, tc.cookie)
		if w.Code != tc.code {
			t.Fatalf("edit permission: %d want %d", w.Code, tc.code)
		}
	}
	var body, photo bytes.Buffer
	if err := png.Encode(&photo, image.NewNRGBA(image.Rect(0, 0, 120, 80))); err != nil {
		t.Fatal(err)
	}
	multi := multipart.NewWriter(&body)
	_ = multi.WriteField("_csrf_token", csrf)
	file, _ := multi.CreateFormFile("images", "phone.png")
	_, _ = file.Write(photo.Bytes())
	_ = multi.Close()
	req := httptest.NewRequest("POST", "/gallery/upload", &body)
	req.Header.Set("Content-Type", multi.FormDataContentType())
	req.AddCookie(admin)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 302 || !strings.Contains(w.Header().Get("Location"), "ok=uploaded") {
		t.Fatalf("upload: %d %s", w.Code, w.Header().Get("Location"))
	}
	page = request("GET", "/gallery", nil, admin)
	if !strings.Contains(page.Body.String(), "data-gallery-edit") || !strings.Contains(page.Body.String(), "phone.webp") {
		t.Fatal("editor or WebP missing")
	}
	revision := regexp.MustCompile(`data-revision="([^"]+)"`).FindStringSubmatch(page.Body.String())[1]
	edit := url.Values{"_csrf_token": {csrf}, "filename": {"phone.webp"}, "revision": {revision}, "turns": {"1"}}
	w = request("POST", "/gallery/edit", edit, admin)
	if w.Code != 303 {
		t.Fatalf("edit: %d %s", w.Code, w.Body.String())
	}
	if w = request("POST", "/gallery/edit", edit, admin); w.Code != 400 {
		t.Fatal("stale edit accepted")
	}
	data, err := os.ReadFile(filepath.Join(dir, "phone.webp"))
	if err != nil {
		t.Fatal(err)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "webp" || config.Width != 80 || config.Height != 120 {
		t.Fatalf("edited file: %v %s %v", config, format, err)
	}
	w = request("GET", "/gallery/image/phone.webp", nil, admin)
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/webp") || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("WebP serving: %d %v", w.Code, w.Header())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("unexpected originals or temp files", entries)
	}
}
