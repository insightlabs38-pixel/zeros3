package main

import (
	"bytes"
	"io"
	"testing"
)

// Saturate the existing process-wide helper slots, then return all of
// them while the same consumer is still draining its queue.
func TestAstraPipeHelpers(t *testing.T) {
	useProductionLayout(t)
	l := newAuthLab(t)
	body := genRandomBytes(3141, 9<<20)
	l.put("helpers", body)
	l.close()
	l.open()
	rng := byteRange{19, int64(len(body)) - 147}
	if authCommitHook != nil {
		b, err := g1ReadAll(l, "helpers", rng)
		if err != nil || !bytes.Equal(b, body[rng.start:rng.end+1]) {
			t.Fatal("retired", err)
		}
		return
	}
	_, sm, err := l.s.headServed("b", "helpers")
	if err != nil {
		t.Fatal(err)
	}
	w, k := pipeWorkers, pipeRunMaxStored
	defer func() { pipeWorkers, pipeRunMaxStored = w, k }()
	pipeWorkers, pipeRunMaxStored = 2, 224<<10
	for _, abort := range []bool{true, false} {
		func() {
			count := 0
			release := func() {
				for count > 0 {
					<-blockDecodeHelpers
					count--
				}
			}
			defer release()
			for blockDecodeHelper() {
				count++
			}
			if count != cap(blockDecodeHelpers) {
				t.Fatal("busy at entry")
			}
			p := l.s.newStreamReader(sm, rng).(*pipeReader)
			defer p.close()
			pos := rng.start
			moved, resumed := false, false
			for {
				b, err := p.next()
				if err == io.EOF && pos == rng.end+1 {
					break
				}
				if err != nil || len(b) == 0 || pos+int64(len(b)) > rng.end+1 || !bytes.Equal(b, body[pos:pos+int64(len(b))]) {
					t.Fatalf("at %d: %v", pos, err)
				}
				pos += int64(len(b))
				if p.cur.inline {
					moved = true
					if abort {
						return
					}
					if count > 0 {
						for _, task := range p.queue {
							<-task.done
							if !task.inline || task.pr != nil || task.data != nil {
								t.Fatal("speculated without a helper")
							}
						}
						release()
					}
				} else if moved {
					resumed = true
				}
			}
			if !moved || !resumed {
				t.Fatal("no handoff", moved, resumed)
			}
		}()
		if len(blockDecodeHelpers) != 0 || l.s.pipeStreams.Load() != 0 {
			t.Fatal("leaked helpers or stream")
		}
	}
}
