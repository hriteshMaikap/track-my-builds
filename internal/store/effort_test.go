package store

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestReadMinutes(t *testing.T) {
	good := map[string]int{
		"45m": 45, "1h 30m": 90, "1h30m": 90, "1h30": 90, "2h": 120, "90": 90, "1.5h": 90, "1,5h": 90, "0.25h": 15,
		" 1 H  30 M ": 90, "45 min": 45, "1 hour 5 minutes": 65, "2 hrs": 120, "1": 1, "24h": 1440, "0h 5m": 5, "007m": 7,
	}
	for text, want := range good {
		if got, err := readMinutes(text); err != nil || got != want {
			t.Errorf("%q = %d, %v, want %d", text, got, err, want)
		}
	}
	bad := map[string]string{
		"": "such as", "  ": "such as", "soon": "such as", "h": "such as", "1.5": "such as", "-5m": "such as", "30m 1h": "such as",
		"1h 2h": "such as", "1:30": "such as", "1d": "such as", "5s": "such as", "0": "no time", "0h": "no time", "0.001h": "no time",
		"24h 1m": "more than a day", "9999": "more than a day", strings.Repeat("9", 400) + "h": "more than a day", strings.Repeat("9", 400): "more than a day",
	}
	for text, want := range bad {
		_, err := readMinutes(text)
		wantMistake(t, err, "time", want)
	}
}

func TestClock(t *testing.T) {
	for minutes, want := range map[int]string{1: "1m", 59: "59m", 60: "1h", 90: "1h 30m", 1440: "24h"} {
		if got := clock(minutes); got != want {
			t.Errorf("clock(%d) = %q, want %q", minutes, got, want)
		}
		if back, err := readMinutes(clock(minutes)); err != nil || back != minutes {
			t.Errorf("%q is read back as %d, %v", clock(minutes), back, err)
		}
	}
}

