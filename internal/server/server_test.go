package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// get asks a server that uses webDir for path, without opening a real port.
func get(webDir, path string) *httptest.ResponseRecorder {
	reply := httptest.NewRecorder()
	New(webDir).ServeHTTP(reply, httptest.NewRequest("GET", path, nil))
	return reply
}

func TestServer(t *testing.T) {
	empty := t.TempDir()
	built := t.TempDir()
	if err := os.WriteFile(filepath.Join(built, "index.html"), []byte("the screens"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		webDir     string
		path       string
		wantStatus int
		wantText   string
	}{
		{"health", built, "/api/health", http.StatusOK, `"status":"ok"`},
		{"health without screens", empty, "/api/health", http.StatusOK, `"status":"ok"`},
		{"unknown API address", built, "/api/nope", http.StatusNotFound, "/api/nope"},
		{"screens", built, "/", http.StatusOK, "the screens"},
		{"screens not built", empty, "/", http.StatusServiceUnavailable, "npm --prefix web run build"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reply := get(test.webDir, test.path)
			if reply.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", reply.Code, test.wantStatus)
			}
			if !strings.Contains(reply.Body.String(), test.wantText) {
				t.Errorf("reply = %q, want it to contain %q", reply.Body.String(), test.wantText)
			}
		})
	}
}
