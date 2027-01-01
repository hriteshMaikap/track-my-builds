package store

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

var india = time.FixedZone("India", 5*3600+1800)

// history writes tasks with a past, which the program itself can't do.
type history struct {
	t     *testing.T
	s     *Store
	tasks int
}

// task adds tasks below a feature at a local time such as "01-04 10:00".
func (h *history) task(feature, at string, numbers ...int) {
	h.t.Helper()
	parent := must(h.s.Item(feature))(h.t)
	for _, n := range numbers {
		_, err := h.s.db.Exec(`INSERT INTO items (project_id, number, type, parent_id, title, status, position)
			VALUES (?, ?, 'task', ?, 'T', 'backlog', ?)`, parent.projectRow, 100+n, parent.row, n)
		if err != nil {
			h.t.Fatal(err)
		}
		h.event(n, "created", "backlog", at)
	}
}

func (h *history) becomes(status, at string, numbers ...int) {
	h.t.Helper()
	for _, n := range numbers {
		h.event(n, "changed", status, at)
	}
}

func (h *history) event(number int, action, status, at string) {
	h.t.Helper()
	_, err := h.s.db.Exec(`INSERT INTO events (project_id, item_id, actor, subject, subject_id, action, field, new_value, at)
		SELECT project_id, id, 'me', 'item', id, ?, 'status', ?, ? FROM items WHERE number = ?`,
		action, status, moment(h.t, at).UTC().Format("2006-01-02T15:04:05.000Z"), 100+number)
	if err != nil {
		h.t.Fatal(err)
	}
}

func moment(t *testing.T, at string) time.Time {
	t.Helper()
	m, err := time.ParseInLocation("2006-01-02 15:04", "2027-"+at, india)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// openHistory has a project with a target date and a feature in each of two
// stories: TMB-4 in TMB-2, and TMB-5 in TMB-3.
func openHistory(t *testing.T) *history {
	t.Helper()
	s := open(t)
	must(s.AddProject(Project{Key: "TMB", Name: "track-my-builds", TargetDate: "2027-01-12"}))(t)
	for _, n := range []NewItem{
		{Type: "epic", Title: "E"}, {Type: "story", Title: "S", Parent: "TMB-1"}, {Type: "story", Title: "S2", Parent: "TMB-1"},
		{Type: "feature", Title: "F", Parent: "TMB-2"}, {Type: "feature", Title: "F2", Parent: "TMB-3"},
	} {
		must(s.AddItem("TMB", n))(t)
	}
	return &history{t: t, s: s}
}

// The three examples in docs/burndown.md. Change both together.
func TestBurndownExamples(t *testing.T) {
	tests := []struct {
		name   string
		happen func(h *history)
		days   []BurndownDay // after the first
		behind int
	}{
		{"a normal week", func(h *history) {
			h.becomes("in_progress", "01-05 09:00", 1, 2)
			h.becomes("done", "01-05 10:00", 1, 2)
			must(h.s.AddItem("TMB", NewItem{Type: "bug", Title: "B", Parent: "TMB-4", Severity: "major"}))(t)
			h.becomes("done", "01-07 00:30", 3)
			h.becomes("done", "01-08 23:30", 4)
		}, []BurndownDay{
			{Day: "2027-01-05", Finished: 2, Left: 6},
			{Day: "2027-01-06", Left: 6},
			{Day: "2027-01-07", Finished: 1, Left: 5},
			{Day: "2027-01-08", Finished: 1, Left: 4},
		}, 0},
		{"work is added", func(h *history) {
			h.becomes("done", "01-05 10:00", 1, 2)
			h.task("TMB-4", "01-06 10:00", 9, 10, 11, 12, 13)
			h.becomes("done", "01-07 10:00", 3)
			h.task("TMB-4", "01-07 11:00", 14)
			h.becomes("done", "01-07 12:00", 14)
			h.becomes("dropped", "01-08 10:00", 4, 5)
		}, []BurndownDay{
			{Day: "2027-01-05", Finished: 2, Left: 6},
			{Day: "2027-01-06", Added: 5, Left: 11},
			{Day: "2027-01-07", Added: 1, Finished: 2, Left: 10},
			{Day: "2027-01-08", Dropped: 2, Left: 8},
		}, 4},
		{"tasks are reopened", func(h *history) {
			h.becomes("done", "01-05 10:00", 1, 2, 3)
			h.becomes("dropped", "01-05 11:00", 4)
			h.becomes("ready", "01-06 10:00", 1, 4)
			h.becomes("done", "01-07 10:00", 1)
			h.becomes("in_progress", "01-07 11:00", 2)
			h.becomes("done", "01-07 12:00", 2)
			h.becomes("done", "01-08 10:00", 4, 5)
		}, []BurndownDay{
			{Day: "2027-01-05", Finished: 3, Dropped: 1, Left: 4},
			{Day: "2027-01-06", Reopened: 2, Left: 6},
			{Day: "2027-01-07", Finished: 1, Left: 5},
			{Day: "2027-01-08", Finished: 2, Left: 3},
		}, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := openHistory(t)
			h.task("TMB-4", "01-04 10:00", 1, 2, 3, 4, 5, 6, 7, 8)
			tt.happen(h)
			got := must(h.s.burndown("TMB", "", moment(t, "01-08 23:45")))(t)
			want := Burndown{
				Days: append([]BurndownDay{{Day: "2027-01-04", Added: 8, Left: 8}}, tt.days...),
				Pace: &Pace{From: 8, Target: "2027-01-12", Behind: tt.behind},
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v %+v\nwant %+v %+v", got.Days, got.Pace, want.Days, want.Pace)
			}
		})
	}
}

