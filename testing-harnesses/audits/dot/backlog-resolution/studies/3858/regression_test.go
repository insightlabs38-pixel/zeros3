package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"sort"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestActualRegionCompactPostingSpans3858(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Family, Source, Path, SHA string
		Size                            int64
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3858/out/corpus.json")
	must(e)
	must(json.Unmarshal(raw, &rows))
	if len(rows) < 200 {
		t.Fatal("actual source corpus")
	}
	p := rsDefaultParams()
	feats := make([][]rsFeat, len(rows))
	levels := make([]uint8, len(rows))
	families := map[string][]int32{}
	for i, v := range rows {
		b, e := os.ReadFile(v.Path)
		must(e)
		if int64(len(b)) != v.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA {
			t.Fatal("source identity", v.Name)
		}
		feats[i], levels[i] = p.features(b)
		families[v.Family] = append(families[v.Family], int32(i))
	}
	x := newRSIndex(p, feats, levels)
	type target struct {
		i          int
		max, total int
	}
	var goTargets []target
	var cases []target
	for i, v := range rows {
		if len(feats[i]) == 0 {
			continue
		}
		stats := target{i: i}
		for _, f := range feats[i] {
			ps := x.postings(f.h)
			span := x.postingSpan3858(f.h)
			if !reflect.DeepEqual(ps, x.nodes[span.lo:span.hi]) {
				t.Fatal("exact posting range")
			}
			stats.max = max(stats.max, len(ps))
			stats.total += len(ps)
		}
		if v.Source == "go" {
			goTargets = append(goTargets, stats)
		} else {
			cases = append(cases, stats)
		}
	}
	sort.Slice(goTargets, func(i, j int) bool {
		if goTargets[i].max == goTargets[j].max {
			return goTargets[i].total < goTargets[j].total
		}
		return goTargets[i].max < goTargets[j].max
	})
	if len(goTargets) < 32 {
		t.Fatal("Go controls")
	}
	cases = append(cases, goTargets[:16]...)
	cases = append(cases, goTargets[len(goTargets)-16:]...)
	low, high := map[int]bool{}, map[int]bool{}
	for _, y := range goTargets[:16] {
		low[y.i] = true
	}
	for _, y := range goTargets[len(goTargets)-16:] {
		high[y.i] = true
	}
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	type arm struct {
		stats    target
		share    []int32
		extra    []int32
		weighted bool
		expected []rsCand
	}
	var arms []arm
	var spanStock, spanNew int64
	maxfan := 0
	for _, c := range cases {
		v := int32(c.i)
		maxfan = max(maxfan, c.max)
		for _, weighted := range []bool{false, true} {
			var share []int32
			if weighted {
				share = make([]int32, len(feats[c.i]))
				for j, f := range feats[c.i] {
					share[j] = int32(max(1, min(7, len(x.postings(f.h)))))
				}
			}
			ok := func(u int32) bool { return u != v && (!weighted || u%11 != 0) }
			a := x.rank(v, rows[c.i].Size, ok, families[rows[c.i].Family], share)
			b := x.rankCompact3858(v, rows[c.i].Size, ok, families[rows[c.i].Family], share)
			if !reflect.DeepEqual(a, b) {
				t.Fatal("exact ordered candidate geometry", rows[c.i].Name, weighted)
			}
			arms = append(arms, arm{c, share, families[rows[c.i].Family], weighted, a})
			spanStock += int64(len(feats[c.i])) * int64(unsafe.Sizeof([]int32{}))
			spanNew += int64(len(feats[c.i])) * int64(unsafe.Sizeof(rsPostingSpan3858{}))
		}
	}
	t.Logf("actual distinct bodies=%d postings=%d targets=%d native rank controls=%d maxPostingFanout=%d span capacity=%d->%d", len(rows), len(x.nodes), len(cases), len(arms), maxfan, spanStock, spanNew)
	// Concurrent exact oracle checks across independent targets on the same immutable index.
	runtime.GOMAXPROCS(min(oldP, 4))
	var wg sync.WaitGroup
	for worker := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := worker; i < len(arms); i += 4 {
				ar := arms[i]
				v := int32(ar.stats.i)
				ok := func(u int32) bool { return u != v && (!ar.weighted || u%11 != 0) }
				a := x.rank(v, rows[ar.stats.i].Size, ok, ar.extra, ar.share)
				b := x.rankCompact3858(v, rows[ar.stats.i].Size, ok, ar.extra, ar.share)
				if !reflect.DeepEqual(a, ar.expected) || !reflect.DeepEqual(b, ar.expected) {
					t.Errorf("concurrent exact candidate set %s", rows[ar.stats.i].Name)
				}
			}
		}()
	}
	wg.Wait()
	runtime.GOMAXPROCS(1)
	// Each measured rank consumes identical immutable features and eligibility.
	groups := map[string][]arm{"all": arms}
	for _, ar := range arms {
		i := ar.stats.i
		source := rows[i].Source
		key := source
		if low[i] {
			key = "go-low-ranked-fanout"
		}
		if high[i] {
			key = "go-high-fanout"
		}
		groups[key] = append(groups[key], ar)
	}
	runtime.GC()
	oldGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(oldGC)
	for _, group := range []string{"all", "curl", "go-low-ranked-fanout", "go-high-fanout", "owner"} {
		selected := groups[group]
		if len(selected) == 0 {
			t.Fatal("missing actual group", group)
		}
		minfan, maxfan := selected[0].stats.max, 0
		for _, ar := range selected {
			minfan = min(minfan, ar.stats.max)
			maxfan = max(maxfan, ar.stats.max)
		}
		t.Logf("actual group=%s arms=%d peakPostingFanout=%d..%d", group, len(selected), minfan, maxfan)
		for rep := range 5 {
			for k := range 2 {
				compact := (k+rep)%2 == 1
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				total := 0
				for _, ar := range selected {
					v := int32(ar.stats.i)
					ok := func(u int32) bool { return u != v && (!ar.weighted || u%11 != 0) }
					var got []rsCand
					if compact {
						got = x.rankCompact3858(v, rows[ar.stats.i].Size, ok, ar.extra, ar.share)
					} else {
						got = x.rank(v, rows[ar.stats.i].Size, ok, ar.extra, ar.share)
					}
					if !reflect.DeepEqual(got, ar.expected) {
						t.Fatal("exact warmed candidate set")
					}
					total += len(got)
				}
				d := time.Since(start)
				runtime.ReadMemStats(&b)
				t.Logf("actual group=%s paired rep=%d compact=%t candidates=%d allocation=%d wallNS=%d", group, rep, compact, total, b.TotalAlloc-a.TotalAlloc, d.Nanoseconds())
			}
		}
	}
}

