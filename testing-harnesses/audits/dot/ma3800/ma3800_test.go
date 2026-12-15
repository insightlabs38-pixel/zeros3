package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

var ma3800Reuse bool
var ma3800ReadFailure = errors.New("MA3800 controlled read failure")

type ma3800Body struct {
	body          *bytes.Reader
	calls, failAt int
	demand        int64
	trace         uint64
}

func (b *ma3800Body) ReadAt(p []byte, off int64) (int, error) {
	b.calls++
	b.demand += int64(len(p))
	b.trace = (b.trace ^ (uint64(off) << 1)) * 1099511628211
	b.trace = (b.trace ^ uint64(len(p))) * 1099511628211
	if b.failAt == b.calls {
		return 0, ma3800ReadFailure
	}
	return b.body.ReadAt(p, off)
}

type ma3800ExactWriter struct {
	want            []byte
	written, writes int
}

func (w *ma3800ExactWriter) Write(p []byte) (int, error) {
	if len(p) > len(w.want)-w.written || !bytes.Equal(w.want[w.written:w.written+len(p)], p) {
		return 0, fmt.Errorf("output differs at %d", w.written)
	}
	w.written += len(p)
	w.writes++
	return len(p), nil
}

type ma3800Work struct {
	calls, writes, written int
	demand                 int64
	trace                  uint64
}

func TestMA3800ExeReplayScratch(t *testing.T) {
	compiler, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "compile"))
	mustOK(t, err)
	pe := b9GoBinaries(t)["windows"][0]
	for _, f := range []struct {
		name string
		raw  []byte
	}{{"compiler", compiler}, {"windows", pe}} {
		t.Run(f.name, func(t *testing.T) {
			im, e := exeParse(f.raw)
			mustOK(t, e)
			canon := bytes.Clone(f.raw)
			tab, e := exeNormalize(canon, im)
			mustOK(t, e)
			packed, e := exeParseTables(tab.marshal(), int64(len(canon)))
			mustOK(t, e)
			packed.hashes, packed.units, e = exeParseUnits(exeUnitTable(im.units))
			mustOK(t, e)
			body := bytes.NewReader(canon)
			read := func(off, n int64, reuse bool, fail int) (ma3800Work, error) {
				r := ma3800Body{body: body, failAt: fail}
				w := ma3800ExactWriter{want: f.raw[off : off+n]}
				e := ma3800ReadRange(packed, &r, off, n, &w, reuse)
				if e == nil && w.written != len(w.want) {
					e = io.ErrUnexpectedEOF
				}
				return ma3800Work{r.calls, w.writes, w.written, r.demand, r.trace}, e
			}
			size := int64(len(f.raw))
			a, e := read(0, size, false, 2)
			if !errors.Is(e, ma3800ReadFailure) {
				t.Fatalf("fixture didn't hit controlled failure: %v", e)
			}
			b, e := read(0, size, true, 2)
			if !errors.Is(e, ma3800ReadFailure) || a != b {
				t.Fatalf("read failure/progress changed: %v %v %v", a, b, e)
			}
			for _, shape := range []string{"whole", "wide-late", "sparse"} {
				var spans [][2]int64
				switch shape {
				case "whole":
					spans = append(spans, [2]int64{0, size})
				case "wide-late":
					spans = append(spans, [2]int64{size / 3, min(4<<20, size-size/3)})
				default:
					for i := range 40 {
						spans = append(spans, [2]int64{(int64(i) * 742901) % (size - 4096), 4096})
					}
				}
				expected := make([]ma3800Work, len(spans))
				for i, s := range spans {
					tr, e := read(s[0], s[1], false, 0)
					mustOK(t, e)
					expected[i] = tr
					got, e := read(s[0], s[1], true, 0)
					mustOK(t, e)
					if got != tr {
						t.Fatalf("%s read/write geometry: %v != %v", shape, got, tr)
					}
				}
				if testRace {
					var wg sync.WaitGroup
					for _, s := range spans {
						wg.Add(1)
						go func() {
							defer wg.Done()
							if _, e := read(s[0], s[1], true, 0); e != nil {
								t.Error(e)
							}
						}()
					}
					wg.Wait()
				}
				total := ma3800Work{}
				for _, x := range expected {
					total.calls += x.calls
					total.demand += x.demand
					total.writes += x.writes
				}
				rounds := 5
				if testRace {
					rounds = 1
				}
				for j := range rounds {
					for _, arm := range []int{j % 2, 1 - j%2} {
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						for i, s := range spans {
							v, e := read(s[0], s[1], arm == 1, 0)
							if e != nil || v != expected[i] {
								t.Fatalf("timed read failed: %v %v", v, e)
							}
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&y)
						t.Logf("MA3800 price name=%s shape=%s round=%d arm=%d ns=%d alloc=%d mallocs=%d demand=%d calls=%d writes=%d", f.name, shape, j, arm, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, total.demand, total.calls, total.writes)
					}
				}
			}
			t.Logf("MA3800 exact: %s whole, wide, sparse, read-error and independent replay scratch", f.name)
		})
	}
}
