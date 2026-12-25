package main

import (
	"sync"
	"testing"
)

func TestAstraWindowCredits(t *testing.T) {
	df127Idle(t)
	const m = 1 << 20
	reader := func(b authBody) *authObjReader {
		return &authObjReader{ctx: new(authCtx), x: &authLong{pool: new(authScratch)}, body: b, end: b.Size() - 1, win: m}
	}
	delta := &authDeltaBody{rec: &authRecord{Size: 10 * m}, hdr: xdHeader{frames: []xdFrame{{span: 6 * m}, {tpos: 6 * m, span: 4 * m}}}}
	r := reader(delta)
	// Rounding past the nominal window and asymmetric read-ahead.
	if n := r.piece(&r.buf, 0); n != 6*m || r.held != 5*m || authLongHeld.Load() != 5*m {
		t.Fatal(n, r.held)
	}
	if n := r.piece(&r.spare, 6*m); n != 4*m || r.held != 8*m || authLongHeld.Load() != 8*m {
		t.Fatal(n, r.held)
	}
	r.close()
	r.close()
	df127Idle(t)
	r = reader(delta)
	r.end = 1300<<10 - 1
	r.x.pool.put(make([]byte, 1500<<10))
	if n := r.piece(&r.buf, 0); n != 1300<<10 || len(r.buf) != 1500<<10 || r.held != 476<<10 {
		t.Fatal(n, len(r.buf), r.held)
	}
	r.close()
	df127Idle(t)
	authLongHeld.Add(authLongBudget)
	defer authLongHeld.Add(-authLongBudget)
	r = reader(delta)
	if n := r.piece(&r.buf, 0); n != m || r.held != 0 {
		t.Fatal(n, r.held)
	}
	if n := r.piece(&r.spare, m); n != 0 || r.spare != nil || r.held != 0 {
		t.Fatal("speculative growth", n)
	}
	r.close()

	win := &authWinBody{rec: &authRecord{Size: 3 * m}, wr: &dwDcoreWRecord{
		tstart: []int64{0, m / 2, 5 * m / 2}, frames: []dwDcore_frameRec{{tlen: m / 2}, {tlen: 2 * m}, {tlen: m / 2}},
	}}
	r = reader(win)
	if n := r.piece(&r.buf, 0); n != m/2 || r.solo {
		t.Fatal("cut a frame", n)
	}
	if n := r.piece(&r.spare, m/2); n != 0 {
		t.Fatal("speculated oversized frame", n)
	}
	if n := r.piece(&r.buf, m/2); n != 2*m || !r.solo || r.held != 0 {
		t.Fatal("failed mandatory frame", n, r.held)
	}
	if n := r.piece(&r.buf, 5*m/2); n != m/2 || r.solo || len(r.buf) > m {
		t.Fatal("retained oversized frame", n)
	}
	r.close()
	if authLongHeld.Load() != authLongBudget {
		t.Fatal("changed another reader's credits")
	}
}

func TestAstraWindowContention(t *testing.T) {
	df127Idle(t)
	// All wait for one simultaneous observation after attempting a
	// two-sided reservation. No reader may take another reader's bytes.
	const n = 48
	var wg sync.WaitGroup
	var ready sync.WaitGroup
	ready.Add(n)
	resume := make(chan struct{})
	readers := make([]*authObjReader, n)
	for i := range readers {
		wg.Go(func() {
			r := &authObjReader{ctx: new(authCtx), x: new(authLong)}
			readers[i] = r
			r.coverWindows(3<<20, 2<<20)
			ready.Done()
			<-resume
			if r.held > 0 && (!r.coverWindows(2<<20, 0) || r.held != 1<<20) {
				t.Error("resize")
			}
			r.close()
			r.close()
		})
	}
	ready.Wait()
	var sum int64
	for _, r := range readers {
		sum += r.held
	}
	if sum != authLongHeld.Load() || sum != authLongBudget/(3<<20)*(3<<20) {
		t.Error(sum, authLongHeld.Load())
	}
	close(resume)
	wg.Wait()
	df127Idle(t)
}
