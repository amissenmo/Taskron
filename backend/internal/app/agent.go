package app

// The solution agent.
//
// 1. Knowledge: every task closed with a "resolution", every ticket closed with one, every manual entry
//    and every "this is how it was really solved" comment becomes a row in `knowledge`.
// 2. Retrieval: normalized text matching finds similar past cases, ranked by relevance and learned quality.
// 3. Answer: the cases are sent to GapGPT (OpenAI-compatible /chat/completions) to write a practical answer
//    in Persian ("people before you handled it like this..."). With no key, or if GapGPT fails, a structured
//    answer is built straight from the database, so the feature never goes dark.
// 4. Learning: like/dislike moves an item's ranking; an optional comment becomes a new, preferred knowledge
//    item for the next person with a similar task. Items with mostly dislikes drop out automatically.

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
)

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`از به با در که را این آن و یا برای تا بر هم هر یک می نمی شود شد شده است نیست بود باید کرد کردن کند کنید
		ها های ای اینکه چه چرا چگونه چطور روی بین پس اگر ولی اما نه همه دیگر خود ما شما او من آنها ایشان the a an of to in on for and or is are be`) {
		stopwords[w] = true
	}
}

// tokens returns distinctive words from a text for similarity matching.
func tokens(text string, max int) []string {
	text = NormalizeFA(text)
	f := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	seen := map[string]bool{}
	out := []string{}
	for _, w := range strings.FieldsFunc(text, f) {
		if len([]rune(w)) < 2 || stopwords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
		if len(out) >= max {
			break
		}
	}
	return out
}

type kItem struct {
	ID         int64   `json:"id"`
	Title      string  `json:"title"`
	Problem    string  `json:"problem"`
	Solution   string  `json:"solution"`
	Category   string  `json:"category"`
	SourceType string  `json:"source_type"`
	SourceRef  string  `json:"source_ref"`
	Author     string  `json:"author"`
	Likes      int     `json:"likes"`
	Dislikes   int     `json:"dislikes"`
	Score      float64 `json:"score"`
	CreatedAt  string  `json:"created_at"`
}

