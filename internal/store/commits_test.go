package store

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"trackmybuilds/internal/git"
)

// fakeRepo stands in for a repo: its commits, the newest first.
type fakeRepo []git.Commit

func (r *fakeRepo) commit(name, message string) {
	made := time.Date(2027, 1, 1, 10, len(*r), 0, 0, time.UTC)
	*r = slices.Insert(*r, 0, git.Commit{SHA: sha(name), Message: message, CommittedAt: made, Additions: 3, Deletions: 1})
}

func (r *fakeRepo) remove(name string) {
	*r = slices.DeleteFunc(*r, func(c git.Commit) bool { return c.SHA == sha(name) })
}

// sha makes a full SHA out of a short name of letters a to f and digits.
func sha(name string) string { return name + strings.Repeat("0", 40-len(name)) }

// refresh does what the server does, and says whether anything changed.
func (r fakeRepo) refresh(t *testing.T, s *Store, pushed ...string) bool {
	t.Helper()
	known := must(s.KnownCommits("TMB"))(t)
	log := git.Log{Pushed: map[string]bool{}}
	for _, c := range r {
		log.Pushed[c.SHA] = slices.ContainsFunc(pushed, func(name string) bool { return sha(name) == c.SHA })
		if !known[c.SHA] {
			log.New = append(log.New, c)
		}
	}
	return must(s.SaveCommits("TMB", log))(t)
}

// links writes the project's commits, the newest first, as "b:TMB-4,TMB-5 a:".
func links(t *testing.T, commits []Commit) string {
	t.Helper()
	var all []string
	for _, c := range commits {
		var ids []string
		for _, item := range c.Items {
			ids = append(ids, item.ID)
		}
		all = append(all, strings.TrimRight(c.SHA, "0")+":"+strings.Join(ids, ","))
	}
	return strings.Join(all, " ")
}

func wantLinks(t *testing.T, s *Store, want string) {
	t.Helper()
	if got := links(t, must(s.Commits("TMB"))(t)); got != want {
		t.Errorf("commits are %q, want %q", got, want)
	}
}

func rowOf(t *testing.T, s *Store, name string) int64 {
	t.Helper()
	return int64(count(t, s, fmt.Sprintf("SELECT id FROM commits WHERE sha = '%s'", sha(name))))
}

func TestIDPattern(t *testing.T) {
	pattern := idPattern("TMB")
	for message, want := range map[string]string{
		"TMB-4: fix":                          "4",
		"Fix TMB-4 and TMB-5.":                "4,5",
		"TMB-4 TMB-5,TMB-6":                   "4,5,6",
		"(TMB-12)":                            "12",
		"Merge branch 'feature/TMB-4-search'": "4",
		"Title\n\nTMB-4":                      "4",
		"XTMB-4 MY-TMB-4 TMB-4b TMB-0 TMB-04": "",
		"tmb-4 TMB 4 TMB4":                    "",
		"TMB-99999999999999999999":            "",
	} {
		var found []string
		for _, match := range pattern.FindAllStringSubmatch(message, -1) {
			found = append(found, match[1])
		}
		if got := strings.Join(found, ","); got != want {
			t.Errorf("%q gives %q, want %q", message, got, want)
		}
	}
}

func TestCommitsAreLinkedByID(t *testing.T) {
	s := openPlan(t)
	var repo fakeRepo
	repo.commit("a", "TMB-4: start, and TMB-5 (TMB-4 again)")
	repo.commit("b", "fix typo")
	repo.commit("c", "TMB-9: not planned yet")
	if !repo.refresh(t, s) {
		t.Error("the first refresh says nothing changed")
	}
	wantLinks(t, s, "c: b: a:TMB-4,TMB-5")
	if repo.refresh(t, s) {
		t.Error("the second refresh changed something")
	}

	// It is enough to push, or to plan the item later.
	if !repo.refresh(t, s, "a") {
		t.Error("pushing was not noticed")
	}
	commits := must(s.Commits("TMB"))(t)
	if !commits[2].Pushed || commits[1].Pushed || commits[2].Additions != 3 || commits[2].Deletions != 1 || commits[2].CommittedAt != "2027-01-01T10:00:00Z" {
		t.Errorf("commits are %+v", commits)
	}
	for range 4 {
		must(s.AddItem("TMB", NewItem{Type: "task", Parent: "TMB-3", Title: "Later"}))(t)
	}
	repo.refresh(t, s, "a")
	wantLinks(t, s, "c:TMB-9 b: a:TMB-4,TMB-5")

	// A feature shows the commits of everything inside it, each once.
	if got := links(t, must(s.ItemCommits("TMB-3"))(t)); got != "c:TMB-9 a:TMB-4,TMB-5" {
		t.Errorf("the feature has %q", got)
	}
	if got := links(t, must(s.ItemCommits("TMB-5"))(t)); got != "a:TMB-4,TMB-5" {
		t.Errorf("the task has %q", got)
	}
}

