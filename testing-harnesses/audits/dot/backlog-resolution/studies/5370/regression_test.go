package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type axisCase5370 struct {
	File, Var, Typ, Status, SHA256 string
	Shape                          []int64
	Queries                        []struct {
		Lo, Hi     string
		Start, End int64
	}
}

func TestRawAxisNative5370(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_CDF_ROOT5293")
	data, e := os.ReadFile(filepath.Join(root, "studies/5370/out/oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []axisCase5370
	if e = json.Unmarshal(data, &cases); e != nil {
		t.Fatal(e)
	}
	if len(cases) != 17 {
		t.Fatal("external profiles")
	}
	dir := t.TempDir()
	for _, name := range []string{"sorted.nc", "pydata-xarray-data-air_temperature.nc"} {
		from := filepath.Join("/tmp/zs-cdf5370", name)
		if name != "sorted.nc" {
			from = filepath.Join("/tmp/zs-netcdf5292-originals", name)
		}
		b, e := os.ReadFile(from)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(dir, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	r, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	views := map[string]*ClassicCDFReader{}
	defer func() {
		for _, v := range views {
			v.Close()
		}
	}()
	for _, name := range []string{"sorted.nc", "pydata-xarray-data-air_temperature.nc"} {
		v, e := s.FileTreeOpenClassicCDF(ctx, r.Tree, r.Gen, name, 0)
		if e != nil {
			t.Fatal(e)
		}
		views[name] = v
	}
	ok, refused, checks := 0, 0, 0
	var bytesRead int64
	var weather *CDFRawAxis
	var weatherCase axisCase5370
	for _, c := range cases {
		view := views[c.File]
		if view == nil {
			t.Fatal("source lookup")
		}
		a, e := view.VerifyRawAxis(ctx, c.Var, 0)
		if c.Status != "ok" {
			if e == nil || a != nil {
				t.Fatal("refused", c.Var)
			}
			refused++
			continue
		}
		if e != nil {
			t.Fatal("axis", c.Var, e)
		}
		i := a.Info()
		if i.Digest != c.SHA256 || i.Count != c.Shape[0] || i.Variable != c.Var || i.Commitment != fmt.Sprintf("%x", r.commit) || i.Generation != r.Gen || i.Path != c.File || i.Tree != r.Tree {
			t.Fatalf("axis identity %+v/%+v", i, c)
		}
		if i.Count > 0 {
			if x, e := view.VerifyRawAxis(ctx, c.Var, 1); e == nil && a.width*i.Count > 1 || e != nil && x != nil {
				t.Fatal("axis validation budget", c.Var)
			}
		}
		for _, q := range c.Queries {
			lo, e := hex.DecodeString(q.Lo)
			if e != nil {
				t.Fatal(e)
			}
			hi, e := hex.DecodeString(q.Hi)
			if e != nil {
				t.Fatal(e)
			}
			b, z, read, e := a.Seek(ctx, lo, hi, 0)
			if e != nil || b != q.Start || z != q.End {
				t.Fatalf("%s interval %s %s =%d,%d wanted %d,%d read%d error%v", c.Var, q.Lo, q.Hi, b, z, q.Start, q.End, read, e)
			}
			if read > a.width*int64(2*(bitsFor5370(i.Count)+1)) {
				t.Fatal("binary work bound")
			}
			bytesRead += read
			checks++
		}
		ok++
		if c.Var == "time" {
			weather = a
			weatherCase = c
		}
	}
	if ok != 12 || refused != 5 || checks != 1134 || weather == nil {
		t.Fatal("coverage", ok, refused, checks)
	}
	q := weatherCase.Queries[0]
	lo, _ := hex.DecodeString(q.Lo)
	hi, _ := hex.DecodeString(q.Hi)
	if _, _, _, e := weather.Seek(ctx, hi, lo, 0); e == nil {
		t.Fatal("reversed bounds")
	}
	if _, _, _, e := weather.Seek(ctx, nil, hi, 0); e == nil {
		t.Fatal("wrong width")
	}
	if a, b, read, e := weather.Seek(ctx, lo, hi, 1); e == nil || a != 0 || b != 0 || read != 0 {
		t.Fatal("query budget", a, b, read, e)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, e = views[weatherCase.File].VerifyRawAxis(canceled, "time", 0); e == nil {
		t.Fatal("canceled validation")
	}
	if _, _, _, e = weather.Seek(canceled, lo, hi, 0); e == nil {
		t.Fatal("canceled query")
	}
	if _, e = views[weatherCase.File].VerifyRawAxis(ctx, "nonexistent", 0); e == nil {
		t.Fatal("unknown variable")
	}
	w, e = s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(weatherCase.File); e != nil {
		t.Fatal(e)
	}
	next, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if _, e = s.FileTreeOpenClassicCDF(ctx, r.Tree, next.Gen, weatherCase.File, 0); e == nil {
		t.Fatal("new head missing control")
	}
	if x, y, _, e := weather.Seek(ctx, lo, hi, 0); e != nil || x != q.Start || y != q.End {
		t.Fatal("old pin", e)
	}
	if e = views[weatherCase.File].Close(); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = weather.Seek(ctx, lo, hi, 0); e == nil {
		t.Fatal("closed pin")
	}
	t.Logf("actual %d valid %d refusing profiles, %d exact intervals, %d logical coordinate bytes", ok, refused, checks, bytesRead)
}
func bitsFor5370(n int64) int {
	b := 0
	for n > 0 {
		n >>= 1
		b++
	}
	return b
}
