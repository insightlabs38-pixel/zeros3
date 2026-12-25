package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df134Source serves ranges of data in pieces, slowly enough to be worth keeping, and fails where bad says.
type df134Source struct {
	data  []byte
	sm    *servedManifest
	delay time.Duration
	bad   func(off int64) bool
	opens atomic.Int64
}

func newDF134Source(seed int64, n int, delay time.Duration) *df134Source {
	x := &df134Source{data: genRandomBytes(seed, n), delay: delay}
	x.sm = &servedManifest{sha: sha256.Sum256(x.data[:min(n, 99)]), man: manifestV1{TotalLength: int64(n), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(x.data))}}
	return x
}

var errDF134 = errors.New("damaged")

type df134Reader struct {
	x        *df134Source
	off, end int64
}

func (r *df134Reader) next() ([]byte, error) {
	if r.off == r.end {
		return nil, io.EOF
	}
	n := min(r.end-r.off, 5000)
	time.Sleep(r.x.delay)
	for at := r.off; r.x.bad != nil && at < r.off+n; at++ {
		if r.x.bad(at) {
			return nil, errDF134
		}
	}
	b := bytes.Clone(r.x.data[r.off : r.off+n]) // the engine's readers reuse their buffers: the caller must copy
	r.off += n
	return b, nil
}

func (r *df134Reader) close() {}

func (x *df134Source) open(rng byteRange) objectReader {
	x.opens.Add(1)
	return &df134Reader{x, rng.start, rng.end + 1}
}

func df134All(rd objectReader) ([]byte, error) {
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out = append(out, b...)
	}
}

// df134Sound checks the accounting of every shard and that it is within its budget.
func df134Sound(t *testing.T, c *winCache) {
	t.Helper()
	for i := range c.sh {
		sh := &c.sh[i]
		var held [winSegs]int64
		n := 0
		for seg := range sh.lru {
			for el := sh.lru[seg].Front(); el != nil; el = el.Next() {
				e := el.Value.(*winEnt)
				if int(e.seg) != seg || sh.ents[e.key] != el || crc32.Checksum(e.data, castagnoliTable) != e.crc {
					t.Fatalf("shard %d: entry %v misplaced or damaged", i, e.key.idx)
				}
				held[seg] += e.cost
				n++
			}
		}
		if held != sh.held || n != len(sh.ents) || held[0]+held[1]+held[2] != sh.tot || sh.tot > c.budget/winShards || held[winFirst] > c.budget/winShards/8 {
			t.Fatalf("shard %d: held %v (%v), %d of %d entries, total %d", i, held, sh.held, n, len(sh.ents), sh.tot)
		}
	}
	if n := c.collecting.Load(); n != 0 {
		t.Fatalf("%d bytes still being collected", n)
	}
}

// TestDF134Spans: small ranges of any alignment by concurrent readers through a cache that evicts, part of the object
// failing: every answer is exact or the error of the request's own bytes, never of a neighbour a read was widened to.
func TestDF134Spans(t *testing.T) {
	s := newAuthLab(t).s
	x := newDF134Source(134, 1<<20+777, 60*time.Microsecond)
	size := int64(len(x.data))
	x.bad = func(off int64) bool { return off >= 300_000 && off < 300_100 }
	c := newWinCache(winShards * 64 << 10)
	var failed atomic.Int64
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(134, uint64(g)))
			for range 500 {
				n := 1 + r.Int64N(1<<(1+r.IntN(16)))
				off := min(r.Int64N(size), size-n)
				if r.IntN(2) == 0 {
					off = min(int64(r.IntN(12))*25_000, size-n) // hot places
				}
				got, err := df134All(s.openSpans(c, x.sm, byteRange{off, off + n - 1}, x.open))
				if own := off < 300_100 && off+n > 300_000; own != (err != nil) || own && !errors.Is(err, errDF134) {
					t.Errorf("[%d,+%d): %v", off, n, err)
					return
				} else if own {
					failed.Add(1)
				} else if !bytes.Equal(got, x.data[off:off+n]) {
					t.Errorf("[%d,+%d): %d wrong bytes", off, n, len(got))
					return
				}
			}
		})
	}
	wg.Wait()
	if failed.Load() == 0 || c.st.spanHits.Load() == 0 || c.st.evict.Load() == 0 {
		t.Fatalf("failed %d, hits %d, evicted %d", failed.Load(), c.st.spanHits.Load(), c.st.evict.Load())
	}
	df134Sound(t, c)
}

