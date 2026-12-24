package main

import (
	"bytes"
	"io"
	"testing"
)

// A byte window counts the whole logical run, including clipped ends.
// Test the exact first-run boundary, a partial refill and serial fallback.
func TestAstraPipeBudget(t *testing.T) {
	useProductionLayout(t)
	lab := newAuthLab(t)
	body := genRandomBytes(577, 9<<20)
	lab.put("quota", body)
	lab.close()
	lab.open()
	rng := byteRange{79, int64(len(body)) - 809}
	if authCommitHook != nil {
		b, e := g1ReadAll(lab, "quota", rng)
		if e != nil || !bytes.Equal(b, body[rng.start:rng.end+1]) {
			t.Fatal("alternate representation", e)
		}
		return
	}
	_, sm, err := lab.s.headServed("b", "quota")
	if err != nil {
		t.Fatal(err)
	}
	workers, limit, run := pipeWorkers, pipeInflightBytes, pipeRunMaxStored
	defer func() { pipeWorkers, pipeInflightBytes, pipeRunMaxStored = workers, limit, run }()
	pipeWorkers, pipeRunMaxStored, pipeInflightBytes = 3, 384<<10, 8<<20
	open := func() *pipeReader {
		rd := lab.s.newStreamReader(sm, rng)
		p, ok := rd.(*pipeReader)
		if !ok {
			rd.close()
			t.Fatal("expected pipeline")
		}
		return p
	}
	p := open()
	_, err = p.next()
	if err != nil || p.cur == nil {
		p.close()
		t.Fatal("prefix", err)
	}
	first := p.cur.bytes
	p.close()
	for _, budget := range []int64{0, 1, first - 1, first, 1 << 20, 8 << 20} {
		pipeInflightBytes = budget
		for _, cancel := range []int64{3 << 20, 0} {
			func() {
				p := open()
				defer p.close()
				pos := rng.start
				queued := false
				for {
					b, err := p.next()
					if err == io.EOF && pos == rng.end+1 {
						break
					}
					if err != nil || len(b) == 0 || pos+int64(len(b)) > rng.end+1 || !bytes.Equal(b, body[pos:pos+int64(len(b))]) {
						t.Fatalf("window %d at %d: %v", budget, pos, err)
					}
					if pos == rng.start && (p.serial != (budget < first)) {
						t.Fatalf("window %d prefix %d serial %v", budget, first, p.serial)
					}
					pos += int64(len(b))
					outstanding := int64(0)
					if p.cur != nil {
						outstanding += p.cur.bytes
					}
					for _, r := range p.queue {
						outstanding += r.bytes
					}
					if outstanding != p.inflight || outstanding > budget || p.serial && (p.cur != nil || len(p.queue) > 0) {
						t.Fatalf("budget=%d actual=%d charged=%d", budget, outstanding, p.inflight)
					}
					queued = queued || len(p.queue) > 0
					if cancel > 0 && pos >= cancel {
						break
					}
				}
				if budget == 1<<20 && !queued {
					t.Fatal("lost speculative work")
				}
				p.close()
				if b, err := p.next(); b != nil || err != io.EOF {
					t.Fatal("closed reader restarted", err)
				}
				if lab.s.pipeStreams.Load() != 0 || p.inflight != 0 || p.cur != nil || p.jobs != nil || p.plan.pr.buf != nil {
					t.Fatal("retained state")
				}
			}()
		}
	}
}
