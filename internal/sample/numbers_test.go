package sample

import (
	"path/filepath"
	"testing"
	"time"

	"trackmybuilds/internal/store"
)

// The worked example in docs/numbers.md. The expected values were counted by
// hand there. Change both together.
func TestNumbersExample(t *testing.T) {
	data, err := store.Open(filepath.Join(t.TempDir(), "sample.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	if err := Load(data); err != nil {
		t.Fatal(err)
	}

	change := func(id, status, priority string) {
		t.Helper()
		if _, err := data.ChangeItem(id, store.ItemChange{Status: &status, Priority: &priority}); err != nil {
			t.Fatal(err)
		}
	}
	effort := func(id, who, spent string, daysAgo int) {
		t.Helper()
		day := time.Now().AddDate(0, 0, -daysAgo).Format(time.DateOnly)
		if _, err := data.LogEffort(id, store.EffortText{Who: who, Time: spent, WorkedOn: day}); err != nil {
			t.Fatal(err)
		}
	}
	change("LOOM-19", "ready", "high")
	change("LOOM-20", "in_progress", "low")
	change("LOOM-21", "ready", "urgent")
	change("LOOM-23", "ready", "urgent")
	if _, err := data.AddBlocker("LOOM-23", "decision", "Which model?", ""); err != nil {
		t.Fatal(err)
	}
	effort("LOOM-20", "me", "1h 30m", 0)
	effort("LOOM-20", "agent", "45m", 0)
	effort("LOOM-4", "me", "2h", 40) // in an earlier week and month, whatever today is

	for period, mine := range map[string]int{"week": 90, "month": 90, "all": 210} {
		board, err := data.Dashboard(store.Scope{Period: period})
		if err != nil {
			t.Fatal(err)
		}
		want := store.Numbers{FeaturesDelivered: 2, MyMinutes: mine, AgentMinutes: 45, Blocked: 1}
		if board.Total != want || board.Projects[0].Numbers != want {
			t.Errorf("%s: total %+v, project %+v, want %+v", period, board.Total, board.Projects[0].Numbers, want)
		}
		if p := board.Projects[0]; p.FeaturesDone != 2 || p.FeaturesTotal != 6 {
			t.Errorf("progress %d of %d, want 2 of 6", p.FeaturesDone, p.FeaturesTotal)
		}
		var next string
		for _, item := range board.Next {
			next += item.ID + " "
		}
		if next != "LOOM-20 LOOM-21 LOOM-19 " {
			t.Errorf("next is %s", next)
		}
	}
}
