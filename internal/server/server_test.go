package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"trackmybuilds/internal/store"
)

// newServer makes a server with an empty database. With built set, it also has
// a page to serve.
func newServer(t *testing.T, built bool) http.Handler {
	t.Helper()
	webDir := t.TempDir()
	if built {
		if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("the screens"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { data.Close() })
	return New(webDir, data)
}

// send asks the server directly, without opening a real port.
// A header is a name and a value, such as "Origin", "https://example.com".
func send(server http.Handler, method, url, body string, header ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, url, strings.NewReader(body))
	if len(header) == 2 {
		request.Header.Set(header[0], header[1])
	}
	reply := httptest.NewRecorder()
	server.ServeHTTP(reply, request)
	return reply
}

const here = "http://127.0.0.1:7410"

func check(t *testing.T, reply *httptest.ResponseRecorder, wantStatus int, wantText string) {
	t.Helper()
	if reply.Code != wantStatus {
		t.Errorf("status = %d, want %d", reply.Code, wantStatus)
	}
	if !strings.Contains(reply.Body.String(), wantText) {
		t.Errorf("reply = %q, want it to contain %q", reply.Body.String(), wantText)
	}
}

func TestScreensAndHealth(t *testing.T) {
	built, empty := newServer(t, true), newServer(t, false)
	tests := []struct {
		name       string
		server     http.Handler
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
			check(t, send(test.server, "GET", here+test.path, ""), test.wantStatus, test.wantText)
		})
	}
}

// These steps build on each other, so they share one server and run in order.
func TestProjects(t *testing.T) {
	server := newServer(t, true)
	steps := []struct {
		name, method, path, body string
		wantStatus               int
		wantText                 string
	}{
		{"none yet", "GET", "/api/projects", "", http.StatusOK, "[]"},
		{"add", "POST", "/api/projects", `{"key":"loom","name":"loomis"}`, http.StatusCreated, `"key":"LOOM"`},
		{"used key", "POST", "/api/projects", `{"key":"LOOM","name":"other"}`, http.StatusUnprocessableEntity, "LOOM is already used by loomis."},
		{"mistake names its field", "POST", "/api/projects", `{"key":"A","name":"x"}`, http.StatusUnprocessableEntity, `"field":"key"`},
		{"not JSON", "POST", "/api/projects", `hello`, http.StatusBadRequest, "could not be read"},
		{"edit", "PUT", "/api/projects/LOOM", `{"name":"loomis 2","targetDate":"2027-03-31"}`, http.StatusOK, `"targetDate":"2027-03-31"`},
		{"edit a missing one", "PUT", "/api/projects/NOPE", `{"name":"x"}`, http.StatusNotFound, "does not exist"},
		{"archive", "POST", "/api/projects/LOOM/archive", "", http.StatusOK, `"archived":true`},
		{"restore", "POST", "/api/projects/LOOM/restore", "", http.StatusOK, `"archived":false`},
		{"listed", "GET", "/api/projects", "", http.StatusOK, "loomis 2"},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			check(t, send(server, step.method, here+step.path, step.body), step.wantStatus, step.wantText)
		})
	}
}

func TestOtherSitesAreRefused(t *testing.T) {
	server := newServer(t, true)
	project := `{"key":"LOOM","name":"loomis"}`
	check(t, send(server, "POST", here+"/api/projects", project, "Origin", "https://example.com"), http.StatusForbidden, "")
	check(t, send(server, "POST", here+"/api/projects", project, "Sec-Fetch-Site", "cross-site"), http.StatusForbidden, "")
	check(t, send(server, "GET", "http://example.com/api/projects", ""), http.StatusForbidden, "127.0.0.1")
	check(t, send(server, "POST", here+"/api/projects", project, "Origin", here), http.StatusCreated, "LOOM")
}
