package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"testing"
)

// df127Idle checks that no read left a helper, a window budget or a busy count behind.
func df127Idle(t *testing.T) {
	t.Helper()
	if h, b, k := authLongHeld.Load(), authLongBusy.Load(), len(blockDecodeHelpers); h != 0 || b != 0 || k != 0 {
		t.Fatalf("left behind: %d window bytes, %d busy, %d helpers", h, b, k)
	}
}

// df127Exact compares the window executor with want over body b: whole, and random sets of extents.
// Then again as a served short range runs (DF131): sparse pieces, long uncoded frames in place, base programs kept.
func df127Exact(t *testing.T, name string, c *authCtx, b authBody, want []byte, seed uint64) {
	t.Helper()
	c.fan = true
	x := &authLong{c: c}
	df127ExactIn(t, name, x, b, want, seed)
	c.sparse = true
	x = &authLong{c: c, top: b}
	df127ExactIn(t, name+" sparse", x, b, want, seed+1<<32)
	if x.progHeld > authLongProgs || x.progHeld != authLongHeld.Load() {
		t.Fatalf("%s: programs of %d bytes, %d accounted", name, x.progHeld, authLongHeld.Load())
	}
	x.close()
	c.sparse = false
}

func df127ExactIn(t *testing.T, name string, x *authLong, b authBody, want []byte, seed uint64) {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 127))
	n := int64(len(want))
	for k := range 15 {
		exts := []authLongExt{{0, make([]byte, n)}}
		if k >= 12 { // many short extents, several of them in one program unit, few of any base unit's blocks
			exts = nil
			for off := r.Int64N(1 + n/50); off < n; off += r.Int64N(1 + n/50) {
				e := authLongExt{off, make([]byte, 1+r.Int64N(min(n-off, 300)))}
				exts, off = append(exts, e), off+int64(len(e.p))
			}
		} else if k > 0 {
			exts = nil
			for off := r.Int64N(n); off < n && len(exts) < 9; off += r.Int64N(1 + n/6) {
				e := authLongExt{off, make([]byte, 1+r.Int64N(min(n-off, 1+n/4)))}
				if exts, off = append(exts, e), off+int64(len(e.p)); k%3 == 0 {
					break
				}
			}
		}
		if err := x.fill(b, exts); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, e := range exts {
			if !bytes.Equal(e.p, want[e.off:e.off+int64(len(e.p))]) {
				t.Fatalf("%s: [%d,+%d) differs", name, e.off, len(e.p))
			}
		}
		if x.bytes > authLongKeep || len(x.tails) > authLongTails {
			t.Fatalf("%s: keeps %d bytes, %d programs", name, x.bytes, len(x.tails))
		}
	}
}

