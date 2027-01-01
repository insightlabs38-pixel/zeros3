package main

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

const day5349 int64 = 86400000000

var timeUnits5349 = regexp.MustCompile(`(?i)^\s*([a-z_]+)\s+since\s+([+-]?\d+)-(\d{1,2})-(\d{1,2})(?:[ T](\d{1,2})(?::(\d{1,2})(?::(\d+(?:\.\d*)?))?)?)?\s*(Z|[+-]\d{1,2}(?::?\d{2})?)?\s*$`)

func floor5349(x, d int64) int64 {
	q, r := x/d, x%d
	if r < 0 {
		q--
	}
	return q
}
func divmod5349(x, d int64) (int64, int64) { q := floor5349(x, d); return q, x - q*d }
func canonical5349(s string) string {
	switch strings.ToLower(s) {
	case "gregorian":
		return "standard"
	case "365_day":
		return "noleap"
	case "366_day":
		return "all_leap"
	default:
		return strings.ToLower(s)
	}
}
func historic5349(c string) bool { return c == "standard" || c == "julian" }
func astro5349(y int64, c string) (int64, error) {
	if historic5349(c) {
		if y == 0 {
			return 0, fmt.Errorf("year zero")
		}
		if y < 0 {
			return y + 1, nil
		}
	}
	return y, nil
}
func civil5349(y int64, c string) int64 {
	if historic5349(c) && y <= 0 {
		return y - 1
	}
	return y
}
func leap5349(y int64, c string) bool {
	switch c {
	case "all_leap":
		return true
	case "noleap", "360_day":
		return false
	case "julian":
		return y%4 == 0
	default:
		return y%4 == 0 && (y%100 != 0 || y%400 == 0)
	}
}
func month5349(y, m int64, c string) int64 {
	if c == "360_day" {
		return 30
	}
	a := [12]int64{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	v := a[m-1]
	if m == 2 && leap5349(y, c) {
		v++
	}
	return v
}
func jdn5349(y, m, d int64, jul bool) int64 {
	a := floor5349(14-m, 12)
	yy := y + 4800 - a
	mm := m + 12*a - 3
	v := d + floor5349(153*mm+2, 5) + 365*yy + floor5349(yy, 4)
	if jul {
		return v - 32083
	}
	return v - floor5349(yy, 100) + floor5349(yy, 400) - 32045
}
func fixed5349(c string) int64 {
	switch c {
	case "360_day":
		return 360
	case "noleap":
		return 365
	case "all_leap":
		return 366
	}
	return 0
}
func ordinal5349(y, m, d int64, c string) (int64, error) {
	if y < -1000000000 || y > 1000000000 {
		return 0, fmt.Errorf("civil year bound")
	}
	yy, e := astro5349(y, c)
	if e != nil {
		return 0, e
	}
	actual := c
	if c == "tai" {
		if y < 1958 {
			return 0, fmt.Errorf("TAI epoch")
		}
		actual = "proleptic_gregorian"
	}
	if c == "standard" {
		if y > 1582 || y == 1582 && (m > 10 || m == 10 && d >= 15) {
			actual = "proleptic_gregorian"
		} else if y < 1582 || y == 1582 && (m < 10 || m == 10 && d <= 4) {
			actual = "julian"
		} else {
			return 0, fmt.Errorf("cutover gap")
		}
	}
	if m < 1 || m > 12 || d < 1 || d > month5349(yy, m, actual) {
		return 0, fmt.Errorf("invalid civil date")
	}
	if n := fixed5349(actual); n != 0 {
		v := yy*n + d - 1
		for i := int64(1); i < m; i++ {
			v += month5349(yy, i, actual)
		}
		return v, nil
	}
	if actual != "julian" && actual != "proleptic_gregorian" {
		return 0, fmt.Errorf("calendar")
	}
	return jdn5349(yy, m, d, actual == "julian"), nil
}
func dayToCivil5349(n int64, c string) ([3]int64, error) {
	actual := c
	if c == "standard" {
		actual = "julian"
		if n >= 2299161 {
			actual = "proleptic_gregorian"
		}
	}
	if c == "tai" {
		actual = "proleptic_gregorian"
		if n < jdn5349(1958, 1, 1, false) {
			return [3]int64{}, fmt.Errorf("TAI epoch")
		}
	}
	if lenyear := fixed5349(actual); lenyear != 0 {
		y, day := divmod5349(n, lenyear)
		if y < -1000000000 || y > 1000000000 {
			return [3]int64{}, fmt.Errorf("civil year bound")
		}
		m := int64(1)
		for day >= month5349(y, m, actual) {
			day -= month5349(y, m, actual)
			m++
		}
		return [3]int64{civil5349(y, c), m, day + 1}, nil
	}
	jul := actual == "julian"
	lo, hi := int64(-1000000000), int64(1000000001)
	if n < jdn5349(lo, 1, 1, jul) || n >= jdn5349(hi, 1, 1, jul) {
		return [3]int64{}, fmt.Errorf("civil year bound")
	}
	for lo+1 < hi {
		y := (lo + hi) / 2
		if jdn5349(y, 1, 1, jul) <= n {
			lo = y
		} else {
			hi = y
		}
	}
	day := n - jdn5349(lo, 1, 1, jul)
	m := int64(1)
	for day >= month5349(lo, m, actual) {
		day -= month5349(lo, m, actual)
		m++
	}
	return [3]int64{civil5349(lo, c), m, day + 1}, nil
}

type calendar5349 struct {
	cal    string
	factor int64
	base   *big.Rat
}

func parse5349(units, cal string) (calendar5349, error) {
	c := canonical5349(cal)
	switch c {
	case "standard", "julian", "proleptic_gregorian", "noleap", "all_leap", "360_day", "tai":
	default:
		return calendar5349{}, fmt.Errorf("unsupported calendar")
	}
	m := timeUnits5349.FindStringSubmatch(units)
	if m == nil {
		return calendar5349{}, fmt.Errorf("units")
	}
	unit := strings.TrimSuffix(strings.ToLower(m[1]), "s")
	var factor int64
	switch unit {
	case "day":
		factor = day5349
	case "hour":
		factor = 3600000000
	case "minute":
		factor = 60000000
	case "second":
		factor = 1000000
	case "millisecond":
		factor = 1000
	case "microsecond":
		factor = 1
	case "month":
		if c == "360_day" {
			factor = 30 * day5349
		}
	case "common_year":
		if c == "noleap" {
			factor = 365 * day5349
		}
	}
	if factor == 0 {
		return calendar5349{}, fmt.Errorf("unit")
	}
	var v [5]int64
	for i := range v {
		if m[i+2] == "" {
			continue
		}
		x, e := strconv.ParseInt(m[i+2], 10, 64)
		if e != nil {
			return calendar5349{}, e
		}
		v[i] = x
	}
	if v[3] < 0 || v[3] >= 24 || v[4] < 0 || v[4] >= 60 {
		return calendar5349{}, fmt.Errorf("time")
	}
	sec := new(big.Rat)
	if m[7] != "" {
		if _, ok := sec.SetString(m[7]); !ok || sec.Sign() < 0 || sec.Cmp(new(big.Rat).SetInt64(60)) >= 0 {
			return calendar5349{}, fmt.Errorf("seconds")
		}
	}
	tz := m[8]
	var offset int64
	if tz != "" && strings.ToUpper(tz) != "Z" {
		sign := int64(1)
		if tz[0] == '-' {
			sign = -1
		}
		z := tz[1:]
		a, b := z, "0"
		if i := strings.IndexByte(z, ':'); i >= 0 {
			a, b = z[:i], z[i+1:]
		} else if len(z) > 2 {
			a, b = z[:len(z)-2], z[len(z)-2:]
		}
		hh, e := strconv.ParseInt(a, 10, 64)
		if e != nil {
			return calendar5349{}, e
		}
		mm, e := strconv.ParseInt(b, 10, 64)
		if e != nil || hh > 23 || mm > 59 {
			return calendar5349{}, fmt.Errorf("timezone")
		}
		offset = sign * (hh*60 + mm) * 60000000
		if c == "tai" && offset != 0 {
			return calendar5349{}, fmt.Errorf("TAI timezone")
		}
	}
	day, e := ordinal5349(v[0], v[1], v[2], c)
	if e != nil {
		return calendar5349{}, e
	}
	base := new(big.Rat).SetInt(new(big.Int).Mul(big.NewInt(day), big.NewInt(day5349)))
	base.Add(base, new(big.Rat).SetInt64(v[3]*3600000000+v[4]*60000000-offset))
	base.Add(base, new(big.Rat).Mul(sec, new(big.Rat).SetInt64(1000000)))
	return calendar5349{c, factor, base}, nil
}
func round5349(r *big.Rat) *big.Int {
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(r.Num(), r.Denom(), rem)
	abs := new(big.Int).Abs(rem)
	abs.Lsh(abs, 1)
	cmp := abs.Cmp(r.Denom())
	if cmp > 0 || cmp == 0 && q.Bit(0) == 1 {
		if r.Sign() > 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	return q
}
func (p calendar5349) date(n num5347) ([7]int64, error) {
	rr := n.rat()
	if rr == nil || float5347(n.t) && (math.IsInf(n.f(), 0) || math.IsNaN(n.f())) {
		return [7]int64{}, fmt.Errorf("nonfinite")
	}
	r := new(big.Rat).Add(p.base, new(big.Rat).Mul(rr, new(big.Rat).SetInt64(p.factor)))
	us := round5349(r)
	day, left := new(big.Int), new(big.Int)
	day.DivMod(us, big.NewInt(day5349), left)
	if !day.IsInt64() {
		return [7]int64{}, fmt.Errorf("ordinal overflow")
	}
	ymd, e := dayToCivil5349(day.Int64(), p.cal)
	if e != nil {
		return [7]int64{}, e
	}
	x := left.Int64()
	hh, x := x/3600000000, x%3600000000
	mi, x := x/60000000, x%60000000
	ss, micro := x/1000000, x%1000000
	return [7]int64{ymd[0], ymd[1], ymd[2], hh, mi, ss, micro}, nil
}
