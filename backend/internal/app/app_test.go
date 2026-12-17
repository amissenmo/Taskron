package app

import (
	"strings"
	"testing"
	"time"
)

func TestJalaliRoundTrip(t *testing.T) {
	cases := map[string]string{"2026-12-09": "1405/09/18", "2025-03-21": "1404/01/01", "2024-03-19": "1402/12/29", "2026-03-20": "1404/12/29"}
	for g, j := range cases {
		gt, _ := time.ParseInLocation("2006-01-02", g, Loc)
		if got := JDate(gt); got != j {
			t.Errorf("JDate(%s)=%s want %s", g, got, j)
		}
		back, err := ParseJalali(j)
		if err != nil || back.Format("2006-01-02") != g {
			t.Errorf("ParseJalali(%s)=%v %v want %s", j, back, err, g)
		}
	}
	if _, err := ParseJalali("1405/07/31"); err == nil {
		t.Error("Mehr has 30 days; 31 must fail")
	}
	if d, err := ParseJalali("۱۴۰۵/۰۹/۱۸"); err != nil || JDate(d) != "1405/09/18" {
		t.Error("Persian digits must parse")
	}
}

func TestNormalizeFA(t *testing.T) {
	if NormalizeFA("پرداخت كارت ملي ۱۲۳") != "پرداخت کارت ملی 123" {
		t.Errorf("got %q", NormalizeFA("پرداخت كارت ملي ۱۲۳"))
	}
}

func TestTehranTimeZone(t *testing.T) {
	if Loc.String() != "Asia/Tehran" {
		t.Errorf("app location=%q want Asia/Tehran", Loc.String())
	}
	if time.Local.String() != "Asia/Tehran" {
		t.Errorf("process location=%q want Asia/Tehran", time.Local.String())
	}
}

func TestDatabaseURLFromEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_NAME", "crm_test")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	want := "app:secret@tcp(db.internal:3307)/crm_test?parseTime=true&multiStatements=true&charset=utf8mb4&loc=Asia%2FTehran&time_zone=%27%2B03%3A30%27"
	if got := databaseURL(); got != want {
		t.Fatalf("databaseURL()=%q want %q", got, want)
	}
}

func TestMySQLBindings(t *testing.T) {
	query, args, err := mysqlBindings(
		"UPDATE users SET role=?/*$2*/ WHERE id IN (?/*$1*/) AND active=?/*$3*/",
		[]any{[]int64{7, 9}, "developer", true},
	)
	if err != nil {
		t.Fatal(err)
	}
	if query != "UPDATE users SET role=? WHERE id IN (?,?) AND active=?" {
		t.Fatalf("query=%q", query)
	}
	want := []any{"developer", int64(7), int64(9), true}
	if len(args) != len(want) {
		t.Fatalf("args=%v", args)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("args[%d]=%v want %v", i, args[i], want[i])
		}
	}
}

func TestTokens(t *testing.T) {
	got := tokens("خطای پرداخت در درگاه بانک و پرداخت دوباره", 10)
	if strings.Join(got, ",") != "خطای,پرداخت,درگاه,بانک,دوباره" {
		t.Errorf("tokens=%v", got)
	}
}

func TestPermsMatrix(t *testing.T) {
	if Perms(DEV)["tasks_create"] {
		t.Error("developers create subtasks only")
	}
	if !Perms(CUS)["tasks_create"] || !Perms(CUS)["tasks_refer"] {
		t.Error("customers define tasks and refer them to the supervisor")
	}
	if !Perms(SA)["api_explorer"] || Perms(OM)["api_explorer"] {
		t.Error("API explorer is super admin only")
	}
	for _, r := range RoleOrder {
		if !Perms(r)["subtasks"] {
			t.Errorf("%s must be able to add subtasks", r)
		}
	}
	for _, r := range []string{SA, OM, PM, SV} {
		if !Perms(r)["task_store"] {
			t.Errorf("%s must see the task store", r)
		}
	}
	for _, r := range []string{DEV, SUP, CUS} {
		if Perms(r)["task_store"] || Perms(r)["points_report"] {
			t.Errorf("%s must not see manager reports/task store", r)
		}
	}
	for _, r := range []string{SA, OM, PM, SV} {
		if !Perms(r)["points_report"] {
			t.Errorf("%s must see each user's performance points next to the name", r)
		}
	}
	if Perms(DEV)["points_report"] || Perms(SUP)["points_report"] {
		t.Error("staff see only their own score through my_score")
	}
}

func TestParseKnowledgeFile(t *testing.T) {
	// full English header
	it := parseKnowledgeFile("kb.csv", []byte("title,problem,solution,category\nخطای پرداخت,تراکنش ناموفق,وضعیت تراکنش را بررسی کنید,پرداخت\n"))
	if len(it) != 1 || it[0].Title != "خطای پرداخت" || it[0].Category != "پرداخت" || it[0].Solution == "" {
		t.Fatalf("english header: %+v", it)
	}
	// Persian header with an unmapped body column: content must not be dropped
	it = parseKnowledgeFile("kb.csv", []byte("عنوان,دسته,متن\nتمدید قرارداد,فروش,۳۰ روز قبل از انقضا تمدید کنید\n"))
	if len(it) != 1 || it[0].Solution == "" || it[0].Category != "فروش" {
		t.Fatalf("persian header: %+v", it)
	}
	// headerless rows
	it = parseKnowledgeFile("kb.csv", []byte("ریست رمز,از پنل کاربری رمز را بازنشانی کنید\n"))
	if len(it) != 1 || it[0].Title != "ریست رمز" {
		t.Fatalf("headerless: %+v", it)
	}
	// blank-line separated text
	it = parseKnowledgeFile("kb.txt", []byte("خطای درگاه\nابتدا وضعیت تراکنش را ببینید\n\nارسال کالا\nبارنامه را ثبت کنید\n"))
	if len(it) != 2 || it[1].Title != "ارسال کالا" {
		t.Fatalf("text blocks: %+v", it)
	}
}

func TestEnsureSixSections(t *testing.T) {
	// a truncated model answer must still carry every heading in order
	got := ensureSixSections("**خلاصه**\nفقط خلاصه")
	norm := func(s string) string { return strings.ReplaceAll(s, "\u200c", "") }
	for _, h := range sixSections {
		if !strings.Contains(norm(got), norm(h)) {
			t.Fatalf("missing section %q in %q", h, got)
		}
	}
	// a complete answer is left untouched
	full := "**خلاصه**\na\n\n**تحلیل مسئله**\nb\n\n**پیشنهادهای عملی**\nc\n\n**سوابق و موارد مشابه**\nd\n\n**اطلاعات دیگری از سیستم**\ne\n\n**نتیجه‌گیری**\nf"
	if ensureSixSections(full) != full {
		t.Error("complete answer should not be modified")
	}
}
