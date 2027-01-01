package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type utcCase5355 struct {
	Tick     int64 `json:"tick_us"`
	UTC, TAI []int64
}
type utcOracle5355 struct {
	TableSHA     string `json:"table_sha256"`
	Expiry, AsOf string
	Cases        []utcCase5355 `json:"authority_cases"`
}

func equal5355(a [7]int64, b []int64) bool {
	if len(b) != 7 {
		return false
	}
	for i, x := range a {
		if x != b[i] {
			return false
		}
	}
	return true
}
func TestNativeUTCReference5355(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	raw, e := os.ReadFile(filepath.Join(root, "studies/5351/out/leap-second.dat"))
	if e != nil {
		t.Fatal(e)
	}
	table, e := parseLeap5355(raw, [3]int64{2027, 1, 1})
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "studies/5351/out/utc-oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var o utcOracle5355
	if e = json.Unmarshal(b, &o); e != nil || len(o.Cases) != 270 || o.TableSHA != fmt.Sprintf("%x", table.digest) {
		t.Fatal("table oracle", e)
	}
	for _, c := range o.Cases {
		if u, e := table.utcDate(c.Tick); e != nil || !equal5355(u, c.UTC) {
			t.Fatal("UTC boundary", c.Tick, u, c.UTC, e)
		}
		if v, e := table.taiDate(c.Tick); e != nil || !equal5355(v, c.TAI) {
			t.Fatal("TAI", c.Tick, v, c.TAI, e)
		}
		d, e := ordinal5349(c.UTC[0], c.UTC[1], c.UTC[2], "proleptic_gregorian")
		if e != nil {
			t.Fatal(e)
		}
		if tick, e := table.utcTick(d, c.UTC[3], c.UTC[4], c.UTC[5], c.UTC[6]); e != nil || tick != c.Tick {
			t.Fatal("UTC inverse", e, tick, c.Tick)
		}
	}
	// Synthetic negative leap only, known authority remains untouched.
	negative := table
	negative.rows = append(append([]leap5355(nil), table.rows...), leap5355{jdn5349(2020, 1, 1, false), 36})
	bnd := negative.boundary(len(negative.rows) - 1)
	if v, e := negative.utcDate(bnd - 1000000); e != nil || v != [7]int64{2019, 12, 31, 23, 59, 58, 0} {
		t.Fatal("negative pre", v, e)
	}
	if v, e := negative.utcDate(bnd); e != nil || v != [7]int64{2020, 1, 1, 0, 0, 0, 0} {
		t.Fatal("negative post", v, e)
	}
	if _, e = negative.utcTick(jdn5349(2019, 12, 31, false), 23, 59, 59, 0); e == nil {
		t.Fatal("removed second")
	}
	for _, bad := range []struct{ d, h, m, s int64 }{{jdn5349(1971, 12, 31, false), 23, 59, 59}, {jdn5349(2016, 12, 30, false), 23, 59, 60}, {jdn5349(2016, 12, 31, false), 12, 0, 60}, {jdn5349(2027, 1, 1, false), 0, 0, 0}} {
		if _, e = table.utcTick(bad.d, bad.h, bad.m, bad.s, 0); e == nil {
			t.Fatal("invalid admitted", bad)
		}
	}
	if _, e = parseUTC5355("seconds since 2016-12-31 23:59:58 +01:00", table); e == nil {
		t.Fatal("nonzero timezone")
	}
	f, e := os.Open("/tmp/zs-time5348/calendar-controls.nc")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	m, e := ParseClassicCDF(f, st.Size(), 32<<20)
	if e != nil {
		t.Fatal(e)
	}
	var v CDFVariable
	found := false
	for _, x := range m.Variables {
		if x.Name == "utc_held" {
			v = x
			found = true
			break
		}
	}
	if !found {
		t.Fatal("actual native UTC variable")
	}
	units := ""
	for _, a := range v.Attrs {
		if a.Name == "units" && a.Type == 2 {
			units = string(a.Raw)
		}
	}
	plan, e := parseUTC5355(units, table)
	if e != nil {
		t.Fatal(e)
	}
	known := [][7]int64{{2016, 12, 31, 23, 59, 58, 0}, {2016, 12, 31, 23, 59, 59, 0}, {2016, 12, 31, 23, 59, 60, 0}, {2017, 1, 1, 0, 0, 0, 0}, {2017, 1, 1, 0, 0, 1, 0}, {2016, 12, 31, 23, 59, 57, 0}, {2017, 1, 1, 23, 59, 57, 0}}
	for i, w := range known {
		raw, e := ReadCDFPoint(f, st.Size(), m.Version, v, []int64{int64(i)})
		if e != nil {
			t.Fatal(e)
		}
		got, e := plan.date(read5347(v.Type, raw))
		if e != nil || got != w {
			t.Fatal("native coordinate", i, got, w, e)
		}
	}
	t.Logf("actual authority 270 ERFA exact UTC/TAI/inverse, seven native CDF coordinate values, negative synthetic and invalid coverage exact")
}
