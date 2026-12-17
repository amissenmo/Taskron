package app

import "testing"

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
