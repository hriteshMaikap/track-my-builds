package store

import (
	"errors"
	"strings"
	"testing"
)

// must returns value, or stops the test if there was an error.
func must[T any](value T, err error) func(t *testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

// openPlan makes a database with TMB-1 epic, TMB-2 story, TMB-3 feature,
// TMB-4 task and TMB-5 task.
func openPlan(t *testing.T) *Store {
	t.Helper()
	s := open(t)
	add(t, s, "TMB", "track-my-builds")
	for _, n := range []NewItem{
		{Type: "epic", Title: "The MVP"},
		{Type: "story", Parent: "TMB-1", Title: "Run a project"},
		{Type: "feature", Parent: "TMB-2", Title: "Build the plan"},
		{Type: "task", Parent: "TMB-3", Title: "First"},
		{Type: "task", Parent: "TMB-3", Title: "Second"},
	} {
		must(s.AddItem("TMB", n))(t)
	}
	return s
}

func wantMistake(t *testing.T, err error, field, text string) {
	t.Helper()
	var invalid InvalidError
	if !errors.As(err, &invalid) || invalid.Field != field || !strings.Contains(invalid.Message, text) {
		t.Errorf("error = %v, want a mistake in %s containing %q", err, field, text)
	}
}

func ptr[T any](value T) *T { return &value }

// order lists the titles under an item, in order.
func order(t *testing.T, s *Store, id string) string {
	t.Helper()
	var titles []string
	for _, child := range must(s.Item(id))(t).Children {
		titles = append(titles, child.Title)
	}
	return strings.Join(titles, ",")
}

func TestAddItem(t *testing.T) {
	s := openPlan(t)
	task := must(s.AddItem("TMB", NewItem{Type: "task", Parent: "tmb-3", Title: "  Third \n task ", DoneWhen: "tested", Size: "S"}))(t)
	if task.ID != "TMB-6" || task.Title != "Third task" || task.Parent != "TMB-3" || task.Status != "backlog" || task.Priority != "medium" || task.Size != "S" {
		t.Errorf("task = %+v", task)
	}
	if bug := must(s.AddItem("TMB", NewItem{Type: "bug", Parent: "TMB-3", Title: "Broken"}))(t); bug.Severity != "major" {
		t.Errorf("bug = %+v", bug)
	}
	if got := order(t, s, "TMB-3"); got != "First,Second,Third task,Broken" {
		t.Errorf("order = %s", got)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE subject = 'item' AND action = 'created' AND field = 'status' AND new_value = 'backlog' AND old_value IS NULL"); n != 7 {
		t.Errorf("created events = %d, want 7", n)
	}

	path := must(s.Item("TMB-4"))(t).Path
	if len(path) != 3 || path[0].ID != "TMB-1" || path[2].ID != "TMB-3" {
		t.Errorf("path = %+v", path)
	}

	// Each project counts from 1.
	add(t, s, "LOOM", "loomis")
	if epic := must(s.AddItem("LOOM", NewItem{Type: "epic", Title: "x"}))(t); epic.ID != "LOOM-1" {
		t.Errorf("first item of another project = %s", epic.ID)
	}
}

func TestAddItemRefusesMistakes(t *testing.T) {
	s := openPlan(t)
	add(t, s, "LOOM", "loomis")
	must(s.AddItem("LOOM", NewItem{Type: "epic", Title: "x"}))(t)

	tests := []struct {
		name        string
		item        NewItem
		field, text string
	}{
		{"unknown type", NewItem{Type: "idea", Title: "x"}, "type", "Choose"},
		{"no title", NewItem{Type: "epic", Title: " "}, "title", "title"},
		{"epic under an epic", NewItem{Type: "epic", Parent: "TMB-1", Title: "x"}, "parent", "top"},
		{"story without an epic", NewItem{Type: "story", Title: "x"}, "parent", "A story goes under an epic."},
		{"feature under an epic", NewItem{Type: "feature", Parent: "TMB-1", Title: "x"}, "parent", "under a story"},
		{"task under a story", NewItem{Type: "task", Parent: "TMB-2", Title: "x"}, "parent", "under a feature"},
		{"task under a task", NewItem{Type: "task", Parent: "TMB-4", Title: "x"}, "parent", "under a feature"},
		{"bug under a task", NewItem{Type: "bug", Parent: "TMB-4", Title: "x"}, "parent", "under a feature"},
		{"another project", NewItem{Type: "story", Parent: "LOOM-1", Title: "x"}, "parent", "another project"},
		{"unknown size", NewItem{Type: "epic", Title: "x", Size: "XL"}, "size", "S, M or L"},
		{"severity on a task", NewItem{Type: "task", Parent: "TMB-3", Title: "x", Severity: "minor"}, "severity", "Only a bug"},
		{"done when on a feature", NewItem{Type: "feature", Parent: "TMB-2", Title: "x", DoneWhen: "x"}, "doneWhen", "criteria"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := s.AddItem("TMB", test.item)
			wantMistake(t, err, test.field, test.text)
		})
	}

	if _, err := s.AddItem("NOPE", NewItem{Type: "epic", Title: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing project: %v", err)
	}
	for _, id := range []string{"TMB-99", "TMB", "TMB-x", ""} {
		if _, err := s.Item(id); !errors.Is(err, ErrItemNotFound) {
			t.Errorf("Item(%q): %v", id, err)
		}
	}
	// Refused items use up no numbers.
	if epic := must(s.AddItem("TMB", NewItem{Type: "epic", Title: "x"}))(t); epic.ID != "TMB-6" {
		t.Errorf("next ID = %s, want TMB-6", epic.ID)
	}
}

func TestChangeItem(t *testing.T) {
	s := openPlan(t)
	changed := must(s.ChangeItem("TMB-4", ItemChange{
		Title: ptr("Renamed"), Priority: ptr("high"), Size: ptr("L"), Status: ptr("ready"), Tags: ptr([]string{"UI", "new-tag", "ui"}),
	}))(t)
	if changed.Title != "Renamed" || changed.Priority != "high" || changed.Size != "L" || changed.Status != "ready" || strings.Join(changed.Tags, ",") != "new-tag,ui" {
		t.Errorf("changed = %+v", changed)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE action = 'changed'"); n != 5 {
		t.Errorf("events = %d, want one for each of 5 fields", n)
	}

	// Sending the same values again changes nothing, and the rest is kept.
	again := must(s.ChangeItem("TMB-4", ItemChange{Title: ptr("Renamed"), Tags: ptr([]string{"ui", "new-tag"})}))(t)
	if again.Priority != "high" {
		t.Errorf("a field that wasn't sent changed: %+v", again)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE action = 'changed'"); n != 5 {
		t.Errorf("events = %d, want still 5", n)
	}
	if cleared := must(s.ChangeItem("TMB-4", ItemChange{Size: ptr(""), Tags: ptr([]string{})}))(t); cleared.Size != "" || len(cleared.Tags) != 0 {
		t.Errorf("cleared = %+v", cleared)
	}
	if tags := must(s.Tags())(t); len(tags) != 7 {
		t.Errorf("tags = %v, want the 6 that come with it and new-tag", tags)
	}

	_, err := s.ChangeItem("TMB-4", ItemChange{Title: ptr(" ")})
	wantMistake(t, err, "title", "title")
	_, err = s.ChangeItem("TMB-4", ItemChange{Status: ptr("finished")})
	wantMistake(t, err, "status", "statuses")
	_, err = s.ChangeItem("TMB-4", ItemChange{Priority: ptr("")})
	wantMistake(t, err, "priority", "Choose")
	_, err = s.ChangeItem("TMB-4", ItemChange{Tags: ptr([]string{"a,b"})})
	wantMistake(t, err, "tags", "hyphens")
}

func TestMoveItem(t *testing.T) {
	s := openPlan(t)
	must(s.AddItem("TMB", NewItem{Type: "task", Parent: "TMB-3", Title: "Third"}))(t)    // TMB-6
	must(s.AddItem("TMB", NewItem{Type: "feature", Parent: "TMB-2", Title: "Board"}))(t) // TMB-7
	must(s.AddItem("TMB", NewItem{Type: "task", Parent: "TMB-7", Title: "Other"}))(t)    // TMB-8

	steps := []struct{ id, parent, before, under, want string }{
		{"TMB-6", "", "TMB-4", "TMB-3", "Third,First,Second"},
		{"TMB-6", "", "", "TMB-3", "First,Second,Third"},
		{"TMB-4", "", "TMB-6", "TMB-3", "Second,First,Third"},
		{"TMB-4", "TMB-7", "TMB-8", "TMB-7", "First,Other"},
		{"TMB-5", "tmb-7", "", "TMB-7", "First,Other,Second"},
	}
	for _, step := range steps {
		must(s.MoveItem(step.id, step.parent, step.before))(t)
		if got := order(t, s, step.under); got != step.want {
			t.Errorf("after moving %s: %s, want %s", step.id, got, step.want)
		}
	}
	if got := order(t, s, "TMB-3"); got != "Third" {
		t.Errorf("left behind: %s, want Third", got)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE field = 'parent' AND old_value = 'TMB-3' AND new_value = 'TMB-7'"); n != 2 {
		t.Errorf("parent events = %d, want 2", n)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE field = 'position'"); n != 3 {
		t.Errorf("position events = %d, want 3", n)
	}

	_, err := s.MoveItem("TMB-4", "TMB-2", "")
	wantMistake(t, err, "parent", "under a feature")
	_, err = s.MoveItem("TMB-1", "TMB-2", "")
	wantMistake(t, err, "parent", "top")
	_, err = s.MoveItem("TMB-4", "", "TMB-6")
	wantMistake(t, err, "before", "same place")
}

func TestDropping(t *testing.T) {
	s := openPlan(t)
	must(s.ChangeItem("TMB-4", ItemChange{Status: ptr("done")}))(t)
	must(s.ChangeItem("TMB-2", ItemChange{Status: ptr("dropped")}))(t)

	// What was unfinished is dropped too, each with its own event.
	want := map[string]string{"TMB-1": "backlog", "TMB-2": "dropped", "TMB-3": "dropped", "TMB-4": "done", "TMB-5": "dropped"}
	for _, item := range must(s.Items("TMB"))(t) {
		if item.Status != want[item.ID] {
			t.Errorf("%s is %s, want %s", item.ID, item.Status, want[item.ID])
		}
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE new_value = 'dropped'"); n != 3 {
		t.Errorf("dropped events = %d, want 3", n)
	}

	_, err := s.AddItem("TMB", NewItem{Type: "task", Parent: "TMB-3", Title: "x"})
	wantMistake(t, err, "parent", "TMB-3 is dropped")
	_, err = s.ChangeItem("TMB-5", ItemChange{Status: ptr("backlog")})
	wantMistake(t, err, "status", "TMB-3 is dropped")

	for _, id := range []string{"TMB-2", "TMB-3", "TMB-5"} { // from the top down it works
		must(s.ChangeItem(id, ItemChange{Status: ptr("backlog")}))(t)
	}
}

func TestStatusMoves(t *testing.T) {
	s := openPlan(t)
	// Work can go forwards, skip a status, and come back. Each move is one
	// event with both statuses, which is what the burndown reads.
	path := []string{"backlog", "ready", "in_progress", "in_review", "done", "in_progress", "done", "backlog"}
	for i := 1; i < len(path); i++ {
		if got := must(s.ChangeItem("TMB-4", ItemChange{Status: &path[i]}))(t).Status; got != path[i] {
			t.Errorf("move %d: %s, want %s", i, got, path[i])
		}
		n := count(t, s, "SELECT count(*) FROM events WHERE id = (SELECT max(id) FROM events) AND field = 'status' AND old_value = '"+path[i-1]+"' AND new_value = '"+path[i]+"'")
		if n != 1 {
			t.Errorf("move %d: no event from %s to %s", i, path[i-1], path[i])
		}
	}
	before := count(t, s, "SELECT count(*) FROM events")
	must(s.ChangeItem("TMB-4", ItemChange{Status: ptr("backlog")}))(t)
	if after := count(t, s, "SELECT count(*) FROM events"); after != before {
		t.Error("moving to the same status was recorded as a change")
	}

	// Nothing moves on its own: the feature stays where it was.
	for _, id := range []string{"TMB-4", "TMB-5"} {
		must(s.ChangeItem(id, ItemChange{Status: ptr("done")}))(t)
	}
	if feature := must(s.Item("TMB-3"))(t); feature.Status != "backlog" {
		t.Errorf("the feature moved on its own to %s", feature.Status)
	}
	// Blocked is not a status.
	_, err := s.ChangeItem("TMB-4", ItemChange{Status: ptr("blocked")})
	wantMistake(t, err, "status", "statuses")
}

func TestCriteria(t *testing.T) {
	s := openPlan(t)
	must(s.AddCriterion("TMB-3", "Works with the keyboard."))(t)
	feature := must(s.AddCriterion("TMB-3", "Survives a restart."))(t)
	if len(feature.Criteria) != 2 || feature.CriteriaTotal != 2 || feature.CriteriaMet != 0 {
		t.Fatalf("criteria = %+v", feature)
	}
	first, second := feature.Criteria[0].ID, feature.Criteria[1].ID

	_, err := s.ChangeItem("TMB-3", ItemChange{Status: ptr("done")})
	wantMistake(t, err, "status", "Still to meet: Works with the keyboard; Survives a restart.")

	must(s.TickCriterion("TMB-3", first, true))(t)
	_, err = s.ChangeItem("TMB-3", ItemChange{Status: ptr("done")})
	wantMistake(t, err, "status", "Still to meet: Survives a restart.")

	must(s.RemoveCriterion("TMB-3", second))(t)
	done := must(s.ChangeItem("TMB-3", ItemChange{Status: ptr("done")}))(t)
	if done.Status != "done" || done.CriteriaMet != 1 || done.CriteriaTotal != 1 {
		t.Errorf("done = %+v", done)
	}

	// A finished feature can't quietly become unfinished.
	_, err = s.TickCriterion("TMB-3", first, false)
	wantMistake(t, err, "met", "is done")
	_, err = s.AddCriterion("TMB-3", "One more")
	wantMistake(t, err, "text", "is done")

	_, err = s.AddCriterion("TMB-4", "x")
	wantMistake(t, err, "text", "Done when")
	_, err = s.AddCriterion("TMB-2", " ")
	wantMistake(t, err, "text", "Write")
	if _, err := s.TickCriterion("TMB-2", first, true); !errors.Is(err, ErrCriterionNotFound) {
		t.Errorf("another item's criterion: %v", err)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE subject = 'criterion'"); n != 4 {
		t.Errorf("events = %d, want 4: two added, one ticked, one removed", n)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE action = 'removed' AND old_value = 'Survives a restart.'"); n != 1 {
		t.Error("the removed text is not in the history")
	}
}
