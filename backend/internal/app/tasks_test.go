package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTaskActionsAllowAssigneeAndHolderToSaveResolution(t *testing.T) {
	assigneeID := int64(10)
	holderID := int64(11)
	task := &taskRow{
		Status:     "in_progress",
		AssigneeID: &assigneeID,
		HolderID:   &holderID,
	}

	for _, id := range []int64{assigneeID, holderID} {
		actions := taskActions(&User{ID: id, Role: DEV}, task)
		if !actions["resolve"].(bool) {
			t.Errorf("user %d should be allowed to save the task resolution", id)
		}
	}

	actions := taskActions(&User{ID: 12, Role: DEV}, task)
	if actions["resolve"].(bool) {
		t.Error("unassigned developer should not be allowed to save the task resolution")
	}
}

func TestTaskActionsKeepFullEditForManagersOnly(t *testing.T) {
	assigneeID := int64(10)
	holderID := int64(11)
	task := &taskRow{Status: "todo", AssigneeID: &assigneeID, HolderID: &holderID}

	if taskActions(&User{ID: assigneeID, Role: DEV}, task)["edit"].(bool) {
		t.Error("assignee should not get the full task editor")
	}
	if taskActions(&User{ID: holderID, Role: DEV}, task)["edit"].(bool) {
		t.Error("referred holder should not get the full task editor")
	}
	if !taskActions(&User{ID: assigneeID, Role: DEV}, task)["resolve"].(bool) {
		t.Error("assignee should still be allowed to save the task resolution")
	}
	if !taskActions(&User{ID: 13, Role: SA}, task)["edit"].(bool) {
		t.Error("manager should be allowed to edit the task")
	}
}

func TestTaskUpdateStatementBindsTaskID(t *testing.T) {
	sets := &Where{}
	cols := []string{"title=" + sets.Next("updated")}
	query, args := taskUpdateStatement(cols, sets, 19)

	boundQuery, boundArgs, err := mysqlBindings(query, args)
	if err != nil {
		t.Fatal(err)
	}
	if boundQuery != "UPDATE tasks SET title=?, updated_at=now() WHERE id=?" {
		t.Fatalf("query=%q", boundQuery)
	}
	if len(boundArgs) != 2 || boundArgs[0] != "updated" || boundArgs[1] != int64(19) {
		t.Fatalf("args=%v", boundArgs)
	}
}

func TestSubtaskKeyUsesParentAndPosition(t *testing.T) {
	if got := subtaskKey("RAG-21", 1); got != "RAG-21-1" {
		t.Fatalf("got %q", got)
	}
	if got := subtaskKey("RAG-21", 12); got != "RAG-21-12" {
		t.Fatalf("got %q", got)
	}
	if got := subtaskKey("RAG-21-1", 2); got != "RAG-21-1-2" {
		t.Fatalf("nested got %q", got)
	}
}

func TestInboxForFilterOnlyForSuperAdmin(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/tasks?mine=inbox&inbox_for=42", nil)
	wh, _ := (&Server{}).taskFilters(r, &User{ID: 7, Role: SA})
	if !strings.Contains(wh.SQL(), "current_holder_id=?") {
		t.Fatalf("super admin inbox_for filter missing: %s", wh.SQL())
	}
	found := false
	for _, a := range wh.Args {
		if a == int64(7) {
			t.Fatalf("super admin inbox_for must replace mine=inbox, got own id in %v", wh.Args)
		}
		if a == int64(42) {
			found = true
		}
	}
	if !found || len(wh.Args) < 2 {
		t.Fatalf("inbox_for args missing: %v", wh.Args)
	}
	wh2, _ := (&Server{}).taskFilters(r, &User{ID: 8, Role: OM, OrgID: 1})
	ownInbox := false
	for _, a := range wh2.Args {
		if a == int64(42) {
			t.Fatalf("non super admin must not use inbox_for: %s args=%v", wh2.SQL(), wh2.Args)
		}
		if a == int64(8) {
			ownInbox = true
		}
	}
	if !ownInbox {
		t.Fatalf("non super admin must still see own inbox: %s args=%v", wh2.SQL(), wh2.Args)
	}
}
