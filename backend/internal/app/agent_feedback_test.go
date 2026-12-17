package app

import (
	"reflect"
	"strings"
	"testing"
)

func TestMySQLSyntaxKeepsDuplicateKeyUpdate(t *testing.T) {
	q := `INSERT INTO agent_feedback(suggestion_id, user_id, vote, comment, knowledge_id) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/)
		ON DUPLICATE KEY UPDATE vote=?/*$3*/, comment=CASE WHEN ?/*$4*/<>'' THEN ?/*$4*/ ELSE agent_feedback.comment END,
		knowledge_id=COALESCE(?/*$5*/, agent_feedback.knowledge_id), created_at=now()`
	got, args, err := mysqlBindings(q, []any{int64(7), int64(3), 1, "", nil})
	if err != nil {
		t.Fatal(err)
	}
	got = mysqlSyntax(got)
	if strings.Contains(got, "`key`") || !strings.Contains(got, "ON DUPLICATE KEY UPDATE") {
		t.Fatalf("ON DUPLICATE KEY UPDATE was mangled: %s", got)
	}
	if strings.Count(got, "?") != 9 || len(args) != 9 {
		t.Fatalf("placeholders=%d args=%d sql=%s", strings.Count(got, "?"), len(args), got)
	}
	if args[3] != "" || args[5] != 1 || args[7] != "" || args[8] != nil {
		t.Fatalf("unexpected bound args: %#v", args)
	}
	// A real column named key must still be quoted.
	if k := mysqlSyntax("SELECT key FROM knowledge WHERE key=?"); k != "SELECT `key` FROM knowledge WHERE `key`=?" {
		t.Fatalf("key column quoting broke: %s", k)
	}
	// The knowledge upsert uses the same syntax.
	if k := mysqlSyntax("INSERT INTO knowledge(title) VALUES (?) ON DUPLICATE KEY UPDATE title=?"); strings.Contains(k, "`key`") {
		t.Fatalf("knowledge upsert mangled: %s", k)
	}
}

func TestParseKnowledgeIDs(t *testing.T) {
	cases := map[string][]int64{
		`[2,5,7]`:   {2, 5, 7},
		`[]`:        {},
		`12`:        {12},
		`2,5,7`:     {2, 5, 7},
		` 2, 5 ,7 `: {2, 5, 7},
		`""`:        nil,
	}
	for in, want := range cases {
		got := parseKnowledgeIDs([]byte(in))
		if len(got) == 0 && len(want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("parseKnowledgeIDs(%q)=%v want %v", in, got, want)
		}
	}
}
