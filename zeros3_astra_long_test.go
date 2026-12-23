package main

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

// One costly completion should pay for just one trial, even with
// concurrent readers. Control measured cost without scheduling sleeps.
func TestAstraLongTrial(t *testing.T) {
	s := newAuthLab(t).s
	x := newDF134Source(743, 400_123, 0)
	c := newWinCache(winDefaultBytes)
	n := int64(len(x.data))
	whole, prefix := byteRange{0, n - 1}, byteRange{0, 32*spanSize - 1}
	open := func(rng byteRange) objectReader {
		return s.openLong(c, x.sm, rng, func() objectReader { return x.open(rng) })
	}
	check := func(rd objectReader, rng byteRange) {
		t.Helper()
		got, err := df134All(rd)
		if err != nil || !bytes.Equal(got, x.data[rng.start:rng.end+1]) {
			t.Fatalf("range %v: %d bytes, %v", rng, len(got), err)
		}
	}
	trial := func(rng byteRange, collect, costly bool) {
		t.Helper()
		r := open(rng).(*longReader)
		if r.again != collect {
			t.Fatalf("collection %t, want %t", r.again, collect)
		}
		r.waited = -time.Hour
		if costly {
			r.waited = time.Hour
		}
		check(r, rng)
		df134Sound(t, c)
	}
	trial(whole, false, true)
	c.collecting.Store(c.budget)
	denied := open(whole).(*longReader)
	if denied.again {
		t.Fatal("over budget")
	}
	denied.close()
	c.collecting.Store(0)

	var readers [12]*longReader
	var wg sync.WaitGroup
	for i := range readers {
		wg.Go(func() { readers[i] = open(whole).(*longReader) })
	}
	wg.Wait()
	owners := 0
	for _, r := range readers {
		if r.again {
			owners++
		}
	}
	if owners != 1 || c.collecting.Load() != n {
		t.Fatalf("owners=%d held=%d", owners, c.collecting.Load())
	}
	for _, r := range readers {
		r.waited = -time.Hour
		check(r, whole)
	}
	df134Sound(t, c)
	for range 3 {
		trial(whole, false, false)
	}
	if c.st.spanKept.Load() != 0 {
		t.Fatal("cheap read kept")
	}

	// Short reads must not consume the trial. A replacement at the same
	// door must survive cancellation by the old owner.
	trial(whole, false, true)
	short := open(whole).(*longReader)
	short.rd.(*df134Reader).end = 5000
	check(short, byteRange{0, 4999})
	r := open(whole).(*longReader)
	if !r.again {
		t.Fatal("short read consumed trial")
	}
	door, h := c.doorOf(longKey(x.sm.sha, 0))
	door.Store(h ^ 2)
	r.close()
	if door.Load() != h^2 {
		t.Fatal("replaced unrelated tag")
	}
	df134Sound(t, c)

	// A cheap, longer miss must not hide an admitted shorter range.
	trial(prefix, false, true)
	trial(prefix, true, true)
	trial(whole, true, false)
	trial(whole, false, false)
	hits := c.st.spanHits.Load()
	check(open(prefix), prefix)
	if c.st.spanHits.Load() != hits+1 {
		t.Fatal("lost prefix hit")
	}
	df134Sound(t, c)
}
