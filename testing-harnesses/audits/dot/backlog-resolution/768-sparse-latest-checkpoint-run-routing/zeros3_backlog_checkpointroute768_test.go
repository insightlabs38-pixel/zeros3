package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"
)

type meta766 struct {
	Base bool
	Dirs [2]nsDirectory
	Keys [2][][]byte
	SHA  [32]byte
}
type run766 struct {
	meta               meta766
	g                  *nsGen
	path               string
	bytes, filterBytes int64
}

func (r *run766) tab(j int) *nsTable { return &nsTable{g: r.g, hist: j == 1, dir: r.meta.Dirs[j]} }
func make766(t *testing.T, dir string, prev, next cd390Rows, base bool) *run766 {
	t.Helper()
	if base {
		prev = cd390Rows{}
	}
	f, e := os.CreateTemp(dir, "delta-run-")
	if e != nil {
		t.Fatal(e)
	}
	r := &run766{path: f.Name()}
	r.meta.Base = base
	out := &nsFileOut{bw: bufio.NewWriter(f), h: sha256.New()}
	for j := range next {
		keys := map[string]bool{}
		for k, v := range next[j] {
			if old, ok := prev[j][k]; !ok || !bytes.Equal(old, v) {
				keys[k] = true
			}
		}
		for k := range prev[j] {
			if _, ok := next[j][k]; !ok {
				keys[k] = true
			}
		}
		order := make([]string, 0, len(keys))
		for k := range keys {
			order = append(order, k)
		}
		sort.Strings(order)
		w := &nsTableWriter{out: out}
		for _, k := range order {
			v, ok := next[j][k]
			p := []byte{0}
			if ok {
				p[0] = 1
				p = append(p, v...)
			}
			if e = w.add([]byte(k), p); e != nil {
				t.Fatal(e)
			}
		}
		if e = w.flush(); e != nil {
			t.Fatal(e)
		}
		r.meta.Dirs[j] = w.dir
		if !base {
			for _, k := range order {
				r.meta.Keys[j] = append(r.meta.Keys[j], []byte(k))
			}
		}
	}
	if e = out.bw.Flush(); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	copy(r.meta.SHA[:], out.h.Sum(nil))
	// Persist and reopen actual sidecar metadata. No new authoritative HEAD in
	// this reference; metadata bytes priced with and without exact key filters.
	full, e := json.Marshal(r.meta)
	if e != nil {
		t.Fatal(e)
	}
	nofilter := r.meta
	nofilter.Keys = [2][][]byte{}
	plain, e := json.Marshal(nofilter)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(f.Name()+".json", full, 0600); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	full, e = os.ReadFile(r.path + ".json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(full, &r.meta); e != nil {
		t.Fatal(e)
	}
	f, e = os.Open(r.path)
	if e != nil {
		t.Fatal(e)
	}
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if n, e := io.Copy(h, io.NewSectionReader(f, 0, st.Size())); e != nil || n != st.Size() || !bytes.Equal(h.Sum(nil), r.meta.SHA[:]) {
		t.Fatal("run full proof", e)
	}
	r.g = &nsGen{f: f, id: nsGenIDs.Add(1), cache: newNSPageCache()}
	r.bytes = st.Size() + int64(len(plain))
	r.filterBytes = int64(len(full) - len(plain))
	lo := int64(0)
	for j := 0; j < 2; j++ {
		d := r.meta.Dirs[j]
		lo, e = d.validate(lo, st.Size())
		if e != nil {
			t.Fatal(e)
		}
		tab := r.tab(j)
		count := 0
		it := tab.iter("")
		for ; it.ok; it.next() {
			if it.err != nil {
				t.Fatal(it.err)
			}
			v := it.payload
			if len(v) == 0 || v[0] > 1 || v[0] == 0 && len(v) != 1 {
				t.Fatal("run tag")
			}
			if !base {
				if count >= len(r.meta.Keys[j]) || string(it.key) != string(r.meta.Keys[j][count]) {
					t.Fatal("filter must exact bind to rows")
				}
			}
			count++
		}
		if it.err != nil {
			t.Fatal(it.err)
		}
		if count != d.Rows || (!base && count != len(r.meta.Keys[j])) {
			t.Fatal("complete run count")
		}
	}
	if lo != st.Size() {
		t.Fatal("run coverage")
	}
	return r
}
func get766(runs []*run766, j int, key string, filter bool) ([]byte, bool, error) {
	for k := len(runs) - 1; k >= 0; k-- {
		r := runs[k]
		if filter && !r.meta.Base {
			a := r.meta.Keys[j]
			i := sort.Search(len(a), func(i int) bool { return string(a[i]) >= key })
			if i == len(a) || string(a[i]) != key {
				continue
			}
		}
		p, ok, e := r.tab(j).get(key)
		if e != nil {
			return nil, false, e
		}
		if !ok {
			continue
		}
		if len(p) == 0 {
			return nil, false, fmt.Errorf("empty run tag")
		}
		if p[0] == 0 {
			return nil, false, nil
		}
		return p[1:], true, nil
	}
	return nil, false, nil
}
func merge766(t *testing.T, runs []*run766, tail []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	out := &nsFileOut{bw: bufio.NewWriter(&b), h: sha256.New()}
	if _, e := io.WriteString(out, nsGenMagic); e != nil {
		t.Fatal(e)
	}
	for j := 0; j < 2; j++ {
		its := make([]*nsTableIter, len(runs))
		for i, r := range runs {
			its[i] = r.tab(j).iter("")
		}
		w := &nsTableWriter{out: out}
		for {
			found := false
			best := ""
			pick := -1
			for k, it := range its {
				if it.err != nil {
					t.Fatal(it.err)
				}
				if it.ok {
					q := string(it.key)
					if !found || q <= best {
						best = q
						pick = k
						found = true
					}
				}
			}
			if !found {
				break
			}
			p := its[pick].payload
			if len(p) == 0 {
				t.Fatal("run tag")
			}
			if p[0] != 0 {
				if e := w.add([]byte(best), p[1:]); e != nil {
					t.Fatal(e)
				}
			}
			for _, it := range its {
				if it.ok && string(it.key) == best {
					it.next()
				}
			}
		}
		if e := w.flush(); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := out.bw.Write(tail); e != nil {
		t.Fatal(e)
	}
	if e := out.bw.Flush(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestBacklogCheckpointRoute768(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for j := 0; j < 8192; j++ {
		if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*j), []byte(fmt.Sprintf("fixture %d", j%57))); e != nil {
			t.Fatal(e)
		}
	}
	for _, k := range []string{"k/éclair", "k/中文", "k/😀", "k/a-", "k/aa"} {
		if e = cd390Put(s, k, []byte("native unicode")); e != nil {
			t.Fatal(e)
		}
	}
	var all, runs []*run766
	defer func() {
		for _, r := range all {
			r.g.f.Close()
		}
	}()
	var prev cd390Rows
	var last cd390Gen
	var total, filterTotal, full int64
	for epoch := 0; epoch < 8; epoch++ {
		if epoch > 0 {
			for j := 0; j < 128; j++ {
				k := (j*97 + epoch*13) % 8192
				if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k), []byte(fmt.Sprintf("updated %d/%d", epoch, j))); e != nil {
					t.Fatal(e)
				}
			}
			if epoch >= 3 {
				for j := 0; j < 64; j++ {
					k := (j*113 + epoch*7) % 8192
					if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k+1), []byte("insert")); e != nil {
						t.Fatal(e)
					}
				}
				for j := 0; j < 32; j++ {
					k := (j*131 + epoch*11) % 8192
					if e = s.DeleteObject("b", fmt.Sprintf("k/%06d", 2*k)); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		g := cd390Capture(t, s)
		last = g
		reset := epoch == 0 || len(runs) == 4
		r := make766(t, s.root, prev, g.rows, reset)
		all = append(all, r)
		if reset {
			runs = nil
		}
		runs = append(runs, r)
		total += r.bytes
		filterTotal += r.filterBytes
		full += int64(len(g.raw))
		prev = g.rows
		at := time.Now()
		raw := merge766(t, runs, g.tail)
		merge := time.Since(at)
		if !bytes.Equal(raw, g.raw) {
			t.Fatal("exact native merged generation", epoch)
		}
		f, e := os.CreateTemp(s.root, "merged-replay-")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(raw); e != nil {
			t.Fatal(e)
		}
		ng, verify, e := openNSGen(f, s.ns.cache)
		if e != nil {
			t.Fatal(e)
		}
		if e = verify(); e != nil {
			t.Fatal(e)
		}
		if e = ng.check(); e != nil {
			t.Fatal(e)
		}
		ng.release()
		os.Remove(f.Name())
		var active int64
		for _, rr := range runs {
			active += rr.bytes + rr.filterBytes
		}
		t.Logf("run768 epoch=%d chain=%d native=%d run=%d filter=%d total=%d filtertotal=%d full=%d active=%d merge=%s", epoch, len(runs), len(g.raw), r.bytes, r.filterBytes, total, filterTotal, full, active, merge)
	}
	// Final target uses the maximum four-run prototype chain.
	// Separate immutable baseline reader; no mutation of the live store's cache.
	f, e := os.CreateTemp(s.root, "final-native-reader-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(last.raw); e != nil {
		t.Fatal(e)
	}
	native, verify, e := openNSGen(f, newNSPageCache())
	if e != nil {
		t.Fatal(e)
	}
	if e = verify(); e != nil {
		t.Fatal(e)
	}
	if e = native.check(); e != nil {
		t.Fatal(e)
	}
	defer native.release()
	obj, hist := native.tables()
	rng := rand.New(rand.NewPCG(766, 19))
	for j, tab := range []*nsTable{obj, hist} {
		var keys []string
		for k := range last.rows[j] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			continue
		}
		var qs []string
		for i := 0; i < 1024; i++ {
			if i%8 == 0 {
				qs = append(qs, fmt.Sprintf("missing/%06d", i))
			} else {
				qs = append(qs, keys[rng.IntN(len(keys))])
			}
		}
		var routes [2]route768
		for mode := 0; mode < 2; mode++ {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			routes[mode] = route768Build(runs, j, mode == 1)
			wall := time.Since(at)
			runtime.ReadMemStats(&b)
			count, keyBytes := 0, 0
			if mode == 0 {
				for k := range routes[mode].m {
					count++
					keyBytes += len(k)
				}
			} else {
				for _, x := range routes[mode].sorted {
					count++
					keyBytes += len(x.key)
				}
			}
			t.Logf("route768 table=%d mode=%d entries=%d keybytes=%d buildalloc=%d buildwall=%s", j, mode, count, keyBytes, b.TotalAlloc-a.TotalAlloc, wall)
		}
		// All changed keys (including deleted ones) agree with the exact final map.
		for key := range routes[0].m {
			want, wok := last.rows[j][key]
			for _, route := range routes {
				got, ok, e := route.lookup(runs, j, key)
				if e != nil || ok != wok || !bytes.Equal(got, want) {
					t.Fatal("routed changed key", key, e)
				}
			}
		}
		for round := 0; round < 5; round++ {
			for arm := 0; arm < 4; arm++ {
				mode := (round + arm) % 4
				// All paths use native cache with fresh generation-local caches at start.
				oldcache := tab.g.cache
				tab.g.cache = newNSPageCache()
				for _, r := range runs {
					r.g.cache = newNSPageCache()
					r.g.reads.Store(0)
				}
				tab.g.reads.Store(0)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for pass := 0; pass < 2; pass++ {
					for _, q := range qs {
						var got []byte
						var ok bool
						if mode == 0 {
							got, ok, e = tab.get(q)
						} else {
							if mode == 1 {
								got, ok, e = get766(runs, j, q, true)
							} else {
								got, ok, e = routes[mode-2].lookup(runs, j, q)
							}
						}
						want, wok := last.rows[j][q]
						if e != nil || ok != wok || !bytes.Equal(got, want) {
							t.Fatal("point exact", j, q, e)
						}
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				reads := tab.g.reads.Load()
				if mode > 0 {
					reads = 0
					for _, r := range runs {
						reads += r.g.reads.Load()
					}
				}
				tab.g.cache = oldcache
				t.Logf("lookup768 table=%d chain=%d mode=%d round=%d reads=%d alloc=%d wall=%s", j, len(runs), mode, round, reads, b.TotalAlloc-a.TotalAlloc, wall)
			}
		}
	}
}
