package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func denseBrotliMatches1868(r hcBrotliz3Recipe, payload, body []byte, probe *hcBrotliz3_cmdProbe) bool {
	m := &hcBrotliz3_matchWriter{want: payload}
	p := r.params()
	st, e := hcBrotliz3NewStream(p, m)
	if e != nil {
		return false
	}
	defer st.Close()
	st.e.probe = probe
	hint := int(p.SizeHint)
	if hint == 0 {
		hint = len(body)
		for _, f := range r.Flushes {
			if f != 0 {
				hint = int(f)
				break
			}
		}
	}
	st.e.h = hcBrotliz3_newHasher(p.Quality, p.LgWin, hint, int(st.e.rb.mask), p.Legacy, hcBrotliz3_theDict.Load())
	pos := uint64(0)
	for _, f := range r.Flushes {
		if f < pos || f > uint64(len(body)) {
			return false
		}
		if f > pos && st.Process(body[pos:f]) != nil {
			return false
		}
		if st.Flush() != nil {
			return false
		}
		pos = f
	}
	rest := body[pos:]
	if r.EmptyLast {
		if st.Process(rest) != nil {
			return false
		}
		rest = nil
	}
	return st.Write(hcBrotliz3OpFinish, rest) == nil && len(m.want) == 0
}

