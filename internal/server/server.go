// Package server answers the browser: data under /api/, screens for the rest.
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

// health is what GET /api/health returns.
type health struct {
	Status    string `json:"status"`
	GoVersion string `json:"goVersion"`
}

// New connects each address to the function that answers it.
// webDir is the folder with the built screens.
func New(webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("/api/", handleUnknownAPI)
	mux.Handle("/", screens(webDir))
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, health{Status: "ok", GoVersion: runtime.Version()})
}

func handleUnknownAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "there is nothing at " + r.URL.Path})
}

// screens serves the built React files, or explains how to build them.
func screens(webDir string) http.Handler {
	files := http.FileServer(http.Dir(webDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			http.Error(w, "The screens are not built yet. Run: npm --prefix web run build", http.StatusServiceUnavailable)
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
