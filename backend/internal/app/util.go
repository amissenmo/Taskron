package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
)

var Loc *time.Location

func init() {
	var err error
	Loc, err = time.LoadLocation("Asia/Tehran")
	if err != nil {
		Loc = time.FixedZone("IRST", 3*3600+1800)
	}
	time.Local = Loc
}

// ---------- Persian text ----------
var faDigits = []rune("۰۱۲۳۴۵۶۷۸۹")
var arDigits = []rune("٠١٢٣٤٥٦٧٨٩")

func EnDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= faDigits[0] && r <= faDigits[9]:
			b.WriteRune('0' + (r - faDigits[0]))
		case r >= arDigits[0] && r <= arDigits[9]:
			b.WriteRune('0' + (r - arDigits[0]))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeFA unifies Arabic/Persian letters, digits, ZWNJ and spaces so search matches however users type.
func NormalizeFA(s string) string {
	r := strings.NewReplacer("ي", "ی", "ى", "ی", "ك", "ک", "ة", "ه", "\u200c", " ", "ـ", "", "أ", "ا", "إ", "ا", "ؤ", "و")
	s = EnDigits(r.Replace(s))
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// ---------- HTTP helpers ----------
type H map[string]any

type apiError struct {
	Status int
	Msg    string
	Fields map[string]string
}

func (e *apiError) Error() string { return e.Msg }

func Err(status int, msg string) error { return &apiError{Status: status, Msg: msg} }
func Bad(msg string) error             { return &apiError{Status: 400, Msg: msg} }
func FieldErr(fields map[string]string) error {
	return &apiError{Status: 400, Msg: "لطفاً خطاهای فرم را برطرف کنید.", Fields: fields}
}

var ErrForbidden = &apiError{Status: 403, Msg: "شما به این بخش دسترسی ندارید."}
var ErrNotFound = &apiError{Status: 404, Msg: "مورد درخواستی یافت نشد."}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var ae *apiError
	if errors.As(err, &ae) {
		body := H{"detail": ae.Msg}
		if ae.Fields != nil {
			errs := map[string][]string{}
			for k, v := range ae.Fields {
				errs[k] = []string{v}
			}
			body["errors"] = errs
		}
		writeJSON(w, ae.Status, body)
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 404, H{"detail": ErrNotFound.Msg})
		return
	}
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			writeJSON(w, 400, H{"detail": "این مقدار قبلاً ثبت شده است (تکراری)."})
			return
		case 1451, 1452:
			writeJSON(w, 400, H{"detail": "به این رکورد در جای دیگری ارجاع شده یا مرجع آن معتبر نیست."})
			return
		case 3819:
			writeJSON(w, 400, H{"detail": "مقدار واردشده مجاز نیست."})
			return
		}
	}
	logger.Error("internal error", "err", err)
	writeJSON(w, 500, H{"detail": "خطای داخلی سرور. موضوع ثبت شد."})
}

func decode(r *http.Request, v any) error {
	if r == nil || r.Body == nil {
		return Bad("بدنه درخواست خالی است.")
	}
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	if err := dec.Decode(v); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &syntaxErr) {
			return Bad("قالب JSON درخواست معتبر نیست.")
		}
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return FieldErr(map[string]string{typeErr.Field: "مقدار این فیلد نامعتبر است."})
		}
		return Bad("مقادیر ارسالی در بدنه درخواست معتبر نیست: " + err.Error())
	}
	return nil
}

func q(r *http.Request, k string) string { return strings.TrimSpace(r.URL.Query().Get(k)) }

