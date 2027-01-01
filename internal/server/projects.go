package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"trackmybuilds/internal/store"
)

// api answers questions about data. It holds the store its handlers need.
type api struct {
	store *store.Store
}

func (a api) listProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := a.store.Projects()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

func (a api) addProject(w http.ResponseWriter, r *http.Request) {
	var sent store.Project
	if !readJSON(w, r, &sent) {
		return
	}
	project, err := a.store.AddProject(sent)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

func (a api) editProject(w http.ResponseWriter, r *http.Request) {
	var sent store.Project
	if !readJSON(w, r, &sent) {
		return
	}
	project, err := a.store.EditProject(r.PathValue("key"), sent)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, project)
}

// setArchived makes the handler for archiving, and the one for bringing back.
func (a api) setArchived(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		project, err := a.store.SetArchived(r.PathValue("key"), archived)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, project)
	}
}

// readJSON fills target from the request. If it can't, it replies with the
// problem and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	const limit = 1 << 20 // 1 MB
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "The request could not be read."})
		return false
	}
	return true
}

// writeError turns an error from the store into the right reply.
func writeError(w http.ResponseWriter, err error) {
	var invalid store.InvalidError
	switch {
	case errors.As(err, &invalid):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": invalid.Message, "field": invalid.Field})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "That project does not exist."})
	case errors.Is(err, store.ErrItemNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "That item does not exist."})
	case errors.Is(err, store.ErrCriterionNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "That criterion is no longer there. Reload the page."})
	default:
		log.Println("error:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong. The details are in the terminal."})
	}
}
