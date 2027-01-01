//go:build df245lab

package main

// DF245 lab (go test -tags 'df236lab df245lab' -run TestDF245Lab): what secondary indexes cost and give, on three histories:
//
//	debian  the package records of Debian sid, main/amd64: a day in November, then seven successive days of December 2026
//	        (snapshot.debian.org; code/deb.py makes $DF245_DEB/DAY.jsonl): 77k records of 500 bytes, 0.3 to 4% changed per day
//	orders  DF236's order table: 50k rows, sparse (20 rows), dense (30%) and appending generations
//	files   DF236's repository history: path -> extension, size, lines and digest of each file, 60 commits
//
// Maintenance arms, per index, each on its own copy of the index, in turn per generation: runs (as shipped), runs2 (the same: A/A), base
// (every edit goes into the base: plain copy on write), rebuild (from the records, every time). Then queries by postings and by scan.
// $DF245_OUT/queries.jsonl holds every query's answer as a digest for code/oracle.py, which asks SQLite the same.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func df245Deb(t *testing.T) (gens []df236Gen) {
	files, _ := filepath.Glob(filepath.Join(os.Getenv("DF245_DEB"), "*.jsonl"))
	slices.Sort(files)
	cur := map[string][]byte{}
	for _, f := range files {
		r := must2(os.Open(f))
		now := map[string][]byte{}
		sc := bufio.NewScanner(r)
		sc.Buffer(nil, 64<<20)
		for sc.Scan() {
			var x struct {
				Key   string          `json:"key"`
				Value json.RawMessage `json:"value"`
			}
			mustOK(t, json.Unmarshal(sc.Bytes(), &x))
			now[x.Key] = x.Value // the last of a name, as a collection has it
		}
		mustOK(t, sc.Err())
		r.Close()
		g := df236Gen{puts: map[string][]byte{}}
		for k, v := range now {
			if string(cur[k]) != string(v) {
				g.puts[k] = v
			}
		}
		for k := range cur {
			if _, ok := now[k]; !ok {
				g.dels = append(g.dels, k)
			}
		}
		gens, cur = append(gens, g), now
	}
	return gens
}

func df245Files(t *testing.T) []df236Gen {
	gens := df236RepoGens(t, 60)
	for _, g := range gens {
		for p, b := range g.puts {
			sum := sha256.Sum256(b)
			v, _ := json.Marshal(map[string]any{"ext": path.Ext(p), "bytes": len(b), "lines": strings.Count(string(b), "\n"), "sha256": hex.EncodeToString(sum[:]), "dir": path.Dir(p)})
			g.puts[p] = v
		}
	}
	return gens
}

func df245Commit(t *testing.T, s *Store, id string, g df236Gen) (gen uint64) {
	var ops []RecordOp
	for _, k := range slices.Sorted(maps.Keys(g.puts)) {
		ops = append(ops, RecordOp{Op: "put", Key: k, Value: g.puts[k]})
	}
	for _, k := range g.dels {
		ops = append(ops, RecordOp{Op: "delete", Key: k})
	}
	if len(ops) == 0 {
		ops = []RecordOp{{Op: "delete", Key: "\x00"}}
	}
	for len(ops) > 0 {
		n := min(len(ops), 100000)
		gen = must2(s.RecordsCommit(id, &RecordBatch{Ops: ops[:n]})).Root.Gen
		ops = ops[n:]
	}
	return gen
}

func df245Spec(specs ...string) (out []IndexField) {
	for _, x := range specs {
		out = append(out, must2(idxSpec(x)))
	}
	return out
}

type df245Arm struct {
	id      string
	times   []time.Duration
	bytes   []int64
	edits   int64
	folded  int64
	runs    int
	rebuilt int
}

func df245Med[T int64 | time.Duration](x []T) T {
	x = slices.Clone(x)
	slices.Sort(x)
	if len(x) == 0 {
		return 0
	}
	return x[len(x)/2]
}

func df245Sum[T int64 | time.Duration](x []T) (n T) {
	for _, v := range x {
		n += v
	}
	return n
}

