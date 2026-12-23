package main

import (
	"bytes"
	"io"
	"testing"
)

// A paused consumer must bound speculation, even on highly fragmented runs.
// Drive the normal reader through refill, EOF and cancellation at chunk edges.
func TestAstraPipeWindow(t *testing.T) {
	useProductionLayout(t)
	l := newAuthLab(t)
	body := genRandomBytes(741, 9<<20)
	l.put("stream", body)
	l.close()
	l.open()
	_, sm, err := l.s.headServed("b", "stream")
	if err != nil {
		t.Fatal(err)
	}
	// In the retire-all lane this same object has a delta body. Its
	// ordinary read must stay exact without entering the CDC pipeline.
	if authCommitHook != nil {
		for _, r := range []byteRange{{0, int64(len(body)) - 1}, {317, int64(len(body)) - 501}} {
			got, err := g1ReadAll(l, "stream", r)
			if err != nil || !bytes.Equal(got, body[r.start:r.end+1]) || l.s.pipeStreams.Load() != 0 {
				t.Fatalf("retired read %v: %v", r, err)
			}
		}
		return
	}
	oldW, oldK := pipeWorkers, pipeRunMaxStored
	defer func() { pipeWorkers, pipeRunMaxStored = oldW, oldK }()
	for _, workers := range []int{2, 3} {
		for _, limit := range []int{64 << 10, 1 << 20} {
			pipeWorkers, pipeRunMaxStored = workers, limit
			for _, stop := range []int{0, 1, workers*2 + 1, -1} {
				rng := byteRange{317, int64(len(body)) - 501}
				rd := l.s.newStreamReader(sm, rng)
				p, ok := rd.(*pipeReader)
				if !ok {
					rd.close()
					t.Fatal("expected pipelined CDC")
				}
				pos := rng.start
				second := -1
				for step := 0; step != stop; step++ {
					data, err := p.next()
					if err == io.EOF && pos == rng.end+1 {
						break
					}
					if err != nil || len(data) == 0 || int64(len(data)) > rng.end-pos+1 || !bytes.Equal(data, body[pos:pos+int64(len(data))]) {
						p.close()
						t.Fatalf("wrong chunk at %d: %v", pos, err)
					}
					pos += int64(len(data))
					if len(p.queue)+1 > 2*workers {
						p.close()
						t.Fatal("read beyond window")
					}
					if p.cur.first == sm.locate(rng.start) {
						second = p.cur.first + p.cur.n
						if p.workers != 0 || len(p.queue) != 0 || p.inflight != p.cur.bytes {
							p.close()
							t.Fatal("speculated before the caller consumed the prefix")
						}
						if p.cur.n > 1 && p.cur.bytes > int64(min(limit, 128<<10)) {
							p.close()
							t.Fatal("first raw run exceeded prefix")
						}
					} else if p.cur.first == second && len(p.queue)+1 != 2*workers {
						p.close()
						t.Fatal("did not fill window after the prefix")
					} else if p.workers != workers {
						p.close()
						t.Fatalf("got %d workers, want %d", p.workers, workers)
					}
				}
				p.close()
				p.close()
				if p.jobs != nil || p.inflight != 0 || p.cur != nil || len(p.queue) != 0 || l.s.pipeStreams.Load() != 0 {
					t.Fatal("retained pipeline state")
				}
			}
		}
	}
}

// In flight work already owns its bytes. Pressure stops replenishment,
// then consumes a serial run. A quiet reader can start workers again at
// the next window. Both transitions must leave the byte stream continuous.
func TestAstraHandoff(t *testing.T) {
	useProductionLayout(t)
	l := newAuthLab(t)
	body := genRandomBytes(1053, 9<<20)
	l.put("handoff", body)
	l.close()
	l.open()
	rng := byteRange{97, int64(len(body)) - 5}
	if authCommitHook != nil {
		got, err := g1ReadAll(l, "handoff", rng)
		if err != nil || !bytes.Equal(got, body[rng.start:rng.end+1]) {
			t.Fatal("retired handoff", err)
		}
		return
	}
	_, sm, err := l.s.headServed("b", "handoff")
	if err != nil {
		t.Fatal(err)
	}
	oldW, oldLim, oldCap, oldRun := pipeWorkers, pipeStreamLimit, pipeInflightBytes, pipeRunMaxStored
	defer func() {
		pipeWorkers, pipeStreamLimit, pipeInflightBytes, pipeRunMaxStored = oldW, oldLim, oldCap, oldRun
	}()
	pipeWorkers, pipeStreamLimit, pipeInflightBytes, pipeRunMaxStored = 2, 1, 1<<20, 384<<10
	for _, abort := range []bool{true, false} {
		func() {
			rd := l.s.newStreamReader(sm, rng)
			defer rd.close()
			p, ok := rd.(*pipeReader)
			if !ok {
				t.Fatal("expected pipeline")
			}
			pos := rng.start
			var other objectReader
			stage := 0
			for {
				b, err := p.next()
				if err == io.EOF && pos == rng.end+1 {
					break
				}
				if err != nil || len(b) == 0 || pos+int64(len(b)) > rng.end+1 || !bytes.Equal(b, body[pos:pos+int64(len(b))]) {
					t.Fatalf("at %d: %v", pos, err)
				}
				pos += int64(len(b))
				if p.inflight > pipeInflightBytes {
					t.Fatal("exceeded planned byte budget")
				}
				switch stage {
				case 0:
					if p.workers > 0 {
						if len(p.queue) == 0 {
							t.Fatal("expected queued work to drain")
						}
						other = l.s.newStreamReader(sm, rng)
						defer other.close()
						stage = 1
					}
				case 1:
					if p.plan.window.buf != nil {
						if p.inflight != 0 || p.cur != nil || len(p.queue) != 0 {
							t.Fatal("overlapped two owners")
						}
						if abort {
							return
						}
						other.close()
						stage = 2
					}
				case 2:
					if p.cur != nil {
						if p.plan.window.buf != nil || p.plan.pr.buf != nil {
							t.Fatal("did not release window")
						}
						stage = 3
					}
				}
			}
			if abort || stage != 3 {
				t.Fatalf("stalled at stage %d", stage)
			}
		}()
		if l.s.pipeStreams.Load() != 0 {
			t.Fatal("stream count leak")
		}
	}
	// A record larger than all available lookahead space still makes
	// progress synchronously. No bytes of it are queued on credit.
	pipeInflightBytes = 1
	p := l.s.newStreamReader(sm, rng).(*pipeReader)
	defer p.close()
	b, err := p.next()
	if err != nil || p.inflight != 0 || p.workers != 0 || p.plan.window.buf == nil || !bytes.Equal(b, body[rng.start:sm.length(0)]) {
		t.Fatal("oversized synchronous first record", err)
	}
}
