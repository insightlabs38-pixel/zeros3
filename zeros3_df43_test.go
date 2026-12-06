package main

// DF43: scale-proportional planning memory and protected-set merge.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestDF43BaseMajorTrialsExact: warmVerify matches every locality's trial program of a block's predicted singles
// base-major, with one private index per base. The graph (every option of every node, in order) is the one the
// target-by-target path builds, at block sizes from one target to the whole store, with and without the plan
// cache, for families at and above the candidate count; and the trials are taken (not recomputed).
func TestDF43BaseMajorTrialsExact(t *testing.T) {
	l := newAuthLab(t)
	for fam := range 4 {
		versions := 5 // <= Candidates + 1: every other version is a single, no shortlist verification
		if fam == 3 {
			versions = 8 // above: shortlists are verified (DF28 preEst) and trials predicted from the ranking
		}
		var v []byte
		if fam%2 == 0 {
			v = b5Text(uint64(4300+fam), 80<<10+fam*7<<10)
		} else {
			v = genRandomBytes(int64(4300+fam), 96<<10)
		}
		for i := range versions {
			l.put(fmt.Sprintf("fam%d/k", fam), v)
			v = b5Mutate(v, uint64(fam*100+i), 6)
		}
	}
	l.reclaim()
	orig := rgWarmBlockBytes
	t.Cleanup(func() { rgWarmBlockBytes = orig })
	for _, cache := range []bool{false, true} {
		pol := func(p OptimizePolicy) OptimizePolicy {
			if !cache {
				p = df24NoCache(p)
			}
			os.RemoveAll(filepath.Join(l.s.root, rgPlanCacheDir))
			return p
		}
		ref := df24Graph(t, l.s, pol(OptimizePolicy{noWarmVerify: true}))
		if ref.preTaken != 0 {
			t.Fatal("control took trial programs")
		}
		for _, blk := range []int64{1, 200 << 10, 64 << 20} {
			rgWarmBlockBytes = blk
			g := df24Graph(t, l.s, pol(OptimizePolicy{}))
			if df24Sig(g) != df24Sig(ref) || g.disc.Verified != ref.disc.Verified {
				t.Fatalf("cache=%v block=%d: graph differs (verified %d vs %d)", cache, blk, g.disc.Verified, ref.disc.Verified)
			}
			if g.preTaken == 0 {
				t.Fatalf("cache=%v block=%d: no trial program was matched ahead", cache, blk)
			}
			if g.preJobs.Load() == 0 || g.xidx.gets.Load() >= ref.xidx.gets.Load() {
				t.Fatalf("cache=%v block=%d: %d jobs without an index; %d index lookups, control %d", cache, blk, g.preJobs.Load(), g.xidx.gets.Load(), ref.xidx.gets.Load())
			}
			if len(g.preOps) != 0 {
				t.Fatalf("cache=%v block=%d: %d trial programs matched ahead were never taken", cache, blk, len(g.preOps))
			}
		}
	}
	// a warm plan cache: pairs whose options it holds are not matched ahead at all
	rgWarmBlockBytes = orig
	df24Graph(t, l.s, OptimizePolicy{})
	g := df24Graph(t, l.s, OptimizePolicy{})
	ref := df24Graph(t, l.s, OptimizePolicy{noWarmVerify: true})
	if df24Sig(g) != df24Sig(ref) || g.preTaken != 0 || len(g.preOps) != 0 {
		t.Fatalf("warm cache: equal=%v taken=%d left=%d", df24Sig(g) == df24Sig(ref), g.preTaken, len(g.preOps))
	}
}

// TestDF43OptimizeOutcomeExact applies the serving optimizer with and without the base-major trials on the same
// store content and compares every published record and the reads.
func TestDF43OptimizeOutcomeExact(t *testing.T) {
	var sigs [2]string
	for arm, noWarm := range []bool{true, false} {
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		cur := map[string][]byte{}
		for i := range 6 {
			k := fmt.Sprintf("f%d", i)
			if i%3 == 2 {
				cur[k] = genRandomBytes(int64(4400+i), 200<<10)
			} else {
				cur[k] = b5Text(uint64(4400+i), 150<<10)
			}
			for v := range 4 {
				if v > 0 {
					cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
				}
				_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
				mustOK(t, err)
			}
		}
		pol := defaultServeOptimizePolicy()
		pol.noWarmVerify = noWarm
		rep, err := s.AuthorityOptimize(t.Context(), pol)
		mustOK(t, err)
		if rep.Applied == 0 {
			t.Fatalf("arm %d: nothing applied", arm)
		}
		for k, want := range cur {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("arm %d %s: %v", arm, k, err)
			}
		}
		sigs[arm] = df39Outcome(t, s)
		mustOK(t, s.Close())
	}
	if sigs[0] != sigs[1] {
		t.Fatalf("outcome differs:\n%s\n%s", sigs[0], sigs[1])
	}
}