var df245Work = []struct {
	name string
	gens func(t *testing.T) []df236Gen
	defs []IndexDef
}{
	{"debian", df245Deb, []IndexDef{
		{Fields: df245Spec("section:text", "size:int:desc"), Include: df245Spec("version:text")},
		{Fields: df245Spec("maintainer:text")},
		{Fields: df245Spec("source:text", "version:text")},
		{Fields: df245Spec("depends:text")},
	}},
	{"orders", func(*testing.T) []df236Gen { return df236OrderGens() }, []IndexDef{
		{Fields: df245Spec("status:text", "updated:timestamp:desc")},
		{Fields: df245Spec("customer:text"), Include: df245Spec("total_cents:int")},
		{Fields: df245Spec("total_cents:int")},
	}},
	{"files", df245Files, []IndexDef{
		{Fields: df245Spec("ext:text", "bytes:int:desc")},
		{Fields: df245Spec("sha256:text")},
	}},
}

func TestDF245Lab(t *testing.T) {
	out := must2(os.Create(filepath.Join(os.Getenv("DF245_OUT"), "queries-"+os.Getenv("DF245_WORK")+".jsonl")))
	defer out.Close()
	enc := json.NewEncoder(out)
	for _, w := range df245Work {
		if w.name != os.Getenv("DF245_WORK") {
			continue
		}
		gens := w.gens(t)
		names := []string{"runs", "runs2", "base", "rebuild", "never"}
		var stores []*Store // one for each arm, for stores hold equal nodes once
		var dirs []string
		for range names {
			dirs = append(dirs, t.TempDir())
			stores = append(stores, b4OpenMaint(t, dirs[len(dirs)-1]))
		}
		s, dir := stores[0], dirs[0]
		src := newUUIDv7()
		var gen uint64
		var load time.Duration
		for _, s := range stores {
			must2(s.recordsCreateAs(src, ""))
			t0 := time.Now()
			gen = df245Commit(t, s, src, gens[0])
			load = time.Since(t0)
		}
		root := must2(s.RecordsRootAt(src, gen))
		t.Logf("== %s: %d generations, %d records, %d bytes of values, loaded in %v", w.name, len(gens), root.Records, root.ValueBytes, load.Round(time.Millisecond))
		type index struct {
			def  IndexDef
			arms []*df245Arm
		}
		var all []*index
		for _, d := range w.defs {
			d.Source = src
			x := &index{def: d}
			spec := ""
			for _, f := range d.Fields {
				spec += f.Path + map[bool]string{true: "-", false: " "}[f.Desc]
			}
			for k := range names {
				s, dir := stores[k], dirs[k]
				s.purgeReadCaches()
				var m0, m1 runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m0)
				before := df236DiskBytes(dir)
				t0 := time.Now()
				r := must2(s.IndexCreate(d, IndexRefreshOptions{}))
				el := time.Since(t0)
				runtime.ReadMemStats(&m1)
				if k == 0 {
					t.Logf("build %-28s %7v  index %8d bytes of keys and values, %8d in nodes, disk +%d, allocated %d MB, long postings %d", spec, el.Round(time.Millisecond),
						r.Root.KeyBytes+r.Root.ValueBytes, r.NodeBytes, df236DiskBytes(dir)-before, (m1.TotalAlloc-m0.TotalAlloc)>>20, r.State.Long)
				}
				x.arms = append(x.arms, &df245Arm{id: r.ID})
			}
			all = append(all, x)
		}
		var edits []int
		for gi, g := range gens[1:] {
			for _, s := range stores {
				gen = df245Commit(t, s, src, g)
			}
			edits = append(edits, len(g.puts)+len(g.dels))
			for _, x := range all {
				for k := range names {
					k = (k + gi) % len(names)
					a := x.arms[k]
					fold, dense := idxFoldBytes, idxRebuild
					if names[k] == "base" {
						idxFoldBytes = 1 << 40
					}
					if names[k] == "never" {
						idxRebuild = 1e9
					}
					t0 := time.Now()
					r := must2(stores[k].IndexRefresh(a.id, IndexRefreshOptions{Rebuild: names[k] == "rebuild"}))
					a.times = append(a.times, time.Since(t0))
					a.bytes = append(a.bytes, r.NodeBytes)
					idxFoldBytes, idxRebuild = fold, dense
					if r.How == "rebuilt" {
						a.rebuilt++
					}
					a.edits += r.Edits
					a.folded += r.Folded
					a.runs = max(a.runs, len(r.State.Runs))
				}
			}
		}
		slices.Sort(edits)
		t.Logf("source changes per generation: least %d, median %d, most %d", edits[0], edits[len(edits)/2], edits[len(edits)-1])
		for i, x := range all {
			for k, a := range x.arms {
				r := must2(stores[k].RecordsRootAt(a.id, 0))
				t.Logf("refresh index %d %-8s time median %8v most %8v sum %8v; node bytes written median %8d sum %9d; edits %d, folded %d, rebuilt %d, most runs %d, rows at end %d", i, names[k],
					df245Med(a.times).Round(time.Microsecond), slices.Max(a.times).Round(time.Millisecond), df245Sum(a.times).Round(time.Millisecond), df245Med(a.bytes), df245Sum(a.bytes), a.edits, a.folded, a.rebuilt, a.runs, r.Records)
			}
			must2(s.IndexVerify(t.Context(), x.arms[0].id, 0))
		}
		// Questions: for the oracle, and for time.
		rd := must2(s.RecordsOpen(src, 0))
		r := rand.New(rand.NewPCG(245, 245))
		n := 0
		for i, x := range all {
			ix := must2(s.IndexOpen(x.arms[0].id, 0))
			var tuples [][]IndexValue
			m := ix.merge(nil, "", "", false)
			for e, ok := m.live(); ok; e, ok = m.live() {
				if r.IntN(1+int(rd.root.Records)/400) == 0 {
					tuples = append(tuples, must2(ix.entry(e)).Tuple)
				}
			}
			ask := func(q IndexQuery) {
				h := sha256.New()
				rows := 0
				for {
					a := must2(s.IndexSelect(t.Context(), x.arms[0].id, 0, q, func(e IndexEntry) error {
						fmt.Fprintf(h, "%s\n%s\n", e.Key, e.Record.Value)
						rows++
						return nil
					}))
					if a.Next == "" {
						break
					}
					q.After = a.Next
				}
				js := func(vs ...IndexValue) []json.RawMessage { return ix.tuple(vs) }
				line := map[string]any{"work": w.name, "gens": len(gens), "fields": x.def.Fields, "eq": js(q.Eq...), "reverse": q.Reverse, "rows": rows, "sha256": hex.EncodeToString(h.Sum(nil))}
				for k, b := range map[string]*IndexBound{"from": q.From, "to": q.To} {
					if b != nil {
						line[k] = []any{idxToJSON(b.Value, x.def.Fields[len(q.Eq)].Type), b.Exclusive}
					}
				}
				mustOK(t, enc.Encode(line))
				n++
			}
			ask(IndexQuery{Values: true, Limit: 7001})
			for _, tp := range tuples[:min(len(tuples), 60)] {
				k := r.IntN(len(tp)) + 1
				ask(IndexQuery{Eq: tp[:k], Values: true, Reverse: r.IntN(2) == 0, Limit: 1 + r.IntN(900)})
				lo, hi := tp[k-1], tuples[r.IntN(len(tuples))][k-1]
				if hi < lo {
					lo, hi = hi, lo
				}
				ask(IndexQuery{Eq: tp[:k-1], From: &IndexBound{lo, r.IntN(2) == 0}, To: &IndexBound{hi, r.IntN(2) == 0}, Values: true, Limit: 2000})
			}
			// Time by size of the answer: a range from a random tuple on, by either plan, with and without caches.
			for _, want := range []int{1, 100, 1000, 10000, 40000} {
				if int64(want) > rd.root.Records {
					continue
				}
				var warm, cold, scan, only []time.Duration
				var pick string
				for try := range 5 {
					q := IndexQuery{From: &IndexBound{Value: tuples[(try*37)%(len(tuples)/3+1)][0]}, Limit: want, Values: true}
					if x.def.Fields[0].Desc {
						q.From, q.To = nil, q.From
					}
					one := func(q IndexQuery, cache bool) time.Duration {
						if !cache {
							s.purgeReadCaches()
						}
						t0 := time.Now()
						a := must2(s.IndexSelect(t.Context(), x.arms[0].id, 0, q, func(IndexEntry) error { return nil }))
						if q.Plan == "" {
							pick = a.Plan
						}
						return time.Since(t0)
					}
					one(q, true)
					q.Plan = "index"
					cold = append(cold, one(q, false))
					warm = append(warm, one(q, true))
					q.Values = false
					one(q, true)
					only = append(only, one(q, true))
					q.Plan, q.Values = "scan", true
					scan = append(scan, one(q, true))
				}
				t.Logf("query index %d, %5d records: postings+records warm %9v cold %9v, postings alone %9v, scan %9v; chosen: %s", i, want, df245Med(warm).Round(time.Microsecond),
					df245Med(cold).Round(time.Microsecond), df245Med(only).Round(time.Microsecond), df245Med(scan).Round(time.Microsecond), pick)
			}
			ix.Close()
		}
		rd.Close()
		t.Logf("%d queries for the oracle", n)
		rec := must2(os.Create(filepath.Join(os.Getenv("DF245_OUT"), "records-"+w.name+".jsonl")))
		bw := bufio.NewWriter(rec)
		must2(0, must2(s.RecordsOpen(src, 0)).lab245(bw))
		mustOK(t, errors.Join(bw.Flush(), rec.Close()))
		// What the indexes keep, history and last generation, after collection.
		for _, s := range stores[1:] {
			mustOK(t, s.Close())
		}
		pass := func() int64 {
			for range 4 {
				must2(s.maintainOnline(t.Context(), b4Opts()))
			}
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
			return df236DiskBytes(dir)
		}
		with := pass()
		for _, x := range all {
			must2(s.RecordsRetain(x.arms[0].id, 1))
		}
		last := pass()
		for _, x := range all {
			mustOK(t, s.RecordsDelete(x.arms[0].id))
		}
		none := pass()
		t.Logf("disk, settled: source history alone %d, with the last generation of each index +%d, with every generation of them +%d", none, last-none, with-none)
		mustOK(t, s.Close())
	}
}

