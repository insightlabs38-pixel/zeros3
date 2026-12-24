package main

import (
	"bytes"
	"testing"
	"time"
)

func TestAstraRepeatedEdges(t *testing.T) {
	s := newAuthLab(t).s
	x := newDF134Source(1647, 5<<20+733, 0)
	// Both partial, only first partial, only last partial, clipped tail of object.
	for _, rng := range []byteRange{{313, 2<<20 + 337}, {4097, 3<<20 - 1}, {4096, 3<<20 + 32}, {2911, int64(len(x.data)) - 1}} {
		c := newWinCache(winDefaultBytes)
		want := x.data[rng.start : rng.end+1]
		open := func() *longReader {
			r := &longReader{s: s, c: c, sm: x.sm, rng: rng, rd: x.open(rng), off: rng.start, waited: time.Second, interior: true}
			r.tryInterior(c.touched(overlapKey(x.sm.sha, rng.start+(rng.end-rng.start)/2)))
			return r
		}
		drain := func(rd objectReader) {
			t.Helper()
			b, e := df134All(rd)
			if e != nil || !bytes.Equal(b, want) {
				t.Fatalf("range %v bytes=%d err=%v", rng, len(b), e)
			}
			df134Sound(t, c)
		}
		drain(open())
		if c.st.spanKept.Load() != 0 {
			t.Fatal("first touch")
		}
		r := open()
		if !r.again {
			t.Fatal("no reservation")
		}
		if _, err := r.next(); err != nil {
			t.Fatal(err)
		}
		r.close()
		if r.leading != nil || c.st.spanKept.Load() != 0 {
			t.Fatal("retained incomplete response")
		}
		df134Sound(t, c)
		drain(open())
		hit := c.covered(x.sm.sha, rng)
		if hit == nil {
			t.Fatalf("exact miss %v", rng)
		}
		drain(hit)
		// A changed offset on a partial edge cannot borrow this fragment,
		// even if the new request asks for one byte less.
		start := rng.start%spanSize != 0
		edge := edgeKey(x.sm.sha, rng.end, false)
		altered := rng
		if start {
			edge = edgeKey(x.sm.sha, rng.start, true)
			altered.start++
		} else {
			altered.end--
		}
		if c.covered(x.sm.sha, altered) != nil {
			t.Fatal("aliased edge", rng)
		}
		if c.covered([32]byte{44}, rng) != nil {
			t.Fatal("aliased manifest")
		}
		if c.purged(map[[32]byte]struct{}{x.sm.sha: {}}).covered(x.sm.sha, rng) != nil {
			t.Fatal("survived purge")
		}
		sh := c.shard(edge)
		sh.ents[edge].Value.(*winEnt).data[0] ^= 1
		if c.covered(x.sm.sha, rng) != nil || c.st.corrupt.Load() != 1 {
			t.Fatal("corrupt edge")
		}
		df134Sound(t, c)
		drain(open())
		sh.ents[edge].Value.(*winEnt).born = cacheNow() - int64(cacheRevalidateAfter) - 1
		if c.covered(x.sm.sha, rng) != nil || sh.ents[edge] != nil {
			t.Fatal("expired edge")
		}
		df134Sound(t, c)
	}
}
