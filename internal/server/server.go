// Package server answers the browser: data under /api/, screens for the rest.
package server

import (
	"encoding/json"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"

	"trackmybuilds/internal/store"
)

// health is what GET /api/health returns.
type health struct {
	Status    string `json:"status"`
	GoVersion string `json:"goVersion"`
}

// New connects each address to the function that answers it.
// web holds the built screens.
func New(web fs.FS, data *store.Store) http.Handler {
	a := api{store: data, webPages: &sync.Map{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/dashboard", a.getDashboard)
	mux.HandleFunc("GET /api/dashboard/{number}", a.getCounted)
	mux.HandleFunc("GET /api/projects", a.listProjects)
	mux.HandleFunc("POST /api/projects", a.addProject)
	mux.HandleFunc("PUT /api/projects/{key}", a.editProject)
	mux.HandleFunc("POST /api/projects/{key}/archive", a.setArchived(true))
	mux.HandleFunc("POST /api/projects/{key}/restore", a.setArchived(false))
	mux.HandleFunc("GET /api/projects/{key}/plan", a.getPlan)
	mux.HandleFunc("GET /api/projects/{key}/numbers", a.getProjectNumbers)
	mux.HandleFunc("GET /api/projects/{key}/burndown", a.getBurndown)
	mux.HandleFunc("POST /api/projects/{key}/items", a.addItem)
	mux.HandleFunc("GET /api/items/{id}", a.getItem)
	mux.HandleFunc("PATCH /api/items/{id}", a.changeItem)
	mux.HandleFunc("POST /api/items/{id}/move", a.moveItem)
	mux.HandleFunc("POST /api/items/{id}/criteria", a.addCriterion)
	mux.HandleFunc("PATCH /api/items/{id}/criteria/{criterion}", a.tickCriterion)
	mux.HandleFunc("DELETE /api/items/{id}/criteria/{criterion}", a.removeCriterion)
	mux.HandleFunc("GET /api/tags", a.listTags)
	mux.HandleFunc("GET /api/items/{id}/timeline", a.getTimeline)
	mux.HandleFunc("POST /api/items/{id}/comments", a.addComment)
	mux.HandleFunc("PATCH /api/comments/{comment}", a.editComment)
	mux.HandleFunc("POST /api/items/{id}/blockers", a.addBlocker)
	mux.HandleFunc("POST /api/items/{id}/blockers/{blocker}/resolve", a.resolveBlocker)
	mux.HandleFunc("POST /api/items/{id}/effort", a.logEffort)
	mux.HandleFunc("PUT /api/items/{id}/effort/{effort}", a.correctEffort)
	mux.HandleFunc("DELETE /api/items/{id}/effort/{effort}", a.removeEffort)
	mux.HandleFunc("GET /api/projects/{key}/decisions", a.listDecisions)
	mux.HandleFunc("POST /api/projects/{key}/decisions", a.addDecision)
	mux.HandleFunc("PUT /api/projects/{key}/decisions/{number}", a.editDecision)
	mux.HandleFunc("GET /api/projects/{key}/commits", a.listCommits)
	mux.HandleFunc("POST /api/projects/{key}/commits/refresh", a.refreshCommits)
	mux.HandleFunc("GET /api/items/{id}/commits", a.listItemCommits)
	mux.HandleFunc("POST /api/commits/{commit}/items", a.linkCommit)
	mux.HandleFunc("DELETE /api/commits/{commit}/items/{id}", a.unlinkCommit)
	mux.HandleFunc("/api/", handleUnknownAPI)
	mux.Handle("/", screens(web))
	return onlyFromHere(mux)
}

// onlyFromHere stops other websites, open in the same browser, from reading or
// changing the data behind the user's back.
func onlyFromHere(next http.Handler) http.Handler {
	next = http.NewCrossOriginProtection().Handler(next) // refuses changes sent by other sites
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host // there was no port
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "Open track-my-builds at 127.0.0.1.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, health{Status: "ok", GoVersion: runtime.Version()})
}

func handleUnknownAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "there is nothing at " + r.URL.Path})
}

// screens serves the built React files, or explains how to build them.
// The pages inside the app are all index.html: React reads the address itself.
func screens(web fs.FS) http.Handler {
	// Go asks Windows for the type of a file, and some computers give the wrong
	// one for scripts. Browsers then refuse to run them.
	mime.AddExtensionType(".js", "text/javascript")
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(web, "index.html"); err != nil {
			http.Error(w, "The screens are not built yet. Run: npm --prefix web run build", http.StatusServiceUnavailable)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/p/") || strings.HasPrefix(r.URL.Path, "/i/") || strings.HasPrefix(r.URL.Path, "/behind/") {
			http.ServeFileFS(w, r, web, "index.html")
			return
		}
		files.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("could not send the reply:", err)
	}
}