func (rd *RecordsReader) lab245(w io.Writer) error {
	defer rd.Close()
	after := ""
	for {
		next, err := rd.Scan(RecordsScan{Values: true, After: after}, func(x Record) error { return json.NewEncoder(w).Encode(x) })
		if after = next; err != nil || next == "" {
			return err
		}
	}
}

// TestDF245Scale: an index of 1.5 million records in bounded memory, and what small changes of it cost.
func TestDF245Scale(t *testing.T) {
	const n = 1_500_000
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	r := rand.New(rand.NewPCG(245, 9))
	src := must2(s.RecordsCreate("")).ID
	val := func() []byte {
		return fmt.Appendf(nil, `{"u":"user-%d","t":%d}`, int(1e6/(1+1e4*r.Float64())), r.IntN(1<<30)) // users by a power law
	}
	for i := 0; i < n; {
		b := &RecordBatch{}
		for ; len(b.Ops) < 100000 && i < n; i++ {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("%09d", i), Value: val()})
		}
		must2(s.RecordsCommit(src, b))
	}
	var peak uint64
	watch := func(fn func()) time.Duration {
		runtime.GC()
		peak = 0
		stop, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			for {
				select {
				case <-stop:
					return
				case <-time.After(20 * time.Millisecond):
					var m runtime.MemStats
					runtime.ReadMemStats(&m)
					peak = max(peak, m.HeapAlloc)
				}
			}
		}()
		t0 := time.Now()
		fn()
		el := time.Since(t0)
		close(stop)
		<-done
		return el
	}
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	var res *IndexResult
	el := watch(func() {
		res = must2(s.IndexCreate(IndexDef{Source: src, Fields: df245Spec("u:text", "t:int:desc")}, IndexRefreshOptions{}))
	})
	t.Logf("build of %d records: %v, %d steps, heap %d MB before, at most %d MB; %d bytes of keys and values, %d node bytes written", n, el.Round(time.Millisecond), res.Steps,
		m.HeapAlloc>>20, peak>>20, res.Root.KeyBytes+res.Root.ValueBytes, res.NodeBytes)
	for _, k := range []int{20, 20, 20, 2000, 20, 50000, 20} {
		b := &RecordBatch{}
		seen := map[int]bool{}
		for len(b.Ops) < k {
			if i := r.IntN(n); !seen[i] {
				seen[i] = true
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("%09d", i), Value: val()})
			}
		}
		t0 := time.Now()
		must2(s.RecordsCommit(src, b))
		commit := time.Since(t0)
		el := watch(func() { res = must2(s.IndexRefresh(res.ID, IndexRefreshOptions{})) })
		t.Logf("%5d records changed: commit %9v, refresh %9v, %4d generations, %9d node bytes, %s, %d runs, heap at most %d MB", k, commit.Round(time.Microsecond), el.Round(time.Microsecond),
			res.Steps, res.NodeBytes, res.How, len(res.State.Runs), peak>>20)
	}
	t0 := time.Now()
	ans := must2(s.IndexSelect(t.Context(), res.ID, 0, IndexQuery{Eq: []IndexValue{IndexText("user-150")}, Limit: 100, Values: true}, func(IndexEntry) error { return nil }))
	t.Logf("100 of about %d records of one user: %v", ans.Estimate, time.Since(t0).Round(time.Microsecond))
}
