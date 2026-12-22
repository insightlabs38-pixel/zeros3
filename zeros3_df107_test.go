package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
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

// TestDF107RestartHeaders: a seekable stream keeps the exact header of every dynamic block longer than
// repIRrestartPredMax (only shorter blocks predict theirs), the encoding stays exact, and a 4 KiB range inside a
// long block decodes only a few units instead of the whole block.
func TestDF107RestartHeaders(t *testing.T) {
	gz, err := os.ReadFile("testing-harnesses/testdata/b2-seek/text.l9.gz")
	mustOK(t, err)
	hl, err := repDFGzipHeader(bytes.NewReader(gz))
	mustOK(t, err)
	stream := gz[len(hl) : len(gz)-8]
	enc := func(restart bool) (*repIRStreamStats, *repIRSkeleton) {
		sink := &zipPlainSink{}
		st, _, err := repIREncodeStream(bytes.NewReader(stream), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1, RestartHeaders: restart}, sink)
		mustOK(t, err)
		sk, err := repIRParseSkeleton(st.Skeleton, len(sink.plain))
		mustOK(t, err)
		units := sink.units
		var out bytes.Buffer
		mustOK(t, repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1}))
		if !bytes.Equal(out.Bytes(), stream) {
			t.Fatalf("restart=%v: stream not exact", restart)
		}
		return st, sk
	}
	blockTokens := func(sk *repIRSkeleton) []int64 { // the block layout (token counts) must not change
		out := make([]int64, len(sk.Blocks))
		for i, b := range sk.Blocks {
			out[i] = int64(b.NTokens)
		}
		return out
	}
	stOld, skOld := enc(false)
	stNew, skNew := enc(true)
	if len(skOld.Blocks) != len(skNew.Blocks) || !slices.Equal(blockTokens(skOld), blockTokens(skNew)) {
		t.Fatal("block layout changed")
	}
	if stOld.PredictedHdrs == 0 || stNew.PredictedHdrs >= stOld.PredictedHdrs {
		t.Fatalf("predicted headers %d -> %d: the fixture has no long predicted block", stOld.PredictedHdrs, stNew.PredictedHdrs)
	}
	t.Logf("predicted headers %d -> %d, skeleton %d -> %d bytes", stOld.PredictedHdrs, stNew.PredictedHdrs, len(stOld.Skeleton), len(stNew.Skeleton))
	// the canonical gzip build is seekable: no predicted block it writes is longer than the limit, and ranges are exact
	l := newAuthLab(t)
	l.put("t.gz", gz)
	root, _, err := l.s.repConstructAt(l.man("t.gz"), nil, nil, 0, true)
	mustOK(t, err)
	z := seekOf(t, l.s, root).(*gzSeek)
	for bi, b := range z.sk.Blocks {
		if !b.Pred {
			continue
		}
		var n int64
		for k := range z.upos {
			if z.utok[k] >= z.btok[bi] && z.utok[k] < z.btok[bi+1] {
				n += int64(z.sk.Units[k].PlainLen)
			}
		}
		if n > repIRrestartPredMax+int64(repIRwarmMax) {
			t.Fatalf("block %d predicts its header over %d plaintext bytes", bi, n)
		}
	}
	r := rand.New(rand.NewPCG(107, 3))
	var units int
	for range 40 {
		off := int64(r.IntN(len(gz) - 4096))
		var tr repCodecTrace
		repSourceObserver = func(_ repReadStats, cw repCodecTrace) { tr.add(cw) }
		got, err := seekRead(t, l.s, root, off, 4096)
		repSourceObserver = nil
		mustOK(t, err)
		if !bytes.Equal(got, gz[off:off+4096]) {
			t.Fatalf("range %d inexact", off)
		}
		units += int(tr.Units)
	}
	if units > 40*6 {
		t.Fatalf("4 KiB ranges decoded %d units on average", units/40)
	}
}

