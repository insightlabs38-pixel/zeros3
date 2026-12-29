package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type pqPageRead3643 struct {
	off int64
	n   int
}
type pqPageReader3643 struct {
	b           []byte
	calls       []pqPageRead3643
	fail, short int
}

var pqPageFault3643 = errors.New("controlled header read/callback failure")

func (r *pqPageReader3643) ReadAt(p []byte, off int64) (int, error) {
	r.calls = append(r.calls, pqPageRead3643{off, len(p)})
	if len(r.calls) == r.fail {
		return 0, pqPageFault3643
	}
	if len(r.calls) == r.short && len(p) > 0 {
		n, _ := bytes.NewReader(r.b).ReadAt(p[:len(p)-1], off)
		return n, nil
	}
	return bytes.NewReader(r.b).ReadAt(p, off)
}

type pqPageWitness3643 struct {
	page repPQPage
	sha  [32]byte
}

func TestBacklogNativeParquetPageScratch3643(t *testing.T) {
	for _, m := range []string{"/tmp/zs-resume/studies/3639/out/producers.json", "/tmp/zs-resume/studies/3640/out/medium.json", "/tmp/zs-resume/studies/3640/out/holdouts.json", "/tmp/zs-resume/studies/3643/out/long.json"} {
		b, e := os.ReadFile(m)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct {
			Name, Path, SHA                   string
			Physical, Footer, Rowgroups, Cols int
		}
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		for _, p := range rows {
			t.Run(p.Name, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				raw, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("actual source mismatch")
				}
				f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
				native := e == nil
				if !native {
					t.Logf("existing native limit retained: %v; generic header reference", e)
					f, e = repPQOpen(bytes.NewReader(raw), int64(len(raw)), repPQLimits{})
				}
				must(e)
				walk := func(reuse bool, r *pqPageReader3643, failCB int) ([]pqPageWitness3643, error) {
					var out []pqPageWitness3643
					var scratch []byte
					for gi := range f.RowGroups {
						for ci := range f.RowGroups[gi].Chunks {
							c := &f.RowGroups[gi].Chunks[ci]
							fn := func(p *repPQPage, h []byte) error {
								out = append(out, pqPageWitness3643{*p, sha256.Sum256(h)})
								if len(out) == failCB {
									return pqPageFault3643
								}
								return nil
							}
							var e error
							if reuse {
								e = f.pagesScratch(r, c, fn, &scratch)
							} else {
								e = f.stockPages3643(r, c, fn)
							}
							if e != nil {
								return out, e
							}
						}
					}
					return out, nil
				}
				compare := func(fail, short, callback int) (int, int, int) {
					a, b := &pqPageReader3643{b: raw, fail: fail, short: short}, &pqPageReader3643{b: raw, fail: fail, short: short}
					x, e := walk(false, a, callback)
					y, g := walk(true, b, callback)
					if fmt.Sprint(e) != fmt.Sprint(g) || !reflect.DeepEqual(a.calls, b.calls) || !reflect.DeepEqual(x, y) {
						t.Fatal("read/callback/parsed header trace changed")
					}
					long, maxHeader := 0, 0
					for _, v := range x {
						if v.page.HdrLen > 512 {
							long++
						}
						maxHeader = max(maxHeader, v.page.HdrLen)
					}
					return len(x), long, maxHeader
				}
				n, long, maxHdr := compare(0, 0, 0)
				if n == 0 {
					t.Fatal("no pages")
				}
				if p.Cols == 1 && long == 0 {
					t.Fatal("actual long-header fixture missed")
				}
				for _, j := range []int{1, min(5, n), min(15, n)} {
					compare(j, 0, 0)
					compare(0, j, 0)
					compare(0, 0, j)
				}
				// Public separate calls retain their independent backing; only the explicit
				// internal scratch callback can be reused across chunks.
				if len(f.RowGroups) > 1 {
					var kept []byte
					must(f.Pages(bytes.NewReader(raw), &f.RowGroups[0].Chunks[0], func(_ *repPQPage, h []byte) error { kept = h; return nil }))
					saved := bytes.Clone(kept)
					must(f.Pages(bytes.NewReader(raw), &f.RowGroups[1].Chunks[0], func(_ *repPQPage, _ []byte) error { return nil }))
					if !bytes.Equal(kept, saved) {
						t.Fatal("public Pages callback lifetime shortened")
					}
				}
				bench := func(reuse bool) (time.Duration, uint64) {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					var scratch []byte
					reader := bytes.NewReader(raw)
					pages := 0
					sum := int64(0)
					fn := func(p *repPQPage, h []byte) error { pages++; sum += int64(p.Uncomp) + int64(len(h)); return nil }
					for gi := range f.RowGroups {
						for ci := range f.RowGroups[gi].Chunks {
							c := &f.RowGroups[gi].Chunks[ci]
							if reuse {
								must(f.pagesScratch(reader, c, fn, &scratch))
							} else {
								must(f.stockPages3643(reader, c, fn))
							}
						}
					}
					elapsed := time.Since(st)
					runtime.ReadMemStats(&b)
					if pages != n || sum <= 0 {
						t.Fatal("benchmark trace")
					}
					return elapsed, b.TotalAlloc - a.TotalAlloc
				}
				var ot, nt time.Duration
				var oa, na uint64
				for i := 0; i < 3; i++ {
					for _, reuse := range []bool{i%2 != 0, i%2 == 0} {
						x, y := bench(reuse)
						if reuse {
							nt += x
							na += y
						} else {
							ot += x
							oa += y
						}
					}
				}
				t.Logf("actual pages=%d long_headers=%d max_header=%d mean stock/new wall=%s/%s allocated=%d/%d", n, long, maxHdr, ot/3, nt/3, oa/3, na/3)
				if native && p.Name == "snappy.parquet" && nativeScratch3643 != nil {
					nativeScratch3643(t, raw)
				}
			})
		}
	}
}

var nativeScratch3643 func(*testing.T, []byte)