func (s *Server) retrieve(ctx context.Context, orgID int64, title, body, category string, exclude [2]any, limit int) ([]kItem, error) {
	words := tokens(title+" "+category+" "+body, 14)
	if len(words) == 0 {
		return nil, nil
	}
	ntitle := NormalizeFA(title)
	rows, err := dbQuery(ctx, s.DB, `
		SELECT k.id, k.title, k.problem, k.solution, k.category, k.source_type,
			COALESCE(t.key, tk.number, '') AS source_ref, COALESCE(u.full_name, '') AS author, k.likes, k.dislikes, k.created_at,
			( CASE WHEN LOWER(k.search_text) LIKE CONCAT('%', ?/*$1*/, '%') THEN 3 ELSE 0 END
			  + CASE WHEN LOWER(k.title) LIKE CONCAT('%', ?/*$2*/, '%') THEN 2 ELSE 0 END
			  + CASE WHEN ?/*$3*/<>'' AND k.category=?/*$3*/ THEN 0.6 ELSE 0 END )
- (1 + ln(1 + k.likes) * 0.6) / (1 + k.dislikes * 0.45) * (1 + ln(1 + k.uses) * 0.05)
- CASE WHEN k.source_type='feedback' THEN 1.15 ELSE 1 END AS score
		FROM knowledge k
		LEFT JOIN tasks t ON k.source_type='task' AND t.id=k.source_id
		LEFT JOIN tickets tk ON k.source_type='ticket' AND tk.id=k.source_id
		LEFT JOIN users u ON u.id=k.author_id
		WHERE k.active AND (k.org_id=?/*$4*/ OR k.org_id IS NULL OR ?/*$4*/=0)
		  AND (LOWER(k.search_text) LIKE CONCAT('%', ?/*$1*/, '%') OR LOWER(k.title) LIKE CONCAT('%', ?/*$2*/, '%') OR (?/*$3*/<>'' AND k.category=?/*$3*/))
		  AND NOT (k.source_type=?/*$5*/ AND k.source_id=?/*$6*/)
		ORDER BY score DESC LIMIT ?/*$7*/`, strings.Join(words, " "), ntitle, category, orgID, exclude[0], exclude[1], limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []kItem{}
	for rows.Next() {
		var k kItem
		var created time.Time
		if err := rows.Scan(&k.ID, &k.Title, &k.Problem, &k.Solution, &k.Category, &k.SourceType, &k.SourceRef, &k.Author, &k.Likes, &k.Dislikes, &created, &k.Score); err != nil {
			return nil, err
		}
		k.CreatedAt = JDate(created)
		if k.Score > 0.02 {
			out = append(out, k)
		}
	}
	return out, rows.Err()
}

// ---------- learning hooks ----------
func (s *Server) learnFromTask(ctx context.Context, taskID int64) {
	var org int64
	var title, desc, cat, res string
	var assignee *int64
	if dbQueryRow(ctx, s.DB, `SELECT org_id, title, description, category, resolution, assignee_id FROM tasks WHERE id=?/*$1*/`, taskID).
		Scan(&org, &title, &desc, &cat, &res, &assignee) != nil || strings.TrimSpace(res) == "" {
		return
	}
	s.upsertKnowledge(ctx, org, "task", taskID, title, desc, res, cat, assignee)
}

func (s *Server) learnFromTicket(ctx context.Context, ticketID int64) {
	var org int64
	var title, body, cat, res string
	var assignee *int64
	if dbQueryRow(ctx, s.DB, `SELECT org_id, subject, body, category, resolution, assignee_id FROM tickets WHERE id=?/*$1*/`, ticketID).
		Scan(&org, &title, &body, &cat, &res, &assignee) != nil {
		return
	}
	if strings.TrimSpace(res) == "" { // fall back to the last public answer from the support desk
		dbQueryRow(ctx, s.DB, `SELECT m.body FROM ticket_messages m JOIN users u ON u.id=m.author_id WHERE m.ticket_id=?/*$1*/ AND NOT m.internal AND u.role<>'customer' ORDER BY m.created_at DESC LIMIT 1`, ticketID).Scan(&res)
	}
	if strings.TrimSpace(res) == "" {
		return
	}
	s.upsertKnowledge(ctx, org, "ticket", ticketID, title, body, res, cat, assignee)
}

func (s *Server) upsertKnowledge(ctx context.Context, org int64, srcType string, srcID int64, title, problem, solution, cat string, author *int64) {
	_, err := dbExec(context.WithoutCancel(ctx), s.DB, `INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, source_id, author_id, search_text)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/)
		ON DUPLICATE KEY UPDATE title=?/*$2*/, problem=?/*$3*/, solution=?/*$4*/, category=?/*$5*/, search_text=?/*$9*/, updated_at=now(), active=TRUE`,
		org, title, truncate(problem, 4000), truncate(solution, 6000), cat, srcType, srcID, author, NormalizeFA(title+" "+cat+" "+problem+" "+solution))
	if err != nil {
		logger.Error("knowledge upsert", "err", err)
	}
}

// ---------- GapGPT ----------
type chatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (s *Server) gapgpt(ctx context.Context, msgs []chatMsg) (string, error) {
	cfg := s.llm()
	if cfg.Key == "" {
		return "", fmt.Errorf("no key")
	}
	body, _ := json.Marshal(map[string]any{"model": cfg.Model, "messages": msgs, "temperature": 0.3, "max_tokens": 1800})
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("gapgpt %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var out struct {
		Choices []struct {
			Message chatMsg `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("gapgpt: bad response")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

const agentSystemPrompt = `تو «ایجنت راهکار» سامانه مدیریت پروژه یک شرکت نرم­افزاری هستی و به فارسی رسمی، روشن و عملی پاسخ می­دهی.
وظیفه: به هر نقشی که مشکلی را مطرح می­کند کمک کنی سریع­تر آن را حل کند، با تکیه بر تجربه­های واقعی سامانه.
منابعی که داری: پرونده­های دانشی که مدیر ارشد بارگذاری کرده و تسک­های انجام­شده با راه­حل ثبت­شده.
قواعد:
- خروجی را با Markdown و دقیقاً با این شش عنوان پررنگ و به همین ترتیب بده و هیچ عنوانی را حذف نکن: **خلاصه**، **تحلیل مسئله**، **پیشنهادهای عملی**، **سوابق و موارد مشابه**، **اطلاعات دیگری از سیستم**، **نتیجه­گیری**.
- بخش «نتیجه­گیری» همیشه باید وجود داشته باشد: یک جمع­bندی دو خطی با قدم بعدی مشخص.
- در «پیشنهادهای عملی» فهرست شماره­دار، کوتاه و قابل اجرا بنویس و هر پیشنهاد را با یکی از برچسب­های [تحلیل ریشه­ای]، [راه حل عملی]، [پیگیری و نظارت]، [مستندسازی] مشخص کن.
- در «سوابق و موارد مشابه» صریح بگو همکاران قبلی با موارد مشابه چگونه برخورد کرده­اند و به شماره­های [۱]، [۲] و غیره ارجاع بده.
- تجربه­هایی که پسند بیشتری دارند معتبرترند؛ موارد با عدم­پسند زیاد را با احتیاط ذکر کن.
- اگر تجربه مرتبطی نیست، صادقانه بگو و راهکار عمومی بده و مشخص کن که از تجربه داخلی نیست.
- اطلاعات محرمانه نساز. حداکثر حدود ۵۰۰ کلمه.`

func buildContext(items []kItem) string {
	var b strings.Builder
	if len(items) == 0 {
		return "هیچ تجربه مشابهی در سامانه ثبت نشده است."
	}
	for i, k := range items {
		fmt.Fprintf(&b, "[%d] عنوان: %s | موضوع: %s | منبع: %s %s | پسند: %d، عدم‌پسند: %d | حل‌کننده: %s\nشرح مشکل: %s\nراه‌حل ثبت‌شده: %s\n\n",
			i+1, k.Title, k.Category, k.SourceType, k.SourceRef, k.Likes, k.Dislikes, k.Author, truncate(k.Problem, 600), truncate(k.Solution, 1200))
	}
	return b.String()
}

// sixSections is the fixed order the product shows for every agent answer.
var sixSections = []string{"خلاصه", "تحلیل مسئله", "پیشنهادهای عملی", "سوابق و موارد مشابه", "اطلاعات دیگری از سیستم", "نتیجه‌گیری"}

// ensureSixSections keeps model output in the agreed shape: any missing heading
// is added so the answer never collapses into a single blob of text.
func ensureSixSections(a string) string {
	var missing []string
	for _, h := range sixSections {
		if !strings.Contains(strings.ReplaceAll(a, "\u200c", ""), strings.ReplaceAll(h, "\u200c", "")) {
			missing = append(missing, h)
		}
	}
	if len(missing) == 0 {
		return a
	}
	var b strings.Builder
	b.WriteString(strings.TrimSpace(a))
	for _, h := range missing {
		b.WriteString("\n\n**" + h + "**\n")
		switch h {
		case "سوابق و موارد مشابه":
			b.WriteString("مورد مشابهی در تجربه‌های ثبت‌شده سامانه پیدا نشد.")
		case "اطلاعات دیگری از سیستم":
			b.WriteString("اطلاعات تکمیلی ثبت نشده است.")
		case "نتیجه‌گیری":
			b.WriteString("ابتدا پیشنهادهای بالا را به ترتیب اجرا کنید و نتیجه را در همین تسک ثبت کنید تا برای همکاران بعدی به تجربه تبدیل شود.")
		default:
			b.WriteString("—")
		}
	}
	return b.String()
}

func dbAnswer(title string, items []kItem, similar []H) string {
	var b strings.Builder
	fmt.Fprintf(&b, "خلاصه\nبرای «%s» بررسی شد.", title)
	if len(items) > 0 || len(similar) > 0 {
		fmt.Fprintf(&b, " %d مورد دانش و %d تسک انجامشده مشابه پیدا شد.", len(items), len(similar))
	} else {
		b.WriteString(" هنوز تجربه مشابهی در سامانه ثبت نشده است.")
	}
	b.WriteString("\n\nتحلیل مسئله\n")
	if len(items) == 0 {
		b.WriteString("برای این موضوع راهحل ثبتشده داخلی وجود ندارد؛ بنابراین پیشنهادها عمومیاند و از تجربه داخلی نیستند.\n\n")
	} else {
		b.WriteString("مهمترین عوامل براساس تجربههای ثبتشده همکاران: ")
		parts := []string{}
		for i, k := range items {
			if i >= 3 {
				break
			}
			parts = append(parts, truncate(k.Solution, 160))
		}
		b.WriteString(strings.Join(parts, "؛ ") + ".\n\n")
	}
	b.WriteString("پیشنهادهای عملی\n")
	b.WriteString("۱. [تحلیل ریشه ای] علت را با نمونههای ثبتشده در سامانه مقایسه و عامل اصلی را مشخص کنید.\n")
	b.WriteString("۲. [راه حل عملی] نزدیکترین تجربه تأییدشده را گامبهگام اجرا کنید.\n")
	b.WriteString("۳. [پیگیری و نظارت] نتیجه را بررسی کنید و در صورت عدم موفقیت گزینه بعدی را امتحان کنید.\n")
	b.WriteString("۴. [مستندسازی] راهحل نهایی را در تسک ثبت کنید تا ایجنت برای همکاران بعدی یاد بگیرد.\n\n")
	b.WriteString("سوابق و موارد مشابه\n")
	if len(items) == 0 {
		b.WriteString("مورد مشابهی یافت نشد.\n\n")
	} else {
		for i, k := range items {
			src := k.SourceRef
			if src == "" {
				src = map[string]string{"manual": "پایگاه دانش", "feedback": "بازخورد همکاران"}[k.SourceType]
			}
			who := ""
			if k.Author != "" {
				who = " — " + k.Author
			}
			fmt.Fprintf(&b, "[%d] %s (%s%s، پسند %d)\nراهحل: %s\n\n", i+1, k.Title, src, who, k.Likes, truncate(k.Solution, 700))
		}
	}
	b.WriteString("اطلاعات دیگری از سیستم\n")
	if len(similar) == 0 {
		b.WriteString("تسک انجامشده مشابهای برای مقایسه وجود ندارد.\n\n")
	} else {
		for _, h := range similar {
			fmt.Fprintf(&b, "- %s · %s · وضعیت: %s · ستاره: %v · امتیاز عملکرد: %v\n", h["key"], h["title"], h["status_label"], h["rating"], h["points"])
		}
		b.WriteString("\n")
	}
	b.WriteString("نتیجه گیری\n")
	b.WriteString("با اجرای گامهای بالا و ثبت نتیجه، هم مشکل فعلی حل میشود و هم تجربه آن برای بقیه نقشها ذخیره میگردد.")
	return b.String()
}

// similarTasks finds completed tasks with a recorded resolution from the same organization.
func (s *Server) similarTasks(ctx context.Context, org int64, title, body, cat string, excludeID int64, limit int) []H {
	words := tokens(title+" "+cat+" "+body, 10)
	if len(words) == 0 {
		return []H{}
	}
	rows, err := dbQuery(ctx, s.DB, `
		SELECT t.id, t.key, t.title, t.status, t.rating,
			COALESCE((SELECT sum(p.points) FROM staff_points p WHERE p.task_id=t.id),0) AS points,
			COALESCE(u.full_name,'') AS assignee,
			(CASE WHEN LOWER(CONCAT(t.title, ' ', t.category, ' ', t.description, ' ', t.resolution)) LIKE CONCAT('%', ?/*$1*/, '%') THEN 1 ELSE 0 END
			 + CASE WHEN LOWER(t.title) LIKE CONCAT('%', ?/*$2*/, '%') THEN 1 ELSE 0 END) AS score
		FROM tasks t LEFT JOIN users u ON u.id=t.assignee_id
		WHERE t.status='done' AND t.resolution<>'' AND t.id<>?/*$3*/
		  AND (?/*$4*/=0 OR t.org_id=?/*$4*/)
		  AND (LOWER(CONCAT(t.title, ' ', t.category, ' ', t.description, ' ', t.resolution)) LIKE CONCAT('%', ?/*$1*/, '%')
			OR LOWER(t.title) LIKE CONCAT('%', ?/*$2*/, '%') OR (?/*$5*/<>'' AND t.category=?/*$5*/))
		ORDER BY score DESC LIMIT ?/*$6*/`, strings.Join(words, " "), NormalizeFA(title), excludeID, org, cat, limit)
	if err != nil {
		return []H{}
	}
	defer rows.Close()
	out := []H{}
	for rows.Next() {
		var id int64
		var key, ttitle, status, assignee string
		var rating, points int
		var score float64
		if rows.Scan(&id, &key, &ttitle, &status, &rating, &points, &assignee, &score) != nil {
			continue
		}
		if score <= 0.01 {
			continue
		}
		out = append(out, H{"id": id, "key": key, "title": ttitle, "status": status,
			"status_label": TaskStatusLabels[status], "rating": rating, "points": points,
			"assignee": assignee, "resolution": ""})
	}
	return out
}

// POST /agent/suggest
func (s *Server) agentSuggest(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		TargetType string `json:"target_type"` // task | ticket | free
		TargetKey  string `json:"target_key"`  // task key
		TargetID   int64  `json:"target_id"`   // ticket id
		Query      string `json:"query"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	start := time.Now()
	var title, body, cat string
	org := u.OrgID
	var targetID any
	var sourceTaskID int64
	exclude := [2]any{"", int64(0)}
	switch in.TargetType {
	case "task":
		t, err := s.findTask(ctx, u, in.TargetKey)
		if err != nil {
			return err
		}
		dbQueryRow(ctx, s.DB, `SELECT title, description, category FROM tasks WHERE id=?/*$1*/`, t.ID).Scan(&title, &body, &cat)
		org, targetID, sourceTaskID, exclude = t.OrgID, t.ID, t.ID, [2]any{"task", t.ID}
	case "ticket":
		tk, err := s.findTicket(ctx, u, in.TargetID)
		if err != nil {
			return err
		}
		title, body, cat = fmt.Sprint(tk["subject"]), fmt.Sprint(tk["body"]), fmt.Sprint(tk["category"])
		org, targetID, exclude = toInt64(tk["org_id"]), in.TargetID, [2]any{"ticket", in.TargetID}
	default:
		in.TargetType = "free"
		title = strings.TrimSpace(in.Query)
		if title == "" {
			return FieldErr(map[string]string{"query": "مشکل یا سؤال را بنویسید."})
		}
	}
	if strings.TrimSpace(in.Query) != "" && in.TargetType != "free" {
		body += "\n" + in.Query
	}
	items, err := s.retrieve(ctx, org, title, body, cat, exclude, 5)
	if err != nil {
		return err
	}
	similar := s.similarTasks(ctx, org, title, body, cat, sourceTaskID, 6)
	engine, answer := "db", ""
	if s.llm().Key != "" {
		sim := ""
		for _, h := range similar {
			sim += fmt.Sprintf("- %s %s | وضعیت: %v | ستاره: %v | امتیاز: %v\n", h["key"], h["title"], h["status_label"], h["rating"], h["points"])
		}
		user := fmt.Sprintf("موضوع: %s\nدسته: %s\nشرح:\n%s\n\n--- تجربههای ثبتشده در سامانه ---\n%s\n--- تسکهای انجامشده مشابه ---\n%s", title, cat, truncate(body, 2500), buildContext(items), sim)
		if a, err := s.gapgpt(ctx, []chatMsg{{"system", agentSystemPrompt}, {"user", user}}); err == nil && a != "" {
			engine, answer = "gapgpt", a
		} else {
			logger.Warn("gapgpt failed, falling back to database answer", "err", err)
		}
	}
	if answer == "" {
		answer = dbAnswer(title, items, similar)
	}
	answer = ensureSixSections(answer)
	ids := make([]int64, len(items))
	for i, k := range items {
		ids[i] = k.ID
	}
	encodedIDs, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	var sid int64
	err = dbQueryRow(ctx, s.DB, `INSERT INTO agent_suggestions(user_id, org_id, target_type, target_id, query, answer, engine, knowledge_ids, latency_ms)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/)`, u.ID, nzID(org), in.TargetType, targetID, truncate(title+"\n"+in.Query, 2000), answer, engine, string(encodedIDs), time.Since(start).Milliseconds()).Scan(&sid)
	if err != nil {
		return err
	}
	if len(ids) > 0 {
		dbExec(ctx, s.DB, `UPDATE knowledge SET uses=uses+1 WHERE id IN (?/*$1*/)`, ids)
	}
	writeJSON(w, 200, H{"suggestion_id": sid, "answer": answer, "engine": engine, "sources": items, "similar_tasks": similar, "latency_ms": time.Since(start).Milliseconds()})
	return nil
}

// parseKnowledgeIDs accepts both JSON arrays stored by newer rows and the
// legacy comma-separated format that older suggestions may still carry.
func parseKnowledgeIDs(raw []byte) []int64 {
	var ids []int64
	if err := json.Unmarshal(raw, &ids); err == nil {
		return ids
	}
	for _, part := range strings.FieldsFunc(string(raw), func(r rune) bool {
		return r == ',' || r == ' ' || r == '[' || r == ']' || r == '"' || r == '\n' || r == '\t'
	}) {
		if n, err := strconv.ParseInt(part, 10, 64); err == nil {
			ids = append(ids, n)
		}
	}
	return ids
}

// POST /agent/feedback  {suggestion_id, vote: 1|-1, comment}
func (s *Server) agentFeedback(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		SuggestionID int64  `json:"suggestion_id"`
		Vote         int    `json:"vote"`
		Comment      string `json:"comment"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Vote != 1 && in.Vote != -1 {
		return Bad("رأی باید پسند یا عدم‌پسند باشد.")
	}
	ctx := r.Context()
	var ids []int64
	var encodedIDs []byte
	var query, ttype string
	var org *int64
	var target *int64
	if err := dbQueryRow(ctx, s.DB, `SELECT knowledge_ids, query, target_type, target_id, org_id FROM agent_suggestions WHERE id=?/*$1*/ AND user_id=?/*$2*/`, in.SuggestionID, u.ID).
		Scan(&encodedIDs, &query, &ttype, &target, &org); err != nil {
		return ErrNotFound
	}
	ids = parseKnowledgeIDs(encodedIDs)
	var prev int
	dbQueryRow(ctx, s.DB, `SELECT vote FROM agent_feedback WHERE suggestion_id=?/*$1*/ AND user_id=?/*$2*/`, in.SuggestionID, u.ID).Scan(&prev)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if prev != in.Vote && len(ids) > 0 { // move the learned counters
		if prev == 1 {
			dbExec(ctx, tx, `UPDATE knowledge SET likes=GREATEST(likes-1,0) WHERE id IN (?/*$1*/)`, ids)
		} else if prev == -1 {
			dbExec(ctx, tx, `UPDATE knowledge SET dislikes=GREATEST(dislikes-1,0) WHERE id IN (?/*$1*/)`, ids)
		}
		if in.Vote == 1 {
			dbExec(ctx, tx, `UPDATE knowledge SET likes=likes+1 WHERE id IN (?/*$1*/)`, ids)
		} else {
			dbExec(ctx, tx, `UPDATE knowledge SET dislikes=dislikes+1 WHERE id IN (?/*$1*/)`, ids)
		}
		// items that keep failing stop being suggested
		dbExec(ctx, tx, `UPDATE knowledge SET active=FALSE WHERE id IN (?/*$1*/) AND dislikes>=5 AND dislikes > likes*2`, ids)
	}
	var kid any
	comment := strings.TrimSpace(in.Comment)
	if comment != "" { // "this is how it was actually solved" → new preferred knowledge
		title := strings.SplitN(query, "\n", 2)[0]
		cat := ""
		problem := query
		switch ttype {
		case "task":
			if target != nil {
				dbQueryRow(ctx, tx, `SELECT title, category, description FROM tasks WHERE id=?/*$1*/`, *target).Scan(&title, &cat, &problem)
			}
		case "ticket":
			if target != nil {
				dbQueryRow(ctx, tx, `SELECT subject, category, body FROM tickets WHERE id=?/*$1*/`, *target).Scan(&title, &cat, &problem)
			}
		}
		var newID int64
		err := dbQueryRow(ctx, tx, `INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, source_id, author_id, likes, search_text)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,'feedback',?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/)`, org, title, truncate(problem, 4000), comment, cat, target, u.ID,
			map[bool]int{true: 2, false: 1}[in.Vote == -1], NormalizeFA(title+" "+cat+" "+problem+" "+comment)).Scan(&newID)
		if err != nil {
			return err
		}
		kid = newID
	}
	_, err = dbExec(ctx, tx, `INSERT INTO agent_feedback(suggestion_id, user_id, vote, comment, knowledge_id) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/)
		ON DUPLICATE KEY UPDATE vote=?/*$3*/, comment=CASE WHEN ?/*$4*/<>'' THEN ?/*$4*/ ELSE agent_feedback.comment END,
		knowledge_id=COALESCE(?/*$5*/, agent_feedback.knowledge_id), created_at=now()`, in.SuggestionID, u.ID, in.Vote, comment, kid)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	msg := "بازخورد شما ثبت شد و در پیشنهادهای بعدی اثر می‌گذارد."
	if kid != nil {
		msg = "توضیح شما به‌عنوان راه‌حل در پایگاه دانش ذخیره شد و به همکاران بعدی پیشنهاد می‌شود."
	}
	writeJSON(w, 200, H{"ok": true, "detail": msg})
	return nil
}

// GET /agent/history?target_type=task&target_key=...  (suggestions already given for this item)
func (s *Server) agentHistory(w http.ResponseWriter, r *http.Request, u *User) error {
	tt := q(r, "target_type")
	var tid int64
	switch tt {
	case "task":
		t, err := s.findTask(r.Context(), u, q(r, "target_key"))
		if err != nil {
			return err
		}
		tid = t.ID
	case "ticket":
		tid = int64(qInt(r, "target_id", 0))
		if _, err := s.findTicket(r.Context(), u, tid); err != nil {
			return err
		}
	default:
		return Bad("موضوع نامعتبر است.")
	}
	items, err := s.list(r.Context(), `SELECT a.id, a.answer, a.engine, a.created_at, u.full_name AS user,
		(SELECT vote FROM agent_feedback f WHERE f.suggestion_id=a.id AND f.user_id=?/*$3*/) AS my_vote,
		(SELECT COUNT(CASE WHEN vote=1 THEN 1 END) FROM agent_feedback f WHERE f.suggestion_id=a.id) AS likes,
		(SELECT COUNT(CASE WHEN vote=-1 THEN 1 END) FROM agent_feedback f WHERE f.suggestion_id=a.id) AS dislikes
		FROM agent_suggestions a LEFT JOIN users u ON u.id=a.user_id WHERE a.target_type=?/*$1*/ AND a.target_id=?/*$2*/ ORDER BY a.created_at DESC LIMIT 10`, tt, tid, u.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, items)
	return nil
}

// ---------- agent console & knowledge base ----------
func (s *Server) agentStats(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	org := u.OrgID
	if u.Is(SA) {
		org = 0
		if v := q(r, "org"); v != "" {
			org = int64(qInt(r, "org", 0))
		}
	}
	st, err := s.one(ctx, `SELECT
		(SELECT count(*) FROM knowledge WHERE active AND (?/*$1*/=0 OR org_id=?/*$1*/ OR org_id IS NULL)) AS knowledge,
		(SELECT count(*) FROM knowledge WHERE source_type='feedback' AND (?/*$1*/=0 OR org_id=?/*$1*/)) AS learned,
		(SELECT count(*) FROM agent_suggestions WHERE (?/*$1*/=0 OR org_id=?/*$1*/)) AS suggestions,
		(SELECT count(*) FROM agent_suggestions WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND created_at > now() - INTERVAL 7 DAY) AS suggestions_week,
		(SELECT count(*) FROM agent_feedback f JOIN agent_suggestions a ON a.id=f.suggestion_id WHERE f.vote=1 AND (?/*$1*/=0 OR a.org_id=?/*$1*/)) AS likes,
		(SELECT count(*) FROM agent_feedback f JOIN agent_suggestions a ON a.id=f.suggestion_id WHERE f.vote=-1 AND (?/*$1*/=0 OR a.org_id=?/*$1*/)) AS dislikes,
		(SELECT COALESCE(avg(latency_ms),0) FROM agent_suggestions WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND created_at > now() - INTERVAL 30 DAY) AS avg_latency,
		(SELECT count(*) FROM agent_suggestions WHERE engine='gapgpt' AND (?/*$1*/=0 OR org_id=?/*$1*/)) AS llm_answers`, org)
	if err != nil {
		return err
	}
	llm := s.llm()
	st["llm_enabled"] = llm.Key != ""
	st["llm_model"] = llm.Model
	st["llm_base"] = llm.BaseURL
	cats, _ := s.list(ctx, `SELECT category, count(*) AS n, sum(likes) AS likes, sum(dislikes) AS dislikes FROM knowledge WHERE active AND category<>'' AND (?/*$1*/=0 OR org_id=?/*$1*/) GROUP BY category ORDER BY n DESC LIMIT 12`, org)
	top, _ := s.list(ctx, `SELECT id, title, category, likes, dislikes, uses FROM knowledge WHERE active AND (?/*$1*/=0 OR org_id=?/*$1*/) ORDER BY likes - dislikes DESC, uses DESC LIMIT 8`, org)
	recent, _ := s.list(ctx, `SELECT f.vote, f.comment, f.created_at, u.full_name AS user, left(a.query, 120) AS query,
		a.id AS suggestion_id, a.target_type, a.target_id,
		t.`+"`key`"+` AS task_key, t.title AS task_title,
		tk.number AS ticket_number, tk.subject AS ticket_subject
		FROM agent_feedback f JOIN agent_suggestions a ON a.id=f.suggestion_id
		LEFT JOIN users u ON u.id=f.user_id
		LEFT JOIN tasks t ON a.target_type='task' AND t.id=a.target_id
		LEFT JOIN tickets tk ON a.target_type='ticket' AND tk.id=a.target_id
		WHERE (?/*$1*/=0 OR a.org_id=?/*$1*/) ORDER BY f.created_at DESC LIMIT 10`, org)
	writeJSON(w, 200, H{"stats": st, "categories": cats, "top": top, "recent_feedback": recent})
	return nil
}

func (s *Server) knowledgeList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	wh.Add("k.deleted_at IS NULL")
	if u.Is(SA) {
		// the super admin browses one organization at a time so huge knowledge bases stay fast
		if v := q(r, "org"); v == "0" {
			wh.Add("k.org_id IS NULL")
		} else if v != "" {
			wh.Add("k.org_id=?", v)
		}
	} else {
		wh.Add("(k.org_id=? OR k.org_id IS NULL)", u.OrgID)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		for _, word := range strings.Fields(v) {
			wh.Add("k.search_text LIKE ?", "%"+word+"%")
		}
	}
	if v := q(r, "source"); v != "" {
		wh.Add("k.source_type=?", v)
	}
	if v := q(r, "category"); v != "" {
		wh.Add("k.category=?", v)
	}
	if q(r, "inactive") != "1" {
		wh.Add("k.active")
	}
	sel := `k.id, k.title, k.problem, k.solution, k.category, k.source_type, k.likes, k.dislikes, k.uses, k.active, k.created_at, k.updated_at,
		k.org_id, o.name AS org, u.full_name AS author, COALESCE(t.key, tk.number) AS source_ref`
	base := `FROM knowledge k LEFT JOIN users u ON u.id=k.author_id LEFT JOIN organizations o ON o.id=k.org_id
		LEFT JOIN tasks t ON k.source_type='task' AND t.id=k.source_id
		LEFT JOIN tickets tk ON k.source_type='ticket' AND tk.id=k.source_id WHERE ` + wh.SQL()
	srcLabels := map[string]string{"task": "تسک", "ticket": "تیکت", "feedback": "بازخورد کاربران", "manual": "ثبت دستی"}
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY k.likes-k.dislikes DESC", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["title"], m["category"], srcLabels[fmt.Sprint(m["source_type"])], m["source_ref"], m["author"], m["likes"], m["dislikes"], m["uses"], m["solution"], m["created_at"]})
		}
		return s.excel(w, r, u, "پایگاه دانش ایجنت", []Col{{"عنوان", 30}, {"موضوع", 12}, {"منبع", 14}, {"مرجع", 12}, {"ثبت‌کننده", 16}, {"پسند", 7}, {"عدم‌پسند", 8}, {"استفاده", 8}, {"راه‌حل", 60}, {"تاریخ", 16}}, rows, nil, nil, "Knowledge")
	}
	res, err := s.page(r, sel, base, "k.likes - k.dislikes DESC, k.updated_at DESC", wh.Args, 20)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["source_label"] = srcLabels[fmt.Sprint(m["source_type"])]
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) knowledgeSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Title    string `json:"title"`
		Problem  string `json:"problem"`
		Solution string `json:"solution"`
		Category string `json:"category"`
		Active   *bool  `json:"active"`
		Global   bool   `json:"global"`
		OrgID    int64  `json:"org_id"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Solution) == "" {
		return FieldErr(map[string]string{"title": "عنوان و راه‌حل لازم است."})
	}
	// knowledge always belongs to exactly one organization; the super admin may also publish it globally
	var org any = nzID(u.OrgID)
	if u.Is(SA) {
		switch {
		case in.Global:
			org = nil
		case in.OrgID != 0:
			org = in.OrgID
		default:
			org = nil
		}
	}
	st := NormalizeFA(in.Title + " " + in.Category + " " + in.Problem + " " + in.Solution)
	if id := chi.URLParam(r, "id"); id != "" {
		active := in.Active == nil || *in.Active
		ct, err := dbExec(r.Context(), s.DB, `UPDATE knowledge SET title=?/*$2*/, problem=?/*$3*/, solution=?/*$4*/, category=?/*$5*/, active=?/*$6*/, search_text=?/*$7*/, updated_at=now()
			WHERE id=?/*$1*/ AND (?/*$8*/ OR org_id=?/*$9*/)`, id, in.Title, in.Problem, in.Solution, in.Category, active, st, u.Is(SA), u.OrgID)
		if err != nil {
			return err
		}
		affected, err := ct.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
		writeJSON(w, 200, H{"ok": true})
		return nil
	}
	var id int64
	if err := dbQueryRow(r.Context(), s.DB, `INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, author_id, search_text) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,'manual',?/*$6*/,?/*$7*/)`,
		org, in.Title, in.Problem, in.Solution, in.Category, u.ID, st).Scan(&id); err != nil {
		return err
	}
	writeJSON(w, 201, H{"id": id})
	return nil
}