func qList(r *http.Request, k string) []string {
	var out []string
	for _, v := range r.URL.Query()[k] {
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(EnDigits(p)); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func qInt(r *http.Request, k string, def int) int {
	raw := strings.TrimSpace(EnDigits(q(r, k)))
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func pathID(r *http.Request, k string) (int64, error) {
	raw := strings.TrimSpace(EnDigits(chi.URLParam(r, k)))
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, ErrNotFound
	}
	return v, nil
}

func wantsExcel(r *http.Request) bool { return q(r, "export") == "xlsx" }

// ---------- SQL building ----------
type Where struct {
	parts []string
	Args  []any
}

func (w *Where) Add(cond string, args ...any) {
	for _, a := range args {
		w.Args = append(w.Args, a)
		cond = strings.Replace(cond, "?", "?/*$"+strconv.Itoa(len(w.Args))+"*/", 1)
	}
	w.parts = append(w.parts, "("+cond+")")
}

func (w *Where) Next(a any) string {
	w.Args = append(w.Args, a)
	return "?/*$" + strconv.Itoa(len(w.Args)) + "*/"
}

func (w *Where) SQL() string {
	if len(w.parts) == 0 {
		return "TRUE"
	}
	return strings.Join(w.parts, " AND ")
}

// ---------- row mapping ----------
// rowsToMaps scans rows into maps; time values become Jalali strings (date-only for *_date / paid_on keys).
func rowsToMaps(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(cols))
		dest := make([]any, len(cols))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		m := make(map[string]any, len(cols))
		for i, col := range cols {
			if b, ok := values[i].([]byte); ok {
				switch strings.ToUpper(columnTypes[i].DatabaseTypeName()) {
				case "DECIMAL", "NEWDECIMAL", "FLOAT", "DOUBLE":
					value, err := strconv.ParseFloat(string(b), 64)
					if err != nil {
						return nil, fmt.Errorf("scan numeric column %s: %w", col, err)
					}
					m[col] = value
				default:
					m[col] = string(b)
				}
			} else {
				m[col] = values[i]
			}
		}
		fixMap(m)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func fixMap(m map[string]any) {
	for k, v := range m {
		switch t := v.(type) {
		case time.Time:
			if strings.HasSuffix(k, "_date") || k == "paid_on" || k == "day" {
				m[k] = JDate(t)
			} else {
				m[k] = JDateTime(t)
			}
		case float64:
			if math.IsNaN(t) {
				m[k] = nil
			}
		}
	}
}

func (s *Server) list(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	query, bound, err := mysqlBindings(sql, args)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, query, bound...)
	if err != nil {
		return nil, err
	}
	return rowsToMaps(rows)
}

type sqlRunner interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type resultRow struct {
	row *sql.Row
	id  int64
	err error
	tx  *sql.Tx
}

func (r *resultRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if r.row != nil {
		err := r.row.Scan(dest...)
		if r.tx != nil {
			if err != nil {
				r.tx.Rollback()
				return err
			}
			return r.tx.Commit()
		}
		return err
	}
	if len(dest) != 1 {
		return fmt.Errorf("expected one destination for generated id, got %d", len(dest))
	}
	switch p := dest[0].(type) {
	case *int64:
		*p = r.id
	case *int:
		*p = int(r.id)
	default:
		return fmt.Errorf("unsupported generated id destination %T", dest[0])
	}
	return nil
}

func dbExec(ctx context.Context, db sqlRunner, query string, args ...any) (sql.Result, error) {
	q, a, err := mysqlBindings(query, args)
	if err != nil {
		return nil, err
	}
	q = mysqlSyntax(q)
	return db.ExecContext(ctx, q, a...)
}

func dbQuery(ctx context.Context, db sqlRunner, query string, args ...any) (*sql.Rows, error) {
	q, a, err := mysqlBindings(query, args)
	if err != nil {
		return nil, err
	}
	q = mysqlSyntax(q)
	return db.QueryContext(ctx, q, a...)
}

func dbQueryRow(ctx context.Context, db sqlRunner, query string, args ...any) *resultRow {
	q, a, err := mysqlBindings(query, args)
	if err != nil {
		return &resultRow{err: err}
	}
	q = mysqlSyntax(q)
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(q)), "INSERT ") {
		res, err := db.ExecContext(ctx, q, a...)
		if err != nil {
			return &resultRow{err: err}
		}
		id, err := res.LastInsertId()
		return &resultRow{id: id, err: err}
	}
	return &resultRow{row: db.QueryRowContext(ctx, q, a...)}
}

func dbUpdateReturning(ctx context.Context, db sqlRunner, update, selectQuery string, args ...any) *resultRow {
	q, updateArgs, err := mysqlBindings(update, args)
	if err != nil {
		return &resultRow{err: err}
	}
	selectSQL, selectArgs, err := mysqlBindings(selectQuery, args)
	if err != nil {
		return &resultRow{err: err}
	}
	runner := db
	var tx *sql.Tx
	if pool, ok := db.(*sql.DB); ok {
		tx, err = pool.BeginTx(ctx, nil)
		if err != nil {
			return &resultRow{err: err}
		}
		runner = tx
	}
	if _, err := runner.ExecContext(ctx, mysqlSyntax(q), updateArgs...); err != nil {
		if tx != nil {
			tx.Rollback()
		}
		return &resultRow{err: err}
	}
	row := runner.QueryRowContext(ctx, mysqlSyntax(selectSQL), selectArgs...)
	return &resultRow{row: row, err: nil, tx: tx}
}

