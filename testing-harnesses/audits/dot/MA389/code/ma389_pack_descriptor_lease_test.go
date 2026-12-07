package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

type ma389Generation struct {
	state   *packState
	files   []*packFile
	loc     map[[32]byte]packLoc
	readers int
	closed  chan struct{}
}

func (g *ma389Generation) close() {
	for _, f := range g.files {
		_ = f.Close()
	}
	close(g.closed)
}
func ma389Read(g *ma389Generation, key [32]byte, proof *packProofScratch) error {
	loc, ok := g.loc[key]
	if !ok {
		return os.ErrNotExist
	}
	_, e := g.state.readPackedRecordFile388(key, loc, nil, nil, false, proof, g.files[loc.pack])
	return e
}

func ma389Prepare(paths ...string) (*ma389Generation, error) {
	g := &ma389Generation{state: &packState{}, loc: map[[32]byte]packLoc{}, closed: make(chan struct{})}
	fail := func(e error) (*ma389Generation, error) { g.close(); return nil, e }
	for i, p := range paths {
		info, rs, e := loadPackFile(p)
		if e != nil {
			return fail(e)
		}
		info.path = p
		f, e := openPack(p)
		if e != nil {
			return fail(e)
		}
		g.files = append(g.files, f)
		g.state.packs = append(g.state.packs, info)
		if f.body != nil {
			return fail(fmt.Errorf("shared lease test is local only"))
		}
		for _, r := range rs {
			if r.codec != packCodecRaw {
				return fail(fmt.Errorf("shared lease test is raw only"))
			}
			g.loc[r.sha] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: int32(i)}
		}
	}
	var p packProofScratch
	for sum := range g.loc {
		if e := ma389Read(g, sum, &p); e != nil {
			return fail(e)
		}
	}
	return g, nil
}

var ma389Busy = errors.New("previous descriptor generation still leased")

type ma389Holder struct {
	mu               sync.Mutex
	current, retired *ma389Generation
}
type ma389Lease struct {
	holder     *ma389Holder
	generation *ma389Generation
	once       sync.Once
}

func (h *ma389Holder) borrow() *ma389Lease {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.current.readers++
	return &ma389Lease{holder: h, generation: h.current}
}
func (l *ma389Lease) release() {
	l.once.Do(func() {
		h, g := l.holder, l.generation
		h.mu.Lock()
		defer h.mu.Unlock()
		g.readers--
		if h.retired == g && g.readers == 0 {
			g.close()
			h.retired = nil
		}
	})
}
func (h *ma389Holder) replace(g *ma389Generation) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.retired != nil {
		return ma389Busy
	}
	old := h.current
	h.current = g
	if old.readers == 0 {
		old.close()
	} else {
		h.retired = old
	}
	return nil
}

func TestMA389RawDescriptorRetirement(t *testing.T) {
	dir := t.TempDir()
	st, e := OpenStore(filepath.Join(dir, "builder"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	bodies := [][]byte{[]byte("retained metadata page A"), []byte("retained metadata page B"), []byte("retained metadata page C")}
	keys := make([][32]byte, len(bodies))
	for i, p := range bodies {
		keys[i] = sha256.Sum256(p)
	}
	makePack := func(order []int) string {
		w, e := st.newPackBuilder(tierHot, nil, len(order))
		if e != nil {
			t.Fatal(e)
		}
		for _, i := range order {
			v := bodies[i]
			w.addEncoded(keys[i], len(v), v, packCodecRaw)
		}
		src, _, e := w.Finish()
		if e != nil {
			t.Fatal(e)
		}
		to := filepath.Join(dir, hex.EncodeToString(w.sum[:])+".pack")
		if e = os.Rename(src, to); e != nil {
			t.Fatal(e)
		}
		return to
	}
	old := makePack([]int{0, 1, 2})
	next := makePack([]int{1, 2, 0})
	third := makePack([]int{2, 0, 1})
	g, e := ma389Prepare(old)
	if e != nil {
		t.Fatal(e)
	}
	h := &ma389Holder{current: g}
	// Two readers keep the old handle alive across publication.
	l1, l2 := h.borrow(), h.borrow()
	n, e := ma389Prepare(next)
	if e != nil {
		t.Fatal(e)
	}
	if e = h.replace(n); e != nil {
		t.Fatal(e)
	}
	select {
	case <-g.closed:
		t.Fatal("retired before old readers drained")
	default:
	}
	var proof packProofScratch
	if e = ma389Read(l1.generation, keys[1], &proof); e != nil {
		t.Fatal(e)
	}
	if e = ma389Read(l2.generation, keys[2], &proof); e != nil {
		t.Fatal(e)
	}
	probe := h.borrow()
	if probe.generation != n {
		t.Fatal("new acquisition used stale generation")
	}
	if e = ma389Read(probe.generation, keys[0], &proof); e != nil {
		t.Fatal(e)
	}
	later, e := ma389Prepare(third)
	if e != nil {
		t.Fatal(e)
	}
	if e = h.replace(later); !errors.Is(e, ma389Busy) {
		t.Fatal("unbounded generation accepted", e)
	}
	l1.release()
	l1.release() // explicit idempotence
	select {
	case <-g.closed:
		t.Fatal("one old reader still holds a lease")
	default:
	}
	l2.release()
	select {
	case <-g.closed:
	default:
		t.Fatal("old descriptor not closed at last release")
	}
	if e = h.replace(later); e != nil {
		t.Fatal(e)
	}
	if e = ma389Read(probe.generation, keys[2], &proof); e != nil {
		t.Fatal(e)
	}
	probe.release()
	select {
	case <-n.closed:
	default:
		t.Fatal("second retired descriptor still open")
	}
	// Controlled read concurrency, actual positional pack reads.
	var wg sync.WaitGroup
	failures := make(chan error, 32)
	for i := range 32 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l := h.borrow()
			defer l.release()
			var w packProofScratch
			for j := 0; j < 128; j++ {
				if e := ma389Read(l.generation, keys[(i+j)%len(keys)], &w); e != nil {
					failures <- e
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(failures)
	for e := range failures {
		t.Fatal(e)
	}
	if later.readers != 0 {
		t.Fatal("lease leak", later.readers)
	}
	later.close()
	t.Log("two active-generation slots, admission backpressure, and 4096 concurrent exact reads verified")
}