// ---------- knowledge file import ----------

type knowledgeItem struct{ Title, Problem, Solution, Category string }

// parseKnowledgeFile understands CSV/TSV (with or without a header row) and plain
// text/markdown where each block separated by a blank line is one item.
func parseKnowledgeFile(name string, data []byte) []knowledgeItem {
	text := strings.TrimPrefix(string(data), "\uFEFF")
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".csv" || ext == ".tsv" {
		rd := csv.NewReader(strings.NewReader(text))
		rd.FieldsPerRecord = -1
		rd.LazyQuotes = true
		if ext == ".tsv" {
			rd.Comma = '\t'
		}
		records, err := rd.ReadAll()
		if err != nil {
			return nil
		}
		if len(records) == 0 {
			return nil
		}
		col := map[string]int{}
		first := records[0]
		for i, h := range first {
			h = strings.ToLower(strings.TrimSpace(h))
			switch {
			case h == "title" || h == "subject" || h == "name" || h == "عنوان" || h == "موضوع":
				if _, ok := col["title"]; !ok {
					col["title"] = i
				}
			case h == "problem" || h == "issue" || h == "question" || h == "مشکل" || h == "شرح مشکل" || h == "سوال" || h == "سؤال":
				col["problem"] = i
			case h == "solution" || h == "answer" || h == "content" || h == "body" || h == "text" ||
				h == "description" || h == "detail" || h == "details" ||
				h == "راه حل" || h == "راه‌حل" || h == "پاسخ" || h == "متن" || h == "توضیح" || h == "توضیحات" || h == "شرح" || h == "محتوا":
				if _, ok := col["solution"]; !ok {
					col["solution"] = i
				}
			case h == "category" || h == "topic" || h == "tag" || h == "دسته" || h == "دسته‌بندی" || h == "برچسب":
				col["category"] = i
			}
		}
		body := records
		if _, ok := col["title"]; ok {
			body = records[1:]
			// a header we could not fully map: use the first unmapped column as the body,
			// otherwise join the remaining columns so no content is silently dropped
			if _, ok := col["solution"]; !ok {
				used := map[int]bool{}
				for _, i := range col {
					used[i] = true
				}
				free := []int{}
				for i := range first {
					if !used[i] {
						free = append(free, i)
					}
				}
				if len(free) > 0 {
					col["solution"] = free[0]
					if len(free) > 1 {
						col["_join"] = free[0]
					}
				}
			}
		} else {
			col = map[string]int{"title": 0, "problem": 1, "solution": 2, "category": 3}
			if len(first) == 2 { // title, solution
				col = map[string]int{"title": 0, "solution": 1}
			}
		}
		out := []knowledgeItem{}
		for _, rec := range body {
			get := func(k string) string {
				if i, ok := col[k]; ok && i < len(rec) {
					return strings.TrimSpace(rec[i])
				}
				return ""
			}
			it := knowledgeItem{Title: get("title"), Problem: get("problem"), Solution: get("solution"), Category: get("category")}
			if from, ok := col["_join"]; ok { // append the rest of the row to the body
				rest := []string{}
				for i := from + 1; i < len(rec); i++ {
					if v := strings.TrimSpace(rec[i]); v != "" {
						rest = append(rest, v)
					}
				}
				if len(rest) > 0 {
					it.Solution = strings.TrimSpace(it.Solution + "\n" + strings.Join(rest, "\n"))
				}
			}
			if it.Title != "" && it.Solution != "" {
				out = append(out, it)
			}
		}
		if len(out) == 0 { // the first row was data, not a header: retry positionally
			col = map[string]int{"title": 0, "solution": 1}
			if len(first) >= 3 {
				col = map[string]int{"title": 0, "solution": 2, "category": 1}
			}
			for _, rec := range records {
				get := func(k string) string {
					if i, ok := col[k]; ok && i < len(rec) {
						return strings.TrimSpace(rec[i])
					}
					return ""
				}
				if it := (knowledgeItem{Title: get("title"), Solution: get("solution"), Category: get("category")}); it.Title != "" && it.Solution != "" {
					out = append(out, it)
				}
			}
		}
		return out
	}
	out := []knowledgeItem{}
	for _, block := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		lines := strings.Split(block, "\n")
		title := strings.TrimSpace(strings.TrimLeft(lines[0], "#"))
		if len(lines) < 2 || title == "" {
			continue
		}
		out = append(out, knowledgeItem{Title: title, Solution: strings.TrimSpace(strings.Join(lines[1:], "\n"))})
	}
	if len(out) == 0 { // no blank-line blocks: one title line followed by its body
		lines := []string{}
		for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		if len(lines) >= 2 {
			out = append(out, knowledgeItem{Title: strings.TrimLeft(lines[0], "# "), Solution: strings.Join(lines[1:], "\n")})
		}
	}
	return out
}