// TestDF107ZipSeekFeature: through the store, an optimized ZIP history publishes indexed ZIP recipes, raises
// "zipseek" before them, and serves exact ranges (cold, after reopen, after gc/compact) that restart inside large
// entries; a legacy (index-less) build raises nothing and still serves exact ranges through learned offsets. The
// feature is negotiated for transfers, and a recipe whose flag and segments disagree is refused.
func TestDF107ZipSeekFeature(t *testing.T) {
	v1 := b8Tree(7, 18)
	v2 := b8Edit(b8Tree(7, 18), 3)
	for _, indexed := range []bool{true, false} {
		t.Run(fmt.Sprintf("indexed=%v", indexed), func(t *testing.T) {
			f34Set(t, indexed)
			l := newAuthLab(t)
			l.put("rel/v1.zip", b8Zip(t, v1))
			l.put("rel/v1.tar", b8Tar(t, v1, 1700000000)) // shares the entries' content: the ZIP is canonicalized
			l.put("rel/v2.zip", b8Zip(t, v2))
			pol := OptimizePolicy{}
			pol.noLZRCFrames = true
			// The test needs a delta over a ZIP representation. DF125's single default locality finds a smaller plan
			// without one in retire-all mode, so ask for the earlier three.
			pol.Locality = []int{0, 32, 256}
			rep := b8Optimize(t, l, pol)
			if rep.Failed != 0 {
				t.Fatalf("failed %d: %+v", rep.Failed, rep.Changes)
			}
			var zipRoots int
			for key, r := range b8Forms(t, l) {
				if r.Form != authFormRep || r.Root == nil {
					continue
				}
				need, err := l.s.repRootReplay(r.Root)
				mustOK(t, err)
				if need.canon && need.codec {
					zipRoots++
					if need.zipSeek != indexed {
						t.Fatalf("%s: zipSeek need %v", key, need.zipSeek)
					}
				}
			}
			if zipRoots == 0 {
				t.Fatal("no ZIP representation published")
			}
			if got := slices.Contains(l.s.formatSnapshot().Features, zipSeekFeature); got != indexed {
				t.Fatalf("store features %v (indexed %v)", l.s.formatSnapshot().Features, indexed)
			}
			ranges := func(stage string) {
				r := rand.New(rand.NewPCG(107, 7))
				for key, want := range l.want {
					for range 30 {
						a := int64(r.IntN(len(want)))
						n := min(int64(1+r.IntN(70000)), int64(len(want))-a)
						_, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + n - 1})
						if err != nil || !bytes.Equal(got, want[a:a+n]) {
							t.Fatalf("%s: %s range %d+%d inexact: %v", stage, key, a, n, err)
						}
					}
				}
			}
			ranges("applied")
			// a delta over a ZIP representation reads its base by range: nothing is materialized whole
			forms := b8Forms(t, l)
			var overZip int
			for key, r := range forms {
				if r.Form != authFormDelta {
					continue
				}
				for _, b := range r.Bases {
					if br, err := l.s.authLoad(b.SHA); err == nil && br.Form == authFormRep && br.Root != nil {
						if need, err := l.s.repRootReplay(br.Root); err == nil && need.canon && need.codec {
							overZip++
							before := l.s.auth.cacheMisses.Load()
							want := l.want[key]
							for _, a := range []int64{0, int64(len(want)) / 3, int64(len(want)) - 5000} {
								_, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + 4095})
								if err != nil || !bytes.Equal(got, want[a:a+4096]) {
									t.Fatalf("%s: nested range %d inexact: %v", key, a, err)
								}
							}
							if m := l.s.auth.cacheMisses.Load() - before; m != 0 {
								t.Fatalf("%s: ranged reads materialized the ZIP base (%d misses)", key, m)
							}
							// DF131: repeated, the base's ranges come from windows
							get := func() (st WinStats) {
								_, _, got, err := l.s.GetObjectRange("b", key, byteRange{0, 4095})
								if err != nil || !bytes.Equal(got, want[:4096]) {
									t.Fatalf("%s: repeated range inexact: %v", key, err)
								}
								return l.s.WindowCacheStats()
							}
							get()
							if a, b := get(), get(); b.Misses != a.Misses || b.Bypass != a.Bypass || a.Bytes == 0 {
								t.Fatalf("%s: a repeated range replayed its base: %+v then %+v", key, a, b)
							}
						}
					}
				}
			}
			if overZip == 0 {
				t.Fatal("no delta over a ZIP representation")
			}
			l.offline(func() {})
			ranges("reopened")
			l.reclaim()
			ranges("reclaimed")
			l.exact("whole")
			l.verifyOK("zipseek")
		})
	}
	if x := (storeFormat{Features: []string{zipSeekFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	if !slices.Contains(caps.Features, zipSeekFeature) {
		t.Fatal("transfer capabilities omit zipseek")
	}
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == zipSeekFeature })
	src := caps
	src.Features = []string{authCanonFeature, zipSeekFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("zipseek is not negotiated")
	}
	// recipe flag and segment types must agree
	data := b8Zip(t, v1)
	f34Set(t, true)
	l := newAuthLab(t)
	_, call, _, done := f34ZipCall(t, l, "z", data)
	defer done()
	if _, err := zipParse(call); err != nil {
		t.Fatal(err)
	}
	for _, r := range [][]byte{call.Rep.Recipe[:len(call.Rep.Recipe)-1], append(slices.Clone(call.Rep.Recipe), 0), append(slices.Clone(call.Rep.Recipe[:len(call.Rep.Recipe)-1]), 2)} {
		bad := *call
		o := *call.Rep
		o.Recipe = r
		bad.Rep = &o
		bad.env = &repEnv{Src: call.env.Src, Limits: call.env.Limits, Body: call.env.Body}
		if _, err := zipParse(&bad); !errors.Is(err, errRepCorrupt) {
			t.Fatalf("recipe %x parsed: %v", r, err)
		}
	}
}