// TestDF43RecycledIndexEqualsFresh: an index built into a recycled table (left dirty by an earlier index) is the
// fresh index; a recycled table that is too small is not used, and the table is taken from the caller.
func TestDF43RecycledIndexEqualsFresh(t *testing.T) {
	p := dwDcoreDefaultParams()
	dirty, err := dwDcoreBuildIndex([][]byte{genRandomBytes(1, 600<<10)}, p)
	mustOK(t, err)
	for _, b := range [][]byte{b5Text(2, 500<<10), genRandomBytes(3, 300<<10), b5Text(4, 40<<10)} {
		want, err := dwDcoreBuildIndex([][]byte{b}, p)
		mustOK(t, err)
		buf := slices.Clone(dirty.table)
		got, err := dwDcoreBuildIndexInto([][]byte{b}, p, &buf)
		mustOK(t, err)
		if buf != nil {
			t.Fatal("recycled table not taken")
		}
		if !slices.Equal(got.table, want.table) || got.Anchors != want.Anchors || got.Dropped != want.Dropped {
			t.Fatalf("recycled index differs (%d bytes)", len(b))
		}
		if len(got.table) < len(dirty.table) && &got.table[0] != &dirty.table[0] && cap(got.table) == len(got.table) {
			t.Fatal("a large enough recycled table was not reused")
		}
	}
	small := make([]uint64, 16)
	got, err := dwDcoreBuildIndexInto([][]byte{b5Text(5, 200<<10)}, p, &small)
	mustOK(t, err)
	want, _ := dwDcoreBuildIndex([][]byte{b5Text(5, 200<<10)}, p)
	if !slices.Equal(got.table, want.table) {
		t.Fatal("index differs when the recycled table is too small")
	}
	var pool dwDcoreTables
	pool.keep = 1
	pool.give(make([]uint64, 8))
	pool.give(make([]uint64, 8))
	if len(pool.free) != 1 || pool.take() == nil || pool.take() != nil {
		t.Fatal("table pool keeps more than keep tables")
	}
}

// df43RefUnion is the DF38 protected set: concatenate every root's entries, sort, drop repeats.
func df43RefUnion(roots [][]remoteRootEntry) []remoteRootEntry {
	var all []remoteRootEntry
	for _, r := range roots {
		all = append(all, r...)
	}
	slices.SortStableFunc(all, func(a, b remoteRootEntry) int { return a.less(b) })
	return slices.CompactFunc(all, func(a, b remoteRootEntry) bool { return a.less(b) == 0 })
}

// TestDF43ProtectedMergeOracle: the k-way merge of validated roots is the DF38 sort-and-compact union for 0, 1,
// 3 and 40 roots (overlapping, disjoint, nested, empty, one kind only); has() answers every probe, member or not,
// as the union does, and sizes are those of the earliest root naming an object.
func TestDF43ProtectedMergeOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(43, 1))
	id := func(i int) (b [32]byte) {
		b[0], b[1], b[2], b[3] = byte(i>>24), byte(i>>16), byte(i>>8), byte(i)
		b[31] = byte(i * 7)
		return
	}
	for trial := range 60 {
		nroots := []int{0, 1, 3, 40}[trial%4]
		space := 1 + rng.IntN(3000)
		var roots [][]remoteRootEntry
		var pb remoteProtectedBuilder
		for r := range nroots {
			var es []remoteRootEntry
			lo, hi := rng.IntN(space), rng.IntN(space)
			if lo > hi {
				lo, hi = hi, lo
			}
			for i := lo; i < hi; i++ {
				if rng.IntN(3) == 0 {
					continue
				}
				kind := byte(1)
				if trial%5 != 0 && i%2 == 1 { // trial%5 == 0: packs only
					kind = 2
				}
				e := remoteRootEntry{Kind: kind, ID: id(i), Size: int64(1 + i)}
				if kind == 2 {
					e.SHA256 = e.ID
				} else {
					e.SHA256 = id(i + 1)
				}
				es = append(es, e)
			}
			slices.SortFunc(es, func(a, b remoteRootEntry) int { return a.less(b) })
			m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: fmt.Sprintf("20261206-0300%02d-0123456789abcdef", r), StoreID: "s", Created: time.Unix(1, 0), InventoryBytes: 1, Entries: es}
			b, err := m.encode()
			mustOK(t, err)
			got, err := pb.decode(b)
			mustOK(t, err)
			if got.Objects != int64(len(es)) || got.Entries != nil {
				t.Fatalf("trial %d root %d: header objects %d, want %d", trial, r, got.Objects, len(es))
			}
			roots = append(roots, es)
		}
		p := pb.finish(nroots)
		want := df43RefUnion(roots)
		if p.objects() != len(want) {
			t.Fatalf("trial %d: %d protected, want %d", trial, p.objects(), len(want))
		}
		var wantBytes int64
		k := [3]int{}
		for _, e := range want {
			g := p.ids[e.Kind][k[e.Kind]]
			k[e.Kind]++
			if g.ID != e.ID || g.Size != e.Size {
				t.Fatalf("trial %d: entry %x differs", trial, e.ID[:4])
			}
			wantBytes += e.Size
		}
		if p.bytes() != wantBytes {
			t.Fatalf("trial %d: bytes %d, want %d", trial, p.bytes(), wantBytes)
		}
		for i := -1; i <= space; i++ {
			for kind := byte(1); kind <= 2; kind++ {
				e := remoteRootEntry{Kind: kind, ID: id(i)}
				_, in := slices.BinarySearchFunc(want, e, func(a, b remoteRootEntry) int { return a.less(b) })
				if p.has(e.key()) != in {
					t.Fatalf("trial %d: has(%s) = %v, want %v", trial, e.key(), !in, in)
				}
			}
		}
	}
	// conflicting sizes for one object across roots: the earliest root's size, deterministically
	a := []remoteProtID{{ID: id(1), Size: 10}, {ID: id(2), Size: 20}}
	b := []remoteProtID{{ID: id(1), Size: 11}, {ID: id(3), Size: 30}}
	if got := mergeSortedIDs([][]remoteProtID{a, b}); len(got) != 3 || got[0].Size != 10 {
		t.Fatalf("merge %v", got)
	}
	if got := mergeSortedIDs([][]remoteProtID{b, a}); len(got) != 3 || got[0].Size != 11 {
		t.Fatalf("merge %v", got)
	}
}

