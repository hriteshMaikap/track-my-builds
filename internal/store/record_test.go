package store

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestComments(t *testing.T) {
	s := openPlan(t)
	mine := must(s.AddComment("TMB-4", "", "  first line\nsecond line  "))(t)
	if mine.Author != "me" || mine.Body != "first line\nsecond line" || mine.CreatedAt == "" || mine.EditedAt != "" {
		t.Errorf("comment = %+v", mine)
	}
	if agent := must(s.AddComment("TMB-1", "agent", "on an epic"))(t); agent.Author != "agent" {
		t.Errorf("comment = %+v", agent)
	}

	edited := must(s.EditComment(mine.ID, "better"))(t)
	if edited.Body != "better" || edited.EditedAt == "" || edited.CreatedAt != mine.CreatedAt {
		t.Errorf("edited = %+v", edited)
	}
	must(s.EditComment(mine.ID, "better"))(t) // the same text again is no change
	if n := count(t, s, "SELECT count(*) FROM events WHERE subject = 'comment' AND action = 'changed' AND old_value = 'first line'||char(10)||'second line'"); n != 1 {
		t.Errorf("edits in the history = %d, want 1 with the old text", n)
	}

	_, err := s.AddComment("TMB-4", "me", " \n ")
	wantMistake(t, err, "body", "Write")
	_, err = s.AddComment("TMB-4", "someone", "x")
	wantMistake(t, err, "author", "me or agent")
	_, err = s.EditComment(mine.ID, "")
	wantMistake(t, err, "body", "Write")
	if _, err := s.EditComment(99, "x"); !errors.Is(err, ErrCommentNotFound) {
		t.Errorf("missing comment: %v", err)
	}
	if _, err := s.AddComment("TMB-99", "me", "x"); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("missing item: %v", err)
	}
}

func TestDecisions(t *testing.T) {
	s := openPlan(t)
	first := must(s.AddDecision("TMB", Decision{Title: "Use SQLite", Why: "one user"}))(t)
	if first.Number != 1 || first.DecidedBy != "me" || first.DecidedOn != time.Now().Format(time.DateOnly) || first.Item != "" {
		t.Errorf("first = %+v", first)
	}
	second := must(s.AddDecision("TMB", Decision{
		Item: "tmb-3", Title: "Use Postgres", Why: "many users", DecidedBy: "agent", DecidedOn: "2026-12-26",
		Checked: "a", Considered: "b", Result: "c", WouldChange: "d", Replaces: 1,
	}))(t)
	if second.Number != 2 || second.Item != "TMB-3" || second.Replaces != 1 || second.Checked != "a" || second.WouldChange != "d" {
		t.Errorf("second = %+v", second)
	}

	// The old one stays, and points to the new one.
	all := must(s.Decisions("TMB"))(t)
	if len(all) != 2 || all[0].Number != 2 || all[1].Number != 1 || all[1].ReplacedBy != 2 || all[1].Title != "Use SQLite" {
		t.Errorf("all = %+v", all)
	}

	_, err := s.AddDecision("TMB", Decision{Title: "x", Why: "x", Replaces: 1})
	wantMistake(t, err, "replaces", "D1 was already replaced by D2")
	if _, err := s.AddDecision("TMB", Decision{Title: "x", Why: "x", Replaces: 9}); !errors.Is(err, ErrDecisionNotFound) {
		t.Errorf("replacing a missing decision: %v", err)
	}
	if n := count(t, s, "SELECT count(*) FROM decisions"); n != 2 {
		t.Errorf("decisions = %d: a refused one was saved", n)
	}

	edited := must(s.EditDecision("TMB", 2, Decision{Title: "Use PostgreSQL", Why: "many users", DecidedBy: "agent", DecidedOn: "2026-12-26", Checked: "a"}))(t)
	if edited.Title != "Use PostgreSQL" || edited.Item != "TMB-3" || edited.Replaces != 1 || edited.Result != "" {
		t.Errorf("edited = %+v", edited)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE subject = 'decision' AND action = 'changed'"); n != 5 {
		t.Errorf("changes = %d, want 5: one replaced, and four fields edited", n)
	}

	add(t, s, "LOOM", "loomis")
	must(s.AddItem("LOOM", NewItem{Type: "epic", Title: "x"}))(t)
	tests := []struct {
		name     string
		decision Decision
		field    string
	}{
		{"no title", Decision{Why: "x"}, "title"},
		{"no reason", Decision{Title: "x", Why: " "}, "why"},
		{"someone else", Decision{Title: "x", Why: "x", DecidedBy: "boss"}, "decidedBy"},
		{"impossible date", Decision{Title: "x", Why: "x", DecidedOn: "2027-02-30"}, "decidedOn"},
		{"another project's item", Decision{Title: "x", Why: "x", Item: "LOOM-1"}, "item"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := s.AddDecision("TMB", test.decision)
			wantMistake(t, err, test.field, "")
		})
	}
	// Each project numbers its own, and can't reach another's.
	if other := must(s.AddDecision("LOOM", Decision{Title: "x", Why: "x"}))(t); other.Number != 1 {
		t.Errorf("first decision of another project = D%d", other.Number)
	}
	if _, err := s.EditDecision("LOOM", 2, Decision{Title: "x", Why: "x"}); !errors.Is(err, ErrDecisionNotFound) {
		t.Errorf("editing through the wrong project: %v", err)
	}
}

func TestTimeline(t *testing.T) {
	s := openPlan(t)
	comment := must(s.AddComment("TMB-3", "me", "a comment"))(t)
	must(s.ChangeItem("TMB-3", ItemChange{Status: ptr("ready")}))(t)
	must(s.AddDecision("TMB", Decision{Item: "TMB-3", Title: "a decision", Why: "x"}))(t)
	must(s.EditComment(comment.ID, "an edited comment"))(t)
	first := must(s.AddCriterion("TMB-3", "old text"))(t).Criteria[0].ID
	must(s.RemoveCriterion("TMB-3", first))(t)
	again := must(s.AddCriterion("TMB-3", "new text"))(t).Criteria[0].ID
	must(s.TickCriterion("TMB-3", again, true))(t)
	if first != again {
		t.Fatalf("the test expects SQLite to use number %d again, got %d", first, again)
	}
	must(s.AddComment("TMB-4", "me", "on another item"))(t)

	var got []string
	for _, e := range must(s.Timeline("TMB-3"))(t) {
		switch {
		case e.Comment != nil:
			got = append(got, "comment "+e.Comment.Body)
		case e.Decision != nil:
			got = append(got, fmt.Sprintf("D%d %s", e.Decision.Number, e.Decision.Title))
		default:
			got = append(got, strings.TrimSpace(e.Change.Subject+" "+e.Change.Action+" "+e.Change.Field+" "+e.Change.About))
		}
	}
	want := []string{
		"criterion changed met new text",
		"criterion created text new text",
		"criterion removed text old text",
		"criterion created text old text",
		"D1 a decision",
		"item changed status",
		"comment an edited comment",
		"item created status",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("timeline:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
