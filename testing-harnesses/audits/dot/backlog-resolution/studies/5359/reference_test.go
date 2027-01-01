package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type query5359 struct {
	Lo, Hi     []int64
	Rows       int
	First, End *int
}
type seekOracle5359 struct {
	File, Var, Status string
	N                 int
	QueryCases        []query5359 `json:"query_cases"`
}
type read5359 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (r *read5359) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}

type arm5359 struct {
	Mode                    string
	Calls, Bytes, ElapsedNS int64
	Queries                 int
	MemoryEstimate          int
}

func compare5359(a, b [7]int64) int {
	for i, v := range a {
		if v < b[i] {
			return -1
		}
		if v > b[i] {
			return 1
		}
	}
	return 0
}
func TestNativeCalendarSeek5359(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(root, "studies/5358/out/seek.json"))
	if e != nil {
		t.Fatal(e)
	}
	var o []seekOracle5359
	if e = json.Unmarshal(b, &o); e != nil {
		t.Fatal(e)
	}
	var want seekOracle5359
	for _, r := range o {
		if r.File == "pydata-xarray-data-air_temperature.nc" && r.Var == "time" {
			want = r
			break
		}
	}
	if want.N != 2920 || len(want.QueryCases) != 100 || want.Status != "verified-monotonic" {
		t.Fatal("oracle")
	}
	raw, e := os.ReadFile("/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc")
	if e != nil {
		t.Fatal(e)
	}
	dir, db := t.TempDir(), t.TempDir()
	if e = os.WriteFile(filepath.Join(dir, "air.nc"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rr, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(rr.Tree, rr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(dir, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	rr, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	ctx := context.Background()
	r, e := s.FileTreeOpenClassicCDF(ctx, rr.Tree, rr.Gen, "air.nc", 0)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	info := r.Info()
	var v CDFVariable
	found := false
	for _, x := range info.Metadata.Variables {
		if x.Name == "time" {
			v = x
			found = true
			break
		}
	}
	if !found || len(v.Shape) != 1 || v.Shape[0] != int64(want.N) {
		t.Fatal("native time geometry")
	}
	units, cal := "", "standard"
	for _, a := range v.Attrs {
		if a.Name == "units" {
			units = string(a.Raw)
		}
		if a.Name == "calendar" {
			cal = string(a.Raw)
		}
	}
	plan, e := parse5349(units, cal)
	if e != nil {
		t.Fatal(e)
	}
	width := size5347(v.Type)
	source := &read5359{r: r.file}
	all := make([][7]int64, 0, want.N)
	h := sha256.New()
	start := time.Now()
	if e = CDFReadWindow(ctx, source, info.FileBytes, info.Metadata.Version, v, []int64{0}, []int64{int64(want.N)}, 0, func(b []byte) error {
		h.Write(b)
		for off := 0; off < len(b); off += width {
			label, e := plan.date(read5347(v.Type, b[off:]))
			if e != nil {
				return e
			}
			if len(all) > 0 && compare5359(all[len(all)-1], label) > 0 {
				return fmt.Errorf("not monotone")
			}
			all = append(all, label)
		}
		return nil
	}); e != nil || len(all) != want.N {
		t.Fatal("verified native monotonicity", e)
	}
	validation := arm5359{"validation", source.calls, source.bytes, time.Since(start).Nanoseconds(), 0, len(all) * 7 * 8}
	binding := info.TreeCommitment
	digest := fmt.Sprintf("%x", h.Sum(nil))
	if binding != fmt.Sprintf("%x", rr.commit) {
		t.Fatal("root binding")
	}
	const page = 128
	var maxima [][7]int64
	for i := 0; i < len(all); i += page {
		maxima = append(maxima, all[min(i+page, len(all))-1])
	}
	var results = []arm5359{validation}
	for _, mode := range []string{"scan", "point", "page", "cache"} {
		source.calls, source.bytes = 0, 0
		start := time.Now()
		for _, q := range want.QueryCases {
			if len(q.Lo) != 7 || len(q.Hi) != 7 {
				t.Fatal("oracle bounds")
			}
			lo, hi := [7]int64(q.Lo), [7]int64(q.Hi)
			search := func(x [7]int64, right bool) (int, error) {
				pred := func(a [7]int64) bool { c := compare5359(a, x); return c > 0 || !right && c == 0 }
				switch mode {
				case "cache":
					return sort.Search(len(all), func(i int) bool { return pred(all[i]) }), nil
				case "point":
					l, h := 0, len(all)
					for l < h {
						mid := (l + h) / 2
						b, e := ReadCDFPoint(source, info.FileBytes, info.Metadata.Version, v, []int64{int64(mid)})
						if e != nil {
							return 0, e
						}
						d, e := plan.date(read5347(v.Type, b))
						if e != nil {
							return 0, e
						}
						if pred(d) {
							h = mid
						} else {
							l = mid + 1
						}
					}
					return l, nil
				case "page":
					p := sort.Search(len(maxima), func(i int) bool { return pred(maxima[i]) })
					if p == len(maxima) {
						return len(all), nil
					}
					from, to := p*page, min((p+1)*page, len(all))
					var labels [][7]int64
					if e := CDFReadWindow(ctx, source, info.FileBytes, info.Metadata.Version, v, []int64{int64(from)}, []int64{int64(to)}, 0, func(b []byte) error {
						for off := 0; off < len(b); off += width {
							a, e := plan.date(read5347(v.Type, b[off:]))
							if e != nil {
								return e
							}
							labels = append(labels, a)
						}
						return nil
					}); e != nil {
						return 0, e
					}
					return from + sort.Search(len(labels), func(i int) bool { return pred(labels[i]) }), nil

				}
				return 0, fmt.Errorf("mode")
			}
			var l, h int
			if mode == "scan" {
				l, h = -1, -1
				n := 0
				if e := CDFReadWindow(ctx, source, info.FileBytes, info.Metadata.Version, v, []int64{0}, []int64{int64(len(all))}, 0, func(b []byte) error {
					for off := 0; off < len(b); off += width {
						a, e := plan.date(read5347(v.Type, b[off:]))
						if e != nil {
							return e
						}
						if l < 0 && compare5359(a, lo) >= 0 {
							l = n
						}
						if h < 0 && compare5359(a, hi) > 0 {
							h = n
						}
						n++
					}
					return nil
				}); e != nil {
					t.Fatal(e)
				}
				if l < 0 {
					l = n
				}
				if h < 0 {
					h = n
				}
			} else {
				var e error
				l, e = search(lo, false)
				if e != nil {
					t.Fatal(e)
				}
				h, e = search(hi, true)
				if e != nil {
					t.Fatal(e)
				}
			}

			if h-l != q.Rows || q.Rows > 0 && (q.First == nil || q.End == nil || l != *q.First || h != *q.End) {
				t.Fatal("range identity", mode, l, h, q)
			}
		}
		mem := 0
		if mode == "cache" {
			mem = len(all) * 7 * 8
		}
		if mode == "page" {
			mem = len(maxima)*7*8 + page*7*8
		}
		q := arm5359{mode, source.calls, source.bytes, time.Since(start).Nanoseconds(), len(want.QueryCases), mem}
		results = append(results, q)
		t.Logf("%s calls%d bytes%d elapsed%s memory%d", mode, q.Calls, q.Bytes, time.Duration(q.ElapsedNS), mem)
	}
	// Compare source binding after current head removes file; old pinned data still exact.
	w, e = s.FileTreeOpen(rr.Tree, rr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove("air.nc"); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if fmt.Sprintf("%x", head.commit) == binding {
		t.Fatal("stale root binding")
	}
	if q, e := s.FileTreeOpenClassicCDF(ctx, head.Tree, head.Gen, "air.nc", 0); e == nil {
		q.Close()
		t.Fatal("new missing path")
	}
	var again bytes.Buffer
	if e = r.ReadWindow(ctx, "time", []int64{0}, []int64{int64(want.N)}, 0, func(b []byte) error { again.Write(b); return nil }); e != nil || fmt.Sprintf("%x", sha256.Sum256(again.Bytes())) != digest {
		t.Fatal("old pin", e)
	}
	b, e = json.MarshalIndent(results, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "studies/5359/out/native-seek.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
