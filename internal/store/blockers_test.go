package store

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBlockers(t *testing.T) {
	s := openPlan(t)
	must(s.ChangeItem("TMB-4", ItemChange{Status: ptr("in_progress")}))(t)
	must(s.AddBlocker("TMB-4", "decision", " One list or two? ", ""))(t)
	item := must(s.AddBlocker("TMB-4", "dependency", "Needs the second", "tmb-5"))(t)
	if item.Blocked != 2 || item.Status != "in_progress" || len(item.Blockers) != 2 {
		t.Fatalf("item = %+v", item)
	}
	first, second := item.Blockers[0], item.Blockers[1]
	if first.Reason != "One list or two?" || first.CausedBy != "" || first.ResolvedAt != "" {
		t.Errorf("first = %+v", first)
	}
	if second.CausedBy != "TMB-5" || second.CausedByStatus != "backlog" {
		t.Errorf("second = %+v", second)
	}

	// Blocked until the last one is resolved, and never done before that.
	done := ItemChange{Status: ptr("done")}
	_, err := s.ChangeItem("TMB-4", done)
	wantMistake(t, err, "status", "One list or two?; Needs the second")
	item = must(s.ResolveBlocker("TMB-4", first.ID, " One list. "))(t)
	if b := item.Blockers[0]; item.Blocked != 1 || b.Resolution != "One list." || b.ResolvedAt == "" {
		t.Errorf("after the first: %+v", item)
	}
	_, err = s.ChangeItem("TMB-4", done)
	wantMistake(t, err, "status", "Needs the second")
	must(s.ChangeItem("TMB-4", ItemChange{Status: ptr("in_review")}))(t) // other moves are fine
	if item = must(s.ResolveBlocker("TMB-4", second.ID, "It is built"))(t); item.Blocked != 0 {
		t.Errorf("still blocked: %+v", item)
	}
	must(s.ChangeItem("TMB-4", done))(t)

	// An item in another project can be the cause.
	add(t, s, "LOOM", "loomis")
	must(s.AddItem("LOOM", NewItem{Type: "epic", Title: "x"}))(t)
	if item = must(s.AddBlocker("TMB-1", "external", "x", "LOOM-1"))(t); item.Blockers[0].CausedBy != "LOOM-1" {
		t.Errorf("cause = %+v", item.Blockers)
	}
	for _, listed := range must(s.Items("TMB"))(t) {
		if want := map[string]int{"TMB-1": 1}[listed.ID]; listed.Blocked != want {
			t.Errorf("%s is listed with %d open blockers, want %d", listed.ID, listed.Blocked, want)
		}
	}
}

func TestBlockersRefuseMistakes(t *testing.T) {
	s := openPlan(t)
	must(s.ChangeItem("TMB-5", ItemChange{Status: ptr("done")}))(t)
	tests := []struct{ name, id, kind, reason, causedBy, field, text string }{
		{"unknown kind", "TMB-4", "mood", "x", "", "kind", "Choose"},
		{"no reason", "TMB-4", "time", " \n", "", "reason", "in the way"},
		{"itself", "TMB-4", "time", "x", "TMB-4", "causedBy", "itself"},
		{"missing cause", "TMB-4", "time", "x", "tmb-99", "causedBy", "no item TMB-99"},
		{"a finished item", "TMB-5", "time", "x", "", "", "TMB-5 is done"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := s.AddBlocker(test.id, test.kind, test.reason, test.causedBy)
			wantMistake(t, err, test.field, test.text)
		})
	}
	if n := count(t, s, "SELECT count(*) FROM blockers"); n != 0 {
		t.Errorf("%d refused blockers were saved", n)
	}

	id := must(s.AddBlocker("TMB-4", "time", "x", ""))(t).Blockers[0].ID
	_, err := s.ResolveBlocker("TMB-4", id, " ")
	wantMistake(t, err, "resolution", "how")
	if _, err := s.ResolveBlocker("TMB-3", id, "x"); !errors.Is(err, ErrBlockerNotFound) {
		t.Errorf("through another item: %v", err)
	}
	must(s.ResolveBlocker("TMB-4", id, "x"))(t)
	_, err = s.ResolveBlocker("TMB-4", id, "again")
	wantMistake(t, err, "", "already resolved")
}

func TestDroppingClosesBlockers(t *testing.T) {
	s := openPlan(t)
	must(s.AddBlocker("TMB-3", "time", "on the feature", ""))(t)
	must(s.AddBlocker("TMB-4", "time", "inside it", ""))(t)
	must(s.ChangeItem("TMB-3", ItemChange{Status: ptr("dropped")}))(t)
	for _, id := range []string{"TMB-3", "TMB-4"} {
		item := must(s.Item(id))(t)
		if item.Blocked != 0 || item.Blockers[0].Resolution != id+" was dropped." {
			t.Errorf("%s = %+v", id, item.Blockers)
		}
	}
}

func TestMinutesOpen(t *testing.T) {
	now := time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, opened, resolved string
		want                   int64
	}{
		{"still open", "2027-01-01T12:00:00.000Z", "", 2 * 24 * 60},
		{"resolved", "2027-01-01T12:00:00.000Z", "2027-01-01T13:30:59.999Z", 90},
		{"at once", "2027-01-01T12:00:00.000Z", "2027-01-01T12:00:00.000Z", 0},
		{"clock set back", "2027-01-03T13:00:00.000Z", "", 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := must(minutesOpen(Blocker{OpenedAt: test.opened, ResolvedAt: test.resolved}, now))(t)
			if got != test.want {
				t.Errorf("minutes = %d, want %d", got, test.want)
			}
		})
	}
}

func TestBlockersInTimeline(t *testing.T) {
	s := openPlan(t)
	id := must(s.AddBlocker("TMB-4", "time", "waiting", ""))(t).Blockers[0].ID
	must(s.AddComment("TMB-4", "me", "a comment"))(t)
	must(s.ResolveBlocker("TMB-4", id, "waited"))(t)
	var got []string
	for _, e := range must(s.Timeline("TMB-4"))(t) {
		switch {
		case e.Blocker != nil:
			got = append(got, fmt.Sprintf("blocker %s resolved=%t", e.Blocker.Reason, e.Resolved))
		case e.Comment != nil:
			got = append(got, "comment")
		default:
			got = append(got, e.Change.Subject)
		}
	}
	if want := "blocker waiting resolved=true,comment,blocker waiting resolved=false,item"; strings.Join(got, ",") != want {
		t.Errorf("timeline = %s\nwant %s", strings.Join(got, ","), want)
	}
}
