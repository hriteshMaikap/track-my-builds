package server

import (
	"net/http"

	"trackmybuilds/internal/store"
)

func (a api) getDashboard(w http.ResponseWriter, r *http.Request) {
	board, err := a.store.Dashboard(scopeOf(r))
	reply(w, http.StatusOK, board, err)
}

func (a api) getProjectNumbers(w http.ResponseWriter, r *http.Request) {
	numbers, err := a.store.ProjectDashboard(r.PathValue("key"))
	reply(w, http.StatusOK, numbers, err)
}

// getBurndown is of the whole project, or of one story.
func (a api) getBurndown(w http.ResponseWriter, r *http.Request) {
	burndown, err := a.store.Burndown(r.PathValue("key"), r.URL.Query().Get("story"))
	reply(w, http.StatusOK, burndown, err)
}

// getCounted lists the items behind one of the dashboard's numbers.
func (a api) getCounted(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.Counted(r.PathValue("number"), scopeOf(r))
	reply(w, http.StatusOK, items, err)
}

// scopeOf reads what the numbers should be about from the address.
func scopeOf(r *http.Request) store.Scope {
	asked := r.URL.Query()
	return store.Scope{Period: asked.Get("period"), Archived: asked.Get("archived") == "1", Project: asked.Get("project")}
}
