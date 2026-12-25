package main

import (
	"bytes"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

// Stage enrollment explicitly so both success and abandonment exercise a
// real second reader even on a single-core host with warm local files.
func TestAstraRunFlight(t *testing.T) {
	useProductionLayout(t)
	lab := newAuthLab(t)
	body := genRandomBytes(38521, 6<<20)
	lab.put("raw", body)
	lab.close()
	lab.open()
	rng := byteRange{0, int64(len(body) - 1)}
	if authCommitHook != nil {
		got, err := g1ReadAll(lab, "raw", rng)
		if err != nil || !bytes.Equal(got, body) {
			t.Fatal("retired", err)
		}
		return
	}
	_, sm, err := lab.s.headServed("b", "raw")
	mustOK(t, err)
	m := lab.s.newServedReader(sm, rng)
	defer m.close()
	if !m.planRun(0, sm.sum(0), 0) || len(m.locs) < 2 || m.locs[0].codec != packCodecRaw {
		t.Fatal("expected contiguous raw")
	}
	sums, locs := m.sums, m.locs
	st := m.pr.st
	// Same starting chunk with a different range. All three readers
	// may be serial. Background work never participates.
	oldWorkers := pipeWorkers
	pipeWorkers = 1
	defer func() { pipeWorkers = oldWorkers }()
	first := lab.s.newStreamReaderFor(sm, rng, false).(*manifestReader)
	bg := lab.s.newStreamReaderFor(sm, rng, true).(*manifestReader)
	if first.interest == nil || first.hasPeer() || bg.interest != nil {
		t.Fatal("background interest")
	}
	second := lab.s.newStreamReader(sm, byteRange{1, rng.end}).(*manifestReader)
	if !first.hasPeer() || !second.hasPeer() {
		t.Fatal("serial match")
	}
	i := second.interest
	second.close()
	second.close()
	if first.hasPeer() || i.Load() != 1 {
		t.Fatal("unbalanced close")
	}
	first.close()
	bg.close()
	if i.Load() != 0 {
		t.Fatal("leaked interest")
	}
	pipeWorkers = oldWorkers
	pipeline := lab.s.newStreamReader(sm, rng)
	pipeline.close()
	pipeline.close()
	if i.Load() != 0 {
		t.Fatal("stream close")
	}
	f := &lab.s.runFlights[sums[0][0]%byte(len(lab.s.runFlights))]
	for _, mode := range []string{"ok", "close", "bad", "miss"} {
		a, owner := f.enter(st, sums, locs)
		if !owner {
			t.Fatal("leaked prior flight")
		}
		other := slices.Clone(sums)
		other[1][0] ^= 1
		shifted := slices.Clone(locs)
		shifted[0].off++
		for _, tc := range []struct {
			st *packState
			s  [][32]byte
			l  []packLoc
		}{
			{new(packState), sums, locs}, {st, other, locs}, {st, sums, shifted}, {st, sums[:1], locs[:1]},
		} {
			if b, lead := f.enter(tc.st, tc.s, tc.l); b != nil || lead {
				t.Fatal("joined different plan")
			}
		}
		peer := newPackRunReader(st, nil, &lab.s.fds)
		peer.stream = lab.s
		done := make(chan packRunWindow, 1)
		go func() { done <- peer.fetchShared(sums, locs) }()
		limit := time.Now().Add(5 * time.Second)
		for a.refs.Load() < 2 && time.Now().Before(limit) {
			runtime.Gosched()
		}
		if a.refs.Load() != 2 {
			t.Fatal("reader did not join")
		}
		leader := newPackRunReader(st, nil, &lab.s.fds)
		w := leader.fetch(sums[0], locs)
		mustOK(t, w.err)
		if mode == "bad" {
			w.buf[int64(locs[0].off)-w.start] ^= 1
		}
		if mode == "miss" {
			w = packRunWindow{err: errDelta}
		}
		f.finish(leader, a, w)
		second := <-done
		mustOK(t, second.err)
		if f.active != nil || a.sums != nil || a.locs != nil || a.st != nil {
			t.Fatal("discoverable after fetch")
		}
		if mode == "miss" {
			if peer.loan != nil || leader.loan != nil {
				t.Fatal("inherited read failure")
			}
			if b, e := peer.verified(&second, 0, sums[0], locs[0], nil); e != nil || !bytes.Equal(b, body[:sm.length(0)]) {
				t.Fatal("private retry", e)
			}
			peer.close()
			leader.close()
			continue
		}
		if &second.buf[0] != &w.buf[0] || leader.buf != nil || peer.loan != a {
			t.Fatal("missing transfer")
		}
		if mode == "close" {
			leader.close()
			leader.close()
			if a.refs.Load() != 1 {
				t.Fatal("early release")
			}
		}
		var wg sync.WaitGroup
		read := func(r *packRunReader, w packRunWindow) {
			b, e := r.verified(&w, 0, sums[0], locs[0], nil)
			if mode == "bad" {
				if e == nil || b != nil {
					t.Error("corrupt shared payload")
				}
			} else if e != nil || !bytes.Equal(b, body[:sm.length(0)]) {
				t.Error("wrong record", e)
			}
			r.close()
			r.close()
		}
		if mode != "close" {
			wg.Go(func() { read(leader, w) })
		}
		wg.Go(func() { read(peer, second) })
		wg.Wait()
		if a.refs.Load() != 0 {
			t.Fatal("loan leak")
		}
	}
}
