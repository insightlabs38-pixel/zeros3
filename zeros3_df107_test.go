package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
)

// f34ZipCall builds the canonical ZIP representation of a b8 archive and an env that resolves its body, with a
// read cache (the cross-request state lives there).
func f34ZipCall(t *testing.T, l *authLab, name string, data []byte) (*repEnv, *repCall, *repRoot, func()) {
	t.Helper()
	l.put(name, data)
	root, c, err := l.s.repConstructCanon(l.man(name), nil, 0, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes),
		Body: func(sha [32]byte, n int64) (io.ReaderAt, error) {
			if sha != c.SHA || n != c.Size {
				return nil, errRepMissing
			}
			return c.File, nil
		}}
	call, err := env.open(root.Rep)
	if err != nil {
		t.Fatal(err)
	}
	return env, call, root, c.close
}

func f34Range(t *testing.T, call *repCall, data []byte, a, n int64) {
	t.Helper()
	var out bytes.Buffer
	if err := zipReadRange(call, a, n, &out); err != nil || !bytes.Equal(out.Bytes(), data[a:a+n]) {
		t.Fatalf("range %d+%d inexact (%v, %d bytes)", a, n, err, out.Len())
	}
}

// f34Set chooses whether new ZIP recipes carry seek indexes (false: legacy recipes, offsets learned by replays).
func f34Set(t *testing.T, index bool) {
	old := zipWriteIndex
	zipWriteIndex = index
	t.Cleanup(func() { zipWriteIndex = old })
}

// TestDF107ZipSeekExact: ZIP entry ranges are exact with the shared DEFLATE seeker, learned or stored offsets and
// the cross-request memo, at unit starts, segment boundaries, random places, concurrently and whole; learning
// makes a later range restart near its start; a stored index is checked by the whole replay.
func TestDF107ZipSeekExact(t *testing.T) {
	data := b8Zip(t, b8Tree(7, 18))
	for _, arm := range []struct {
		name   string
		stored bool
	}{{"learned", false}, {"stored", true}} {
		t.Run(arm.name, func(t *testing.T) {
			f34Set(t, arm.stored)
			l := newAuthLab(t)
			env, call, root, done := f34ZipCall(t, l, "z", data)
			defer done()
			segs, err := zipParse(call)
			mustOK(t, err)
			var cuts []int64
			big := -1
			for k, s := range segs {
				cuts = append(cuts, s.out, s.out+s.outLen)
				if s.kind == zipSegDeflate && (big < 0 || s.outLen > segs[big].outLen) {
					big = k
				}
				if arm.stored != (s.index != nil) && s.kind == zipSegDeflate && len(s.units) > 1 {
					t.Fatalf("segment %d: stored index %v", k, s.index != nil)
				}
			}
			z, err := zipSeekOf(call, big, &segs[big])
			mustOK(t, err)
			if z == nil || len(z.bits) < 8 {
				t.Fatalf("largest entry has no predictive units (%v)", z)
			}
			s := &segs[big]
			// a cold range deep in the largest entry, then one just before it: the second restarts nearby
			deep := s.out + s.outLen*3/4
			var tr repCodecTrace
			call.trace = &tr
			f34Range(t, call, data, deep, 4096)
			first := tr
			{
				if z.known < len(z.bits)/2 {
					t.Fatalf("after a deep range %d of %d unit offsets are known", z.known, len(z.bits))
				}
				tr = repCodecTrace{}
				f34Range(t, call, data, deep-20000, 4096)
				if tr.Units > 8 || tr.Units >= first.Units && !arm.stored {
					t.Fatalf("a range near a learned unit decoded %d units (first %d)", tr.Units, first.Units)
				}
			}
			call.trace = nil
			r := rand.New(rand.NewPCG(34, 1))
			var offs []int64
			for k := range z.known {
				offs = append(offs, s.out+z.bits[k]/8-1, s.out+z.bits[k]/8, s.out+z.bits[k]/8+1)
			}
			for range 150 {
				offs = append(offs, cuts[r.IntN(len(cuts))]+int64(r.IntN(9))-4, int64(r.IntN(len(data))))
			}
			for i, a := range offs {
				a = min(max(a, 0), int64(len(data))-1)
				n := min([]int64{1, 7, 4096, 70000, 1 << 20}[i%5], int64(len(data))-a)
				f34Range(t, call, data, a, n)
			}
			// concurrent ranges share the seeker (and its learned offsets) and the memo
			var wg sync.WaitGroup
			errs := make(chan error, 8)
			for g := range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					r := rand.New(rand.NewPCG(uint64(g), 9))
					for range 25 {
						a := s.out + int64(r.IntN(int(s.outLen)))
						n := min(int64(1+r.IntN(9000)), int64(len(data))-a)
						cc := *call
						cc.trace = &repCodecTrace{}
						var out bytes.Buffer
						if err := zipReadRange(&cc, a, n, &out); err != nil || !bytes.Equal(out.Bytes(), data[a:a+n]) {
							errs <- errors.Join(err, errors.New("concurrent range inexact"))
							return
						}
					}
				}()
			}
			wg.Wait()
			close(errs)
			for err := range errs {
				t.Fatal(err)
			}
			var whole bytes.Buffer
			if n, sum, err := env.reconstruct(root.Rep, &whole); err != nil || n != int64(len(data)) || sum != sha256.Sum256(data) {
				t.Fatalf("whole %v", err)
			}
		})
	}
}