func TestBacklogNativeBrotliSparseWorkspace1868(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(hcBrotliEnsureDict())
	dir := os.Getenv("ZS_DOT_BROTLI1868")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1868/data"
	}
	b, e := os.ReadFile(filepath.Join(dir, "..", "manifest.json"))
	ok(e)
	var manifest struct {
		Rows []struct {
			Name, File, RawSHA, PackedSHA string
			Quality, LgWin, Raw, Packed   int
		}
	}
	ok(json.Unmarshal(b, &manifest))
	if len(manifest.Rows) != 18 {
		t.Fatal("fixture inventory", len(manifest.Rows))
	}
	type fixture struct {
		name          string
		body, payload []byte
		q, win        int
	}
	var fs []fixture
	for _, x := range manifest.Rows {
		raw, e := os.ReadFile(filepath.Join(dir, x.Name+".raw"))
		ok(e)
		p, e := os.ReadFile(filepath.Join(dir, x.File))
		ok(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != x.RawSHA || fmt.Sprintf("%x", sha256.Sum256(p)) != x.PackedSHA {
			t.Fatal("fixture identity")
		}
		fs = append(fs, fixture{x.Name, raw, p, x.Quality, x.LgWin})
	}
	encode := func(f fixture, stock bool) ([]byte, bool, int, int, error) {
		p := hcBrotliz3Params{Quality: f.q, LgWin: f.win, SizeHint: uint32(len(f.body))}
		var sink hcBrotliz3_sliceWriter
		st, e := hcBrotliz3NewStream(p, &sink)
		if e != nil {
			return nil, false, 0, 0, e
		}
		defer st.Close()
		if stock {
			st.e.h = hcBrotliz3_newHasher(p.Quality, p.LgWin, int(p.SizeHint), int(st.e.rb.mask), p.Legacy, hcBrotliz3_theDict.Load())
		}
		if e = st.Write(hcBrotliz3OpFinish, f.body); e != nil {
			return nil, false, 0, 0, e
		}
		var sparse bool
		var grown, slots int
		if h := st.e.h; h != nil {
			if h.sparse != nil {
				sparse = true
				grown = len(h.sparse.grown)
				slots = len(h.sparse.small)
				for _, r := range h.sparse.grown {
					slots += len(r)
				}
			} else {
				slots = len(h.buckets)
			}
		}
		out := sink.b
		if n := len(f.body); len(out) > n+2+4*(n>>14)+3+1 {
			out = hcBrotliz3_uncompressedStream(f.body)
		}
		return out, sparse, grown, slots, nil
	}
	compare := func(f fixture, stock bool) (bool, int, int, error) {
		p, s, g, n, e := encode(f, stock)
		if e != nil {
			return s, g, n, e
		}
		if !bytes.Equal(p, f.payload) {
			return s, g, n, fmt.Errorf("producer exact mismatch %s/q%d", f.name, f.q)
		}
		return s, g, n, nil
	}
	for _, f := range fs {
		stock, _, _, _, e := encode(f, true)
		ok(e)
		actual, sparse, grown, slots, e := encode(f, false)
		ok(e)
		if !bytes.Equal(stock, actual) || !bytes.Equal(actual, f.payload) {
			t.Fatalf("publisher/native byte mismatch %s q%d", f.name, f.q)
		}
		raw, _, e := hcBrotliz3DecodeTrace(actual, len(f.body))
		ok(e)
		if !bytes.Equal(raw, f.body) {
			t.Fatal("full decode")
		}
		t.Logf("case=%s q=%d raw=%d packed=%d sparse=%t grown=%d positionSlots=%d wireSHA=%x", f.name, f.q, len(f.body), len(actual), sparse, grown, slots, sha256.Sum256(actual))
		if f.q >= 8 && len(f.body) <= 64<<10 && !sparse {
			t.Fatal("small terminal path did not choose sparse")
		}
		if (f.q < 8 || len(f.body) > 64<<10) && sparse {
			t.Fatal("control unexpectedly sparse")
		}
	}
	// Mixed shape cycles after pool reset and warm repeat. All native streams
	// remain exact; no shared live writer state. Four concurrent lanes verify
	// normal and race behavior without resetting live pools.
	for _, shape := range []string{"mixed", "warm-q9", "wide", "concurrent"} {
		var work []fixture
		for _, f := range fs {
			switch shape {
			case "mixed", "concurrent":
				if len(f.body) <= 64<<10 {
					work = append(work, f)
				}
			case "warm-q9":
				if f.name == "source32" && f.q == 9 {
					for i := 0; i < 8; i++ {
						work = append(work, f)
					}
				}
			case "wide":
				if f.name == "source128" {
					work = append(work, f)
				}
			}
		}
		for pair := range 3 {
			for arm := range 2 {
				stock := (pair+arm)%2 == 0
				runtime.GC()
				hcBrotliz3_hasherPool = sync.Pool{}
				hcBrotliz3_sparsePool = sync.Pool{}
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				if shape == "concurrent" {
					var wg sync.WaitGroup
					errs := make(chan error, len(work))
					for lane := range 4 {
						wg.Add(1)
						go func(l int) {
							defer wg.Done()
							for i := l; i < len(work); i += 4 {
								_, _, _, e := compare(work[i], stock)
								errs <- e
							}
						}(lane)
					}
					wg.Wait()
					close(errs)
					for e := range errs {
						ok(e)
					}
				} else {
					for _, f := range work {
						_, _, _, e := compare(f, stock)
						ok(e)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				t.Logf("shape=%s stock=%t pair=%d streams=%d wall=%v alloc=%d heapAllocDelta=%d", shape, stock, pair, len(work), elapsed, z.TotalAlloc-a.TotalAlloc, int64(z.HeapAlloc)-int64(a.HeapAlloc))
			}
		}
	}
	// Four native terminal streams remain live concurrently before Close.
	// Measure exact live table geometry, distinct from process RSS.
	selected := []fixture{}
	for _, f := range fs {
		if (f.name == "source32" || f.name == "tar32") && (f.q == 8 || f.q == 9) {
			selected = append(selected, f)
		}
	}
	if len(selected) != 4 {
		t.Fatal("live fixture count")
	}
	for _, stock := range []bool{true, false} {
		runtime.GC()
		hcBrotliz3_hasherPool = sync.Pool{}
		hcBrotliz3_sparsePool = sync.Pool{}
		type lane struct {
			st *hcBrotliz3Stream
			w  *hcBrotliz3_sliceWriter
			f  fixture
		}
		var lanes []lane
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for _, f := range selected {
			w := &hcBrotliz3_sliceWriter{}
			p := hcBrotliz3Params{Quality: f.q, LgWin: f.win, SizeHint: uint32(len(f.body))}
			st, e := hcBrotliz3NewStream(p, w)
			ok(e)
			if stock {
				st.e.h = hcBrotliz3_newHasher(p.Quality, p.LgWin, int(p.SizeHint), int(st.e.rb.mask), p.Legacy, hcBrotliz3_theDict.Load())
			}
			lanes = append(lanes, lane{st, w, f})
		}
		var wg sync.WaitGroup
		errs := make(chan error, len(lanes))
		for _, l := range lanes {
			wg.Add(1)
			go func(l lane) { defer wg.Done(); errs <- l.st.Write(hcBrotliz3OpFinish, l.f.body) }(l)
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			ok(e)
		}
		var tableBytes int64
		for _, l := range lanes {
			if !bytes.Equal(l.w.b, l.f.payload) {
				t.Fatal("live exact")
			}
			h := l.st.e.h
			tableBytes += int64(len(h.num)) * 2
			if h.sparse == nil {
				tableBytes += int64(len(h.buckets)) * 4
			} else {
				tableBytes += int64(len(h.sparse.small)) * 4
				for _, r := range h.sparse.grown {
					tableBytes += int64(len(r)) * 4
				}
			}
		}
		runtime.ReadMemStats(&after)
		t.Logf("heldLive stock=%t streams=%d tableBytes=%d heapAllocDelta=%d", stock, len(lanes), tableBytes, int64(after.HeapAlloc)-int64(before.HeapAlloc))
		for _, l := range lanes {
			l.st.Close()
		}
	}
	for _, f := range fs {
		if !(f.name == "source32" && f.q == 8 || f.name == "tar32" && f.q == 9 || f.name == "repeat32" && f.q == 9) {
			continue
		}
		raw, tr, e := hcBrotliz3DecodeTrace(f.payload, len(f.body))
		ok(e)
		if !bytes.Equal(raw, f.body) {
			t.Fatal("trace")
		}
		var a, z runtime.MemStats
		var wantRecipe []byte
		for pair := range 3 {
			for arm := range 2 {
				stock := (pair+arm)%2 == 0
				runtime.GC()
				hcBrotliz3_hasherPool = sync.Pool{}
				hcBrotliz3_sparsePool = sync.Pool{}
				runtime.ReadMemStats(&a)
				start := time.Now()
				var r hcBrotliz3Recipe
				var found bool
				if stock {
					r, found = stockBrotliDerive1868(f.payload, raw, tr, 5)
				} else {
					r, found = hcBrotliz3Derive(f.payload, raw, tr, 5)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				if !found {
					t.Fatal("native derive", f.name, f.q)
				}
				recipe := r.Marshal()
				if wantRecipe == nil {
					wantRecipe = bytes.Clone(recipe)
				} else if !bytes.Equal(recipe, wantRecipe) {
					t.Fatal("first-hit recipe order changed")
				}
				p, e := r.Replay(raw)
				ok(e)
				if !bytes.Equal(p, f.payload) {
					t.Fatal("first-hit proof")
				}
				t.Logf("derive=%s q=%d stock=%t pair=%d wall=%v alloc=%d exactRecipeSHA=%x", f.name, f.q, stock, pair, elapsed, z.TotalAlloc-a.TotalAlloc, sha256.Sum256(r.Marshal()))
			}
		}
	}
}
