package app

import (
	"database/sql"
	"testing"
)

func testKeyRow(id int64, parent int64, key string) taskKeyRow {
	row := taskKeyRow{ID: id, Key: key, Title: "t" + key}
	if parent > 0 {
		row.ParentID = sql.NullInt64{Int64: parent, Valid: true}
	}
	return row
}

func TestPlanSubtaskKeysRenumbersLegacyChildren(t *testing.T) {
	rows := []taskKeyRow{
		testKeyRow(24, 0, "RAG-24"),
		testKeyRow(25, 24, "RAG-25"),
		testKeyRow(26, 24, "RAG-26"),
		testKeyRow(27, 25, "RAG-27"),
	}
	plan := planSubtaskKeys(rows)
	want := map[int64]string{25: "RAG-24-1", 26: "RAG-24-2", 27: "RAG-24-1-1"}
	if len(plan) != len(want) {
		t.Fatalf("plan=%v want %v", plan, want)
	}
	for _, c := range plan {
		if want[c.ID] != c.NewKey {
			t.Fatalf("task %d -> %q want %q", c.ID, c.NewKey, want[c.ID])
		}
		if c.NewKey == c.OldKey {
			t.Fatalf("unchanged change returned: %v", c)
		}
	}
}

func TestPlanSubtaskKeysOrdersByCreationAndSwapsCleanly(t *testing.T) {
	rows := []taskKeyRow{
		testKeyRow(24, 0, "RAG-24"),
		testKeyRow(30, 24, "RAG-24-1"), // created later but already new-style
		testKeyRow(25, 24, "RAG-25"),
	}
	plan := planSubtaskKeys(rows)
	want := map[int64]string{25: "RAG-24-1", 30: "RAG-24-2"}
	if len(plan) != len(want) {
		t.Fatalf("plan=%v want %v", plan, want)
	}
	for _, c := range plan {
		if want[c.ID] != c.NewKey {
			t.Fatalf("task %d -> %q want %q", c.ID, c.NewKey, want[c.ID])
		}
	}
}

func TestPlanSubtaskKeysNoChangesWhenAlreadyNumbered(t *testing.T) {
	rows := []taskKeyRow{
		testKeyRow(24, 0, "RAG-24"),
		testKeyRow(25, 24, "RAG-24-1"),
		testKeyRow(26, 24, "RAG-24-2"),
		testKeyRow(27, 25, "RAG-24-1-1"),
	}
	if plan := planSubtaskKeys(rows); len(plan) != 0 {
		t.Fatalf("expected no changes, got %v", plan)
	}
}
