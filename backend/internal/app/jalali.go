package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Jalali (Shamsi) calendar conversion, jalaali-js algorithm.
var jBreaks = []int{-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635, 2060, 2097, 2192, 2262, 2324, 2394, 2456, 3178}

func idiv(a, b int) int { return a / b }
func imod(a, b int) int { return a - (a/b)*b }

func jalCal(jy int) (leap, gy, march int) {
	gy = jy + 621
	leapJ := -14
	jp := jBreaks[0]
	jump := 0
	for i := 1; i < len(jBreaks); i++ {
		jm := jBreaks[i]
		jump = jm - jp
		if jy < jm {
			break
		}
		leapJ += idiv(jump, 33)*8 + idiv(imod(jump, 33), 4)
		jp = jm
	}
	n := jy - jp
	leapJ += idiv(n, 33)*8 + idiv(imod(n, 33)+3, 4)
	if imod(jump, 33) == 4 && jump-n == 4 {
		leapJ++
	}
	leapG := idiv(gy, 4) - idiv((idiv(gy, 100)+1)*3, 4) - 150
	march = 20 + leapJ - leapG
	if jump-n < 6 {
		n = n - jump + idiv(jump+4, 33)*33
	}
	leap = imod(imod(n+1, 33)-1, 4)
	if leap == -1 {
		leap = 4
	}
	return
}

func g2d(gy, gm, gd int) int {
	d := idiv((gy+idiv(gm-8, 6)+100100)*1461, 4) + idiv(153*imod(gm+9, 12)+2, 5) + gd - 34840408
	return d - idiv(idiv(gy+100100+idiv(gm-8, 6), 100)*3, 4) + 752
}

func d2g(jdn int) (gy, gm, gd int) {
	j := 4*jdn + 139361631
	j = j + idiv(idiv(4*jdn+183187720, 146097)*3, 4)*4 - 3908
	i := idiv(imod(j, 1461), 4)*5 + 308
	gd = idiv(imod(i, 153), 5) + 1
	gm = imod(idiv(i, 153), 12) + 1
	gy = idiv(j, 1461) - 100100 + idiv(8-gm, 6)
	return
}

func j2d(jy, jm, jd int) int {
	_, gy, march := jalCal(jy)
	return g2d(gy, 3, march) + (jm-1)*31 - idiv(jm, 7)*(jm-7) + jd - 1
}

func d2j(jdn int) (jy, jm, jd int) {
	gy, _, _ := d2g(jdn)
	jy = gy - 621
	leap, _, march := jalCal(jy)
	k := jdn - g2d(gy, 3, march)
	if k >= 0 {
		if k <= 185 {
			return jy, 1 + idiv(k, 31), imod(k, 31) + 1
		}
		k -= 186
	} else {
		jy--
		k += 179
		if leap == 1 {
			k++
		}
	}
	return jy, 7 + idiv(k, 30), imod(k, 30) + 1
}

// ToJalali converts a time (in the app time zone) to y, m, d.
func ToJalali(t time.Time) (int, int, int) {
	t = t.In(Loc)
	return d2j(g2d(t.Year(), int(t.Month()), t.Day()))
}

func JDate(t time.Time) string {
	y, m, d := ToJalali(t)
	return fmt.Sprintf("%04d/%02d/%02d", y, m, d)
}

func JDateTime(t time.Time) string {
	t = t.In(Loc)
	return fmt.Sprintf("%s %02d:%02d", JDate(t), t.Hour(), t.Minute())
}

func JalaliMonthLength(jy, jm int) int {
	if jm <= 6 {
		return 31
	}
	if jm <= 11 {
		return 30
	}
	if leap, _, _ := jalCal(jy); leap == 0 {
		return 30
	}
	return 29
}

// FromJalali returns the Gregorian date (midnight, app zone) for a Jalali date.
func FromJalali(jy, jm, jd int) time.Time {
	gy, gm, gd := d2g(j2d(jy, jm, jd))
	return time.Date(gy, time.Month(gm), gd, 0, 0, 0, 0, Loc)
}

// ParseJalali accepts 1405/09/20, ۱۴۰۵-۹-۲۰, 1405.09.20 and also ISO 2026-12-11.
func ParseJalali(s string) (time.Time, error) {
	s = strings.TrimSpace(EnDigits(s))
	if s == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	s = strings.NewReplacer("-", "/", ".", "/").Replace(s)
	p := strings.Split(s, "/")
	if len(p) != 3 {
		return time.Time{}, fmt.Errorf("bad date")
	}
	y, e1 := strconv.Atoi(p[0])
	m, e2 := strconv.Atoi(p[1])
	d, e3 := strconv.Atoi(p[2])
	if e1 != nil || e2 != nil || e3 != nil {
		return time.Time{}, fmt.Errorf("bad date")
	}
	if y > 1700 { // Gregorian ISO
		return time.Date(y, time.Month(m), d, 0, 0, 0, 0, Loc), nil
	}
	if m < 1 || m > 12 || d < 1 || d > JalaliMonthLength(y, m) {
		return time.Time{}, fmt.Errorf("bad date")
	}
	return FromJalali(y, m, d), nil
}

var JMonths = []string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"}

// JMonthLabel e.g. "آذر ۱۴۰۵" key "1405-09"
func JMonthKey(t time.Time) (string, string) {
	y, m, _ := ToJalali(t)
	return fmt.Sprintf("%04d-%02d", y, m), fmt.Sprintf("%s %d", JMonths[m-1], y)
}
