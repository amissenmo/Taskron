package app

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type Col struct {
	Label string
	Width float64
}

// excel writes the one formal RTL template used by every export in the system.
func (s *Server) excel(w http.ResponseWriter, r *http.Request, u *User, title string, cols []Col, rows [][]any, filters H, totals []any, slug string) error {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "گزارش"
	f.SetSheetName("Sheet1", sheet)
	rtl := true
	f.SetSheetView(sheet, 0, &excelize.ViewOptions{RightToLeft: &rtl})
	font := "Vazirmatn"
	last, _ := excelize.ColumnNumberToName(len(cols))
	border := []excelize.Border{{Type: "left", Color: "BFC7D5", Style: 1}, {Type: "right", Color: "BFC7D5", Style: 1},
		{Type: "top", Color: "BFC7D5", Style: 1}, {Type: "bottom", Color: "BFC7D5", Style: 1}}
	st := func(sz float64, bold bool, color, fill, align string) int {
		sty := &excelize.Style{Font: &excelize.Font{Family: font, Size: sz, Bold: bold, Color: color},
			Alignment: &excelize.Alignment{Horizontal: align, Vertical: "center", WrapText: true, ReadingOrder: 2}}
		if fill != "" {
			sty.Fill = excelize.Fill{Type: "pattern", Color: []string{fill}, Pattern: 1}
			sty.Border = border
		}
		id, _ := f.NewStyle(sty)
		return id
	}
	sCompany := st(15, true, "0F2A4A", "", "center")
	sTitle := st(13, true, "1E4E8C", "", "center")
	sInfo := st(10, false, "1F2937", "", "right")
	sHead := st(11, true, "FFFFFF", "1E4E8C", "center")
	sCell := st(10, false, "1F2937", "FFFFFF", "right")
	sZebra := st(10, false, "1F2937", "F3F6FA", "right")
	sNum := st(10, false, "1F2937", "FFFFFF", "center")
	sNumZ := st(10, false, "1F2937", "F3F6FA", "center")
	sTotal := st(10, true, "0F2A4A", "DCE6F2", "center")
	sFoot := st(9, false, "6B7280", "", "right")

	banner := func(row int, text string, style int, h float64) {
		a, b := fmt.Sprintf("A%d", row), fmt.Sprintf("%s%d", last, row)
		f.MergeCell(sheet, a, b)
		f.SetCellValue(sheet, a, text)
		f.SetCellStyle(sheet, a, b, style)
		if h > 0 {
			f.SetRowHeight(sheet, row, h)
		}
	}
	now := time.Now()
	banner(1, s.Cfg.CompanyName, sCompany, 26)
	banner(2, title, sTitle, 22)
	banner(3, fmt.Sprintf("تهیه‌کننده: %s (%s)    |    تاریخ تهیه: %s", u.FullName, RoleLabels[u.Role], JDateTime(now)), sInfo, 18)
	hr := 5
	for i, c := range cols {
		cell, _ := excelize.CoordinatesToCellName(i+1, hr)
		f.SetCellValue(sheet, cell, c.Label)
		name, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, name, name, c.Width)
	}
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", hr), fmt.Sprintf("%s%d", last, hr), sHead)
	f.SetRowHeight(sheet, hr, 24)
	row := hr
	for i, data := range rows {
		row = hr + 1 + i
		for j, v := range data {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			if v == nil {
				v = "—"
			}
			f.SetCellValue(sheet, cell, v)
			zebra := i%2 == 1
			style := sCell
			switch v.(type) {
			case int, int32, int64, float64:
				style = sNum
				if zebra {
					style = sNumZ
				}
			default:
				if zebra {
					style = sZebra
				}
			}
			f.SetCellStyle(sheet, cell, cell, style)
		}
	}
	if totals != nil {
		row++
		for j, v := range totals {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellValue(sheet, cell, v)
			f.SetCellStyle(sheet, cell, cell, sTotal)
		}
	}
	f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: hr, TopLeftCell: fmt.Sprintf("A%d", hr+1), ActivePane: "bottomLeft"})
	f.AutoFilter(sheet, fmt.Sprintf("A%d:%s%d", hr, last, max(row, hr)), nil)
	banner(row+2, "این گزارش به‌صورت سیستمی تولید شده است.", sFoot, 0)
	orient := "landscape"
	fit := true
	f.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orient, FitToWidth: intPtr(1)})
	f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit})
	f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$%d:$%d", sheet, hr, hr), Scope: sheet})

	meta := "مشخصات گزارش"
	f.NewSheet(meta)
	f.SetSheetView(meta, 0, &excelize.ViewOptions{RightToLeft: &rtl})
	f.SetColWidth(meta, "A", "A", 24)
	f.SetColWidth(meta, "B", "B", 50)
	info := [][2]any{{"عنوان گزارش", title}, {"تهیه‌کننده", u.FullName}, {"نقش", RoleLabels[u.Role]}, {"زمان تهیه", JDateTime(now)}, {"تعداد ردیف", len(rows)}}
	keys := make([]string, 0, len(filters))
	for k, v := range filters {
		if fmt.Sprint(v) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		info = append(info, [2]any{k, filters[k]})
	}
	sb, sn := st(10, true, "0F2A4A", "", "right"), st(10, false, "1F2937", "", "right")
	for i, kv := range info {
		f.SetCellValue(meta, fmt.Sprintf("A%d", i+1), kv[0])
		f.SetCellValue(meta, fmt.Sprintf("B%d", i+1), kv[1])
		f.SetCellStyle(meta, fmt.Sprintf("A%d", i+1), fmt.Sprintf("A%d", i+1), sb)
		f.SetCellStyle(meta, fmt.Sprintf("B%d", i+1), fmt.Sprintf("B%d", i+1), sn)
	}
	f.SetActiveSheet(0)

	stamp := strings.NewReplacer("/", "-", " ", "_", ":", "").Replace(JDateTime(now))
	name := fmt.Sprintf("%s_%s.xlsx", slug, stamp)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, name, url.PathEscape(name)))
	s.audit(r, u, "export", "خروجی اکسل", "export", slug, fmt.Sprintf("%s (%d ردیف)", title, len(rows)))
	return f.Write(w)
}

func intPtr(i int) *int { return &i }
