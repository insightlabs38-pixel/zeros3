package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"testing"
)

// DF153: the proofs of one operation share what they read and decode (authProofSet); an optimizer pass does not repeat
// rankings' searches, indexes and prices nobody needs.

// df153Records is a history whose blocks move between versions, as delta records over shared bases, bases first.
func df153Records(t *testing.T) (*authLab, []*authRecord) {
	l := newAuthLab(t)
	const n, block = 6, 24 << 10
	var parts [][]byte
	for i := range 64 {
		parts = append(parts, b5Text(uint64(15300+i), block))
	}
	r := rand.New(rand.NewPCG(153, 1))
	for v := range n {
		for range 12 {
			i, j := r.IntN(len(parts)), r.IntN(len(parts))
			parts[i], parts[j] = parts[j], parts[i]
		}
		parts[r.IntN(len(parts))] = b5Text(uint64(15400+v), block)
		l.put("cur/"+string(rune('a'+v)), bytes.Join(parts, nil))
	}
	l.migrate(AuthPolicy{MinSaving: 0.02, MaxDepth: 2, MaxBases: 1, AllowDelta: true, Order: "oldest"})
	fs, err := l.s.authFiles()
	mustOK(t, err)
	var rs []*authRecord
	for _, f := range fs {
		if rec, _ := l.s.authLoad(f); rec != nil && rec.Form == authFormDelta {
			rs = append(rs, rec)
		}
	}
	if len(rs) < 3 {
		if authCommitHook != nil {
			t.Skip("retire-all: objects are committed as pins, so migration builds no deltas")
		}
		t.Fatalf("%d delta records", len(rs))
	}
	slices.SortFunc(rs, func(a, b *authRecord) int {
		return cmp.Or(cmp.Compare(a.Depth, b.Depth), bytes.Compare(a.SHA[:], b.SHA[:]))
	})
	return l, rs
}

func df153Released(t *testing.T) {
	t.Helper()
	if n := authProofHeld.Load(); n != 0 {
		t.Fatalf("%d pool bytes still held", n)
	}
}

// A set reads each shared chunk once, whatever number of records it proves, reports the same logical reads as a proof
// alone (admission prices those), stays in its budgets and gives them back.
func TestDF153ProofSetReadsOnce(t *testing.T) {
	l, rs := df153Records(t)
	ctx := context.Background()
	var alone, together, distinct int64
	seen := map[[32]byte]bool{}
	for _, r := range rs {
		chunks, err := l.s.authClosureOrder(r.SHA, nil)
		mustOK(t, err)
		for _, c := range chunks {
			for _, p := range c.Pieces {
				if !seen[p.SHA] {
					seen[p.SHA] = true
					distinct += p.Len
				}
			}
		}
	}
	batch := l.s.newAuthProofSet()
	defer batch.close()
	for _, r := range rs {
		one := l.s.newAuthProofSet()
		_, _, err := one.prove(ctx, r, nil, 2, nil)
		mustOK(t, err)
		alone += one.pool.loaded
		one.close()
		one.pool.cap = 0 // shares nothing, not even between a proof and its own probes
		_, p1, err := one.prove(ctx, r, nil, 2, nil)
		mustOK(t, err)
		var out bytes.Buffer
		_, p2, err := batch.prove(ctx, r, nil, 2, &out)
		mustOK(t, err)
		if p1 != p2 || int64(out.Len()) != r.Size || sha256.Sum256(out.Bytes()) != r.SHA {
			t.Fatalf("%d bytes of %d, probes %.0f alone, %.0f in the batch", out.Len(), r.Size, p1, p2)
		}
		if batch.pool.used != authProofHeld.Load() || batch.pool.used > batch.pool.cap {
			t.Fatalf("pool %d of %d, held %d", batch.pool.used, batch.pool.cap, authProofHeld.Load())
		}
	}
	if together = batch.pool.loaded; together > distinct || together >= alone || authCommitHook == nil && 2*together > alone {
		t.Fatalf("a batch read %d bytes, the closures hold %d, proofs alone read %d", together, distinct, alone)
	}
	batch.close()
	df153Released(t)

	// no room: other sets hold the process budget, or the set's own is smaller than a chunk
	authProofHeld.Add(verifyReuseBudget())
	_, _, err := batch.prove(ctx, rs[0], nil, 2, nil)
	mustOK(t, err)
	if batch.pool.used != 0 {
		t.Fatalf("kept %d bytes beyond the process budget", batch.pool.used)
	}
	authProofHeld.Add(-verifyReuseBudget())
	for _, n := range []int64{0, 100 << 10} {
		tight := l.s.newAuthProofSet()
		tight.pool.cap = n
		for _, r := range rs {
			_, _, err := tight.prove(ctx, r, nil, 0, nil)
			mustOK(t, err)
		}
		if tight.pool.used > n {
			t.Fatalf("%d bytes kept of %d", tight.pool.used, n)
		}
		tight.close()
	}
	df153Released(t)
}