// TestDF127WindowsEqualOriginals: windows of deltas in every frame mode, over pins, over deltas (four levels) and
// over bodies the executor reads through ReadAt, equal the original bytes, with helpers and without any.
func TestDF127WindowsEqualOriginals(t *testing.T) {
	s := newTestStore(t)
	type node struct {
		name string
		rec  *authRecord
		data []byte
	}
	var nodes []node
	chain := map[[32]byte]*authRecord{}
	delta := func(name string, bases [][]byte, target []byte, o xdEncOpts, depth int) *authRecord {
		blob, refs, err := xdEncodeOpsPol(df16Srcs(bases), df16Match(t, bases, target), target, sha256Sum(target), o)
		mustOK(t, err)
		_, rec := df106Delta(t, s, target, blob, refs, true)
		rec.Depth = uint8(depth)
		if len(refs) > 0 {
			nodes = append(nodes, node{name, rec, target})
		}
		return rec
	}
	for _, c := range df81Cases() {
		for _, b := range c.bases {
			_, err := g1Pin(s, b)
			mustOK(t, err)
		}
		for on, o := range df81Opts() {
			delta(c.name+"/"+on, c.bases, c.target, o, 1)
		}
	}
	// four levels; the third has one frame longer than a batch of base units
	v := genRandomBytes(1270, 9<<20)
	_, err := g1Pin(s, v)
	mustOK(t, err)
	for d, span := range []int64{128 << 10, 16 << 10, 6 << 20, 128 << 10} {
		w := authVersion(v, uint64(d))
		// and the halves change places, so base order is not target order
		w = append(slices.Clone(w[len(w)/2:]), w[:len(w)/2]...)
		rec := delta(fmt.Sprintf("level %d", d+1), [][]byte{v}, w, xdEncOpts{span: span, dict: d == 1, coding: d == 3, resid: d == 3}, d+1)
		chain[rec.SHA] = rec
		v = w
	}
	run := func(t *testing.T, pc *xdProgCache) {
		var modes [256]int
		dicts, others := int64(0), 0
		for i, n := range nodes {
			for _, fake := range []bool{false, true} {
				c := s.newAuthCtx()
				c.overlay, c.pc = maps.Clone(chain), pc
				c.overlay[n.rec.SHA] = n.rec
				b, _, err := c.body(n.rec.SHA, 0, 1)
				mustOK(t, err)
				d := b.(*authDeltaBody)
				for _, f := range d.hdr.frames {
					modes[f.mode]++
				}
				if fake {
					for i, bb := range d.bases {
						data := make([]byte, bb.Size())
						mustOK(t, authReadFull(bb, data, 0))
						d.bases[i] = &authFakeBody{data: data}
						others++
					}
				}
				df127Exact(t, fmt.Sprintf("%s fake=%v", n.name, fake), c, b, n.data, uint64(i))
				dicts += c.st.dicts.Load()
				c.close()
			}
		}
		used := 0
		for _, n := range modes {
			if n > 0 {
				used++
			}
		}
		if used < 4 || dicts == 0 || others == 0 {
			t.Fatalf("covered %d frame modes, %d dictionaries, %d other bases", used, dicts, others)
		}
	}
	t.Run("helpers", func(t *testing.T) { run(t, s.xdprogs) })
	df127Idle(t)
	for range cap(blockDecodeHelpers) {
		blockDecodeHelpers <- struct{}{}
	}
	t.Run("alone", func(t *testing.T) { run(t, nil) })
	for range cap(blockDecodeHelpers) {
		<-blockDecodeHelpers
	}
	df127Idle(t)
}

// TestDF127SparseUnits: the part of a base unit that copies read holds every byte they read, in whole blocks, and is
// used only when it is less than half of the unit.
func TestDF127SparseUnits(t *testing.T) {
	r := rand.New(rand.NewPCG(127, 9))
	parts, whole := 0, 0
	for range 400 {
		unit := genRandomBytes(r.Int64(), 1+r.IntN(1<<20))
		cs := make([]authLongCopy, 1+r.IntN(60))
		for i := range cs {
			src := r.IntN(len(unit))
			cs[i] = authLongCopy{src: uint32(src), n: uint32(1 + r.IntN(min(len(unit)-src, 9000)))}
			if i%3 == 0 {
				cs[i].n |= authLongRes
			}
		}
		p := authLongPartOf(cs, int64(len(unit)))
		if p == nil {
			whole++
			continue
		}
		parts++
		var got []byte
		for _, run := range p.runs {
			got = append(got, unit[run[0]:run[1]]...)
		}
		if int64(len(got)) != p.size || 2*p.size >= int64(len(unit)) {
			t.Fatalf("part of %d bytes holds %d of %d", p.size, len(got), len(unit))
		}
		for _, c := range cs {
			n := c.n &^ authLongRes
			at := p.at[c.src>>authLongSparse] + c.src&(1<<authLongSparse-1)
			if !bytes.Equal(got[at:at+n], unit[c.src:c.src+n]) {
				t.Fatalf("copy of %d bytes at %d is elsewhere in the part", n, c.src)
			}
		}
	}
	if parts < 50 || whole < 50 {
		t.Fatalf("%d parts, %d whole units", parts, whole)
	}
}

// TestDF127ApplyResidual: the eight-byte sums equal byte sums at every length and alignment.
func TestDF127ApplyResidual(t *testing.T) {
	base, res := genRandomBytes(1, 200), genRandomBytes(2, 200)
	for n := range 70 {
		for at := range 9 {
			got := slices.Clone(res)
			authLongApply([]authLongCopy{{src: uint32(at), dst: uint32(3 * at), n: uint32(n) | authLongRes}}, base, []authLongExt{{0, got}})
			for i := range got {
				want := res[i]
				if i >= 3*at && i < 3*at+n {
					want += base[i-2*at]
				}
				if got[i] != want {
					t.Fatalf("%d bytes at %d: byte %d", n, at, i)
				}
			}
		}
	}
}