func TestLinksByHand(t *testing.T) {
	s := openPlan(t)
	add(t, s, "WEB", "Another")
	must(s.AddItem("WEB", NewItem{Type: "epic", Title: "Elsewhere"}))(t)
	var repo fakeRepo
	repo.commit("a", "TMB-4: start")
	repo.commit("b", "fix typo")
	repo.refresh(t, s)

	for range 2 { // the second time changes nothing
		if err := s.LinkCommit(rowOf(t, s, "b"), " tmb-5 "); err != nil {
			t.Fatal(err)
		}
		if err := s.UnlinkCommit(rowOf(t, s, "a"), "TMB-4"); err != nil {
			t.Fatal(err)
		}
	}
	wantLinks(t, s, "b:TMB-5 a:")
	if repo.refresh(t, s) {
		t.Error("refreshing changed links made by hand")
	}
	wantLinks(t, s, "b:TMB-5 a:")
	if n := count(t, s, "SELECT count(*) FROM events WHERE subject = 'commit_link'"); n != 2 {
		t.Errorf("%d events, want 2", n)
	}
	newest := must(s.Timeline("TMB-5"))(t)[0]
	if newest.Change == nil || newest.Change.Subject != "commit_link" || newest.Change.After != "b000000 fix typo" {
		t.Errorf("the timeline starts with %+v", newest.Change)
	}

	// A removed link can be put back.
	if err := s.LinkCommit(rowOf(t, s, "a"), "TMB-4"); err != nil {
		t.Fatal(err)
	}
	wantLinks(t, s, "b:TMB-5 a:TMB-4")

	wantMistake(t, s.LinkCommit(rowOf(t, s, "a"), ""), "item", "Type the ID")
	wantMistake(t, s.LinkCommit(rowOf(t, s, "a"), "TMB-77"), "item", "no item TMB-77")
	wantMistake(t, s.LinkCommit(rowOf(t, s, "a"), "WEB-1"), "item", "another project")
	if err := s.LinkCommit(999, "TMB-4"); err != ErrCommitNotFound {
		t.Errorf("an unknown commit gives %v", err)
	}
}

func TestRewrittenCommits(t *testing.T) {
	s := openPlan(t)
	var repo fakeRepo
	repo.commit("a", "TMB-4: start")
	repo.commit("b", "fix typo")
	repo.commit("c", "wip")
	repo.commit("d", "wip")
	repo.refresh(t, s)
	for commit, item := range map[string]string{"b": "TMB-5", "c": "TMB-4", "d": "TMB-5"} {
		if err := s.LinkCommit(rowOf(t, s, commit), item); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.UnlinkCommit(rowOf(t, s, "a"), "TMB-4"); err != nil {
		t.Fatal(err)
	}

	before := slices.Clone(repo)
	repo = nil
	repo.commit("a1", "TMB-4: start")
	repo.commit("b1", "fix typo")
	repo.commit("c1", "wip")
	repo.commit("d1", "wip")
	repo.refresh(t, s)
	wantLinks(t, s, "d1: c1: b1:TMB-5 a1:") // the two called wip can't be told apart
	if repo.refresh(t, s) {
		t.Error("the second refresh changed something")
	}

	// Undoing the rebase brings back the old ones with their links.
	before.refresh(t, s)
	wantLinks(t, s, "d:TMB-5 c:TMB-4 b:TMB-5 a:")

	before.remove("d")
	before.refresh(t, s)
	wantLinks(t, s, "c:TMB-4 b:TMB-5 a:")
}