// TestDF43ProtectedSetValidatesEveryRoot: a malformed, truncated, reordered or rebound root anywhere in the list
// (the last one included) fails the whole set before any set exists, through the collector's own loader.
func TestDF43ProtectedSetValidatesEveryRoot(t *testing.T) {
	enc := func(backup string, es []remoteRootEntry) []byte {
		m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: backup, StoreID: "s", Created: time.Unix(1, 0), InventoryBytes: 1, Entries: es}
		b, err := m.encode()
		mustOK(t, err)
		return b
	}
	e := func(i byte) remoteRootEntry {
		var x remoteRootEntry
		x.Kind, x.ID[0], x.Size, x.SHA256[1] = 1, i, int64(i)+1, i
		return x
	}
	good := enc("20261206-030000-0123456789abcdef", []remoteRootEntry{e(1), e(2)})
	late := enc("20261206-030001-0123456789abcdef", []remoteRootEntry{e(3), e(4)})
	bad := map[string][]byte{"flipped": slices.Clone(late), "truncated": late[:len(late)-40]}
	bad["flipped"][len(late)/2] ^= 1
	// unsorted, resealed with a valid digest
	us := slices.Clone(late)
	body := us[:len(us)-32]
	off := len(body) - 2*remoteRootEntryBytes
	tmp := slices.Clone(body[off : off+remoteRootEntryBytes])
	copy(body[off:], body[off+remoteRootEntryBytes:])
	copy(body[len(body)-remoteRootEntryBytes:], tmp)
	sum := sha256.Sum256(body)
	copy(us[len(us)-32:], sum[:])
	bad["unsorted"] = us
	for name, b := range bad {
		var pb remoteProtectedBuilder
		if _, err := pb.decode(good); err != nil {
			t.Fatal(err)
		}
		if _, err := pb.decode(b); err == nil {
			t.Fatalf("%s: a damaged late root was accepted", name)
		}
	}
	if _, err := decodeRemoteRootManifest(us); err == nil {
		t.Fatal("DF38 decoder accepts the unsorted root")
	}
	// the decoders agree on every prefix of a valid root (each truncation is refused by both)
	for n := 0; n < len(good); n += 7 {
		_, e1 := decodeRemoteRootManifest(good[:n])
		var pb remoteProtectedBuilder
		_, e2 := pb.decode(good[:n])
		if (e1 == nil) != (e2 == nil) {
			t.Fatalf("prefix %d: decoders disagree (%v / %v)", n, e1, e2)
		}
	}
}