// TestDF127ServedLongReads: whole reads and long ranges of nested windowed histories (ZW1, ZW2, ZW3) through the
// store are exact at any moment they are abandoned, with and without a window budget, alone and side by side; a frame
// is checked against its own digest, and damage ends a read after an exact prefix.
func TestDF127ServedLongReads(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // the nested fixture optimizes a CDC store itself; the hook already published a record per object
	for _, c := range []struct {
		name    string
		segment int64
		zw2     bool
	}{{"zw1", 0, false}, {"zw2", 16 << 10, true}, {"zw3", 16 << 10, false}} {
		t.Run(c.name, func(t *testing.T) {
			l, key, rec := authNestedLabPol(t, c.segment, c.zw2)
			want := l.want[key]
			size := int64(len(want))
			read := func(rng byteRange, stop int) (got []byte, err error) {
				rd, err := l.s.authOpenReader(l.man(key), rng)
				if err != nil || rd == nil {
					return nil, fmt.Errorf("open: %v", err)
				}
				defer rd.close()
				if r, ok := rd.(*primedReader).rd.(*authObjReader); !ok || r.x == nil {
					return nil, errors.New("read not in windows")
				}
				for k := 0; k != stop; k++ {
					b, err := rd.next()
					if err == io.EOF {
						break
					}
					if err != nil {
						if _, again := rd.next(); again == nil || again == io.EOF {
							return got, fmt.Errorf("a failed read continued: %v", again)
						}
						return got, err
					}
					got = append(got, b...)
				}
				return got, nil
			}
			ranges := []byteRange{{0, size - 1}, {1, authSpanReadMax + 1}, {size - authSpanReadMax - 7, size - 1}, {64<<10 - 1, size - 2}}
			check := func(rng byteRange, stop int) error {
				got, err := read(rng, stop)
				if w := want[rng.start : rng.end+1]; err != nil || stop < 0 && len(got) != len(w) || !bytes.HasPrefix(w, got) {
					return fmt.Errorf("range %v stopped after %d: %d of %d bytes, %v", rng, stop, len(got), len(w), err)
				}
				return nil
			}
			all := func() {
				for _, rng := range ranges {
					for stop := -1; stop < 4; stop++ {
						mustOK(t, check(rng, stop))
					}
				}
			}
			all()
			df127Idle(t)
			authLongHeld.Add(authLongBudget) // no budget: windows stay at authLongFree
			all()
			authLongHeld.Add(-authLongBudget)
			df127Idle(t)
			var wg sync.WaitGroup
			errs := make(chan error, 64)
			for g := range 8 {
				wg.Go(func() {
					for k := range 3 {
						errs <- check(ranges[(g+k)%len(ranges)], (g*k)%5-1)
					}
				})
			}
			wg.Wait()
			close(errs)
			for err := range errs {
				mustOK(t, err)
			}
			df127Idle(t)

			// a frame whose bytes are not those its record names
			ctx := l.s.newAuthCtx()
			b, _, err := ctx.body(rec.SHA, 0, 1)
			mustOK(t, err)
			w := b.(*authWinBody)
			w.wr.frames = slices.Clone(w.wr.frames)
			w.wr.frames[1].sum[0] ^= 1
			x := &authLong{c: ctx}
			p := make([]byte, size)
			if err := x.fill(b, []authLongExt{{0, p}}); !errors.Is(err, errAuthMismatch) {
				t.Fatalf("a frame with another digest was accepted: %v", err)
			}
			mustOK(t, x.fill(b, []authLongExt{{0, p[:w.wr.tstart[1]]}}))
			ctx.close()

			// damage deep in the closure
			root := rec
			for len(root.Bases) > 0 {
				root, err = l.s.authLoad(root.Bases[0].SHA)
				mustOK(t, err)
			}
			corruptChunkAnyLayout(t, l.s, root.Pieces[len(root.Pieces)*3/4].SHA)
			l.offline(func() {})
			for _, rng := range ranges[:1] {
				got, err := read(rng, -1)
				if err == nil || int64(len(got)) == size || !bytes.HasPrefix(want, got) {
					t.Fatalf("damaged base: %d bytes, %v", len(got), err)
				}
			}
			df127Idle(t)
		})
	}
}

