package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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
	return New(os.DirFS(webDir), data)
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
		{"link to a plan", built, "/p/LOOM/plan", http.StatusOK, "the screens"},
		{"link to an item", built, "/i/LOOM-12", http.StatusOK, "the screens"},
		{"missing file", built, "/assets/nope.js", http.StatusNotFound, ""},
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

func TestItems(t *testing.T) {
	server := newServer(t, true)
	steps := []struct {
		name, method, path, body string
		wantStatus               int
		wantText                 string
	}{
		{"project", "POST", "/api/projects", `{"key":"LOOM","name":"loomis"}`, http.StatusCreated, ""},
		{"empty plan", "GET", "/api/projects/LOOM/plan", "", http.StatusOK, `"items":[]`},
		{"missing plan", "GET", "/api/projects/NOPE/plan", "", http.StatusNotFound, "project does not exist"},
		{"epic", "POST", "/api/projects/LOOM/items", `{"type":"epic","title":"one"}`, http.StatusCreated, `"id":"LOOM-1"`},
		{"story", "POST", "/api/projects/LOOM/items", `{"type":"story","parent":"LOOM-1","title":"two"}`, http.StatusCreated, `"parent":"LOOM-1"`},
		{"wrong parent", "POST", "/api/projects/LOOM/items", `{"type":"task","parent":"LOOM-1","title":"x"}`, http.StatusUnprocessableEntity, "A task goes under a feature."},
		{"second story", "POST", "/api/projects/LOOM/items", `{"type":"story","parent":"LOOM-1","title":"three"}`, http.StatusCreated, ""},
		{"change", "PATCH", "/api/items/LOOM-2", `{"priority":"high","tags":["ui"]}`, http.StatusOK, `"priority":"high"`},
		{"mistake", "PATCH", "/api/items/LOOM-2", `{"priority":"huge"}`, http.StatusUnprocessableEntity, `"field":"priority"`},
		{"reorder", "POST", "/api/items/LOOM-3/move", `{"before":"LOOM-2"}`, http.StatusOK, ""},
		{"reordered", "GET", "/api/items/LOOM-1", "", http.StatusOK, `"children":[{"id":"LOOM-3"`},
		{"criterion", "POST", "/api/items/LOOM-2/criteria", `{"text":"it works"}`, http.StatusOK, `"criteria":[{"id":1,"text":"it works","met":false}]`},
		{"tick", "PATCH", "/api/items/LOOM-2/criteria/1", `{"met":true}`, http.StatusOK, `"met":true`},
		{"remove", "DELETE", "/api/items/LOOM-2/criteria/1", "", http.StatusOK, `"criteria":[]`},
		{"remove again", "DELETE", "/api/items/LOOM-2/criteria/1", "", http.StatusNotFound, "no longer there"},
		{"missing item", "GET", "/api/items/LOOM-99", "", http.StatusNotFound, "item does not exist"},
		{"tags", "GET", "/api/tags", "", http.StatusOK, `"backend"`},
		{"comment", "POST", "/api/items/LOOM-2/comments", `{"author":"agent","body":"hello"}`, http.StatusCreated, `"author":"agent"`},
		{"empty comment", "POST", "/api/items/LOOM-2/comments", `{"body":""}`, http.StatusUnprocessableEntity, `"field":"body"`},
		{"edit comment", "PATCH", "/api/comments/1", `{"body":"hello again"}`, http.StatusOK, "hello again"},
		{"edit a missing comment", "PATCH", "/api/comments/x", `{"body":"x"}`, http.StatusNotFound, "comment does not exist"},
		{"blocker", "POST", "/api/items/LOOM-2/blockers", `{"kind":"time","reason":"busy","causedBy":"LOOM-1"}`, http.StatusCreated, `"causedBy":"LOOM-1"`},
		{"blocker without a reason", "POST", "/api/items/LOOM-2/blockers", `{"kind":"time"}`, http.StatusUnprocessableEntity, `"field":"reason"`},
		{"resolve a missing blocker", "POST", "/api/items/LOOM-2/blockers/9/resolve", `{"resolution":"x"}`, http.StatusNotFound, "no longer there"},
		{"resolve blocker", "POST", "/api/items/LOOM-2/blockers/1/resolve", `{"resolution":"free again"}`, http.StatusOK, `"resolution":"free again"`},
		{"no decisions", "GET", "/api/projects/LOOM/decisions", "", http.StatusOK, "[]"},
		{"decision", "POST", "/api/projects/LOOM/decisions", `{"title":"one","why":"because","item":"LOOM-2"}`, http.StatusCreated, `"number":1`},
		{"replace it", "POST", "/api/projects/LOOM/decisions", `{"title":"two","why":"because","replaces":1}`, http.StatusCreated, `"replaces":1`},
		{"edit decision", "PUT", "/api/projects/LOOM/decisions/2", `{"title":"two","why":"better"}`, http.StatusOK, `"why":"better"`},
		{"edit a missing decision", "PUT", "/api/projects/LOOM/decisions/9", `{"title":"x","why":"x"}`, http.StatusNotFound, "decision does not exist"},
		{"decisions", "GET", "/api/projects/LOOM/decisions", "", http.StatusOK, `"replacedBy":2`},
		{"timeline", "GET", "/api/items/LOOM-2/timeline", "", http.StatusOK, `"comment":{"id":1,"author":"agent","body":"hello again"`},
		{"feature", "POST", "/api/projects/LOOM/items", `{"type":"feature","parent":"LOOM-2","title":"four"}`, http.StatusCreated, `"id":"LOOM-4"`},
		{"task", "POST", "/api/projects/LOOM/items", `{"type":"task","parent":"LOOM-4","title":"five"}`, http.StatusCreated, `"id":"LOOM-5"`},
		{"log effort", "POST", "/api/items/LOOM-5/effort", `{"time":"1h 30m"}`, http.StatusCreated, `"myMinutes":90`},
		{"effort that is no time", "POST", "/api/items/LOOM-5/effort", `{"time":"soon"}`, http.StatusUnprocessableEntity, `"field":"time"`},
		{"correct effort", "PUT", "/api/items/LOOM-5/effort/1", `{"time":"20","who":"agent"}`, http.StatusOK, `"myMinutes":0,"agentMinutes":20`},
		{"effort in the project", "GET", "/api/projects", "", http.StatusOK, `"agentMinutes":20`},
		{"remove effort", "DELETE", "/api/items/LOOM-5/effort/1", "", http.StatusOK, `"effort":[]`},
		{"remove it again", "DELETE", "/api/items/LOOM-5/effort/1", "", http.StatusNotFound, "no longer there"},
		{"missing timeline", "GET", "/api/items/LOOM-99/timeline", "", http.StatusNotFound, "item does not exist"},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			check(t, send(server, step.method, here+step.path, step.body), step.wantStatus, step.wantText)
		})
	}
}

