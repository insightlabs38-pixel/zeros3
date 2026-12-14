package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
)

// DF97: deep body proofs share the frames this pass decoded (authPiecePool.loadFrame) and visit
// bodies in dependency order (bodyProofOrder).

// df97Incumbent counts the frames the incumbent body pass decodes: serial, one scan context per body,
// nothing shared.
func df97Incumbent(t *testing.T, s *Store, rr reachabilityResult) (int, []VerifyIssue, int64) {
	var progs int64
	for _, hx := range rr.AuthLive {
		sha, _ := decodeHexSHA256(hx)
		ctx := s.newAuthScanCtx()
		if body, _, err := ctx.body(sha, 0, 1); err == nil {
			buf := make([]byte, authReadPiece)
			for off := int64(0); off < body.Size(); off += int64(len(buf)) {
				if _, err := body.ReadAt(buf[:min(int64(len(buf)), body.Size()-off)], off); err != nil {
					break
				}
			}
		}
		progs += ctx.st.progs.Load()
		ctx.close()
	}
	n, want := df87BodiesIncumbent(s, rr)
	return n, want, progs
}

// On a history of deltas up to four deep (bases of bases, two-base deltas), the body pass reports what
// the incumbent reports at every budget and worker count, healthy and after damage to a chunk or the
// record of a delta that other deltas use as a base; with room in the pool it decodes fewer frames than
// the incumbent, and the pool stays within its budget.
func TestDF97BodiesSharedFramesEqualIncumbent(t *testing.T) {
	for _, damage := range []string{"none", "delta-base-chunk", "delta-base-record"} {
		t.Run(damage, func(t *testing.T) {
			l := authHistoryLab(t, 97, 8, 900_000)
			l.migrate(AuthPolicy{MinSaving: 0.02, MaxDepth: 4, MaxBases: 2, AllowDelta: true, Order: "oldest"})
			l.reclaim()
			s := l.s
			rr := df87Scan(t, s)
			// a delta body that is itself a base of another live body
			live := map[[32]byte]*authRecord{}
			for _, hx := range rr.AuthLive {
				sha, _ := decodeHexSHA256(hx)
				rec, err := s.authLoad(sha)
				if err != nil || rec == nil {
					t.Fatal(err)
				}
				live[sha] = rec
			}
			var target [32]byte
			deep := 0
			for _, rec := range live {
				deep = max(deep, int(rec.Depth))
				for _, b := range rec.Bases {
					if br := live[b.SHA]; br != nil && br.Form == authFormDelta && len(br.Pieces) > 0 {
						target = b.SHA
					}
				}
			}
			if deep < 2 || live[target] == nil {
				t.Fatalf("no delta base among %d live bodies (max depth %d)", len(live), deep)
			}
			switch damage {
			case "delta-base-chunk":
				rec := live[target]
				corruptChunkAnyLayout(t, s, rec.Pieces[len(rec.Pieces)-1].SHA)
			case "delta-base-record":
				authDropRecord(t, s, target)
				s.authInvalidate()
			}
			wantN, want, incProgs := df97Incumbent(t, s, rr)
			if damage != "none" && len(want) < 2 {
				t.Fatalf("the incumbent found %d damaged bodies", len(want))
			}
			var progs int64
			var pool *authPiecePool
			verifyBodyStatsHook = func(d int64, p *authPiecePool) { progs, pool = d, p }
			t.Cleanup(func() { verifyBodyStatsHook = nil })
			for _, b := range []int64{0, 256 << 10, 3 << 20, 64 << 20} {
				for _, w := range []string{"1", "4", "8"} {
					n, got := df87Bodies(t, s, rr, b, w)
					if n != wantN || df87Fmt(got) != df87Fmt(want) {
						t.Fatalf("budget %d workers %s: %d verified, want %d\n got %s\nwant %s", b, w, n, wantN, df87Fmt(got), df87Fmt(want))
					}
					if pool == nil || pool.peak > pool.cap || pool.used > pool.cap || len(pool.fly) != 0 {
						t.Fatalf("budget %d workers %s: pool used %d peak %d cap %d", b, w, pool.used, pool.peak, pool.cap)
					}
					if damage == "none" && b == 64<<20 && w == "1" && progs >= incProgs {
						t.Fatalf("decoded %d frames, the incumbent %d", progs, incProgs)
					}
				}
			}
		})
	}
}