func TestLogAndCorrectEffort(t *testing.T) {
	s := openPlan(t)
	today := time.Now().Format(time.DateOnly)
	item := must(s.LogEffort("TMB-4", EffortText{Time: "45m"}))(t)
	if want := (Effort{ID: item.Effort[0].ID, Who: "me", Minutes: 45, WorkedOn: today}); item.Effort[0] != want {
		t.Errorf("effort = %+v, want %+v", item.Effort[0], want)
	}
	id := item.Effort[0].ID
	item = must(s.LogEffort("TMB-4", EffortText{Who: "agent", Time: "1h", WorkedOn: "2026-12-30", Note: " first\ntry "}))(t)
	if item.MyMinutes != 45 || item.AgentMinutes != 60 || item.Effort[1].Note != "first try" {
		t.Errorf("item = %+v", item)
	}

	item = must(s.CorrectEffort("TMB-4", id, EffortText{Who: "me", Time: "30m", WorkedOn: "2026-12-29"}))(t)
	if item.MyMinutes != 30 || item.Effort[1].ID != id || item.Effort[1].WorkedOn != "2026-12-29" {
		t.Errorf("corrected = %+v", item)
	}
	must(s.CorrectEffort("TMB-4", id, EffortText{Who: "me", Time: "0.5h", WorkedOn: "2026-12-29"}))(t) // no difference
	item = must(s.RemoveEffort("TMB-4", id))(t)
	if item.MyMinutes != 0 || item.AgentMinutes != 60 || len(item.Effort) != 1 {
		t.Errorf("removed = %+v", item)
	}

	var got []string
	for _, e := range must(s.Timeline("TMB-4"))(t) {
		if e.Change.Subject == "effort" {
			got = append(got, e.Change.Action+"|"+e.Change.Before+"|"+e.Change.After)
		}
	}
	want := []string{
		"removed|30m by me on 2026-12-29|",
		fmt.Sprintf("changed|45m by me on %s|30m by me on 2026-12-29", today),
		"created||1h by the agent on 2026-12-30, first try",
		fmt.Sprintf("created||45m by me on %s", today),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("history:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestEffortRefusesMistakes(t *testing.T) {
	s := openPlan(t)
	tomorrow := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
	tests := []struct {
		name, id    string
		typed       EffortText
		field, text string
	}{
		{"on a feature", "TMB-3", EffortText{Time: "1h"}, "", "task or bug"},
		{"no time", "TMB-4", EffortText{}, "time", "such as"},
		{"someone else", "TMB-4", EffortText{Time: "1h", Who: "boss"}, "who", "me or agent"},
		{"impossible date", "TMB-4", EffortText{Time: "1h", WorkedOn: "2026-02-30"}, "workedOn", "real date"},
		{"tomorrow", "TMB-4", EffortText{Time: "1h", WorkedOn: tomorrow}, "workedOn", "hasn't come"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := s.LogEffort(test.id, test.typed)
			wantMistake(t, err, test.field, test.text)
		})
	}
	if n := count(t, s, "SELECT count(*) FROM effort"); n != 0 {
		t.Errorf("%d refused entries were saved", n)
	}

	id := must(s.LogEffort("TMB-4", EffortText{Time: "1h"}))(t).Effort[0].ID
	if _, err := s.CorrectEffort("TMB-5", id, EffortText{Time: "2h"}); !errors.Is(err, ErrEffortNotFound) {
		t.Errorf("correcting through another item: %v", err)
	}
	if _, err := s.RemoveEffort("TMB-5", id); !errors.Is(err, ErrEffortNotFound) {
		t.Errorf("removing through another item: %v", err)
	}
	_, err := s.CorrectEffort("TMB-4", id, EffortText{Time: "soon"})
	wantMistake(t, err, "time", "such as")
}

func TestEffortTotals(t *testing.T) {
	s := openPlan(t)
	must(s.AddItem("TMB", NewItem{Type: "feature", Parent: "TMB-2", Title: "Another"}))(t) // TMB-6
	must(s.AddItem("TMB", NewItem{Type: "bug", Parent: "TMB-6", Title: "Broken"}))(t)      // TMB-7
	must(s.AddItem("TMB", NewItem{Type: "epic", Title: "Later"}))(t)                       // TMB-8
	add(t, s, "LOOM", "loomis")
	for _, n := range []NewItem{{Type: "epic", Title: "x"}, {Type: "story", Parent: "LOOM-1", Title: "x"}, {Type: "feature", Parent: "LOOM-2", Title: "x"}, {Type: "task", Parent: "LOOM-3", Title: "x"}} {
		must(s.AddItem("LOOM", n))(t)
	}
	for _, e := range []struct{ id, who, time string }{
		{"TMB-4", "me", "10"}, {"TMB-4", "me", "5"}, {"TMB-4", "agent", "100"}, {"TMB-5", "me", "20"}, {"TMB-7", "agent", "1"}, {"LOOM-4", "me", "500"},
	} {
		must(s.LogEffort(e.id, EffortText{Who: e.who, Time: e.time}))(t)
	}
	must(s.ChangeItem("TMB-5", ItemChange{Status: ptr("dropped")}))(t) // its time was still spent

	check := func(when string, want map[string][2]int) {
		t.Helper()
		for _, item := range must(s.Items("TMB"))(t) {
			if got := [2]int{item.MyMinutes, item.AgentMinutes}; got != want[item.ID] {
				t.Errorf("%s, %s: me and agent = %v, want %v", when, item.ID, got, want[item.ID])
			}
		}
	}
	check("at first", map[string][2]int{
		"TMB-1": {35, 101}, "TMB-2": {35, 101}, "TMB-3": {35, 100}, "TMB-4": {15, 100}, "TMB-5": {20, 0}, "TMB-6": {0, 1}, "TMB-7": {0, 1},
	})
	must(s.MoveItem("TMB-4", "TMB-6", ""))(t) // takes its time along
	check("after a move", map[string][2]int{
		"TMB-1": {35, 101}, "TMB-2": {35, 101}, "TMB-3": {20, 0}, "TMB-4": {15, 100}, "TMB-5": {20, 0}, "TMB-6": {15, 101}, "TMB-7": {0, 1},
	})

	for key, want := range map[string][2]int{"TMB": {35, 101}, "LOOM": {500, 0}} {
		p := must(s.Project(key))(t)
		if got := [2]int{p.MyMinutes, p.AgentMinutes}; got != want {
			t.Errorf("project %s = %v, want %v", key, got, want)
		}
	}
}