// TestDF134SpanAdmission: an expensive aligned read is kept at once, an unaligned one when it repeats, a cheap one
// never; a sequential reader leaves nothing; a damaged block is a miss.
func TestDF134SpanAdmission(t *testing.T) {
	s := newAuthLab(t).s
	x, cheap := newDF134Source(1341, 300_000, 500*time.Microsecond), newDF134Source(1342, 300_000, 0)
	c := newWinCache(winDefaultBytes)
	opens := func(x *df134Source, off, n int64) int64 {
		t.Helper()
		n0 := x.opens.Load()
		got, err := df134All(s.openSpans(c, x.sm, byteRange{off, off + n - 1}, x.open))
		if err != nil || !bytes.Equal(got, x.data[off:off+n]) {
			t.Fatalf("[%d,+%d): %v", off, n, err)
		}
		return x.opens.Load() - n0
	}
	for i, w := range []struct {
		x      *df134Source
		off, n int64
		opens  int64
	}{{x, 8192, 4096, 1}, {x, 8192, 4096, 0}, {x, 8200, 100, 0}, {x, 100_001, 6000, 1}, {x, 100_001, 6000, 1}, {x, 100_001, 6000, 0},
		{x, 299_000, 1000, 1}, {x, 299_000, 1000, 1}, {x, 299_000, 1000, 0},
		{x, 200_704, 4096, 1}, {x, 204_800, 4096, 1}, {x, 208_896, 4096, 1}, {x, 204_800, 4096, 1}, {x, 204_800, 4096, 0}} {
		if n := opens(w.x, w.off, w.n); n != w.opens {
			t.Fatalf("read %d opened %d readers, want %d", i, n, w.opens)
		}
	}
	kept := c.st.spanKept.Load()
	for range 4 { // nothing stops a slow host from pricing one of these up; four in a row it will not
		opens(cheap, 8192, 64)
	}
	if n := c.st.spanKept.Load() - kept; n > 2 {
		t.Fatalf("%d cheap blocks kept", n)
	}
	k := spanKey(x.sm.sha, 2)
	c.shard(k).ents[k].Value.(*winEnt).data[5] ^= 1
	if n := opens(x, 8192, 4096); n != 1 || c.st.corrupt.Load() != 1 {
		t.Fatalf("a damaged block: %d opens, %d noticed", n, c.st.corrupt.Load())
	}
	df134Sound(t, c)
}