func TestCommits(t *testing.T) {
	folder := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", "git@github.com:me/app.git"},
		{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "LOOM-1: start"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", folder}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	path := strings.ReplaceAll(folder, `\`, `\\`) // as JSON writes it
	server := newServer(t, true)
	projects := here + "/api/projects"

	check(t, send(server, "POST", projects, `{"key":"LOOM","name":"loomis","repoPath":"code"}`), http.StatusUnprocessableEntity, `"field":"repoPath"`)
	check(t, send(server, "POST", projects, `{"key":"LOOM","name":"loomis"}`), http.StatusCreated, `"repoPath":""`)
	check(t, send(server, "POST", projects+"/LOOM/commits/refresh", ""), http.StatusOK, `"changed":false`)
	check(t, send(server, "POST", projects+"/LOOM/items", `{"type":"epic","title":"The MVP"}`), http.StatusCreated, "LOOM-1")
	check(t, send(server, "PUT", projects+"/LOOM", `{"name":"loomis","repoPath":"`+path+`no"}`), http.StatusUnprocessableEntity, "no folder")
	check(t, send(server, "PUT", projects+"/LOOM", `{"name":"loomis","repoPath":"`+path+`"}`), http.StatusOK, path)
	check(t, send(server, "POST", projects+"/LOOM/commits/refresh", ""), http.StatusOK, `"changed":true`)
	check(t, send(server, "POST", projects+"/LOOM/commits/refresh", ""), http.StatusOK, `"changed":false`)
	check(t, send(server, "GET", projects+"/LOOM/commits", ""), http.StatusOK, `"webPage":"https://github.com/me/app"`)
	check(t, send(server, "GET", here+"/api/items/LOOM-1/commits", ""), http.StatusOK, "LOOM-1: start")
	check(t, send(server, "DELETE", here+"/api/commits/1/items/LOOM-1", ""), http.StatusOK, "false")
	check(t, send(server, "GET", here+"/api/items/LOOM-1/commits", ""), http.StatusOK, `"commits":[]`)
	check(t, send(server, "POST", here+"/api/commits/1/items", `{"item":"LOOM-1"}`), http.StatusCreated, "true")
	check(t, send(server, "POST", here+"/api/commits/1/items", `{"item":"LOOM-9"}`), http.StatusUnprocessableEntity, "no item LOOM-9")
	check(t, send(server, "POST", here+"/api/commits/9/items", `{"item":"LOOM-1"}`), http.StatusNotFound, "no longer there")
	check(t, send(server, "GET", projects+"/NONE/commits", ""), http.StatusNotFound, "does not exist")
}

func TestDashboard(t *testing.T) {
	server := newServer(t, true)
	check(t, send(server, "GET", here+"/api/dashboard", ""), http.StatusOK, `"projects":[]`)
	check(t, send(server, "POST", here+"/api/projects", `{"key":"LOOM","name":"loomis"}`), http.StatusCreated, "LOOM")
	check(t, send(server, "GET", here+"/api/dashboard?period=week", ""), http.StatusOK, `"featuresTotal":0`)
	check(t, send(server, "POST", here+"/api/projects/LOOM/archive", ""), http.StatusOK, "LOOM")
	check(t, send(server, "GET", here+"/api/dashboard", ""), http.StatusOK, `"projects":[],"archived":1`)
	check(t, send(server, "GET", here+"/api/dashboard?archived=1", ""), http.StatusOK, `"key":"LOOM"`)
	check(t, send(server, "GET", here+"/api/dashboard?period=year", ""), http.StatusUnprocessableEntity, "Choose week")
	check(t, send(server, "GET", here+"/api/dashboard/effort?period=month", ""), http.StatusOK, "[]")
	check(t, send(server, "GET", here+"/api/dashboard/luck", ""), http.StatusNotFound, "no such number")
	check(t, send(server, "GET", here+"/api/projects/LOOM/numbers", ""), http.StatusOK, `"stories":[]`)
	check(t, send(server, "GET", here+"/api/projects/NONE/numbers", ""), http.StatusNotFound, "does not exist")
	check(t, send(server, "GET", here+"/api/projects/LOOM/burndown", ""), http.StatusOK, `{"days":[],"pace":null}`)
	check(t, send(server, "GET", here+"/api/projects/LOOM/burndown?story=LOOM-9", ""), http.StatusNotFound, "does not exist")
	check(t, send(server, "GET", here+"/behind/effort", ""), http.StatusOK, "the screens")
}

func TestOtherSitesAreRefused(t *testing.T) {
	server := newServer(t, true)
	project := `{"key":"LOOM","name":"loomis"}`
	check(t, send(server, "POST", here+"/api/projects", project, "Origin", "https://example.com"), http.StatusForbidden, "")
	check(t, send(server, "POST", here+"/api/projects", project, "Sec-Fetch-Site", "cross-site"), http.StatusForbidden, "")
	check(t, send(server, "GET", "http://example.com/api/projects", ""), http.StatusForbidden, "127.0.0.1")
	check(t, send(server, "POST", here+"/api/projects", project, "Origin", here), http.StatusCreated, "LOOM")
}
