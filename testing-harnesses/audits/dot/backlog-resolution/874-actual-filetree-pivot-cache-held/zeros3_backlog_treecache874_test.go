package main

import (
	"bytes"
	"container/list"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type event874 struct {
	sum    [32]byte
	charge int64
	pivot  string
}

var trace874On atomic.Bool
var trace874Mu sync.Mutex
var trace874 []event874

func backlogFTTrace874(ref volRef, n *ftNode) {
	if !trace874On.Load() {
		return
	}
	p := ""
	if len(n.keys) > 0 {
		p = n.keys[0][:min(len(n.keys[0]), 20)]
	}
	pivot := fmt.Sprintf("%d:%s", ref.level, p)
	trace874Mu.Lock()
	trace874 = append(trace874, event874{ref.sum, volCached{ft: n}.size() + n.cost, pivot})
	trace874Mu.Unlock()
}

type sim874Res struct {
	miss, hit, bypass int
	bytes             int64
}

func simNative874(trace []event874, budget int64) (r sim874Res) {
	cur, old := map[[32]byte]int64{}, map[[32]byte]int64{}
	var n int64
	for _, x := range trace {
		if _, ok := cur[x.sum]; ok {
			r.hit++
			continue
		}
		if _, ok := old[x.sum]; ok {
			r.hit++
		} else {
			r.miss++
			r.bytes += x.charge
		}
		if n+x.charge > budget/2 {
			old, cur, n = cur, map[[32]byte]int64{}, 0
		}
		cur[x.sum] = x.charge
		n += x.charge
	}
	return
}

type entry874 struct {
	x  event874
	at *list.Element
}
type hint874 struct {
	score uint8
	epoch int
}

func simLRU874(trace []event874, budget int64, useHint bool) (r sim874Res) {
	// Bounded hint memory explicitly subtracted even when no hints are populated.
	maxHints := min(256, max(1, int(budget/4096)))
	if useHint {
		budget -= int64(maxHints) * 128
	}
	hints := map[string]hint874{}
	q := list.New()
	cache := map[[32]byte]*entry874{}
	var used int64
	score := func(key string, epoch int) uint8 {
		v := hints[key]
		dt := min(max(epoch-v.epoch, 0), 8)
		return v.score >> dt
	}
	for i, x := range trace {
		epoch := i / 1024
		if useHint {
			v, ok := hints[x.pivot]
			if !ok && len(hints) >= maxHints {
				cold := ""
				minScore := uint8(255)
				for k := range hints {
					z := score(k, epoch)
					if z < minScore || (z == minScore && (cold == "" || k < cold)) {
						cold, minScore = k, z
					}
				}
				delete(hints, cold)
			}
			v.score = min(uint8(63), score(x.pivot, epoch)+1)
			v.epoch = epoch
			hints[x.pivot] = v
		}
		if h := cache[x.sum]; h != nil {
			r.hit++
			q.MoveToFront(h.at)
			continue
		}
		r.miss++
		r.bytes += x.charge
		if x.charge > budget {
			r.bypass++
			continue
		}
		if useHint && used+x.charge > budget {
			tail := q.Back()
			if tail != nil && score(x.pivot, epoch) < score(tail.Value.(*entry874).x.pivot, epoch) {
				r.bypass++
				continue
			}
		}
		for used+x.charge > budget && q.Len() > 0 {
			victim := q.Back()
			if useHint {
				for v, n := victim.Prev(), 1; v != nil && n < 8; v, n = v.Prev(), n+1 {
					if score(v.Value.(*entry874).x.pivot, epoch) < score(victim.Value.(*entry874).x.pivot, epoch) {
						victim = v
					}
				}
			}
			e := victim.Value.(*entry874)
			q.Remove(victim)
			delete(cache, e.x.sum)
			used -= e.x.charge
		}
		e := &entry874{x: x}
		e.at = q.PushFront(e)
		cache[x.sum] = e
		used += x.charge
	}
	return
}
func TestBacklogTreeCache874(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_874_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	const count = 4096
	name := func(i int) string { return fmt.Sprintf("g%02d-%04d", i/128, i%128) }
	data := make([][]byte, count)
	w, e := s.fileTreeNew()
	must(e)
	for i := 0; i < count; i++ {
		at := (i * 8191) % (len(raw) - 256)
		data[i] = raw[at : at+256]
		must(w.Apply(&FileTreeOp{Op: "write", Path: name(i), Data: data[i]}))
	}
	r, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{r}
	expected := [][][]byte{append([][]byte(nil), data...)}
	for gen := 1; gen <= 3; gen++ {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		for j := 0; j < 512; j++ {
			i := (gen*641 + j) % count
			at := (i*19391 + gen*130007) % (len(raw) - 2048)
			data[i] = raw[at : at+2048]
			must(w.Apply(&FileTreeOp{Op: "write", Path: name(i), Data: data[i]}))
		}
		r, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, r)
		expected = append(expected, append([][]byte(nil), data...))
	}
	for i, r := range roots {
		t.Logf("treecache874 native generation=%d levels=%d runs=%d files=%d", i, r.tree.level, len(r.runs), r.Counts.Files)
	}
	for _, kind := range []string{"stable", "shift", "uniform", "scan-mix"} {
		trace874 = nil
		trace874On.Store(true)
		rng := rand.New(rand.NewSource(874))
		start := time.Now()
		for g, r := range roots {
			cur, e := s.FileTreeOpenReader(r.Tree, r.Gen)
			must(e)
			var prev *FileTreeReader
			if g > 0 {
				prev, e = s.FileTreeOpenReader(roots[g-1].Tree, roots[g-1].Gen)
				must(e)
			}
			for j := 0; j < 2500; j++ {
				var i int
				switch kind {
				case "stable":
					if j%10 < 8 {
						i = 3*128 + rng.Intn(128)
					} else {
						i = rng.Intn(count)
					}
				case "shift":
					if j%10 < 8 {
						i = ((3+g*7)%32)*128 + rng.Intn(128)
					} else {
						i = rng.Intn(count)
					}
				case "uniform":
					i = rng.Intn(count)
				default:
					if j%10 < 6 {
						i = 7*128 + rng.Intn(128)
					} else {
						i = j % count
					}
				}
				rr, gg := cur, g
				if prev != nil && j%5 == 0 {
					rr, gg = prev, g-1
				}
				f, e := rr.Open(name(i))
				must(e)
				want := expected[gg][i]
				got := make([]byte, len(want))
				n, e := f.ReadAt(got, 0)
				if n != len(want) || e != nil && e != io.EOF || !bytes.Equal(want, got) {
					t.Fatal("exact actual selected source", name(i), gg, e)
				}
			}
			must(cur.Close())
			if prev != nil {
				must(prev.Close())
			}
		}
		trace874On.Store(false)
		unique := map[[32]byte]int64{}
		var total int64
		for _, x := range trace874 {
			if unique[x.sum] == 0 {
				unique[x.sum] = x.charge
				total += x.charge
			}
		}
		t.Logf("trace874 kind=%s requests=%d pages=%d distinct=%d charged_distinct=%d actual_exact_wall=%s", kind, len(roots)*2500, len(trace874), len(unique), total, time.Since(start))
		if len(trace874) == 0 || len(unique) < 4 {
			t.Fatal("insufficient actual native tree access")
		}
		for _, budget := range []int64{256 << 10, 1 << 20, 4 << 20, volCacheBytes} {
			n := simNative874(trace874, budget)
			l := simLRU874(trace874, budget, false)
			h := simLRU874(trace874, budget, true)
			t.Logf("cache874 kind=%s budget=%d native_miss=%d bytes=%d lru_miss=%d bytes=%d hint_miss=%d bytes=%d bypass=%d", kind, budget, n.miss, n.bytes, l.miss, l.bytes, h.miss, h.bytes, h.bypass)
		}
	}
	// Check all final files and deep all retained native roots outside the measured trace.
	r = roots[len(roots)-1]
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	must(e)
	for i, w := range expected[len(expected)-1] {
		f, e := rd.Open(name(i))
		must(e)
		got := make([]byte, len(w))
		n, e := f.ReadAt(got, 0)
		if n != len(w) || e != nil && e != io.EOF || !bytes.Equal(w, got) {
			t.Fatal("exact complete final file", i, e)
		}
	}
	must(rd.Close())
	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("native deep", e, deep.Issues)
	}
}
