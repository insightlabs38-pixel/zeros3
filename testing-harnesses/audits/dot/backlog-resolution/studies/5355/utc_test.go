package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"
)

type leap5355 struct{ day, offset int64 }
type utcTable5355 struct {
	rows                    []leap5355
	expiry, coverage, epoch int64
	digest                  [32]byte
}

func parseLeap5355(raw []byte, asof [3]int64) (utcTable5355, error) {
	epoch := jdn5349(1972, 1, 1, false)
	t := utcTable5355{epoch: epoch, digest: sha256.Sum256(raw)}
	as, e := ordinal5349(asof[0], asof[1], asof[2], "proleptic_gregorian")
	if e != nil {
		return t, e
	}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if x, ok := strings.CutPrefix(line, "#  File expires on "); ok {
				d, e := time.Parse("2 January 2006", strings.TrimSpace(x))
				if e != nil {
					return t, e
				}
				if t.expiry != 0 {
					return t, fmt.Errorf("multiple expiry")
				}
				t.expiry = jdn5349(int64(d.Year()), int64(d.Month()), int64(d.Day()), false)
			}
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 5 {
			return t, fmt.Errorf("table row")
		}
		a, e := strconv.ParseFloat(fields[0], 64)
		if e != nil || a != float64(int64(a)) {
			return t, fmt.Errorf("MJD")
		}
		d, e := strconv.ParseInt(fields[1], 10, 64)
		if e != nil {
			return t, e
		}
		m, e := strconv.ParseInt(fields[2], 10, 64)
		if e != nil {
			return t, e
		}
		y, e := strconv.ParseInt(fields[3], 10, 64)
		if e != nil {
			return t, e
		}
		off, e := strconv.ParseInt(fields[4], 10, 64)
		if e != nil {
			return t, e
		}
		day, e := ordinal5349(y, m, d, "proleptic_gregorian")
		if e != nil || day-jdn5349(1858, 11, 17, false) != int64(a) {
			return t, fmt.Errorf("authority date/MJD")
		}
		if len(t.rows) == 0 {
			if day != epoch || off != 10 {
				return t, fmt.Errorf("authority epoch")
			}
		} else {
			p := t.rows[len(t.rows)-1]
			if day <= p.day || off != p.offset+1 && off != p.offset-1 {
				return t, fmt.Errorf("authority step")
			}
		}
		t.rows = append(t.rows, leap5355{day, off})
	}
	if e := sc.Err(); e != nil {
		return t, e
	}
	if len(t.rows) == 0 || t.expiry <= t.rows[len(t.rows)-1].day || as <= epoch {
		return t, fmt.Errorf("authority coverage")
	}
	t.coverage = min(t.expiry, as)
	return t, nil
}
func (t utcTable5355) boundary(i int) int64 {
	return (t.rows[i].day-t.epoch)*day5349 + (t.rows[i].offset-10)*1000000
}
func (t utcTable5355) utcTick(day, h, m, s, micro int64) (int64, error) {
	if day < t.epoch || day >= t.coverage || h < 0 || h > 23 || m < 0 || m > 59 || micro < 0 || micro >= 1000000 {
		return 0, fmt.Errorf("UTC coverage or time")
	}
	i := sort.Search(len(t.rows), func(i int) bool { return t.rows[i].day > day }) - 1
	if i < 0 {
		return 0, fmt.Errorf("epoch")
	}
	step := int64(0)
	if i+1 < len(t.rows) && t.rows[i+1].day == day+1 {
		step = t.rows[i+1].offset - t.rows[i].offset
	}
	base := (day-t.epoch)*day5349 + (t.rows[i].offset-10)*1000000
	if s == 60 {
		if h != 23 || m != 59 || step != 1 {
			return 0, fmt.Errorf("invalid leap second")
		}
		return base + day5349 + micro, nil
	}
	if s < 0 || s > 59 || step == -1 && h == 23 && m == 59 && s == 59 {
		return 0, fmt.Errorf("invalid UTC second")
	}
	return base + (h*3600+m*60+s)*1000000 + micro, nil
}
func (t utcTable5355) utcDate(tick int64) ([7]int64, error) {
	i := sort.Search(len(t.rows), func(i int) bool { return t.boundary(i) > tick }) - 1
	if i < 0 {
		return [7]int64{}, fmt.Errorf("UTC epoch")
	}
	if i+1 < len(t.rows) && t.rows[i+1].offset-t.rows[i].offset == 1 && tick >= t.boundary(i+1)-1000000 {
		day := t.rows[i+1].day - 1
		if day >= t.coverage {
			return [7]int64{}, fmt.Errorf("UTC coverage")
		}
		y, e := dayToCivil5349(day, "proleptic_gregorian")
		return [7]int64{y[0], y[1], y[2], 23, 59, 60, tick - (t.boundary(i+1) - 1000000)}, e
	}
	day, x := divmod5349(tick-(t.rows[i].offset-10)*1000000, day5349)
	day += t.epoch
	if day >= t.coverage || day < t.epoch {
		return [7]int64{}, fmt.Errorf("UTC coverage")
	}
	y, e := dayToCivil5349(day, "proleptic_gregorian")
	if e != nil {
		return [7]int64{}, e
	}
	h, x := x/3600000000, x%3600000000
	m, x := x/60000000, x%60000000
	s, micro := x/1000000, x%1000000
	return [7]int64{y[0], y[1], y[2], h, m, s, micro}, nil
}
func (t utcTable5355) taiDate(tick int64) ([7]int64, error) {
	if _, e := t.utcDate(tick); e != nil {
		return [7]int64{}, e
	}
	day, x := divmod5349(tick+10000000, day5349)
	y, e := dayToCivil5349(day+t.epoch, "tai")
	if e != nil {
		return [7]int64{}, e
	}
	h, x := x/3600000000, x%3600000000
	m, x := x/60000000, x%60000000
	s, micro := x/1000000, x%1000000
	return [7]int64{y[0], y[1], y[2], h, m, s, micro}, nil
}

