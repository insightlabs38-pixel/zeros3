package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func hsRef(b []byte) xdBaseRef { return xdBaseRef{sha256.Sum256(b), int64(len(b))} }

// hsTestStack is a history in which every version edits the one before it, and the envelope of the last over the first.
func hsTestStack(t testing.TB, seed uint64, n int) (vs [][]byte, segs [][]byte) {
	r := rand.New(rand.NewPCG(seed, 154))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < 300<<10 {
		v = append(v, word()...)
	}
	vs = append(vs, v)
	for i := 1; i < n; i++ {
		p := vs[i-1]
		w := bytes.Clone(p)
		for range 1 + r.IntN(12) {
			at := r.IntN(len(w))
			switch r.IntN(4) {
			case 0: // a run moves
				k := min(r.IntN(40<<10), len(w)-at)
				run := bytes.Clone(w[at : at+k])
				w = append(w[:at:at], w[at+k:]...)
				to := r.IntN(len(w))
				w = append(append(w[:to:to], run...), w[to:]...)
			default:
				var ins []byte
				for k := r.IntN(20) * (1 + 200*(r.IntN(8)/7)); k > 0; k-- { // now and then an insertion of several windows
					ins = append(ins, word()...)
				}
				w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+r.IntN(200), len(w)):]...)
			}
		}
		x, err := dwDcoreBuildIndex([][]byte{p}, dwDcoreLocalParams([]int{rgDefaultLocality}))
		if err != nil {
			t.Fatal(err)
		}
		plan := i%2 == 0
		s := hsEncode(hsRef(p), hsRef(w), x.MatchLocal(w, rgDefaultLocality), func(b []byte) (byte, []byte) { return jhPack(b, plan) })
		if s == nil {
			t.Fatal("no segment")
		}
		vs, segs = append(vs, w), append(segs, s)
	}
	return vs, segs
}

func hsBuild(p *xdProg, base, out []byte) ([]byte, error) {
	for k := range p.rel {
		tp, n, b, off, data := p.op(k)
		switch {
		case tp != int64(len(out)):
			return nil, fmt.Errorf("operation at %d, output at %d", tp, len(out))
		case b < 0:
			out = append(out, data...)
		default:
			out = append(out, base[off:off+n]...)
		}
	}
	return out, nil
}

// TestDF154StackRoundTrip: every version is composed exactly from any prefix of a stack at any frame size, a stack composed over one of its
// versions says the same, and the pieces of a segment do not depend on the envelope it is in.
func TestDF154StackRoundTrip(t *testing.T) {
	for seed := range uint64(4) {
		vs, segs := hsTestStack(t, seed, 24)
		full := bytes.Join(segs, nil)
		at := 0
		var ends []int
		for _, s := range segs {
			for _, e := range authPieceEnds(s) {
				ends = append(ends, at+e)
			}
			at += len(s)
		}
		if got := authPieceEnds(full); fmt.Sprint(got) != fmt.Sprint(ends) {
			t.Fatal("pieces of an envelope are not those of its segments")
		}
		for _, k := range []int{1, 2, 11, len(segs)} {
			env := bytes.Join(segs[:k], nil)
			h, err := hsOpenStack(hsBytes(env), int64(len(env)))
			mustOK(t, err)
			for _, span := range []int64{jhFrameSpan, 4097, 1 << 20} {
				var out []byte
				for a := int64(0); a < int64(len(vs[k])); a += span {
					p, err := h.frame(xdFrame{tpos: a, span: min(span, int64(len(vs[k]))-a)})
					mustOK(t, err)
					out, err = hsBuild(p, vs[0], out)
					mustOK(t, err)
				}
				if !bytes.Equal(out, vs[k]) {
					t.Fatalf("seed %d version %d differs", seed, k)
				}
			}
			for _, floor := range []int{0, k / 2} {
				ops, err := h.compose(floor)
				mustOK(t, err)
				var out []byte
				for _, o := range ops {
					if o.Base < 0 {
						out = append(out, o.Lit...)
					} else {
						out = append(out, vs[floor][o.Off:o.Off+o.N]...)
					}
				}
				if !bytes.Equal(out, vs[k]) {
					t.Fatalf("seed %d version %d composed over %d differs", seed, k, floor)
				}
			}
		}
	}
}