// POST /agent/knowledge/upload (multipart: file, category, org_id)
func (s *Server) knowledgeDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	if !u.Is(SA) {
		return ErrForbidden
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var title string
	if err := dbQueryRow(ctx, s.DB, `SELECT title FROM knowledge WHERE id=?/*$1*/ AND deleted_at IS NULL`, id).Scan(&title); err != nil {
		return ErrNotFound
	}
	if _, err := dbExec(ctx, s.DB, `UPDATE knowledge SET active=FALSE, deleted_at=NOW(), deleted_by=?/*$1*/ WHERE id=?/*$2*/`, u.ID, id); err != nil {
		return err
	}
	s.audit(r, u, "agent", "انتقال دانش به سطل زباله", "knowledge", fmt.Sprint(id), title)
	writeJSON(w, 200, H{"ok": true, "detail": "آیتم دانش به سطل زباله منتقل شد."})
	return nil
}

func (s *Server) knowledgeUpload(w http.ResponseWriter, r *http.Request, u *User) error {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		return Bad("فایل خوانده نشد. حداکثر حجم ۸ مگابایت است.")
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return Bad("فایلی انتخاب نشده است.")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 5<<20))
	if err != nil {
		return Bad("خواندن فایل انجام نشد.")
	}
	description := strings.TrimSpace(r.FormValue("description"))
	items := parseKnowledgeFile(hdr.Filename, data)
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	textExt := map[string]bool{".csv": true, ".tsv": true, ".txt": true, ".md": true, ".text": true}
	if !textExt[ext] || len(items) == 0 {
		// PDF/Word/Excel and other binary files are stored as a described knowledge item.
		// The description the admin typed becomes the searchable solution text.
		title := strings.TrimSpace(strings.TrimSuffix(hdr.Filename, ext))
		if title == "" {
			title = "فایل دانش"
		}
		solution := description
		if solution == "" {
			solution = "فایل «" + hdr.Filename + "» در پایگاه دانش ذخیره شد."
		}
		items = []knowledgeItem{{Title: truncate(title, 250), Problem: description, Solution: truncate(solution, 6000), Category: strings.TrimSpace(r.FormValue("category"))}}
	}
	if len(items) == 0 {
		return Bad("محتوایی برای افزودن پیدا نشد. فایل متنی با بلوک‌های جدا شده با خط خالی، یا CSV با ستون‌های title, problem, solution, category بفرستید.")
	}
	if len(items) > 300 {
		items = items[:300]
	}
	org := nzID(u.OrgID)
	if u.Is(SA) {
		org = nil
		if v := strings.TrimSpace(r.FormValue("org_id")); v != "" && v != "0" {
			org = v
		}
	}
	category := strings.TrimSpace(r.FormValue("category"))
	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	created := 0
	for _, it := range items {
		cat := it.Category
		if cat == "" {
			cat = category
		}
		problem := strings.TrimSpace(it.Problem)
		if description != "" {
			if problem == "" {
				problem = description
			} else {
				problem = description + "\n" + problem
			}
		}
		title := truncate(strings.TrimSpace(it.Title), 250)
		solution := truncate(strings.TrimSpace(it.Solution), 6000)
		if title == "" || solution == "" {
			continue
		}
		if _, err := dbExec(ctx, tx, `INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, author_id, search_text)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,'manual',?/*$6*/,?/*$7*/)`, org, title, truncate(problem, 4000), solution, cat, u.ID,
			NormalizeFA(title+" "+cat+" "+problem+" "+solution)); err != nil {
			return err
		}
		created++
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.audit(r, u, "agent", "بارگذاری فایل دانش", "knowledge", hdr.Filename, fmt.Sprintf("%d مورد", created))
	writeJSON(w, 201, H{"created": created, "detail": fmt.Sprintf("%d مورد دانش از فایل «%s» افزوده شد.", created, hdr.Filename)})
	return nil
}
