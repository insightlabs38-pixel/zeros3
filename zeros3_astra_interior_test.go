package main

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestAstraInteriorSpans(t *testing.T) {
	s := newAuthLab(t).s
	x := newDF134Source(4099, 4<<20+89, 0)
	c := newWinCache(winDefaultBytes)
	rng := byteRange{115, 3<<20 + 190}
	n := rng.end + 1 - rng.start
	open := func(seen bool, cost time.Duration) *longReader {
		r := &longReader{s: s, c: c, sm: x.sm, rng: rng, rd: x.open(rng), off: rng.start, interior: true, waited: cost}
		r.tryInterior(seen)
		return r
	}
	for _, trial := range []struct {
		seen bool
		cost time.Duration
	}{{false, time.Second}, {true, 0}} {
		r := open(trial.seen, trial.cost)
		if r.again {
			t.Fatal("unearned collection")
		}
		r.close()
	}
	c.collecting.Store(c.budget)
	r := open(true, time.Second)
	if r.again {
		t.Fatal("collection over budget")
	}
	r.close()
	c.collecting.Store(0)
	r = open(true, time.Second)
	if !r.again || c.collecting.Load() != n {
		t.Fatal("range not reserved")
	}
	for range 4 {
		if _, err := r.next(); err != nil {
			t.Fatal(err)
		}
	}
	r.close()
	r.close()
	if r.blocks != nil || c.st.spanKept.Load() != 0 {
		t.Fatal("abandoned collection")
	}
	df134Sound(t, c)
	x.bad = func(at int64) bool { return at == rng.start+30000 }
	if _, err := df134All(open(true, time.Second)); !errors.Is(err, errDF134) || c.st.spanKept.Load() != 0 {
		t.Fatal("failed collection", err)
	}
	x.bad = nil
	if got, err := df134All(open(true, time.Second)); err != nil || !bytes.Equal(got, x.data[rng.start:rng.end+1]) {
		t.Fatal("bytes", err)
	}
	df134Sound(t, c)
	if c.covered(x.sm.sha, rng) != nil || !c.touched(overlapKey(x.sm.sha, 2<<20)) {
		t.Fatal("partial edge or no hint")
	}
	if b, _ := c.span(spanKey(x.sm.sha, 3<<20/spanSize)); b != nil {
		t.Fatal("partial last block")
	}
	middle := byteRange{spanSize + 103, 3<<20 - 11}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			hit := c.covered(x.sm.sha, middle)
			if hit == nil {
				t.Error("interior miss")
				return
			}
			got, err := df134All(hit)
			if err != nil || !bytes.Equal(got, x.data[middle.start:middle.end+1]) {
				t.Error("clipped hit", err)
			}
		})
	}
	wg.Wait()
	// Construct clips crossing each side of a block boundary. A lookup
	// touching a dropped edge must miss without exposing partial data.
	for i := range 113 {
		lo := int64(i*349) % (2 * spanSize)
		hi := int64(3<<20) - 1 + int64(i%5) - 2
		clip := byteRange{lo, hi}
		hit := c.covered(x.sm.sha, clip)
		if lo < spanSize || hi >= 3<<20 {
			if hit != nil {
				t.Fatalf("edge hit %v", clip)
			}
			continue
		}
		if hit == nil {
			t.Fatalf("interior miss %v", clip)
		}
		for at := lo; at <= hi; {
			part, err := hit.next()
			if err != nil || len(part) == 0 || at+int64(len(part)) > hi+1 || !bytes.Equal(part, x.data[at:at+int64(len(part))]) {
				t.Fatalf("clip %v offset %d: %v", clip, at, err)
			}
			at += int64(len(part))
		}
		hit.close()
	}
	k := spanKey(x.sm.sha, 111)
	c.shard(k).ents[k].Value.(*winEnt).data[0] ^= 1
	if c.covered(x.sm.sha, middle) != nil || c.st.corrupt.Load() != 1 {
		t.Fatal("damaged hit")
	}
	df134Sound(t, c)
	before := c.st.spanKept.Load()
	s.retired.note(x.sm.sha)
	if _, err := df134All(open(true, time.Second)); err != nil || c.st.spanKept.Load() != before {
		t.Fatal("retired collection", err)
	}
	df134Sound(t, c)
}