// hsHistory is a text history of n versions of about size bytes, each editing the one before it in a few dozen places.
func hsHistory(seed uint64, n, size int) (vs [][]byte) {
	r := rand.New(rand.NewPCG(seed, 1540))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < size {
		v = append(v, word()...)
	}
	for vs = [][]byte{v}; len(vs) < n; {
		w := bytes.Clone(vs[len(vs)-1])
		for range 60 {
			at := r.IntN(len(w))
			var ins []byte
			for range 1 + r.IntN(60) {
				ins = append(ins, word()...)
			}
			w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+r.IntN(200), len(w)):]...)
		}
		vs = append(vs, w)
	}
	return vs
}

// hsMembers is the versions of a store that live in stacks, by key.
func hsMembers(t *testing.T, l *authLab) map[string]*authRecord {
	out := map[string]*authRecord{}
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec != nil && rec.Form == authFormDelta {
			if b, err := l.s.casRead(rec.Pieces[0].SHA); err == nil && string(b[:4]) == hsMagic {
				out[k] = rec
			}
		}
	}
	return out
}

// hsSmall lets stacks hold the small contents of these tests.
func hsSmall(t *testing.T) {
	old := hsPlanMin
	hsPlanMin = 1 << 20
	t.Cleanup(func() { hsPlanMin = old })
}

func hsPolicy() OptimizePolicy {
	pol := defaultServeOptimizePolicy()
	pol.noJoint = true // small contents would share blocks
	return pol
}

// hsArrive stores a history one version at a time, planning after each.
func hsArrive(t *testing.T, seed uint64, n int) *authLab {
	l := newAuthLab(t)
	for i, v := range hsHistory(seed, n, 1200<<10) {
		l.put(fmt.Sprintf("rel/%02d", i), v)
		if rep := l.optimize(hsPolicy()); rep.Failed != 0 {
			t.Fatalf("optimize: %+v", rep)
		}
	}
	return l
}

func hsRanges(t *testing.T, l *authLab, stage string) {
	t.Helper()
	r := rand.New(rand.NewPCG(7, 154))
	for k, want := range l.want {
		for _, span := range []int64{1, 4 << 10, jhFrameSpan + 5, 700 << 10} {
			a := r.Int64N(int64(len(want)))
			b := min(int64(len(want))-1, a+span)
			if got := repReadAll(t, l.s, l.man(k), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
				t.Fatalf("%s: %s [%d,%d] differs", stage, k, a, b)
			}
		}
	}
}

