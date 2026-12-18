package app

import (
	"strings"
	"testing"
)

func TestProjectScopeShowsAssignedProjectsAcrossOrgMismatch(t *testing.T) {
	wh := &Where{}
	projectScope(wh, &User{ID: 8, OrgID: 2, Role: DEV})
	sql := wh.SQL()
	if strings.Contains(sql, "p.org_id") {
		t.Fatalf("assigned staff project scope must not be blocked by project org: %s", sql)
	}
	for _, frag := range []string{"p.manager_id=?", "p.customer_id=?", "p.id IN (SELECT DISTINCT project_id FROM tasks", "assignee_id=?", "creator_id=?", "current_holder_id=?"} {
		if !strings.Contains(sql, frag) {
			t.Fatalf("project scope missing %q: %s", frag, sql)
		}
	}
	ownID := 0
	for _, a := range wh.Args {
		if a == int64(8) {
			ownID++
		}
	}
	if ownID != 5 {
		t.Fatalf("expected user id 8 for manager, customer and three task relations, got %d in %v", ownID, wh.Args)
	}
}

func TestProjectMetricsOnlyCountBoardRootTasks(t *testing.T) {
	if got := strings.Count(projectCols, "t.parent_id IS NULL"); got < 3 {
		t.Fatalf("total, done and overdue metrics must ignore subtasks, got %d guards", got)
	}
}