func mysqlBindings(query string, args []any) (string, []any, error) {
	inPattern := regexp.MustCompile(`(?i)([a-z0-9_.]+)\s+IN\s*\(\?/\*\$(\d+)\*/\)`)
	expandedArgs := append([]any(nil), args...)
	expandArray := func(pattern *regexp.Regexp, match string) string {
		parts := pattern.FindStringSubmatch(match)
		n, _ := strconv.Atoi(parts[2])
		if n < 1 || n > len(args) {
			return match
		}
		v := reflect.ValueOf(args[n-1])
		if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
			return match
		}
		if v.Len() == 0 {
			return "1=0"
		}
		var placeholders strings.Builder
		placeholders.WriteString(parts[1] + " IN (")
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				placeholders.WriteByte(',')
			}
			expandedArgs = append(expandedArgs, v.Index(i).Interface())
			placeholders.WriteString("?/*$" + strconv.Itoa(len(expandedArgs)) + "*/")
		}
		placeholders.WriteByte(')')
		return placeholders.String()
	}
	query = inPattern.ReplaceAllStringFunc(query, func(match string) string { return expandArray(inPattern, match) })
	args = expandedArgs
	var out strings.Builder
	bound := make([]any, 0, len(args))
	next := 0
	for i := 0; i < len(query); {
		if query[i] != '?' {
			out.WriteByte(query[i])
			i++
			continue
		}
		if strings.HasPrefix(query[i:], "?/*$") {
			end := strings.Index(query[i+4:], "*/")
			if end < 0 {
				return "", nil, fmt.Errorf("invalid positional placeholder in query")
			}
			end += i + 4
			n, err := strconv.Atoi(query[i+4 : end])
			if err != nil || n < 1 || n > len(args) {
				return "", nil, fmt.Errorf("invalid positional placeholder in query")
			}
			out.WriteByte('?')
			bound = append(bound, args[n-1])
			i = end + 2
			continue
		}
		if next >= len(args) {
			return "", nil, fmt.Errorf("not enough arguments for query")
		}
		out.WriteByte('?')
		bound = append(bound, args[next])
		next++
		i++
	}
	return out.String(), bound, nil
}

func mysqlSyntax(query string) string {
	for _, cast := range []string{"text", "bigint", "date", "numeric", "float8", "int", "timestamptz"} {
		query = strings.ReplaceAll(query, "::"+cast, "")
	}
	return quoteMySQLKey(query)
}

func quoteMySQLKey(query string) string {
	var out strings.Builder
	inQuote := byte(0)
	for i := 0; i < len(query); {
		ch := query[i]
		if inQuote != 0 {
			out.WriteByte(ch)
			if ch == inQuote && (i == 0 || query[i-1] != '\\') {
				inQuote = 0
			}
			i++
			continue
		}
		if ch == '\'' || ch == '"' || ch == '`' {
			inQuote = ch
			out.WriteByte(ch)
			i++
			continue
		}
		if (ch == 'k' || ch == 'K') && i+3 <= len(query) && strings.EqualFold(query[i:i+3], "key") &&
			(i == 0 || !isSQLWord(query[i-1])) && (i+3 == len(query) || !isSQLWord(query[i+3])) &&
			!isSQLKeyKeyword(prevSQLWord(query, i)) {
			out.WriteString("`key`")
			i += 3
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String()
}

func isSQLWord(ch byte) bool {
	return ch == '_' || ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func prevSQLWord(query string, i int) string {
	j := i - 1
	for j >= 0 && (query[j] == ' ' || query[j] == '\t' || query[j] == '\n' || query[j] == '\r') {
		j--
	}
	end := j + 1
	for j >= 0 && isSQLWord(query[j]) {
		j--
	}
	return strings.ToLower(query[j+1 : end])
}

// isSQLKeyKeyword reports words after which KEY is part of SQL syntax, not a column name.
func isSQLKeyKeyword(word string) bool {
	switch word {
	case "duplicate", "primary", "foreign", "unique", "fulltext", "spatial":
		return true
	}
	return false
}

func (s *Server) one(ctx context.Context, sql string, args ...any) (map[string]any, error) {
	l, err := s.list(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	return l[0], nil
}

func oneWith(ctx context.Context, db sqlRunner, query string, args ...any) (map[string]any, error) {
	rows, err := dbQuery(ctx, db, query, args...)
	if err != nil {
		return nil, err
	}
	items, err := rowsToMaps(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return items[0], nil
}

// page runs a paginated query. base must be "FROM ... WHERE ..." and sel the column list.
func (s *Server) page(r *http.Request, sel, base, order string, args []any, defSize int) (H, error) {
	size := qInt(r, "page_size", defSize)
	if size < 1 || size > 200 {
		size = defSize
	}
	p := qInt(r, "page", 1)
	if p < 1 {
		p = 1
	}
	var count int64
	query, bound, err := mysqlBindings("SELECT count(*) "+base, args)
	if err != nil {
		return nil, err
	}
	query = mysqlSyntax(query)
	if err := s.DB.QueryRowContext(r.Context(), query, bound...).Scan(&count); err != nil {
		return nil, err
	}
	pages := int((count + int64(size) - 1) / int64(size))
	if pages < 1 {
		pages = 1
	}
	if p > pages {
		p = pages
	}
	items, err := s.list(r.Context(), fmt.Sprintf("SELECT %s %s ORDER BY %s LIMIT %d OFFSET %d", sel, base, order, size, (p-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return H{"count": count, "page": p, "pages": pages, "page_size": size, "results": items}, nil
}

func nz(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func nzID(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

func optDate(s string, field string, errs map[string]string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	t, err := ParseJalali(s)
	if err != nil {
		errs[field] = "تاریخ معتبر نیست. نمونه درست: ۱۴۰۵/۰۹/۲۰"
		return nil
	}
	return t
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func today() time.Time {
	n := time.Now().In(Loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, Loc)
}