// TestDF154StackLifecycle: a history planned into stacks, as it arrives and at once, through the in-memory and the windowed encoder, reads exactly over
// arrivals, reopen, reclamation, transfer, repair, the loss of versions others are stated over, and the loss of the base.
func TestDF154StackLifecycle(t *testing.T) {
	hsSmall(t)
	for _, c := range []struct {
		name     string
		windowed bool
		arrive   bool
	}{{"arrive", false, true}, {"import", false, false}, {"arrive windowed", true, true}, {"import windowed", true, false}} {
		t.Run(c.name, func(t *testing.T) {
			const n = 14
			if c.windowed {
				defer func(a, b int64) { authWindowMin, authWindowSize = a, b }(authWindowMin, authWindowSize)
				authWindowMin, authWindowSize = 1<<20, 256<<10
			}
			var l *authLab
			pol := hsPolicy()
			if c.arrive {
				l = hsArrive(t, 1, n)
			} else {
				l = newAuthLab(t)
				for i, v := range hsHistory(1, n, 1200<<10) {
					l.put(fmt.Sprintf("rel/%02d", i), v)
				}
				if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied == 0 {
					t.Fatalf("optimize: %+v", rep)
				}
			}
			ms := hsMembers(t, l)
			least, shared := n/2, true
			if os.Getenv("ZEROS3_G1_RETIRE_ALL") != "" && c.name == "import" {
				least, shared = 4, false // every version has a delta record before it is planned, and moving one is charged its proof
			}
			if len(ms) < least {
				t.Fatalf("only %d of %d versions live in stacks", len(ms), n)
			}
			first := map[[32]byte]int{}
			var key string
			for k, r := range ms {
				first[r.Pieces[0].SHA]++
				if len(r.Bases) != 1 {
					t.Fatalf("%s: %d bases", k, len(r.Bases))
				}
				if key == "" || len(r.Pieces) > len(ms[key].Pieces) {
					key = k
				}
			}
			if len(ms[key].Pieces) < 2 || shared && len(first) == len(ms) {
				t.Fatalf("no segment is shared: %d pieces at most, %d first segments of %d versions", len(ms[key].Pieces), len(first), len(ms))
			}
			raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
			mustOK(t, err)
			if !strings.Contains(string(raw), `"hstack1"`) {
				t.Fatalf("FORMAT.json does not carry hstack1: %s", raw)
			}
			l.exact("stacked")
			hsRanges(t, l, "stacked")
			l.verifyOK("stacked")

			sha := ms[key].SHA
			caps := l.s.AuthorityCaps()
			caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authStackFeature })
			if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
				t.Fatal("exported a stack to a peer without hstack1")
			}
			var wire bytes.Buffer
			mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
			dst := newAuthLab(t)
			mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
			dst.put(key, l.want[key])
			dst.exact("imported")
			dst.verifyOK("imported")
			if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"hstack1"`) {
				t.Fatal("import did not raise hstack1")
			}

			l.reclaim()
			l.close()
			l.open()
			l.exact("reopened")
			l.verifyOK("reopened")
			mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
			l.exact("repaired")

			// every other version goes: later ones stay readable through the segments of retired ones, with no record of theirs left
			base := ms[key].Bases[0].SHA
			gone := map[[32]byte]bool{}
			for i := 1; i < n; i += 2 {
				k := fmt.Sprintf("rel/%02d", i)
				h := sha256.Sum256(l.want[k])
				if h == base || slices.ContainsFunc(slices.Collect(func(y func(*authRecord) bool) {
					for _, r := range ms {
						if !y(r) {
							return
						}
					}
				}), func(r *authRecord) bool { return r.Bases[0].SHA == h }) {
					continue
				}
				gone[h] = true
				mustOK(t, l.s.DeleteObject("b", k))
				delete(l.want, k)
			}
			l.s.maintPruneHistory(0)
			l.reclaim()
			for h := range gone {
				if r, err := l.s.authLoad(h); err != nil || r != nil && r.Form == authFormDelta && !hsNamed(t, l, h) {
					t.Fatalf("a retired version's record stays: %v %v", r != nil, err)
				}
			}
			l.exact("half retired")
			hsRanges(t, l, "half retired")
			l.verifyOK("half retired")

			// the base itself goes: its record is held as long as a version is stated over it
			for k, v := range l.want {
				if sha256.Sum256(v) == base {
					mustOK(t, l.s.DeleteObject("b", k))
					delete(l.want, k)
				}
			}
			l.s.maintPruneHistory(0)
			l.reclaim()
			l.exact("base retired")
			for range 2 {
				if rep := l.optimize(pol); rep.Failed != 0 {
					t.Fatalf("replan: %+v", rep)
				}
				l.exact("replanned")
				l.reclaim()
			}
			hsRanges(t, l, "replanned")
			l.verifyOK("at the end")
		})
	}
}

// hsNamed reports whether a live version's record is built on h.
func hsNamed(t *testing.T, l *authLab, h [32]byte) bool {
	for _, data := range l.want {
		r, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if r != nil && slices.ContainsFunc(r.Bases, func(b xdBaseRef) bool { return b.SHA == h }) {
			return true
		}
	}
	return false
}

// TestDF154StackStable: a second pass changes nothing, and a version that arrives adds its segment without moving a published version.
func TestDF154StackStable(t *testing.T) {
	hsSmall(t)
	const n = 10
	l := hsArrive(t, 2, n)
	pol := hsPolicy()
	if rep := l.optimize(pol); rep.Applied != 0 || rep.Failed != 0 {
		t.Fatalf("another pass published %d records, failed %d", rep.Applied, rep.Failed)
	}
	before := hsMembers(t, l)
	if len(before) < n/2 {
		t.Fatalf("%d members", len(before))
	}
	l.put("rel/99", hsHistory(2, n+1, 1200<<10)[n])
	if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied > 2 {
		t.Fatalf("one arrival published %d records, failed %d", rep.Applied, rep.Failed)
	}
	for k, r := range before {
		now, err := l.s.authLoad(r.SHA)
		mustOK(t, err)
		if now == nil || !slices.Equal(now.Pieces, r.Pieces) {
			t.Fatalf("%s moved", k)
		}
	}
	l.exact("after an arrival")
	l.verifyOK("after an arrival")

	pol.noStack = true
	c := newAuthLab(t)
	for i, v := range hsHistory(2, 4, 1200<<10) {
		c.put(fmt.Sprintf("rel/%02d", i), v)
	}
	if rep := c.optimize(pol); rep.Failed != 0 || len(hsMembers(t, c)) != 0 {
		t.Fatalf("the ablation wrote stacks: %+v", rep)
	}
}

// TestDF154StackDamage: a lost segment fails every read that needs it and verification; a record that disagrees with its envelope is refused.
func TestDF154StackDamage(t *testing.T) {
	hsSmall(t)
	l := hsArrive(t, 3, 8)
	ms := hsMembers(t, l)
	var key string
	for k, r := range ms {
		if key == "" || len(r.Pieces) > len(ms[key].Pieces) {
			key = k
		}
	}
	if key == "" || len(ms[key].Pieces) < 2 {
		t.Fatal("no path of two segments")
	}
	good := *ms[key]
	try := func(r authRecord) error {
		c := l.s.newAuthBgCtx()
		defer c.close()
		c.overlay = map[[32]byte]*authRecord{r.SHA: &r}
		b, _, err := c.body(r.SHA, 0, 1)
		if err == nil {
			_, err = io.Copy(io.Discard, io.NewSectionReader(b, 0, r.Size))
		}
		return err
	}
	mustOK(t, try(good))
	for name, f := range map[string]func(r *authRecord){
		"foreign version": func(r *authRecord) { r.SHA[0] ^= 1 },
		"size":            func(r *authRecord) { r.Size++ },
		"base":            func(r *authRecord) { r.Bases = []xdBaseRef{{r.SHA, r.Size}} },
		"base size":       func(r *authRecord) { r.Bases = []xdBaseRef{{r.Bases[0].SHA, r.Bases[0].Size - 1}} },
		"more bases":      func(r *authRecord) { r.Bases = append(slices.Clone(r.Bases), xdBaseRef{r.SHA, r.Size}) },
		"a segment less":  func(r *authRecord) { r.Pieces = r.Pieces[1:] },
		"cut short":       func(r *authRecord) { r.Pieces = r.Pieces[:len(r.Pieces)-1] },
		"out of order":    func(r *authRecord) { r.Pieces = slices.Clone(r.Pieces); slices.Reverse(r.Pieces) },
	} {
		r := good
		f(&r)
		if try(r) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	removeChunkAnyLayout(t, l.s, good.Pieces[0].SHA)
	l.s.purgeReadCaches()
	if try(good) == nil {
		t.Fatal("read a version whose first segment is gone")
	}
	if res, err := l.s.Verify(true); err == nil && len(res.Issues) == 0 {
		t.Fatal("verification missed the segment")
	}
}

// TestDF154StackBounds: a header that declares more than the format allows is refused before anything is allocated for it.
func TestDF154StackBounds(t *testing.T) {
	_, segs := hsTestStack(t, 9, 4)
	open := func(b []byte) error { _, err := hsOpenStack(hsBytes(b), int64(len(b))); return err }
	mustOK(t, open(bytes.Join(segs, nil)))
	for name, b := range map[string][]byte{
		"empty":            {},
		"order":            slices.Concat(segs[1], segs[0]),
		"gap":              slices.Concat(segs[0], segs[2]),
		"trailing":         append(slices.Clone(segs[0]), 0),
		"header past end":  append(binary.AppendUvarint([]byte(hsMagic), 1<<20), segs[0][8:]...),
		"header too large": append(binary.AppendUvarint([]byte(hsMagic), 1<<40), segs[0][8:]...),
	} {
		if open(b) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// a path of windows that hold next to nothing each may still not decode more than an envelope's bound in all
	p := xdBaseRef{[32]byte{1}, 1 << 30}
	big := bytes.Repeat([]byte{'x'}, 40<<20)
	raw := func(b []byte) (byte, []byte) { return jhPack(b, true) }
	q := xdBaseRef{[32]byte{2}, int64(len(big))}
	a := hsEncode(p, q, []dwDcoreOp{{N: q.Size, Base: -1, Lit: big}}, raw)
	b := hsEncode(q, xdBaseRef{[32]byte{3}, q.Size}, []dwDcoreOp{{N: q.Size, Base: -1, Lit: big}}, raw)
	if a == nil || b == nil || open(a) != nil || open(b) != nil {
		t.Fatal("a segment of 40 MiB of literals should do")
	}
	if open(slices.Concat(a, b)) == nil {
		t.Fatal("80 MiB of edits accepted")
	}
}

func FuzzDF154Stack(f *testing.F) {
	for seed := range uint64(2) {
		_, segs := hsTestStack(f, seed, 5)
		f.Add(bytes.Join(segs[:1+3*int(seed)], nil))
	}
	// small ones, raw and coded, that mutations reach the inside of: a move, an insertion and a second version
	p, q, r := xdBaseRef{[32]byte{1}, 900}, xdBaseRef{[32]byte{2}, 520}, xdBaseRef{[32]byte{3}, 560}
	lit := bytes.Repeat([]byte("abcdefghij"), 12)
	for _, pack := range []func([]byte) (byte, []byte){func(b []byte) (byte, []byte) { return jhRaw, b }, func(b []byte) (byte, []byte) { return jhPack(b, false) }} {
		f.Add(slices.Concat(hsEncode(p, q, []dwDcoreOp{{N: 300, Off: 500}, {N: 120, Base: -1, Lit: lit}, {N: 100, Off: 40}}, pack),
			hsEncode(q, r, []dwDcoreOp{{N: 40, Base: -1, Lit: lit[:40]}, {N: 520}}, pack)))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		t0 := time.Now()
		h, err := hsOpenStack(hsBytes(b), int64(len(b)))
		if err != nil {
			return
		}
		size, base := h.seg[len(h.seg)-1].self.Size, h.seg[0].parent.Size
		for a := int64(0); a < min(size, 8*jhFrameSpan); a += jhFrameSpan {
			p, err := h.frame(xdFrame{tpos: a, span: min(jhFrameSpan, size-a)})
			if err != nil {
				continue
			}
			var n int64
			for k := range p.rel {
				_, m, bi, off, data := p.op(k)
				n += m
				if m <= 0 || bi < 0 && int64(len(data)) != m || bi >= 0 && (off < 0 || off+m > base) {
					t.Fatal("operation out of bounds")
				}
			}
			if n != p.span {
				t.Fatal("frame not covered")
			}
		}
		if d := time.Since(t0); d > 5*time.Second {
			t.Fatal("too slow", d)
		}
	})
}
