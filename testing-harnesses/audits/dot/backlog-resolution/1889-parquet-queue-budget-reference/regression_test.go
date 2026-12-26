package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type pqWriter1889 struct {
	buf    bytes.Buffer
	first  func()
	delay  time.Duration
	calls  int
	failAt int
}

func (w *pqWriter1889) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == 1 && w.first != nil {
		w.first()
	}
	if w.delay > 0 {
		time.Sleep(w.delay)
	}
	if w.failAt == w.calls {
		return 0, errors.New("owned writer stopped")
	}
	return w.buf.Write(p)
}
func TestBacklogReferencePQQueue1889(t *testing.T) {
	t.Setenv("ZEROS3_PQ_WORKERS", "4")
	root := "/tmp/zs-resume/studies/1889/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256 string
		Bytes        int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			source, e := os.ReadFile(filepath.Join(root, r.Name+".parquet"))
			if e != nil || len(source) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(source)) != r.SHA256 {
				t.Fatal("actual source identity")
			}
			comps := map[repPQID][]byte{}
			recipe, _, st, e := repPQEncode(bytes.NewReader(source), int64(len(source)), repPQOptions{Limits: lim}, func(_ string, id repPQID, p []byte) error {
				if sha256.Sum256(p) != id {
					return fmt.Errorf("component identity")
				}
				comps[id] = bytes.Clone(p)
				return nil
			})
			if e != nil {
				t.Fatalf("native encode %v", e)
			}
			get := func(id repPQID) ([]byte, error) {
				p, ok := comps[id]
				if !ok {
					return nil, fmt.Errorf("component not found")
				}
				return p, nil
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			var verified bytes.Buffer
			if e = repPQDecode(&verified, recipe, get, lim); e != nil || !bytes.Equal(verified.Bytes(), source) {
				t.Fatalf("source exact replay %v", e)
			}
			start, end, runStart, runLen := 0, 0, 0, 0
			hard := 0
			for i, s := range rec.Segs {
				if (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard {
					hard++
					if runLen == 0 {
						runStart = i
					}
					runLen++
					if runLen > end-start {
						start, end = runStart, i+1
					}
				} else {
					runLen = 0
				}
			}
			t.Logf("source=%s hard=%d longest=%d logical=%d opaque=%d", r.Name, hard, end-start, st.LogicalChunks, st.OpaqueChunks)
			if hard == 0 {
				t.Log("no admitted hard pages; negative admission control")
				return
			}
			off := rec.Segs[start].Off
			last := rec.Segs[end-1]
			n := last.Off + last.Total - off
			expected := source[off : off+n]
			for _, purge := range []bool{false, true} {
				for _, bound := range []bool{false, true} {
					cache := newRepReadCache(96 << 20)
					memo := &repPQpageMemo{cache: cache, id: sha256.Sum256(recipe)}
					for i := start; i < end; i++ {
						s := rec.Segs[i]
						memo.put(i, bytes.Clone(source[s.Off:s.Off+s.Total]))
					}
					g := &pqGauge1889{}
					w := &pqWriter1889{}
					if purge {
						w.first = cache.purge
					}
					t0 := time.Now()
					_, e = refPQQueue1889(w, rec, get, off, n, lim, memo, bound, 0, g)
					if e != nil || !bytes.Equal(w.buf.Bytes(), expected) || g.n != 0 || g.cur != 0 || g.cacheCur != 0 {
						t.Fatalf("cache bound=%v purge=%v %v", bound, purge, e)
					}
					t.Logf("warm bound=%v purge=%v peak_count=%d retained_cache_ref=%d replay_charge=%d wall=%s", bound, purge, g.countPeak, g.cachePeak, g.peak, time.Since(t0))
				}
			}
			var prefix []byte
			for _, bound := range []bool{false, true} {
				memo := &repPQpageMemo{cache: newRepReadCache(96 << 20), id: sha256.Sum256(recipe)}
				for i := start; i < end; i++ {
					s := rec.Segs[i]
					memo.put(i, bytes.Clone(source[s.Off:s.Off+s.Total]))
				}
				g := &pqGauge1889{}
				w := &pqWriter1889{failAt: 2}
				_, e = refPQQueue1889(w, rec, get, off, n, lim, memo, bound, 0, g)
				if end-start > 1 {
					if e == nil || g.n != 0 {
						t.Fatal("failure contract")
					}
					if !bound {
						prefix = bytes.Clone(w.buf.Bytes())
					} else if !bytes.Equal(prefix, w.buf.Bytes()) {
						t.Fatal("failure prefix mismatch")
					}
				}
			}
			for _, limit := range []int64{0, 4 << 20, 16 << 20} {
				g := &pqGauge1889{}
				var wg sync.WaitGroup
				errs := make(chan error, 8)
				t0 := time.Now()
				for i := 0; i < 8; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						w := &pqWriter1889{delay: time.Millisecond}
						_, e := refPQQueue1889(w, rec, get, off, n, lim, nil, true, limit, g)
						if e != nil {
							errs <- e
							return
						}
						if !bytes.Equal(w.buf.Bytes(), expected) {
							errs <- fmt.Errorf("concurrent content mismatch")
						}
					}()
				}
				wg.Wait()
				close(errs)
				for e := range errs {
					t.Fatal(e)
				}
				if g.n != 0 || g.cur != 0 || g.cacheCur != 0 || (limit > 0 && g.peak > limit) {
					t.Fatal("reservation accounting")
				}
				t.Logf("cold clients=8 cap=%d peak_count=%d charged_peak=%d serial_fallback=%d wall=%s", limit, g.countPeak, g.peak, g.fallback, time.Since(t0))
			}
		})
	}
}

var _ io.Writer = (*pqWriter1889)(nil)
