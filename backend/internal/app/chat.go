package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (s *Server) ensureChatTables(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS chat_groups (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			org_id BIGINT NOT NULL,
			name VARCHAR(120) NOT NULL,
			created_by BIGINT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_chat_groups_org (org_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS chat_group_members (
			group_id BIGINT NOT NULL,
			user_id BIGINT NOT NULL,
			joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (group_id, user_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			org_id BIGINT NOT NULL,
			sender_id BIGINT NOT NULL,
			recipient_id BIGINT NULL,
			group_id BIGINT NULL,
			body TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_chat_dm (org_id, sender_id, recipient_id, created_at),
			INDEX idx_chat_group (group_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS chat_reads (
			user_id BIGINT NOT NULL,
			peer_id BIGINT NOT NULL DEFAULT 0,
			group_id BIGINT NOT NULL DEFAULT 0,
			last_read_id BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY (user_id, peer_id, group_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}
	for _, st := range stmts {
		if _, err := s.DB.ExecContext(ctx, st); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) chatPeers(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	var users []map[string]any
	var err error
	if u.Is(SA) {
		users, err = s.list(ctx, `SELECT x.id, x.full_name AS name, x.username, x.role, COALESCE(un.name,'') AS unit, COALESCE(NULLIF(o.name,''),'بدون سازمان') AS org,
			(SELECT count(*) FROM chat_messages m WHERE m.group_id IS NULL AND m.sender_id=x.id AND m.recipient_id=?/*$1*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$1*/ AND cr.peer_id=x.id AND cr.group_id=0), 0)) AS unread
			FROM users x LEFT JOIN units un ON un.id=x.unit_id LEFT JOIN organizations o ON o.id=x.org_id
			WHERE x.active=1 AND x.id<>?/*$1*/
			ORDER BY o.name, x.full_name`, u.ID)
	} else {
		users, err = s.list(ctx, `SELECT x.id, x.full_name AS name, x.username, x.role, COALESCE(un.name,'') AS unit,
			(SELECT count(*) FROM chat_messages m WHERE m.group_id IS NULL AND m.sender_id=x.id AND m.recipient_id=?/*$2*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$2*/ AND cr.peer_id=x.id AND cr.group_id=0), 0)) AS unread
			FROM users x LEFT JOIN units un ON un.id=x.unit_id
			WHERE x.org_id=?/*$1*/ AND x.active=1 AND x.id<>?/*$2*/
			ORDER BY x.full_name`, u.OrgID, u.ID)
	}
	if err != nil {
		return err
	}
	for _, m := range users {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}

	var groups []map[string]any
	if u.Is(SA) {
		groups, err = s.list(ctx, `SELECT g.id, g.name, g.created_by, g.created_at, COALESCE(NULLIF(o.name,''),'بدون سازمان') AS org,
			(SELECT count(*) FROM chat_group_members gm WHERE gm.group_id=g.id) AS member_count,
			(SELECT count(*) FROM chat_messages m WHERE m.group_id=g.id AND m.sender_id<>?/*$1*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$1*/ AND cr.peer_id=0 AND cr.group_id=g.id), 0)) AS unread
			FROM chat_groups g LEFT JOIN organizations o ON o.id=g.org_id ORDER BY o.name, g.id DESC`, u.ID)
	} else if u.Is(OM) {
		groups, err = s.list(ctx, `SELECT g.id, g.name, g.created_by, g.created_at,
			(SELECT count(*) FROM chat_group_members gm WHERE gm.group_id=g.id) AS member_count,
			(SELECT count(*) FROM chat_messages m WHERE m.group_id=g.id AND m.sender_id<>?/*$2*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$2*/ AND cr.peer_id=0 AND cr.group_id=g.id), 0)) AS unread
			FROM chat_groups g WHERE g.org_id=?/*$1*/ ORDER BY g.id DESC`, u.OrgID, u.ID)
	} else {
		groups, err = s.list(ctx, `SELECT g.id, g.name, g.created_by, g.created_at,
			(SELECT count(*) FROM chat_group_members gm WHERE gm.group_id=g.id) AS member_count,
			(SELECT count(*) FROM chat_messages m WHERE m.group_id=g.id AND m.sender_id<>?/*$2*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$2*/ AND cr.peer_id=0 AND cr.group_id=g.id), 0)) AS unread
			FROM chat_groups g
			JOIN chat_group_members me ON me.group_id=g.id AND me.user_id=?/*$2*/
			WHERE g.org_id=?/*$1*/ ORDER BY g.id DESC`, u.OrgID, u.ID)
	}
	if err != nil {
		return err
	}

	writeJSON(w, 200, H{
		"users":             users,
		"groups":            groups,
		"can_manage_groups": u.Is(SA, OM),
		"is_super_admin":    u.Is(SA),
		"org_id":            u.OrgID,
	})
	return nil
}

func (s *Server) chatCreateGroup(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	var in struct {
		Name      string  `json:"name"`
		MemberIDs []int64 `json:"member_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return FieldErr(map[string]string{"name": "نام گروه الزامی است."})
	}
	res, err := dbExec(ctx, s.DB, `INSERT INTO chat_groups(org_id, name, created_by) VALUES (?/*$1*/, ?/*$2*/, ?/*$3*/)`, u.OrgID, name, u.ID)
	if err != nil {
		return err
	}
	gid, err := res.LastInsertId()
	if err != nil {
		return err
	}
	seen := map[int64]bool{u.ID: true}
	if _, err := dbExec(ctx, s.DB, `INSERT IGNORE INTO chat_group_members(group_id, user_id) VALUES (?/*$1*/, ?/*$2*/)`, gid, u.ID); err != nil {
		return err
	}
	for _, mid := range in.MemberIDs {
		if mid <= 0 || seen[mid] {
			continue
		}
		var ok int64
		if u.Is(SA) {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE id=?/*$1*/ AND active=1`, mid).Scan(&ok)
		} else {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE id=?/*$1*/ AND org_id=?/*$2*/ AND active=1`, mid, u.OrgID).Scan(&ok)
		}
		if ok > 0 {
			seen[mid] = true
			_, _ = dbExec(ctx, s.DB, `INSERT IGNORE INTO chat_group_members(group_id, user_id) VALUES (?/*$1*/, ?/*$2*/)`, gid, mid)
		}
	}
	writeJSON(w, 201, H{"id": gid, "name": name, "member_count": len(seen)})
	return nil
}

func (s *Server) chatMessages(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	kind := q(r, "type")
	var rows []map[string]any
	var err error
	if kind == "group" {
		gid := int64(qInt(r, "group_id", 0))
		if gid <= 0 {
			return FieldErr(map[string]string{"group_id": "شناسه گروه نامعتبر است."})
		}
		var allowed int64
		if u.Is(SA, OM) {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, gid, u.OrgID).Scan(&allowed)
		} else {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups g JOIN chat_group_members gm ON gm.group_id=g.id WHERE g.id=?/*$1*/ AND g.org_id=?/*$2*/ AND gm.user_id=?/*$3*/`, gid, u.OrgID, u.ID).Scan(&allowed)
		}
		if allowed == 0 {
			return ErrForbidden
		}
		rows, err = s.list(ctx, `SELECT m.id, m.sender_id, x.full_name AS sender_name, m.body, m.created_at
			FROM chat_messages m JOIN users x ON x.id=m.sender_id
			WHERE m.org_id=?/*$1*/ AND m.group_id=?/*$2*/
			ORDER BY m.id ASC LIMIT 200`, u.OrgID, gid)
	} else {
		peerID := int64(qInt(r, "peer_id", 0))
		if peerID <= 0 {
			return FieldErr(map[string]string{"peer_id": "شناسه کاربر نامعتبر است."})
		}
		var ok int64
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE id=?/*$1*/ AND org_id=?/*$2*/`, peerID, u.OrgID).Scan(&ok)
		if ok == 0 {
			return ErrForbidden
		}
		rows, err = s.list(ctx, `SELECT m.id, m.sender_id, x.full_name AS sender_name, m.body, m.created_at
			FROM chat_messages m JOIN users x ON x.id=m.sender_id
			WHERE m.org_id=?/*$1*/ AND m.group_id IS NULL
			AND ((m.sender_id=?/*$2*/ AND m.recipient_id=?/*$3*/) OR (m.sender_id=?/*$3*/ AND m.recipient_id=?/*$2*/))
			ORDER BY m.id ASC LIMIT 200`, u.OrgID, u.ID, peerID)
	}
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		lastID := toInt64(rows[len(rows)-1]["id"])
		if lastID > 0 {
			if kind == "group" {
				gid := int64(qInt(r, "group_id", 0))
				_, _ = dbExec(ctx, s.DB, `INSERT INTO chat_reads(user_id, peer_id, group_id, last_read_id) VALUES (?/*$1*/, 0, ?/*$2*/, ?/*$3*/) ON DUPLICATE KEY UPDATE last_read_id=GREATEST(last_read_id, VALUES(last_read_id))`, u.ID, gid, lastID)
			} else {
				peerID := int64(qInt(r, "peer_id", 0))
				_, _ = dbExec(ctx, s.DB, `INSERT INTO chat_reads(user_id, peer_id, group_id, last_read_id) VALUES (?/*$1*/, ?/*$2*/, 0, ?/*$3*/) ON DUPLICATE KEY UPDATE last_read_id=GREATEST(last_read_id, VALUES(last_read_id))`, u.ID, peerID, lastID)
			}
		}
	}
	writeJSON(w, 200, H{"results": rows})
	return nil
}

func (s *Server) chatSend(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	var in struct {
		Type    string `json:"type"`
		PeerID  int64  `json:"peer_id"`
		GroupID int64  `json:"group_id"`
		Body    string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return err
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return FieldErr(map[string]string{"body": "متن پیام خالی است."})
	}
	if in.Type == "group" {
		if in.GroupID <= 0 {
			return FieldErr(map[string]string{"group_id": "شناسه گروه نامعتبر است."})
		}
		var allowed int64
		if u.Is(SA, OM) {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, in.GroupID, u.OrgID).Scan(&allowed)
		} else {
			_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups g JOIN chat_group_members gm ON gm.group_id=g.id WHERE g.id=?/*$1*/ AND g.org_id=?/*$2*/ AND gm.user_id=?/*$3*/`, in.GroupID, u.OrgID, u.ID).Scan(&allowed)
		}
		if allowed == 0 {
			return ErrForbidden
		}
		res, err := dbExec(ctx, s.DB, `INSERT INTO chat_messages(org_id, sender_id, group_id, body) VALUES (?/*$1*/, ?/*$2*/, ?/*$3*/, ?/*$4*/)`, u.OrgID, u.ID, in.GroupID, body)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		writeJSON(w, 201, H{"id": id, "sender_id": u.ID, "sender_name": u.FullName, "body": body})
		return nil
	}
	if in.PeerID <= 0 {
		return FieldErr(map[string]string{"peer_id": "شناسه گیرنده نامعتبر است."})
	}
	var ok int64
	_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE id=?/*$1*/ AND org_id=?/*$2*/ AND active=1`, in.PeerID, u.OrgID).Scan(&ok)
	if ok == 0 {
		return ErrForbidden
	}
	res, err := dbExec(ctx, s.DB, `INSERT INTO chat_messages(org_id, sender_id, recipient_id, body) VALUES (?/*$1*/, ?/*$2*/, ?/*$3*/, ?/*$4*/)`, u.OrgID, u.ID, in.PeerID, body)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	writeJSON(w, 201, H{"id": id, "sender_id": u.ID, "sender_name": u.FullName, "body": body})
	return nil
}

func (s *Server) chatDeleteGroup(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	gid, err := pathID(r, "id")
	if err != nil || gid <= 0 {
		return FieldErr(map[string]string{"id": "شناسه گروه نامعتبر است."})
	}
	var allowed int64
	if u.Is(SA) {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/`, gid).Scan(&allowed)
	} else {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, gid, u.OrgID).Scan(&allowed)
	}
	if allowed == 0 {
		return ErrForbidden
	}
	_, _ = dbExec(ctx, s.DB, `DELETE FROM chat_messages WHERE group_id=?/*$1*/`, gid)
	_, _ = dbExec(ctx, s.DB, `DELETE FROM chat_reads WHERE group_id=?/*$1*/`, gid)
	_, _ = dbExec(ctx, s.DB, `DELETE FROM chat_group_members WHERE group_id=?/*$1*/`, gid)
	if _, err := dbExec(ctx, s.DB, `DELETE FROM chat_groups WHERE id=?/*$1*/`, gid); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true, "id": gid})
	return nil
}