// TestDF134Long: a long read is kept when an expensive one repeats, answers short ranges as well, ends with the object's
// digest, and gives back what it held when it is abandoned or fails.
func TestDF134Long(t *testing.T) {
	s := newAuthLab(t).s
	x := newDF134Source(1343, 400_123, 500*time.Microsecond)
	size := int64(len(x.data))
	c := newWinCache(winDefaultBytes)
	read := func(rng byteRange, stop int) ([]byte, error) {
		rd := s.openLong(c, x.sm, rng, func() objectReader { return x.open(rng) })
		if stop < 0 {
			return df134All(rd)
		}
		for range stop {
			rd.next()
		}
		rd.close()
		return nil, nil
	}
	for _, rng := range []byteRange{{17 * spanSize, 95*spanSize - 1}, {0, size - 1}} {
		c = newWinCache(winDefaultBytes)
		x.opens.Store(0)
		for i, want := range []int64{1, 2, 3, 4, 4, 4} { // expensive, abandoned, failed, kept, hits
			x.bad = nil
			stop := -1
			if i == 1 {
				stop = 3
			} else if i == 2 {
				x.bad = func(off int64) bool { return off == rng.start+200_000 }
			}
			got, err := read(rng, stop)
			if (err != nil) != (i == 2) || i != 1 && i != 2 && !bytes.Equal(got, x.data[rng.start:rng.end+1]) || x.opens.Load() != want {
				t.Fatalf("%v read %d: %v, %d bytes, %d opens", rng, i, err, len(got), x.opens.Load())
			}
			if i < 3 && c.st.spanKept.Load() != 0 {
				t.Fatalf("read %d was kept", i)
			}
			df134Sound(t, c)
		}
	}
	n0 := x.opens.Load()
	if got, err := df134All(s.openSpans(c, x.sm, byteRange{12345, 23456}, x.open)); err != nil || !bytes.Equal(got, x.data[12345:23457]) || x.opens.Load() != n0 {
		t.Fatalf("a short range of a kept object: %v, %d opens", err, x.opens.Load()-n0)
	}
	// a block that is not the object's although its checksum holds: the digest at the end refuses the read
	k := spanKey(x.sm.sha, 40)
	e := c.shard(k).ents[k].Value.(*winEnt)
	e.data[0] ^= 1
	e.crc = crc32.Checksum(e.data, castagnoliTable)
	if _, err := read(byteRange{0, size - 1}, -1); !errors.Is(err, errAuthMismatch) {
		t.Fatalf("a wrong block passed the object digest: %v", err)
	}
	c.collecting.Store(c.budget) // others collect all there is: served, not collected
	if r := s.openLong(c, x.sm, byteRange{0, 80*spanSize - 1}, func() objectReader { return x.open(byteRange{0, 80*spanSize - 1}) }); r != nil {
		if lr, ok := r.(*longReader); ok && lr.again {
			t.Fatal("collects above the limit")
		}
		r.close()
	}
	c.collecting.Add(-c.budget)
	df134Sound(t, c)
}

// TestDF134PurgePoints: a purge point keeps the spans of live manifests and drops those of a pruned one, which later
// reads cannot bring back; verification drops all. Served reads stay exact throughout.
func TestDF134PurgePoints(t *testing.T) {
	l := newAuthLab(t)
	for k := range 3 {
		l.put(fmt.Sprintf("k%d", k), bytes.Repeat(genRandomBytes(int64(1350+k), 50_000), 3))
	}
	sm := map[string]*servedManifest{}
	read := func(key string, times int) {
		t.Helper()
		for range times {
			got, err := df134All(l.s.openServedReader(sm[key], byteRange{40_960, 45_055}))
			if err != nil || !bytes.Equal(got, l.want[key][40_960:45_056]) {
				t.Fatalf("%s: %v", key, err)
			}
		}
	}
	held := func(key string) (n int) {
		c := l.s.win.Load()
		for i := range c.sh {
			for k := range c.sh[i].ents {
				if k.rep == sm[key].sha && k.idx < 0 {
					n++
				}
			}
		}
		return
	}
	for key := range l.want {
		entry, err := l.s.lookupObject("b", key)
		mustOK(t, err)
		sm[key], err = l.s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
		mustOK(t, err)
	}
	keep := func(key string) { // as a slow read would
		read(key, 1)
		l.s.win.Load().keepSpan(spanKey(sm[key].sha, 10), bytes.Clone(l.want[key][40_960:45_056]), false)
	}
	for key := range l.want {
		keep(key)
	}
	dead := l.want["k1"]
	l.put("k1", genRandomBytes(1360, 60_000))
	df50Prune(t, l.s, "k1")
	if held("k0") != 1 || held("k2") != 1 || held("k1") != 0 {
		t.Fatalf("after a prune: %d, %d, %d spans", held("k0"), held("k1"), held("k2"))
	}
	if !l.s.retired.has(sm["k1"].sha) {
		t.Fatal("fixture: the old manifest was not retired")
	}
	x := newDF134Source(1361, 100_000, 500*time.Microsecond) // a read of the pruned manifest that comes in late
	x.data, x.sm = dead, sm["k1"]
	for range 3 {
		if got, err := df134All(l.s.openSpans(l.s.win.Load(), x.sm, byteRange{40_960, 45_055}, x.open)); err != nil || !bytes.Equal(got, dead[40_960:45_056]) {
			t.Fatal(err)
		}
	}
	if held("k1") != 0 || x.opens.Load() != 3 {
		t.Fatalf("a retired manifest left %d spans after %d reads", held("k1"), x.opens.Load())
	}
	read("k0", 2)
	read("k2", 2)
	df134Sound(t, l.s.win.Load())
	l.verifyOK("spans held")
	if n := l.s.WindowCacheStats().Bytes; n != 0 {
		t.Fatalf("verification left %d bytes", n)
	}
	l.exact("after the purge points")
}

