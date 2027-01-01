package server

import (
	"errors"
	"net/http"
	"strings"

	"trackmybuilds/internal/git"
	"trackmybuilds/internal/store"
)

// commitList is a list of commits and where to open them.
type commitList struct {
	RepoPath string         `json:"repoPath"` // empty while the project has no repo
	WebPage  string         `json:"webPage"`  // the repo on GitHub, or empty
	Commits  []store.Commit `json:"commits"`
}

func (a api) listCommits(w http.ResponseWriter, r *http.Request) {
	commits, err := a.store.Commits(r.PathValue("key"))
	a.replyCommits(w, r.PathValue("key"), commits, err)
}

func (a api) listItemCommits(w http.ResponseWriter, r *http.Request) {
	commits, err := a.store.ItemCommits(r.PathValue("id"))
	key, _, _ := strings.Cut(r.PathValue("id"), "-")
	a.replyCommits(w, key, commits, err)
}

func (a api) replyCommits(w http.ResponseWriter, key string, commits []store.Commit, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	project, err := a.store.Project(strings.ToUpper(key))
	if err != nil {
		writeError(w, err)
		return
	}
	list := commitList{RepoPath: project.RepoPath, Commits: commits}
	if project.RepoPath != "" && len(commits) > 0 {
		page, known := a.webPages.Load(project.RepoPath)
		if !known {
			page = a.findWebPage(project.RepoPath)
		}
		list.WebPage = page.(string)
	}
	writeJSON(w, http.StatusOK, list)
}

// findWebPage asks git for the repo's page and remembers it, because asking
// takes longer than everything else the list needs.
func (a api) findWebPage(folder string) string {
	page := git.WebPage(folder)
	a.webPages.Store(folder, page)
	return page
}

// refreshCommits reads what is new in the project's repo.
func (a api) refreshCommits(w http.ResponseWriter, r *http.Request) {
	project, err := a.store.Project(r.PathValue("key"))
	if err != nil {
		writeError(w, err)
		return
	}
	changed := false
	if project.RepoPath != "" {
		changed, err = a.readRepo(project)
	}
	reply(w, http.StatusOK, map[string]bool{"changed": changed}, err)
}

func (a api) readRepo(project store.Project) (changed bool, err error) {
	known, err := a.store.KnownCommits(project.Key)
	if err != nil {
		return false, err
	}
	log, err := git.Read(project.RepoPath, known)
	if err != nil {
		return false, repoMistake(err)
	}
	changed, err = a.store.SaveCommits(project.Key, log)
	if changed {
		a.webPages.Delete(project.RepoPath) // it may be the first push
	}
	return changed, err
}

func (a api) linkCommit(w http.ResponseWriter, r *http.Request) {
	var sent struct{ Item string }
	if !readJSON(w, r, &sent) {
		return
	}
	err := a.store.LinkCommit(pathNumber(r, "commit"), sent.Item)
	reply(w, http.StatusCreated, map[string]bool{"linked": true}, err)
}

func (a api) unlinkCommit(w http.ResponseWriter, r *http.Request) {
	err := a.store.UnlinkCommit(pathNumber(r, "commit"), r.PathValue("id"))
	reply(w, http.StatusOK, map[string]bool{"linked": false}, err)
}

// checkRepo checks a repo folder that was typed in. One that hasn't changed
// isn't checked, so a project can still be edited after its folder has moved.
func checkRepo(typed, before string) (string, error) {
	typed = strings.TrimSpace(typed)
	if typed == "" || typed == before {
		return typed, nil
	}
	folder, err := git.Check(typed)
	return folder, repoMistake(err)
}

// repoMistake turns a problem with a repo folder into a mistake in that field.
func repoMistake(err error) error {
	var problem git.RepoError
	if errors.As(err, &problem) {
		return store.InvalidError{Field: "repoPath", Message: problem.Error()}
	}
	return err
}