// bodyProofOrder: every body once; a live base before its dependents (two bases: after both); a body
// whose base is not live, or whose record is missing, is not held back; a cycle is still visited.
func TestDF97BodyProofOrder(t *testing.T) {
	type j struct {
		sha [32]byte
		rec *authRecord
	}
	id := func(i int) (s [32]byte) { s[0] = byte(i); return }
	rec := func(bases ...int) *authRecord {
		r := &authRecord{}
		for _, b := range bases {
			r.Bases = append(r.Bases, xdBaseRef{SHA: id(b)})
		}
		return r
	}
	// 0 <- 1 <- 2, 3 <- {1, 4}, 4 pin, 5 base 99 (not live), 6 no record, 7 <-> 8 cycle, 2 again (duplicate)
	jobs := []j{{id(2), rec(1)}, {id(3), rec(1, 4)}, {id(1), rec(0)}, {id(0), rec()}, {id(4), rec()},
		{id(5), rec(99)}, {id(6), nil}, {id(7), rec(8)}, {id(8), rec(7)}}
	order := bodyProofOrder(jobs, func(x j) ([32]byte, *authRecord) { return x.sha, x.rec })
	if len(order) != len(jobs) {
		t.Fatalf("order %v", order)
	}
	pos := map[int]int{}
	for k, i := range order {
		if _, dup := pos[i]; dup {
			t.Fatalf("body %d twice: %v", i, order)
		}
		pos[i] = k
	}
	before := func(a, b int) {
		if pos[a] > pos[b] {
			t.Fatalf("%d after %d: %v", a, b, order)
		}
	}
	before(3, 2) // 0 before 1
	before(2, 0) // 1 before 2
	before(2, 1) // 1 before 3
	before(4, 1) // 4 before 3
	// the chain is visited depth first: 0, 1, then 1's dependents before unrelated bodies
	if pos[3] != 0 || pos[2] != 1 || pos[0] != 2 {
		t.Fatalf("not depth first: %v", order)
	}
	if !slices.Contains(order, 5) || !slices.Contains(order, 6) || !slices.Contains(order, 7) || !slices.Contains(order, 8) {
		t.Fatalf("order %v", order)
	}
}

// loadFrame: concurrent loads of one frame decode it once; a failed decode is not kept and each waiter
// decodes again and sees its own result; a piece that does not fit evicts frames while they hold more
// than half the pool, and the pool never holds more than its cap.
func TestDF97FramePool(t *testing.T) {
	p := newAuthPiecePool(1000)
	k := authFrameKey{frame: 1}
	var mu sync.Mutex
	calls := 0
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			ops, err := p.loadFrame(k, func() ([]xdOp, int64, error) {
				mu.Lock()
				calls++
				mu.Unlock()
				<-gate
				return []xdOp{{n: 7}}, 100, nil
			})
			if err != nil || len(ops) != 1 || ops[0].n != 7 {
				t.Errorf("load: %v %v", ops, err)
			}
		})
	}
	for !p.hasFrame(k) {
	}
	close(gate)
	wg.Wait()
	if calls != 1 || p.used != 100 || p.fused != 100 {
		t.Fatalf("calls %d used %d fused %d", calls, p.used, p.fused)
	}
	// failure: not kept; a waiter decodes itself
	bad := authFrameKey{frame: 2}
	fail := errors.New("damaged")
	first := make(chan struct{})
	release := make(chan struct{})
	var werr error
	wg.Go(func() {
		_, err := p.loadFrame(bad, func() ([]xdOp, int64, error) { close(first); <-release; return nil, 0, fail })
		if err != fail {
			t.Errorf("first: %v", err)
		}
	})
	<-first
	wg.Go(func() {
		_, werr = p.loadFrame(bad, func() ([]xdOp, int64, error) { return nil, 0, fmt.Errorf("own: %w", fail) })
	})
	for len(p.fly) != 1 {
	}
	close(release)
	wg.Wait()
	if werr == nil || werr.Error() != "own: damaged" || p.hasFrame(bad) {
		t.Fatalf("waiter %v kept %v", werr, p.hasFrame(bad))
	}
	// frames beyond half the pool leave before pieces
	for i := range 6 {
		p.loadFrame(authFrameKey{frame: int32(10 + i)}, func() ([]xdOp, int64, error) { return nil, 150, nil })
	}
	sha := [32]byte{1}
	p.put(&sha, make([]byte, 400))
	if p.used > p.cap || p.peak > p.cap || p.get(&sha, 400) == nil {
		t.Fatalf("used %d fused %d piece kept %v", p.used, p.fused, p.get(&sha, 400) != nil)
	}
	// a nil pool keeps nothing
	var np *authPiecePool
	if np.hasFrame(k) {
		t.Fatal("nil pool")
	}
}
