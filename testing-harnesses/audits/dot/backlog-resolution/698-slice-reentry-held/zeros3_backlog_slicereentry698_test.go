package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

type rank698Key struct{ graph, target [32]byte }
type rank698State struct {
	sync.Mutex
	active                                                   bool
	graph                                                    [32]byte
	graphSet                                                 bool
	graphTime, rank, repeatRank                              time.Duration
	calls, identicalInputs, identicalOutputs, changedOutputs int
	previous                                                 map[rank698Key][32]byte
	previousTarget                                           map[[32]byte][32]byte
}

var backlogRank698 rank698State

func rank698Graph(g *rgGraph, by map[string][]int32) [32]byte {
	h := sha256.New()
	var b []byte
	put := func(v uint64) { b = binary.LittleEndian.AppendUint64(b[:0], v); h.Write(b) }
	text := func(s string) { put(uint64(len(s))); h.Write([]byte(s)) }
	text(g.pol.Order)
	text(fmt.Sprint(g.pol.Region))
	put(uint64(g.pol.Candidates))
	put(uint64(len(g.nodes)))
	for i, n := range g.nodes {
		h.Write(n.sha[:])
		put(uint64(n.size))
		if n.live {
			put(1)
		} else {
			put(0)
		}
		if n.canon != nil {
			put(1)
		} else {
			put(0)
		}
		if n.obj == nil {
			put(0)
		} else {
			put(1)
			text(n.obj.bucket)
			text(n.obj.key)
			put(uint64(n.obj.t.UnixNano()))
			put(uint64(len(n.obj.man.Chunks)))
			for _, c := range n.obj.man.Chunks {
				text(c.SHA256)
				put(uint64(c.Length))
			}
		}
		put(uint64(g.rs.lvl[i]))
		put(uint64(len(g.rs.feats[i])))
		for _, f := range g.rs.feats[i] {
			put(f.h)
			put(uint64(f.pos))
			put(uint64(f.lvl))
		}
	}
	var keys []string
	for k := range by {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		text(k)
		put(uint64(len(by[k])))
		for _, v := range by[k] {
			put(uint64(v))
		}
	}
	var ids [][32]byte
	for k := range g.chunkRefs {
		ids = append(ids, k)
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for _, id := range ids {
		h.Write(id[:])
		put(uint64(g.chunkRefs[id]))
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}
func backlogRank698Record(g *rgGraph, v int32, by map[string][]int32, cands []rsCand, elapsed time.Duration) {
	r := &backlogRank698
	r.Lock()
	defer r.Unlock()
	if !r.active {
		return
	}
	if !r.graphSet {
		at := time.Now()
		r.graph = rank698Graph(g, by)
		r.graphTime = time.Since(at)
		r.graphSet = true
	}
	n := g.nodes[v]
	w := rgPW{b: rgSizeKey(n.sha, n.size)}
	for _, c := range cands {
		un := g.nodes[c.u]
		w.sha(un.sha)
		w.i(un.size)
		w.i(c.cov)
		w.i(c.w)
		w.u(uint64(c.lvl))
		w.u(uint64(len(c.bits)))
		for _, x := range c.bits {
			w.u(x)
		}
		w.u(uint64(len(c.share)))
		for _, x := range c.share {
			w.i(int64(x))
		}
	}
	out := sha256.Sum256(w.b)
	k := rank698Key{r.graph, n.sha}
	r.calls++
	r.rank += elapsed
	if previous, ok := r.previous[k]; ok {
		r.identicalInputs++
		r.repeatRank += elapsed
		if previous != out {
			panic("same observed ranking inputs differed")
		}
	}
	if previous, ok := r.previousTarget[n.sha]; ok {
		if previous == out {
			r.identicalOutputs++
		} else {
			r.changedOutputs++
		}
	}
	r.previous[k] = out
	r.previousTarget[n.sha] = out
}
func rank698Plan(r OptimizeReport) [32]byte {
	h := sha256.New()
	fmt.Fprintf(h, "%d/%d/%d/%d/%d", r.Nodes, r.Options, r.Planned.ComponentBytes, r.Planned.LogicalBytes, r.Planned.MetaBytes)
	cc := slices.Clone(r.Changes)
	slices.SortFunc(cc, func(a, b OptimizeChange) int {
		if a.SHA < b.SHA {
			return -1
		}
		if a.SHA > b.SHA {
			return 1
		}
		return 0
	})
	for _, c := range cc {
		fmt.Fprintf(h, "%s:%s:%s:%v:%d\n", c.SHA, c.From, c.To, c.Bases, c.Depth)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}
func TestBacklogNativeSliceReentry698(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_698_ROOT")
	source := filepath.Join(root, "ref72-structured/cldr-numbers")
	var bodies [][]byte
	seen := map[[32]byte]bool{}
	if e := filepath.WalkDir(source, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || len(bodies) >= 288 || filepath.Ext(p) != ".json" {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(b) >= 4096 && len(b) <= 8192 {
			sum := sha256.Sum256(b)
			if !seen[sum] {
				seen[sum] = true
				bodies = append(bodies, b)
			}
		}
		return nil
	}); e != nil || len(bodies) != 288 {
		t.Fatal("real CLDR cohort", len(bodies), e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		done := s.beginOp()
		in, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("f/%04d", i), in, "application/json", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinObject: 1, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", Discovery: "region", scopes: []optScope{{Bucket: "b", Prefix: "f/"}}, lean: true}
	r := &backlogRank698
	r.Lock()
	r.previous = map[rank698Key][32]byte{}
	r.previousTarget = map[[32]byte][32]byte{}
	r.Unlock()
	var final [32]byte
	for ix, budget := range []int64{256 << 10, 512 << 10, 1 << 20, 2 << 20, 0, 0} {
		pol := base
		pol.WorkBudget = budget
		pol.analyze = budget > 0
		pol.noPlanCache = ix == 5
		r.Lock()
		r.active = true
		r.graphSet = false
		r.graphTime = 0
		r.rank = 0
		r.repeatRank = 0
		r.calls = 0
		r.identicalInputs = 0
		r.identicalOutputs = 0
		r.changedOutputs = 0
		r.Unlock()
		at := time.Now()
		report, e := s.AuthorityOptimize(t.Context(), pol)
		wall := time.Since(at)
		if e != nil || report.Failed != 0 {
			t.Fatal("native plan", e, report.Failed)
		}
		r.Lock()
		r.active = false
		graph, gt, rt, repeat, calls, inp, out, changed := r.graph, r.graphTime, r.rank, r.repeatRank, r.calls, r.identicalInputs, r.identicalOutputs, r.changedOutputs
		r.Unlock()
		t.Logf("slice698 slice=%d budget=%d graph=%x fingerprint_wall=%s calls=%d rank_wall=%s identical_input_calls=%d rank_wall_for_identical=%s identical_outputs=%d changed_outputs=%d work=%d deferred=%d candidate=%.6f search=%.6f wall=%s reuse=%+v", ix, budget, graph, gt, calls, rt, inp, repeat, out, changed, report.WorkBytes, report.Deferred, report.CandidateSeconds, report.SearchSeconds, wall, report.Reuse)
		if ix == 4 {
			if report.Deferred != 0 {
				t.Fatal("unbounded continuation deferred")
			}
			final = rank698Plan(report)
		}
		if ix == 5 && rank698Plan(report) != final {
			t.Fatal("cached continuation final differs from independently recomputed plan", rank698Plan(report), final)
		}
	}
	for i, b := range bodies {
		_, m, e := s.headServed("b", fmt.Sprintf("f/%04d", i))
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, int64(len(b)))
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("native full corpus", i, e)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
}