func (s *Server) chatGroupMembers(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	gid, err := pathID(r, "id")
	if err != nil || gid <= 0 {
		return FieldErr(map[string]string{"id": "شناسه گروه نامعتبر است."})
	}
	var allowed int64
	if u.Is(SA) {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/`, gid).Scan(&allowed)
	} else if u.Is(OM) {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, gid, u.OrgID).Scan(&allowed)
	} else {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups g JOIN chat_group_members gm ON gm.group_id=g.id WHERE g.id=?/*$1*/ AND g.org_id=?/*$2*/ AND gm.user_id=?/*$3*/`, gid, u.OrgID, u.ID).Scan(&allowed)
	}
	if allowed == 0 {
		return ErrForbidden
	}
	rows, err := s.list(ctx, `SELECT x.id, x.full_name AS name, x.role, COALESCE(un.name,'') AS unit
		FROM chat_group_members gm JOIN users x ON x.id=gm.user_id LEFT JOIN units un ON un.id=x.unit_id
		WHERE gm.group_id=?/*$1*/ ORDER BY x.full_name`, gid)
	if err != nil {
		return err
	}
	for _, m := range rows {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}
	writeJSON(w, 200, H{"results": rows})
	return nil
}

func (s *Server) chatAddGroupMember(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	gid, err := pathID(r, "id")
	if err != nil || gid <= 0 {
		return FieldErr(map[string]string{"id": "شناسه گروه نامعتبر است."})
	}
	var in struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.UserID <= 0 {
		return FieldErr(map[string]string{"user_id": "کاربر معتبر نیست."})
	}
	var allowed int64
	if u.Is(SA) {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/`, gid).Scan(&allowed)
	} else {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, gid, u.OrgID).Scan(&allowed)
	}
	if allowed == 0 {
		return ErrForbidden
	}
	if _, err := dbExec(ctx, s.DB, `INSERT IGNORE INTO chat_group_members(group_id, user_id) VALUES (?/*$1*/, ?/*$2*/)`, gid, in.UserID); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) chatRemoveGroupMember(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	gid, err := pathID(r, "id")
	if err != nil || gid <= 0 {
		return FieldErr(map[string]string{"id": "شناسه گروه نامعتبر است."})
	}
	uid, err := pathID(r, "uid")
	if err != nil || uid <= 0 {
		return FieldErr(map[string]string{"uid": "شناسه کاربر نامعتبر است."})
	}
	var allowed int64
	if u.Is(SA) {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/`, gid).Scan(&allowed)
	} else {
		_ = dbQueryRow(ctx, s.DB, `SELECT count(*) FROM chat_groups WHERE id=?/*$1*/ AND org_id=?/*$2*/`, gid, u.OrgID).Scan(&allowed)
	}
	if allowed == 0 {
		return ErrForbidden
	}
	_, _ = dbExec(ctx, s.DB, `DELETE FROM chat_group_members WHERE group_id=?/*$1*/ AND user_id=?/*$2*/`, gid, uid)
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) chatEditMessage(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil || id <= 0 {
		return FieldErr(map[string]string{"id": "شناسه پیام نامعتبر است."})
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return err
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return FieldErr(map[string]string{"body": "متن پیام خالی است."})
	}
	var senderID int64
	if err := dbQueryRow(ctx, s.DB, `SELECT sender_id FROM chat_messages WHERE id=?/*$1*/`, id).Scan(&senderID); err != nil {
		return ErrNotFound
	}
	if senderID != u.ID {
		return ErrForbidden
	}
	if _, err := dbExec(ctx, s.DB, `UPDATE chat_messages SET body=?/*$1*/ WHERE id=?/*$2*/`, body, id); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true, "id": id, "body": body})
	return nil
}

func (s *Server) chatDeleteMessage(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.ensureChatTables(ctx); err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil || id <= 0 {
		return FieldErr(map[string]string{"id": "شناسه پیام نامعتبر است."})
	}
	var senderID int64
	if err := dbQueryRow(ctx, s.DB, `SELECT sender_id FROM chat_messages WHERE id=?/*$1*/`, id).Scan(&senderID); err != nil {
		return ErrNotFound
	}
	if senderID != u.ID {
		return ErrForbidden
	}
	if _, err := dbExec(ctx, s.DB, `DELETE FROM chat_messages WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true, "id": id})
	return nil
}