// TestDF127LongChainsSearch: the decoder's search returns the walk's candidates, in order, at every position of
// text, repetitive, sparse and random plaintext, for windows starting anywhere, never at more than twice the work.
func TestDF127LongChainsSearch(t *testing.T) {
	r := rand.New(rand.NewPCG(127, 3))
	few := make([]byte, 120<<10)
	for i := range few {
		few[i] = "ab"[r.IntN(2)]
	}
	mixed := append(b5Text(7, 60<<10), genRandomBytes(7, 20<<10)...)
	mixed = append(mixed, make([]byte, 3000)...)
	mixed = append(mixed, mixed[10<<10:50<<10]...)
	for name, all := range map[string][]byte{"text": b5Text(127, 150<<10), "few": few, "mixed": mixed, "random": genRandomBytes(9, 90<<10),
		"period": bytes.Repeat([]byte("abcdefgh1"), 9000), "short": []byte("abcabcabcab")} {
		for id := range repIRProfiles {
			prof := &repIRProfiles[id]
			var carry repIRcarry
			for abs, n := len(all)/9*r.IntN(3), 0; abs < len(all); abs += n { // consecutive units, each given its own slice of the plaintext
				if n = min(1+r.IntN(40<<10), len(all)-abs); r.IntN(4) == 0 {
					abs += n / 2 // a unit that does not follow the last one
					n = min(n, len(all)-abs)
				}
				from := max(0, abs-32768-r.IntN(5000))
				plain, start := all[from:abs+n], abs-from
				a, b := repIRnewWindowFor(plain, start, n, prof, false, nil, 0), repIRnewWindowFor(plain, start, n, prof, false, &carry, int64(abs))
				if (b.long != nil) != (prof.Frontier && prof.MaxInsert == 0 && prof.MaxChain >= 16) {
					t.Fatalf("%s: long chains %v", prof.Name, b.long != nil)
				}
				a.budget, b.budget = 1<<60, 1<<60
				for pos := start; pos < start+n; {
					var la int
					for look := range min(2, start+n-pos) {
						capLen := min(258, start+n-pos-look)
						x, lx, _ := a.search(pos+look, capLen)
						y, ly, _ := b.search(pos+look, capLen)
						if lx != ly || !slices.Equal(x, y) {
							t.Fatalf("%s %s unit %d pos %d: %v %d, walk %v %d", name, prof.Name, abs, pos+look, y, ly, x, lx)
						}
						if look == 0 {
							la = lx
						}
					}
					step := 1
					if la >= 3 && r.IntN(3) > 0 {
						step = 3 + r.IntN(la-2)
						a.afterMatch(pos, step)
						b.afterMatch(pos, step)
					}
					pos += step
				}
				if b.work > 2*a.work+1 {
					t.Fatalf("%s %s: work %d, walk %d", name, prof.Name, b.work, a.work)
				}
				a.release()
				b.release()
			}
			carry.release()
		}
	}
}

// TestDF127ReplayBatches: a DEFLATE stream of many units replays exactly with its units decoded one by one or in
// runs by several workers, and a damaged unit in the middle of a run ends the replay with an error.
func TestDF127ReplayBatches(t *testing.T) {
	gz, err := os.ReadFile("testing-harnesses/testdata/b2-seek/text.l9.gz")
	mustOK(t, err)
	hl, err := repDFGzipHeader(bytes.NewReader(gz))
	mustOK(t, err)
	stream := gz[len(hl) : len(gz)-8]
	for _, restart := range []bool{false, true} {
		sink := &zipPlainSink{}
		st, _, err := repIREncodeStream(bytes.NewReader(stream), repIRStreamConfig{Target: 8 << 10, Profile: repIRAutoProfile, Workers: 1, RestartHeaders: restart}, sink)
		mustOK(t, err)
		units := sink.units
		if len(units) < 3*8 {
			t.Fatalf("%d units", len(units))
		}
		for _, workers := range []int{1, 2, 4} {
			for _, bad := range []int{-1, 0, 9, len(units) - 2} {
				var out bytes.Buffer
				err := repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) {
					if i == bad {
						return units[i][:len(units[i])/2], nil
					}
					return units[i], nil
				}, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: workers})
				if bad < 0 && (err != nil || !bytes.Equal(out.Bytes(), stream)) || bad >= 0 && err == nil {
					t.Fatalf("restart %v, %d workers, damaged unit %d: %d bytes, %v", restart, workers, bad, out.Len(), err)
				}
			}
		}
	}
}
