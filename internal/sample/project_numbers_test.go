package sample

import (
	"path/filepath"
	"reflect"
	"testing"

	"trackmybuilds/internal/store"
)

// The second worked example in docs/numbers.md, counted by hand there. Change
// both together.
func TestProjectNumbersExample(t *testing.T) {
	data, err := store.Open(filepath.Join(t.TempDir(), "sample.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	if err := Load(data); err != nil {
		t.Fatal(err)
	}
	check := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	effort := func(id, who, spent string) {
		t.Helper()
		check(data.LogEffort(id, store.EffortText{Who: who, Time: spent}))
	}
	status := func(id, status string) {
		t.Helper()
		check(data.ChangeItem(id, store.ItemChange{Status: &status}))
	}

	// Five finished S tasks and four finished M tasks.
	effort("LOOM-6", "me", "10m")
	effort("LOOM-7", "me", "20m")
	effort("LOOM-9", "me", "30m")
	effort("LOOM-12", "me", "40m")
	effort("LOOM-13", "me", "10h") // one that took far longer than usual
	effort("LOOM-13", "agent", "1h")
	for _, id := range []string{"LOOM-4", "LOOM-5", "LOOM-8", "LOOM-10"} {
		effort(id, "me", "1h")
	}
	effort("LOOM-20", "me", "5h") // not finished, so it says nothing about size

	// A second story that is dropped after an hour's work, and two bugs.
	for _, n := range []store.NewItem{
		{Type: "story", Parent: "LOOM-1", Title: "Share looms"},                   // LOOM-38
		{Type: "feature", Parent: "LOOM-38", Title: "Invite people"},              // LOOM-39
		{Type: "task", Parent: "LOOM-39", Title: "Send a link"},                   // LOOM-40
		{Type: "bug", Parent: "LOOM-3", Title: "Wrong count", Severity: "minor"},  // LOOM-41
		{Type: "bug", Parent: "LOOM-3", Title: "Slow to open", Severity: "major"}, // LOOM-42
	} {
		check(data.AddItem("LOOM", n))
	}
	effort("LOOM-40", "agent", "1h")
	check(data.AddBlocker("LOOM-41", "external", "Waiting for a fix", ""))
	status("LOOM-38", "dropped")
	status("LOOM-42", "done")

	got, err := data.ProjectDashboard("LOOM")
	if err != nil {
		t.Fatal(err)
	}
	const looms = 10 + 20 + 30 + 40 + 600 + 4*60 + 300
	want := store.ProjectDashboard{
		FeaturesDone: 2, FeaturesTotal: 6, MyMinutes: looms, AgentMinutes: 120, OpenBugs: 1, Blocked: 1,
		Stories: []store.StoryEffort{
			{ID: "LOOM-2", Title: "Looms home", Status: "in_progress", MyMinutes: looms, AgentMinutes: 60},
			{ID: "LOOM-38", Title: "Share looms", Status: "dropped", AgentMinutes: 60},
		},
		Sizes: []store.SizeEffort{
			{Size: "S", Tasks: 5, Needed: 5, MyMinutes: 30, AgentMinutes: 0},
			{Size: "M", Tasks: 4, Needed: 5},
			{Size: "L", Tasks: 0, Needed: 5},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	// What opens behind a number holds as many items as the number says, and
	// that stays so for an archived project.
	check(data.SetArchived("LOOM", true))
	for number, n := range map[string]int{"features": 2, "bugs": 1, "blocked": 1} {
		list, err := data.Counted(number, store.Scope{Project: "LOOM"})
		if err != nil || len(list) != n {
			t.Errorf("behind %s: %d items, %v, want %d", number, len(list), err, n)
		}
	}
}