func TestActualRegionLowFanout3858(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var source []struct {
		Name, Family, Source, Path, SHA string
		Size                            int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3858/out/corpus.json")
	must(e)
	must(json.Unmarshal(b, &source))
	families := map[string][]int{}
	var order []string
	for i, r := range source {
		if _, ok := families[r.Family]; !ok {
			order = append(order, r.Family)
		}
		families[r.Family] = append(families[r.Family], i)
	}
	sort.Strings(order)
	var selected []int
	for _, f := range order {
		ids := families[f]
		if len(ids) >= 2 {
			selected = append(selected, ids[0], ids[len(ids)-1])
			if len(selected) == 16 {
				break
			}
		}
	}
	if len(selected) != 16 {
		t.Fatal("source family pair count")
	}
	p := rsDefaultParams()
	feats := make([][]rsFeat, len(selected))
	levels := make([]uint8, len(selected))
	sizes := make([]int64, len(selected))
	for i, j := range selected {
		r := source[j]
		b, e := os.ReadFile(r.Path)
		must(e)
		if int64(len(b)) != r.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
			t.Fatal("actual low cohort source")
		}
		sizes[i] = r.Size
		feats[i], levels[i] = p.features(b)
	}
	x := newRSIndex(p, feats, levels)
	var expected [][]rsCand
	maxfan := 0
	var capOld, capNew int64
	for i, fs := range feats {
		for _, f := range fs {
			maxfan = max(maxfan, len(x.postings(f.h)))
		}
		v := int32(i)
		ok := func(u int32) bool { return u != v }
		extra := []int32{v ^ 1}
		a := x.rank(v, sizes[i], ok, extra, nil)
		b := x.rankCompact3858(v, sizes[i], ok, extra, nil)
		if !reflect.DeepEqual(a, b) {
			t.Fatal("true low fanout exact")
		}
		expected = append(expected, a)
		capOld += int64(len(fs)) * int64(unsafe.Sizeof([]int32{}))
		capNew += int64(len(fs)) * int64(unsafe.Sizeof(rsPostingSpan3858{}))
	}
	if maxfan > p.Rare || maxfan == 0 {
		t.Fatal("actual all rare control", maxfan)
	}
	t.Logf("actual independent low fanout sources=%d max=%d native rare cutoff=%d span capacity=%d->%d", len(selected), maxfan, p.Rare, capOld, capNew)
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	runtime.GC()
	oldGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(oldGC)
	for rep := range 7 {
		for k := range 2 {
			compact := (k+rep)%2 == 1
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			n := 0
			for i := range selected {
				v := int32(i)
				ok := func(u int32) bool { return u != v }
				extra := []int32{v ^ 1}
				var got []rsCand
				if compact {
					got = x.rankCompact3858(v, sizes[i], ok, extra, nil)
				} else {
					got = x.rank(v, sizes[i], ok, extra, nil)
				}
				if !reflect.DeepEqual(got, expected[i]) {
					t.Fatal("exact low timed")
				}
				n += len(got)
			}
			d := time.Since(start)
			runtime.ReadMemStats(&b)
			t.Logf("actual group=true-low-fanout paired rep=%d compact=%t candidates=%d allocation=%d wallNS=%d", rep, compact, n, b.TotalAlloc-a.TotalAlloc, d.Nanoseconds())
		}
	}
}