// TestDF107ZipSeekIntegrity: wrong offsets never turn into wrong bytes. A learned offset that disagrees with the
// replay fails the ranges that pass it; a forged stored index fails the whole replay (so the proof rejects it)
// and every range crossing the forged entry; a damaged index fails to parse.
func TestDF107ZipSeekIntegrity(t *testing.T) {
	data := b8Zip(t, b8Tree(7, 18))
	t.Run("learned", func(t *testing.T) {
		f34Set(t, false)
		l := newAuthLab(t)
		_, call, _, done := f34ZipCall(t, l, "z", data)
		defer done()
		segs, _ := zipParse(call)
		big := 0
		for k := range segs {
			if segs[k].kind == zipSegDeflate && (segs[big].kind != zipSegDeflate || segs[k].outLen > segs[big].outLen) {
				big = k
			}
		}
		s := &segs[big]
		f34Range(t, call, data, s.out+s.outLen-10, 10) // learns every unit
		z, _ := zipSeekOf(call, big, s)
		mid := z.known / 2
		z.bits[mid] += 8 // as if memory held a wrong offset
		var out bytes.Buffer
		a := s.out + z.bits[mid-1]/8 + 2
		if err := zipReadRange(call, a, z.bits[mid+1]/8-z.bits[mid-1]/8, &out); err == nil {
			t.Fatalf("a range passing a wrong learned offset served %d bytes (exact %v)", out.Len(), bytes.Equal(out.Bytes(), data[a:a+int64(out.Len())]))
		}
	})
	t.Run("stored", func(t *testing.T) {
		f34Set(t, true)
		l := newAuthLab(t)
		env, call, _, done := f34ZipCall(t, l, "z", data)
		defer done()
		segs, _ := zipParse(call)
		big := 0
		for k := range segs {
			if segs[k].kind == zipSegDeflate && (segs[big].kind != zipSegDeflate || segs[k].outLen > segs[big].outLen) {
				big = k
			}
		}
		forged := slices.Clone(segs)
		s := &forged[big]
		bits, err := zipIndexBits(s, len(s.units))
		mustOK(t, err)
		mid := len(bits) / 2
		var ix []byte
		var prev int64
		for k, b := range bits {
			if k == mid {
				b += 8
			}
			ix = appendUvarint(ix, uint64(b-prev))
			prev = b
		}
		s.index = ix
		bad := *call
		bad.env = &repEnv{Src: env.Src, Limits: env.Limits, Body: env.Body}
		var out bytes.Buffer
		if err := zipWrite(&bad, big, s, mustBody(t, call), 0, s.outLen, &out); err == nil {
			t.Fatal("a whole replay accepted a forged stored index")
		}
		for _, a := range []int64{bits[mid-1]/8 + 1, bits[mid]/8 + 1, bits[mid]/8 + 3} {
			hi := min(bits[min(mid+2, len(bits)-1)]/8, s.outLen)
			if hi <= a {
				continue
			}
			out.Reset()
			z, err := newDFSeek(mustSkel(t, s), s.plainLen, mustBits(t, s), len(s.units))
			mustOK(t, err)
			units := s.units
			z.unit = func(_ *repCall, i int) ([]byte, error) { return units[i], nil }
			pw := &repPlainWin{body: io.NewSectionReader(mustBody(t, call), s.plain, s.plainLen), size: s.plainLen, tr: &repCodecTrace{}}
			if err := z.deflate(&bad, a, hi, &out, pw); err == nil {
				t.Fatalf("a range %d-%d crossing a forged entry served %d bytes (exact %v)", a, hi, out.Len(), bytes.Equal(out.Bytes(), data[s.out+a:s.out+a+int64(out.Len())]))
			}
		}
		// truncated or overlong index
		for _, cut := range [][]byte{s.index[:len(s.index)-1], append(slices.Clone(s.index), 1)} {
			t2 := *s
			t2.index = cut
			if _, err := zipIndexBits(&t2, len(t2.units)); err == nil {
				t.Fatal("a damaged stored index parsed")
			}
		}
	})
}

func appendUvarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func mustBody(t *testing.T, c *repCall) io.ReaderAt {
	nt := len(c.Rep.Members) - 1
	b, err := c.bodyAt(&c.Rep.Members[nt])
	mustOK(t, err)
	return b
}

func mustSkel(t *testing.T, s *zipSeg) *repIRSkeleton {
	sk, err := repIRParseSkeleton(s.skel, int(max(s.plainLen, 1)))
	mustOK(t, err)
	return sk
}

func mustBits(t *testing.T, s *zipSeg) []int64 {
	b, err := zipIndexBits(s, len(s.units))
	mustOK(t, err)
	return b
}
