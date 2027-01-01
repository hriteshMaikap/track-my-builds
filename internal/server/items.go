package server

import (
	"net/http"
	"strconv"

	"trackmybuilds/internal/store"
)

// plan is a project with everything in it.
type plan struct {
	Project store.Project `json:"project"`
	Items   []store.Item  `json:"items"`
}

func (a api) getPlan(w http.ResponseWriter, r *http.Request) {
	project, err := a.store.Project(r.PathValue("key"))
	if err != nil {
		writeError(w, err)
		return
	}
	items, err := a.store.Items(project.Key)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan{project, items})
}

func (a api) addItem(w http.ResponseWriter, r *http.Request) {
	var sent store.NewItem
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.AddItem(r.PathValue("key"), sent)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a api) getItem(w http.ResponseWriter, r *http.Request) {
	item, err := a.store.Item(r.PathValue("id"))
	writeItem(w, item, err)
}

func (a api) changeItem(w http.ResponseWriter, r *http.Request) {
	var sent store.ItemChange
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.ChangeItem(r.PathValue("id"), sent)
	writeItem(w, item, err)
}

func (a api) moveItem(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Parent, Before string }
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.MoveItem(r.PathValue("id"), sent.Parent, sent.Before)
	writeItem(w, item, err)
}

func (a api) addCriterion(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Text string }
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.AddCriterion(r.PathValue("id"), sent.Text)
	writeItem(w, item, err)
}

func (a api) tickCriterion(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Met bool }
	if !readJSON(w, r, &sent) {
		return
	}
	item, err := a.store.TickCriterion(r.PathValue("id"), pathNumber(r, "criterion"), sent.Met)
	writeItem(w, item, err)
}

func (a api) removeCriterion(w http.ResponseWriter, r *http.Request) {
	item, err := a.store.RemoveCriterion(r.PathValue("id"), pathNumber(r, "criterion"))
	writeItem(w, item, err)
}

func (a api) listTags(w http.ResponseWriter, r *http.Request) {
	tags, err := a.store.Tags()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

func writeItem(w http.ResponseWriter, item store.ItemDetail, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// pathNumber reads a number in the address. Anything else becomes 0, which
// nothing has as its number.
func pathNumber(r *http.Request, name string) int64 {
	number, _ := strconv.ParseInt(r.PathValue(name), 10, 64)
	return number
}