// TestDF134ReadAhead: readers that go through a body in small steps, two in one body at once, decode each byte about once
// and far fewer times than they ask; a random reader decodes nothing ahead. No flight stays behind.
func TestDF134ReadAhead(t *testing.T) {
	l := newAuthLab(t)
	want := genRandomBytes(1370, 2<<20+99)
	size := int64(len(want))
	c := newWinCache(winDefaultBytes)
	var calls, decoded atomic.Int64
	id := [32]byte{77}
	step := func(off, n int64) {
		t.Helper()
		var b bytes.Buffer
		ahead := l.s.readAhead(id, off, off+n)
		err := winRangeReader(c, id, size, off, n, ahead, func(off, n int64, w io.Writer) error {
			calls.Add(1)
			decoded.Add(n)
			_, err := w.Write(want[off : off+n])
			return err
		})(&b)
		if err != nil || !bytes.Equal(b.Bytes(), want[off:off+n]) {
			t.Fatalf("[%d,+%d): %v", off, n, err)
		}
	}
	for k := range int64(200) {
		step(8192+k*4096, 4096)
		step(min(1_100_001+k*3000, size-3000), 3000)
	}
	if asked := int64(200*4096 + 200*3000); calls.Load() > 400/10 || decoded.Load() > asked+4*winAheadMin {
		t.Fatalf("sequential: %d calls, %d bytes for %d", calls.Load(), decoded.Load(), asked)
	}
	id, size = [32]byte{78}, int64(len(want))
	calls.Store(0)
	decoded.Store(0)
	r := rand.New(rand.NewPCG(137, 0))
	p := r.Perm(int(size / (3 * winSize)))
	for _, k := range p {
		step(int64(k)*3*winSize, 4096)
	}
	if decoded.Load() != int64(len(p))*4096 {
		t.Fatalf("random: %d bytes for %d requests", decoded.Load(), len(p))
	}
	for i := range c.sh {
		if len(c.sh[i].flights) != 0 {
			t.Fatal("flights left")
		}
	}
	df134Sound(t, c)
}

// TestDF134Replayed: a store of canonical archives, read sequentially, in repeated ranges and whole by several readers
// while it is maintained: exact, from kept spans and windows, and closed.
func TestDF134Replayed(t *testing.T) {
	l, vs := df110History(t)
	rep, err := l.s.AuthorityOptimize(t.Context(), df110ZN7Policy(false))
	if err != nil || rep.Failed != 0 {
		t.Fatalf("optimize: %v", err)
	}
	var keys []string
	for k := range l.want {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) == 0 || len(vs) == 0 {
		t.Fatal("fixture: no objects")
	}
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(138, uint64(g)))
			for range 60 {
				key := keys[r.IntN(len(keys))]
				want := l.want[key]
				entry, err := l.s.lookupObject("b", key)
				if err != nil {
					t.Error(err)
					return
				}
				sm, err := l.s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
				if err != nil {
					t.Error(err)
					return
				}
				off, n, steps := int64(0), int64(len(want)), 1
				switch r.IntN(3) {
				case 0:
					n, steps = 4096, 12
					off = r.Int64N(int64(len(want)) / 2)
				case 1:
					n = 1 + r.Int64N(20_000)
					off = int64(r.IntN(5)) * int64(len(want)) / 6
				}
				for range steps {
					end := min(off+n, int64(len(want)))
					if off >= end {
						break
					}
					if got, err := df134All(l.s.openServedReader(sm, byteRange{off, end - 1})); err != nil || !bytes.Equal(got, want[off:end]) {
						t.Errorf("%s [%d,%d): %v", key, off, end, err)
						return
					}
					off = end
				}
				if r.IntN(20) == 0 {
					l.s.purgeServingCaches()
				}
			}
		})
	}
	wg.Wait()
	df134Sound(t, l.s.win.Load())
	l.verifyOK("after the reads")
}
