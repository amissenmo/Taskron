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