type utcPlan5355 struct {
	t      utcTable5355
	base   *big.Rat
	factor int64
}

func parseUTC5355(units string, t utcTable5355) (utcPlan5355, error) {
	m := timeUnits5349.FindStringSubmatch(units)
	if m == nil {
		return utcPlan5355{}, fmt.Errorf("units")
	}
	var factor int64
	switch strings.TrimSuffix(strings.ToLower(m[1]), "s") {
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
	}
	if factor == 0 {
		return utcPlan5355{}, fmt.Errorf("unit")
	}
	tz := m[8]
	if tz != "" && strings.ToUpper(tz) != "Z" {
		z := strings.ReplaceAll(strings.TrimPrefix(strings.TrimPrefix(tz, "+"), "-"), ":", "")
		if strings.Trim(z, "0") != "" {
			return utcPlan5355{}, fmt.Errorf("UTC timezone")
		}
	}
	var v [5]int64
	for i := range v {
		if m[i+2] == "" {
			continue
		}
		a, e := strconv.ParseInt(m[i+2], 10, 64)
		if e != nil {
			return utcPlan5355{}, e
		}
		v[i] = a
	}
	sec := new(big.Rat)
	if m[7] != "" {
		if _, ok := sec.SetString(m[7]); !ok || sec.Sign() < 0 || sec.Cmp(new(big.Rat).SetInt64(61)) >= 0 {
			return utcPlan5355{}, fmt.Errorf("second")
		}
	}
	whole := new(big.Int).Quo(sec.Num(), sec.Denom())
	day, e := ordinal5349(v[0], v[1], v[2], "proleptic_gregorian")
	if e != nil {
		return utcPlan5355{}, e
	}
	tick, e := t.utcTick(day, v[3], v[4], whole.Int64(), 0)
	if e != nil {
		return utcPlan5355{}, e
	}
	frac := new(big.Rat).Sub(sec, new(big.Rat).SetInt(whole))
	base := new(big.Rat).Add(new(big.Rat).SetInt64(tick), new(big.Rat).Mul(frac, new(big.Rat).SetInt64(1000000)))
	return utcPlan5355{t, base, factor}, nil
}
func (p utcPlan5355) date(n num5347) ([7]int64, error) {
	r := n.rat()
	if r == nil {
		return [7]int64{}, fmt.Errorf("nonfinite")
	}
	tick := round5349(new(big.Rat).Add(p.base, new(big.Rat).Mul(r, new(big.Rat).SetInt64(p.factor))))
	if !tick.IsInt64() {
		return [7]int64{}, fmt.Errorf("tick overflow")
	}
	return p.t.utcDate(tick.Int64())
}
