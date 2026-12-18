package app

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
)

type taskKeyRow struct {
	ID          int64
	ParentID    sql.NullInt64
	Key         string
	Title       string
	Category    string
	Description string
}

type taskKeyChange struct {
	ID         int64
	OldKey     string
	NewKey     string
	SearchText string
}

// planSubtaskKeys computes the parent-based key for every subtask, in sibling
// creation order (RAG-24 -> RAG-24-1, RAG-24-2, ...). Top-level task keys are
// left untouched. It can return an empty plan when everything is already right.
func planSubtaskKeys(rows []taskKeyRow) []taskKeyChange {
	byParent := map[int64][]taskKeyRow{}
	present := map[int64]bool{}
	for _, r := range rows {
		present[r.ID] = true
	}
	for _, r := range rows {
		if r.ParentID.Valid && present[r.ParentID.Int64] {
			byParent[r.ParentID.Int64] = append(byParent[r.ParentID.Int64], r)
		}
	}
	for id := range byParent {
		siblings := byParent[id]
		sort.Slice(siblings, func(i, j int) bool { return siblings[i].ID < siblings[j].ID })
		byParent[id] = siblings
	}

	out := []taskKeyChange{}
	var walk func(parentID int64, parentKey string)
	walk = func(parentID int64, parentKey string) {
		for i, child := range byParent[parentID] {
			newKey := subtaskKey(parentKey, i+1)
			if child.Key != newKey {
				out = append(out, taskKeyChange{
					ID: child.ID, OldKey: child.Key, NewKey: newKey,
					SearchText: NormalizeFA(newKey + " " + child.Title + " " + child.Category + " " + child.Description),
				})
			}
			walk(child.ID, newKey)
		}
	}
	roots := make([]taskKeyRow, 0, len(rows))
	for _, r := range rows {
		if !r.ParentID.Valid || !present[r.ParentID.Int64] {
			roots = append(roots, r)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].ID < roots[j].ID })
	for _, root := range roots {
		walk(root.ID, root.Key)
	}
	return out
}

func renumberSubtasksTx(ctx context.Context, tx *sql.Tx) ([]taskKeyChange, error) {
	rows, err := dbQuery(ctx, tx, "SELECT id, parent_id, `key`, title, category, description FROM tasks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []taskKeyRow{}
	for rows.Next() {
		var row taskKeyRow
		var key, title, cat, desc sql.NullString
		if err := rows.Scan(&row.ID, &row.ParentID, &key, &title, &cat, &desc); err != nil {
			return nil, err
		}
		row.Key, row.Title, row.Category, row.Description = key.String, title.String, cat.String, desc.String
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	plan := planSubtaskKeys(list)
	if len(plan) == 0 {
		return nil, nil
	}
	// First move every changed row to a temporary unique key so swapping or
	// shifting sibling numbers never collides with the UNIQUE(key) index.
	for _, c := range plan {
		if _, err := tx.ExecContext(ctx, "UPDATE tasks SET `key`=? WHERE id=?", fmt.Sprintf("__renum__%d", c.ID), c.ID); err != nil {
			return nil, err
		}
	}
	for _, c := range plan {
		if _, err := tx.ExecContext(ctx, "UPDATE tasks SET `key`=?, search_text=? WHERE id=?", c.NewKey, c.SearchText, c.ID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE staff_points SET task_key=? WHERE task_id=?", c.NewKey, c.ID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE notifications SET link=? WHERE link=?", "/tasks/"+c.NewKey, "/tasks/"+c.OldKey); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

// RenumberSubtasks migrates legacy subtasks (CRM-7, CRM-8, ...) to the
// parent-based numbering (CRM-4-1, CRM-4-2, ...). It is safe to run on every
// startup: once keys match, it does no writes.
func RenumberSubtasks(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	changed, err := renumberSubtasksTx(ctx, tx)
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		return nil
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	logger.Info("subtask keys renumbered", "count", len(changed))
	return nil
}
