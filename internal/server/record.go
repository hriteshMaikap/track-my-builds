package server

import (
	"net/http"

	"trackmybuilds/internal/store"
)

func (a api) getTimeline(w http.ResponseWriter, r *http.Request) {
	entries, err := a.store.Timeline(r.PathValue("id"))
	reply(w, http.StatusOK, entries, err)
}

func (a api) addComment(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Author, Body string }
	if !readJSON(w, r, &sent) {
		return
	}
	comment, err := a.store.AddComment(r.PathValue("id"), sent.Author, sent.Body)
	reply(w, http.StatusCreated, comment, err)
}

func (a api) editComment(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Body string }
	if !readJSON(w, r, &sent) {
		return
	}
	comment, err := a.store.EditComment(pathNumber(r, "comment"), sent.Body)
	reply(w, http.StatusOK, comment, err)
}

func (a api) addBlocker(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Kind, Reason, CausedBy string }
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.AddBlocker(r.PathValue("id"), sent.Kind, sent.Reason, sent.CausedBy)
	reply(w, http.StatusCreated, item, err)
}

func (a api) resolveBlocker(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Resolution string }
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.ResolveBlocker(r.PathValue("id"), pathNumber(r, "blocker"), sent.Resolution)
	reply(w, http.StatusOK, item, err)
}

func (a api) logEffort(w http.ResponseWriter, r *http.Request) {
	var sent store.EffortText
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.LogEffort(r.PathValue("id"), sent)
	reply(w, http.StatusCreated, item, err)
}

func (a api) correctEffort(w http.ResponseWriter, r *http.Request) {
	var sent store.EffortText
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.CorrectEffort(r.PathValue("id"), pathNumber(r, "effort"), sent)
	reply(w, http.StatusOK, item, err)
}

func (a api) removeEffort(w http.ResponseWriter, r *http.Request) {
	item, err := a.store.RemoveEffort(r.PathValue("id"), pathNumber(r, "effort"))
	reply(w, http.StatusOK, item, err)
}

func (a api) listDecisions(w http.ResponseWriter, r *http.Request) {
	decisions, err := a.store.Decisions(r.PathValue("key"))
	reply(w, http.StatusOK, decisions, err)
}

func (a api) addDecision(w http.ResponseWriter, r *http.Request) {
	var sent store.Decision
	if !readJSON(w, r, &sent) {
		return
	}
	decision, err := a.store.AddDecision(r.PathValue("key"), sent)
	reply(w, http.StatusCreated, decision, err)
}

func (a api) editDecision(w http.ResponseWriter, r *http.Request) {
	var sent store.Decision
	if !readJSON(w, r, &sent) {
		return
	}
	decision, err := a.store.EditDecision(r.PathValue("key"), int(pathNumber(r, "number")), sent)
	reply(w, http.StatusOK, decision, err)
}

// reply sends value, or the error if there is one.
func reply(w http.ResponseWriter, status int, value any, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, value)
}