// What a warm set knows never proves a record: another candidate of the same content and generation, a dependency that
// left the store, a damaged chunk of the candidate itself, a canceled proof.
func TestDF153ProofSetProvesEachRecord(t *testing.T) {
	l, rs := df153Records(t)
	s, ctx := l.s, context.Background()
	ps := s.newAuthProofSet()
	defer df153Released(t)
	defer ps.close()
	rec := rs[0]
	_, _, err := ps.prove(ctx, rec, nil, 2, nil)
	mustOK(t, err)

	// The same digest, size, generation, bases and piece lengths, but an envelope with one other program: every frame
	// index the set holds for the good candidate exists here too.
	blob, err := s.authRecordBlob(rec)
	mustOK(t, err)
	h, more, err := xdParseHeader(blob)
	if err != nil || more {
		t.Skipf("the lab's delta is no in-memory envelope: %v", err)
	}
	bad := 0
	for i, f := range h.frames {
		for at := f.poff; at < f.poff+f.plen; at += max(1, f.plen/3) {
			forged := bytes.Clone(blob)
			forged[at] ^= 1
			ends, sum := []int{}, 0
			for _, p := range rec.Pieces {
				sum += int(p.Len)
				ends = append(ends, sum)
			}
			var ps2 []authPiece
			b := s.newCASBatch()
			for k, end := range ends {
				from := 0
				if k > 0 {
					from = ends[k-1]
				}
				sum, err := b.Add(forged[from:end])
				mustOK(t, err)
				ps2 = append(ps2, authPiece{sum, int64(end - from)})
			}
			mustOK(t, b.Flush())
			c := *rec
			c.Pieces = ps2
			if _, _, err := ps.prove(ctx, &c, nil, 0, nil); err == nil {
				t.Fatalf("a candidate with a changed frame %d was proved", i)
			}
			bad++
		}
	}
	if bad == 0 {
		t.Fatal("no candidate forged")
	}
	if _, _, err := ps.prove(ctx, rec, nil, 2, nil); err != nil {
		t.Fatalf("the good candidate after bad ones: %v", err)
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := ps.prove(stop, rec, nil, 0, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled proof: %v", err)
	}

	// its own chunk is damaged; the set has proved another record of the history, but has not read this chunk
	var other *authRecord
	var own [32]byte
	for k := len(rs) - 1; k > 0 && other == nil; k-- { // the deepest record that is no dependency of one before it
		rec, own = rs[k], rs[k].Pieces[len(rs[k].Pieces)-1].SHA
		cl, err := s.authClosureOrder(rs[0].SHA, nil)
		mustOK(t, err)
		if !slices.ContainsFunc(cl, func(c *authRecord) bool {
			return slices.ContainsFunc(c.Pieces, func(p authPiece) bool { return p.SHA == own })
		}) {
			other = rs[0]
		}
	}
	if other == nil {
		t.Fatal("no record with a chunk of its own")
	}
	cold := s.newAuthProofSet()
	defer cold.close()
	_, _, err = cold.prove(ctx, other, nil, 0, nil)
	mustOK(t, err)
	corruptChunkAnyLayout(t, s, own)
	if _, _, err := cold.prove(ctx, rec, nil, 0, nil); err == nil {
		t.Fatal("proved over a damaged chunk of its own")
	}
	if _, _, err := cold.prove(ctx, other, nil, 0, nil); err != nil {
		t.Fatalf("an intact record beside it: %v", err)
	}
}

// A chunk the set holds is used only while the store has it.
func TestDF153ProofSetMissingChunk(t *testing.T) {
	l, rs := df153Records(t)
	s, ctx := l.s, context.Background()
	rec := rs[0]
	data, err := s.casRead(rec.Pieces[0].SHA)
	mustOK(t, err)
	ps := s.newAuthProofSet()
	defer ps.close()
	_, _, err = ps.prove(ctx, rec, nil, 0, nil)
	mustOK(t, err)
	if ps.pool.get(&rec.Pieces[0].SHA, rec.Pieces[0].Len) == nil {
		t.Fatal("the set does not hold the chunk")
	}
	if _, packed := s.packLookup(rec.Pieces[0].SHA); packed {
		t.Skip("packed: the chunk cannot be removed alone")
	}
	mustOK(t, os.Remove(s.chunkPath(rec.Pieces[0].SHA)))
	if _, _, err := ps.prove(ctx, rec, nil, 0, nil); err == nil {
		t.Fatal("proved over a chunk the store no longer has")
	}
	_, err = s.casWrite(data)
	mustOK(t, err)
	_, _, err = ps.prove(ctx, rec, nil, 0, nil)
	mustOK(t, err)
}

// Concurrent proofs in one set, and sets that end while others work.
func TestDF153ProofSetConcurrent(t *testing.T) {
	l, rs := df153Records(t)
	shared := l.s.newAuthProofSet()
	shared.pool.cap = 1 << 20
	var wg sync.WaitGroup
	for w := range 6 {
		wg.Go(func() {
			ps := shared
			for k := range 2 * len(rs) {
				if w%2 == 1 {
					ps = l.s.newAuthProofSet()
				}
				if _, _, err := ps.prove(context.Background(), rs[(k+w)%len(rs)], nil, 1, nil); err != nil {
					t.Error(err)
				}
				if w%2 == 1 || k%5 == 4 {
					ps.close()
				}
			}
		})
	}
	wg.Wait()
	shared.close()
	df153Released(t)
}

// df153Rank is the ranking as it was: maps for scores, one search per fingerprint and shortlisted base.
func df153Rank(x *rsIndex, v int32, size int64, ok func(int32) bool, extra, share []int32) []rsCand {
	tf := x.feats[v]
	if len(tf) == 0 {
		return nil
	}
	lt := x.lvl[v]
	rare, common := map[int32]int64{}, map[int32]int64{}
	for _, f := range tf {
		ps := x.postings(f.h)
		n := 0
		for _, u := range ps {
			if u == v || f.lvl < x.lvl[u] {
				continue
			}
			w := int64(1) << max(lt, x.lvl[u])
			if len(ps) <= x.p.Rare+1 {
				rare[u] += w
			} else if n++; n <= x.p.Rare {
				common[u] += w
			} else {
				break
			}
		}
	}
	top := func(m map[int32]int64, k int) (out []int32) {
		for u := range m {
			if ok(u) {
				out = append(out, u)
			}
		}
		slices.SortFunc(out, func(a, b int32) int { return cmp.Or(cmp.Compare(m[b], m[a]), cmp.Compare(a, b)) })
		return out[:min(len(out), k)]
	}
	short := append(top(rare, x.p.Short), top(common, max(2, x.p.Short/6))...)
	for _, u := range extra {
		if u != v && ok(u) {
			short = append(short, u)
		}
	}
	slices.Sort(short)
	var out []rsCand
	for _, u := range slices.Compact(short) {
		l := max(lt, x.lvl[u])
		c := rsCand{u: u, bits: make([]uint64, (len(tf)+63)/64), w: int64(1) << l, lvl: l, share: share}
		for i, f := range tf {
			if f.lvl >= l && rsHolds(x.postings(f.h), u) {
				c.bits[i/64] |= 1 << (i % 64)
				c.cov += c.weight(i)
			}
		}
		if c.cov = min(c.cov, size); c.cov > 0 {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b rsCand) int { return cmp.Or(cmp.Compare(b.cov, a.cov), cmp.Compare(a.u, b.u)) })
	return out
}

func TestDF153RankEqualsReference(t *testing.T) {
	r := rand.New(rand.NewPCG(153, 2))
	cases := 0
	for _, nodes := range []int{2, 9, 60, 700} {
		for range 6 {
			p := rsDefaultParams()
			p.Rare, p.Short = 1+r.IntN(16), 1+r.IntN(24)
			pool := make([]uint64, 1+r.IntN(400))
			for i := range pool {
				pool[i] = r.Uint64()
			}
			feats, lvl := make([][]rsFeat, nodes), make([]uint8, nodes)
			for v := range feats {
				lvl[v] = uint8(4 + r.IntN(4))
				seen := map[uint64]bool{}
				for range r.IntN(300) {
					h := r.Uint64()
					if r.IntN(4) > 0 { // held by many, some by nearly all
						h = pool[int(float64(len(pool))*math.Pow(r.Float64(), 3))]
					}
					if !seen[h] {
						seen[h] = true
						feats[v] = append(feats[v], rsFeat{h: h, lvl: lvl[v] + uint8(r.IntN(5))})
					}
				}
			}
			x := newRSIndex(p, feats, lvl)
			for range 40 {
				v := int32(r.IntN(nodes))
				no := int32(r.IntN(nodes))
				ok := func(u int32) bool { return u != no }
				extra := []int32{int32(r.IntN(nodes)), int32(r.IntN(nodes)), v}
				var share []int32
				if r.IntN(2) == 0 {
					for range feats[v] {
						share = append(share, int32(r.IntN(5)))
					}
				}
				size := int64(1) << (8 + r.IntN(20))
				got, want := x.rank(v, size, ok, extra, share), df153Rank(x, v, size, ok, extra, share)
				if !slices.EqualFunc(got, want, func(a, b rsCand) bool {
					return a.u == b.u && a.cov == b.cov && a.w == b.w && a.lvl == b.lvl && slices.Equal(a.bits, b.bits) && slices.Equal(a.share, b.share)
				}) {
					t.Fatalf("%d nodes, content %d: %d candidates, reference %d", nodes, v, len(got), len(want))
				}
				cases += len(want)
			}
		}
	}
	if cases < 1000 {
		t.Fatalf("only %d candidates compared", cases)
	}
}

// The oracle keeps the combination it kept when it priced the reads of every one before asking whether it is one,
// and prices fewer.
func TestDF153OracleChecksFirst(t *testing.T) {
	l := df24Lab(t)
	saved := int64(0)
	for _, w := range []struct{ read, whole float64 }{{0, 0}, {40, 0}, {40, 0.2}} {
		g := df24Graph(t, l.s, OptimizePolicy{ReadWeight: w.read, WholeWeight: w.whole})
		g.pc, g.rtab = nil, nil // count every price
		const limit = 1 << 11
		var part []int32
		prod, tried := 1, 0
		for v := range g.nodes {
			k := len(g.nodes[v].opts)
			if k < 2 {
				continue
			}
			if prod*k <= limit {
				part, prod = append(part, int32(v)), prod*k
				continue
			}
			tried++
			a, b := newRGEval(g, g.currentSel()), newRGEval(g, g.currentSel())
			g.readMemo = rgReadMemo{}
			if !a.oracle(part, limit) {
				t.Fatal("refused")
			}
			now := g.readMemo.miss
			g.readMemo = rgReadMemo{}
			df153Oracle(b, part)
			if saved += g.readMemo.miss - now; g.readMemo.miss < now {
				t.Fatalf("priced %d reads, before %d", now, g.readMemo.miss)
			}
			if !slices.Equal(a.sel, b.sel) || math.Abs(a.objective()-b.objective()) > 1e-3 {
				t.Fatalf("weights %v: selections differ: %f and %f", w, a.objective(), b.objective())
			}
			part, prod = nil, 1
		}
		if tried == 0 {
			t.Fatal("no partition")
		}
	}
	if saved == 0 {
		t.Fatal("no price saved: the lab has no infeasible combination")
	}
}

// df153Oracle is oracle's search in its earlier order.
func df153Oracle(e *rgEval, part []int32) {
	best, bestJ := slices.Clone(e.sel), math.Inf(1)
	if e.feasibleAll(part) {
		bestJ = e.objective()
	}
	var rec func(k int)
	rec = func(k int) {
		if k == len(part) {
			if j := e.objectiveBelow(bestJ); j < bestJ-1e-6 && e.feasibleAll(part) {
				bestJ = j
				copy(best, e.sel)
			}
			return
		}
		v := part[k]
		old := e.sel[v]
		for o := range int32(len(e.g.nodes[v].opts)) {
			if e.allowed(v, o) {
				e.set(v, o)
				rec(k + 1)
			}
		}
		e.set(v, old)
	}
	rec(0)
	for _, v := range part {
		e.set(v, best[v])
	}
}
