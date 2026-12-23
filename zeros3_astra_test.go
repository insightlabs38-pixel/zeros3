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
					if p.workers != workers || len(p.queue)+1 > 2*workers {
						p.close()
						t.Fatalf("bad window with %d workers", workers)
					}
					if step == 0 {
						if p.cur.n > 1 && p.cur.bytes > int64(min(limit, 128<<10)) {
							p.close()
							t.Fatal("first raw run exceeded prefix")
						}
						if len(p.queue)+1 != 2*workers {
							p.close()
							t.Fatal("did not fill window")
						}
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