// TestDF43TableAdmission: the table size estimate is the size BuildIndex allocates, and admission bounds the bytes
// in use (one table always fits).
func TestDF43TableAdmission(t *testing.T) {
	p := dwDcoreDefaultParams()
	for _, n := range []int{0, 15, 16, 5000, 300 << 10, 1 << 20, 3<<20 + 17} {
		x, err := dwDcoreBuildIndex([][]byte{genRandomBytes(int64(n), n)}, p)
		mustOK(t, err)
		if got := dwDcoreTableBytes(int64(n), p); got != int64(len(x.table))*8 {
			t.Fatalf("%d bytes: estimate %d, table %d", n, got, len(x.table)*8)
		}
	}
	tb := &dwDcoreTables{budget: 100}
	tb.admit(500) // over budget alone: admitted
	done := make(chan struct{})
	go func() { tb.admit(10); close(done) }()
	select {
	case <-done:
		t.Fatal("admitted past the budget")
	case <-time.After(50 * time.Millisecond):
	}
	tb.release(500)
	<-done
	tb.admit(90)
	if tb.used != 100 {
		t.Fatalf("used %d", tb.used)
	}
}

// FuzzDF43ProtectedDecode: the collector's builder accepts exactly what the DF38 decoder accepts, and keeps exactly
// the accepted entries' IDs and sizes, by kind and in order.
func FuzzDF43ProtectedDecode(f *testing.F) {
	good := df38FuzzManifest()
	f.Add(good)
	f.Add(good[:len(good)-32])
	f.Fuzz(func(t *testing.T, b []byte) {
		sum := sha256.Sum256(b)
		for _, in := range [][]byte{b, append(append([]byte(nil), b...), sum[:]...)} {
			m, err := decodeRemoteRootManifest(in)
			var pb remoteProtectedBuilder
			h, err2 := pb.decode(in)
			if (err == nil) != (err2 == nil) {
				t.Fatalf("decoders disagree: %v / %v", err, err2)
			}
			if err != nil {
				continue
			}
			if h.Objects != int64(len(m.Entries)) {
				t.Fatalf("objects %d, entries %d", h.Objects, len(m.Entries))
			}
			p := pb.finish(1)
			k := [3]int{}
			for _, e := range m.Entries {
				g := p.ids[e.Kind][k[e.Kind]]
				k[e.Kind]++
				if g.ID != e.ID || g.Size != e.Size {
					t.Fatal("kept entry differs")
				}
			}
			if k[1]+k[2] != p.objects() {
				t.Fatal("extra kept entries")
			}
		}
	})
}

// TestDF43BaseMajorUnreadableBase: a base whose bytes cannot be read when its block is matched (a chunk removed) and
// a pass canceled mid-block leave its targets to match their own trials; nothing panics, the read failure is
// counted, and the graph is the target-by-target control's on the same damaged store.
func TestDF43BaseMajorUnreadableBase(t *testing.T) {
	l := newAuthLab(t)
	var first []byte
	for fam := range 2 {
		v := b5Text(uint64(4500+fam), 90<<10)
		for i := range 5 {
			l.put(fmt.Sprintf("fam%d/k", fam), v)
			if fam == 0 && i == 2 {
				first = slices.Clone(v)
			}
			v = b5Mutate(v, uint64(fam*100+i), 6)
		}
	}
	l.reclaim()
	// remove one chunk of a middle version of family 0
	var victim [32]byte
	mustOK(t, l.s.eachLiveManifest(nil, func(lm liveMan) error {
		if lm.man.TotalLength == int64(len(first)) && victim == ([32]byte{}) {
			victim, _ = decodeHexSHA256(lm.man.Chunks[len(lm.man.Chunks)/2].SHA256)
		}
		return nil
	}))
	if victim == ([32]byte{}) {
		t.Fatal("no victim chunk")
	}
	removeChunkAnyLayout(t, l.s, victim)
	ref := df24Graph(t, l.s, df24NoCache(OptimizePolicy{noWarmVerify: true}))
	g := df24Graph(t, l.s, df24NoCache(OptimizePolicy{}))
	if df24Sig(g) != df24Sig(ref) {
		t.Fatal("graph differs from the control on a store with an unreadable base")
	}
	// canceled at every successive cancellation check of the pass (warmVerify's per-base check included): an
	// error, never a panic
	for k := int64(0); k < 400; k += 5 {
		ctx := &df43CountCtx{Context: context.Background(), left: k}
		g, err := l.s.rgBuild(ctx, df24Policy(df24NoCache(OptimizePolicy{})).norm())
		if err == nil {
			err = g.generate(ctx)
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled after %d checks: %v", k, err)
		}
	}
}

// df43CountCtx reports cancellation from its left+1-th Err call on.
type df43CountCtx struct {
	context.Context
	left int64
	mu   sync.Mutex
}

func (c *df43CountCtx) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.left <= 0 {
		return context.Canceled
	}
	c.left--
	return nil
}
