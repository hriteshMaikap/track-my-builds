package store

import (
	"fmt"
	"testing"
	"time"
)

func TestFirstDay(t *testing.T) {
	india := time.FixedZone("India", 5*3600+1800)
	tests := []struct{ period, now, want string }{
		{"week", "2027-01-01 18:00", "2026-12-28"}, // a Friday: the week began last year
		{"week", "2026-12-28 00:00", "2026-12-28"}, // a Monday
		{"week", "2027-01-03 23:59", "2026-12-28"}, // a Sunday
		{"month", "2027-01-31 23:59", "2027-01-01"},
		{"month", "2027-01-01 00:00", "2027-01-01"},
		{"all", "2027-01-01 18:00", "0001-01-01"},
		{"", "2027-01-01 18:00", "0001-01-01"},
	}
	for _, tt := range tests {
		now, err := time.ParseInLocation("2006-01-02 15:04", tt.now, india)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := firstDay(tt.period, now); err != nil || got.Format(time.DateOnly) != tt.want {
			t.Errorf("%s at %s starts %v, %v, want %s", tt.period, tt.now, got, err, tt.want)
		}
	}
	_, err := firstDay("year", time.Now())
	wantMistake(t, err, "period", "Choose week")
}

// The numbers around the edge of a month, in local time.
func TestPeriodEdges(t *testing.T) {
	s := openPlan(t)
	now := time.Date(2030, 5, 15, 12, 0, 0, 0, time.Local)
	first := time.Date(2030, 5, 1, 0, 0, 0, 0, time.Local)
	feature := must(s.Item("TMB-3"))(t)
	if _, err := s.db.Exec("UPDATE items SET status = 'done' WHERE id = ?", feature.row); err != nil {
		t.Fatal(err)
	}
	// Done, opened again and done again: only the last time counts.
	becomes := func(status string, at time.Time) {
		t.Helper()
		_, err := s.db.Exec(`INSERT INTO events (project_id, item_id, actor, subject, subject_id, action, field, new_value, at)
			VALUES (?, ?, 'me', 'item', ?, 'changed', 'status', ?, ?)`,
			feature.projectRow, feature.row, feature.row, status, at.UTC().Format("2006-01-02T15:04:05.000Z"))
		if err != nil {
			t.Fatal(err)
		}
	}
	delivered := func() int {
		t.Helper()
		return must(s.dashboard(Scope{Period: "month"}, now))(t).Total.FeaturesDelivered
	}
	becomes("done", first.Add(-time.Millisecond))
	if n := delivered(); n != 0 {
		t.Errorf("done just before the month began: %d, want 0", n)
	}
	becomes("in_progress", first.Add(-time.Millisecond))
	becomes("done", first)
	if n := delivered(); n != 1 {
		t.Errorf("done again as the month began: %d, want 1", n)
	}

	task := must(s.Item("TMB-4"))(t)
	for day, minutes := range map[string]int{"2030-04-30": 100, "2030-05-01": 7, "2030-05-15": 20} {
		if _, err := s.db.Exec("INSERT INTO effort (item_id, who, minutes, worked_on) VALUES (?, 'me', ?, ?)", task.row, minutes, day); err != nil {
			t.Fatal(err)
		}
	}
	for period, want := range map[string]int{"week": 20, "month": 27, "all": 127} {
		if got := must(s.dashboard(Scope{Period: period}, now))(t).Total.MyMinutes; got != want {
			t.Errorf("effort for %s = %d, want %d", period, got, want)
		}
	}
}

func TestDashboardAcrossProjects(t *testing.T) {
	s := openPlan(t)
	for _, key := range []string{"OLD", "NEW"} {
		add(t, s, key, key)
		for i, n := range []NewItem{
			{Type: "epic", Title: "E"}, {Type: "story", Title: "S"}, {Type: "feature", Title: "F"}, {Type: "task", Title: "T"},
		} {
			if i > 0 {
				n.Parent = fmt.Sprintf("%s-%d", key, i)
			}
			must(s.AddItem(key, n))(t)
		}
		must(s.ChangeItem(key+"-4", ItemChange{Status: ptr("in_progress")}))(t)
		must(s.LogEffort(key+"-4", EffortText{Time: "1h"}))(t)
		must(s.AddBlocker(key+"-3", "external", "first", ""))(t)
		must(s.AddBlocker(key+"-3", "external", "second", ""))(t)
	}
	must(s.LogEffort("TMB-4", EffortText{Time: "10m", Who: "agent"}))(t)
	must(s.SetArchived("OLD", true))(t)

	board := must(s.Dashboard(Scope{}))(t)
	if board.Total != (Numbers{MyMinutes: 60, AgentMinutes: 10, Blocked: 1}) || len(board.Projects) != 2 || board.Archived != 1 {
		t.Errorf("without archived: %+v, %d projects", board.Total, len(board.Projects))
	}
	if len(board.Next) != 1 || board.Next[0].ID != "NEW-4" {
		t.Errorf("next = %v, want only NEW-4", board.Next)
	}
	board = must(s.Dashboard(Scope{Archived: true}))(t)
	if board.Total != (Numbers{MyMinutes: 120, AgentMinutes: 10, Blocked: 2}) || len(board.Projects) != 3 {
		t.Errorf("with archived: %+v, %d projects", board.Total, len(board.Projects))
	}
	blocked := must(s.Counted("blocked", Scope{Project: "NEW"}))(t)
	if len(blocked) != 1 || blocked[0].ID != "NEW-3" || blocked[0].Reason != "first" {
		t.Errorf("behind blocked: %+v", blocked)
	}
	if _, err := s.Counted("luck", Scope{}); err == nil {
		t.Error("an unknown number was accepted")
	}
}

func TestDashboardWithNoData(t *testing.T) {
	board := must(open(t).Dashboard(Scope{Period: "week"}))(t)
	if board.Total != (Numbers{}) || board.Projects == nil || board.Next == nil || board.Since == "" {
		t.Errorf("with no projects: %+v", board)
	}
}