// TestDF107ZipConcurrentFirstTouch: readers that touch a legacy (index-less) entry for the first time at once all
// learn and publish offsets into the one shared seeker; every range is exact and the published prefix is the one a
// single full replay records.
func TestDF107ZipConcurrentFirstTouch(t *testing.T) {
	f34Set(t, false)
	data := b8Zip(t, b8Tree(7, 18))
	l := newAuthLab(t)
	_, call, _, done := f34ZipCall(t, l, "z", data)
	defer done()
	segs, err := zipParse(call)
	mustOK(t, err)
	big := 0
	for k := range segs {
		if segs[k].kind == zipSegDeflate && segs[k].outLen > segs[big].outLen {
			big = k
		}
	}
	s := &segs[big]
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for g := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := s.out + s.outLen*int64(g+1)/18
			cc := *call
			cc.trace = &repCodecTrace{}
			var out bytes.Buffer
			if err := zipReadRange(&cc, a, 4096, &out); err != nil || !bytes.Equal(out.Bytes(), data[a:a+4096]) {
				errs <- errors.Join(err, errors.New("concurrent first touch inexact"))
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	z, err := zipSeekOf(call, big, s)
	mustOK(t, err)
	ref, err := newDFSeek(mustSkel(t, s), s.plainLen, make([]int64, len(s.units)), 0)
	mustOK(t, err)
	units := s.units
	ref.unit = func(_ *repCall, i int) ([]byte, error) { return units[i], nil }
	pw := &repPlainWin{body: io.NewSectionReader(mustBody(t, call), s.plain, s.plainLen), size: s.plainLen, tr: &repCodecTrace{}}
	mustOK(t, ref.deflate(call, 0, s.outLen, io.Discard, pw))
	if ref.known != len(ref.bits) || z.known < len(z.bits)/2 || !slices.Equal(z.bits[:z.known], ref.bits[:z.known]) {
		t.Fatalf("learned %d of %d offsets, reference %d; prefixes differ", z.known, len(z.bits), ref.known)
	}
}

// TestDF107ZipDeclaredSizeHint: the encoder's ring is sized from an entry's declared size; an entry whose headers
// understate its plaintext is kept raw (never replayed from a wrapped ring) and the archive stays exact.
func TestDF107ZipDeclaredSizeHint(t *testing.T) {
	var big bytes.Buffer
	r := rand.New(rand.NewPCG(107, 9))
	for big.Len() < 600<<10 {
		fmt.Fprintf(&big, "line %d %x\n", r.IntN(5000), r.Uint64()%4096)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for _, name := range []string{"small.txt", "big.txt"} {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		mustOK(t, err)
		if name == "small.txt" {
			w.Write([]byte("hello hello hello hello\n"))
		} else {
			w.Write(big.Bytes())
		}
	}
	mustOK(t, zw.Close())
	honest := zb.Bytes()
	// understate big.txt's uncompressed size in its local header and its central directory entry
	lying := slices.Clone(honest)
	real := uint32(big.Len())
	var patched int
	for i := 0; i+30 <= len(lying); i++ {
		sig := binary.LittleEndian.Uint32(lying[i:])
		var at int
		switch sig {
		case 0x04034b50:
			at = i + 22
		case 0x02014b50:
			at = i + 24
		default:
			continue
		}
		if binary.LittleEndian.Uint32(lying[at:]) == real {
			binary.LittleEndian.PutUint32(lying[at:], real-70000)
			patched++
		}
	}
	if patched == 0 {
		t.Fatal("no size field patched")
	}
	for name, data := range map[string][]byte{"honest": honest, "lying": lying} {
		l := newAuthLab(t)
		l.put(name, data)
		root, c, err := l.s.repConstructCanon(l.man(name), nil, 0, nil, false)
		if err != nil {
			if name == "lying" && errors.Is(err, errRepUnsupported) {
				continue
			}
			t.Fatalf("%s: %v", name, err)
		}
		env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits,
			Body: func(sha [32]byte, n int64) (io.ReaderAt, error) { return c.File, nil }}
		var out bytes.Buffer
		if n, sum, err := env.reconstruct(root.Rep, &out); err != nil || n != int64(len(data)) || sum != sha256.Sum256(data) {
			t.Fatalf("%s: not exact: %v", name, err)
		}
		call, err := env.open(root.Rep)
		mustOK(t, err)
		segs, err := zipParse(call)
		mustOK(t, err)
		var deflated int
		for _, s := range segs {
			if s.kind == zipSegDeflate {
				deflated++
			}
		}
		if want := map[string]int{"honest": 2, "lying": 1}[name]; deflated != want {
			t.Fatalf("%s: %d replayed entries, want %d", name, deflated, want)
		}
		c.close()
	}
}