// Every way a task can change during a day keeps the sum right.
func TestBurndownDayCount(t *testing.T) {
	for _, tt := range []struct {
		was, is string
		want    BurndownDay
	}{
		{"", "ready", BurndownDay{Added: 1}},
		{"", "done", BurndownDay{Added: 1, Finished: 1}},
		{"", "dropped", BurndownDay{}},
		{"backlog", "in_review", BurndownDay{}},
		{"ready", "done", BurndownDay{Finished: 1}},
		{"ready", "dropped", BurndownDay{Dropped: 1}},
		{"done", "ready", BurndownDay{Reopened: 1}},
		{"done", "done", BurndownDay{}},
		{"done", "dropped", BurndownDay{}},
		{"dropped", "ready", BurndownDay{Reopened: 1}},
		{"dropped", "done", BurndownDay{Reopened: 1, Finished: 1}},
		{"dropped", "dropped", BurndownDay{}},
	} {
		var got BurndownDay
		if got.count(tt.was, tt.is); got != tt.want {
			t.Errorf("%q to %q: %+v, want %+v", tt.was, tt.is, got, tt.want)
		}
	}
}

func TestBurndownOfOneStory(t *testing.T) {
	h := openHistory(t)
	now := moment(t, "01-06 12:00")
	h.task("TMB-4", "01-04 10:00", 1, 2)
	h.task("TMB-5", "01-05 10:00", 3)
	lefts := func(story string) []int {
		t.Helper()
		var list []int
		for _, d := range must(h.s.burndown("TMB", story, now))(t).Days {
			list = append(list, d.Left)
		}
		return list
	}
	for story, want := range map[string][]int{"": {2, 3, 3}, "TMB-2": {2, 2, 2}, "TMB-3": {1, 1}} {
		if got := lefts(story); !reflect.DeepEqual(got, want) {
			t.Errorf("story %q: %v, want %v", story, got, want)
		}
	}
	// A feature that moves takes its past with it.
	must(h.s.MoveItem("TMB-4", "TMB-3", ""))(t)
	if got := lefts("TMB-3"); !reflect.DeepEqual(got, []int{2, 3, 3}) {
		t.Errorf("after the move: %v", got)
	}
	if got := lefts("TMB-2"); got != nil {
		t.Errorf("the story it left: %v", got)
	}

	_, err := h.s.Burndown("TMB", "TMB-4")
	wantMistake(t, err, "story", "not a story")
	if _, err := h.s.Burndown("TMB", "TMB-99"); err != ErrItemNotFound {
		t.Errorf("a story that isn't there: %v", err)
	}
	if _, err := h.s.Burndown("NONE", ""); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("a project that isn't there: %v", err)
	}
}

func TestSteadyPace(t *testing.T) {
	days := make([]BurndownDay, 5) // 4 to 8 January
	for i := range days {
		days[i] = BurndownDay{Day: time.Date(2027, 1, 4+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), Left: 8}
	}
	for target, want := range map[string]*Pace{
		"":           nil,
		"2027-01-04": nil,                  // no time at all
		"2027-01-06": {8, "2027-01-06", 8}, // passed: nothing should be left
		"2027-01-08": {8, "2027-01-08", 8},
		"2027-01-20": {8, "2027-01-20", 2}, // a quarter of the way
	} {
		if got := steadyPace(days, target); !reflect.DeepEqual(got, want) {
			t.Errorf("target %q: %+v, want %+v", target, got, want)
		}
	}
	if got := steadyPace(nil, "2027-01-20"); got != nil {
		t.Errorf("without days: %+v", got)
	}
}
