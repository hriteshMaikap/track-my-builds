package sample

import (
	"path/filepath"
	"testing"

	"trackmybuilds/internal/store"
)

func TestLoad(t *testing.T) {
	data, err := store.Open(filepath.Join(t.TempDir(), "sample.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	for range 2 { // the second time must change nothing
		if err := Load(data); err != nil {
			t.Fatal(err)
		}
	}

	items, err := data.Items("LOOM")
	if err != nil {
		t.Fatal(err)
	}
	// Counted by hand in loomis US-1: 6 features with 29 tasks, 12 of them done.
	count := map[string]int{}
	for _, item := range items {
		count[item.Type]++
		if item.Status == "done" {
			count[item.Type+" done"]++
		}
	}
	want := map[string]int{"epic": 1, "story": 1, "feature": 6, "task": 29, "feature done": 2, "task done": 12}
	for what, n := range want {
		if count[what] != n {
			t.Errorf("%s = %d, want %d", what, count[what], n)
		}
	}
}
