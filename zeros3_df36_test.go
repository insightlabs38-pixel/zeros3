package main

// DF36: read-path efficiency. Exactness and bounds of the authority range reader, the allocation-free
// digest decode (Dot MA1-001), declared lengths on verified repeat hits and prefetch accounting (Dot MA30-001/002)
// and the persisted-run span reuse (Dot MA3-001).

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"testing"
)

// df36DecodeRef is the pre-DF36 decodeHexSHA256, kept as the differential oracle.
func df36DecodeRef(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(s)
	if err != nil {
		return out, fmt.Errorf("invalid sha256 hex %q: %w", s, err)
	}
	if len(b) != 32 {
		return out, fmt.Errorf("invalid sha256 hex length %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func TestDF36DecodeHexSHA256Parity(t *testing.T) {
	r := rand.New(rand.NewPCG(36, 1))
	var inputs []string
	for range 200 {
		var d [32]byte
		for i := range d {
			d[i] = byte(r.IntN(256))
		}
		h := hex.EncodeToString(d[:])
		inputs = append(inputs, h, string(bytes.ToUpper([]byte(h))))
		for _, bad := range []byte{'g', 'G', ' ', 0, 0xff, '-'} {
			b := []byte(h)
			b[r.IntN(len(b))] = bad
			inputs = append(inputs, string(b))
		}
		inputs = append(inputs, h[:63], h[:62], h+"0", h+"00", h[:63]+"z", "z"+h[:62])
	}
	inputs = append(inputs, "", "0", "zz", "00")
	for _, in := range inputs {
		got, gerr := decodeHexSHA256(in)
		want, werr := df36DecodeRef(in)
		if got != want || (gerr == nil) != (werr == nil) || gerr != nil && gerr.Error() != werr.Error() {
			t.Fatalf("%q: got %x %v, want %x %v", in, got, gerr, want, werr)
		}
	}
	if n := testing.AllocsPerRun(100, func() { decodeHexSHA256(inputs[0]) }); n != 0 {
		t.Fatalf("valid digest decode allocates %v times", n)
	}
}

// TestDF36RepCachedHitLength: a verified chunk served from the request's last-chunk or prefetch cache is
// still refused when the descriptor that asks for it declares another length (Dot MA30-001).
func TestDF36RepCachedHitLength(t *testing.T) {
	data := []byte("verified chunk bytes")
	sum := [32]byte{1, 2, 3}
	for _, src := range []*storeRepSource{
		{last: sum, lastD: data},
		{pre: map[[32]byte][]byte{sum: data}},
	} {
		if got, err := src.chunk(sum, int64(len(data))); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("matching length: %q %v", got, err)
		}
		if got, err := src.chunk(sum, -1); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("unknown length: %q %v", got, err)
		}
		if _, err := src.chunk(sum, int64(len(data))+1); !errors.Is(err, errRepMismatch) {
			t.Fatalf("declared length differs: %v", err)
		}
	}
}

// TestDF36PrefetchChargesResidentBytes: prefetching the same adjacent records twice keeps one copy of each and
// charges it once (Dot MA30-002).
func TestDF36PrefetchChargesResidentBytes(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	// one object of several chunks: its records are adjacent in the repacked pack
	if _, err := s.PutObject("b", "k0", b5Text(3600, 400<<10), "application/octet-stream", nil); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}); err != nil {
		t.Fatal(err)
	}
	if s, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st := s.packSnap()
	var ents []repPrefetchEnt
	want := 0
	for i := range 1 {
		_, man, err := s.HeadObject("b", fmt.Sprint("k", i))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range man.Chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			loc, ok := st.lookup(sum)
			if !ok {
				t.Fatalf("chunk of k%d is not packed", i)
			}
			ents = append(ents, repPrefetchEnt{sum, loc})
			want += int(c.Length)
		}
	}
	src := s.newRepSource(nil, nil)
	defer src.close()
	src.prefetchEnts(ents)
	if len(ents) < 3 || len(src.pre) == 0 {
		t.Fatalf("fixture: %d chunks, %d coalesced", len(ents), len(src.pre))
	}
	first := src.preB
	resident := 0
	for _, d := range src.pre {
		resident += len(d)
	}
	src.prefetchEnts(ents)
	again := 0
	for _, d := range src.pre {
		again += len(d)
	}
	if first != resident || src.preB != again || again != resident {
		t.Fatalf("charged %d then %d for %d then %d resident bytes (%d logical)", first, src.preB, resident, again, want)
	}
}

// df36AuthLab stores a base and a delta of it and migrates them to authority records (archive order), so the
// second key is served by the authority reader.
func df36AuthLab(t testing.TB) (*authLab, []byte) {
	l := newAuthLab(t)
	base := b5Text(3610, 700<<10)
	l.put("base", base)
	l.put("delta", b5Mutate(base, 3611, 30))
	l.offline(func() {
		if _, err := gcCollect(l.dir, true); err != nil {
			t.Fatal(err)
		}
	})
	l.migrate(AuthPolicy{MaxDepth: 2, MaxBases: 2, MinSaving: 0.10})
	return l, l.want["delta"]
}

func TestDF36AuthRangeReader(t *testing.T) {
	l, want := df36AuthLab(t)
	man := l.man("delta")
	sha, _ := decodeHexSHA256(man.ObjectSHA256)
	if rec, err := l.s.authLoad(sha); err != nil || rec == nil {
		t.Fatalf("delta has no authority record: %v", err)
	}
	size := int64(len(want))
	read := func(rng byteRange) (out []byte, firstCap int) {
		rd, err := l.s.authOpenReader(man, rng)
		if err != nil || rd == nil {
			t.Fatalf("%v: %v", rng, err)
		}
		defer rd.close()
		for i := 0; ; i++ {
			b, err := rd.next()
			if i == 0 {
				firstCap = cap(b)
			}
			out = append(out, b...)
			if err == io.EOF {
				return out, firstCap
			}
			if err != nil {
				t.Fatalf("%v: %v", rng, err)
			}
		}
	}
	piece := int64(authReadPiece)
	for _, rg := range []byteRange{{0, 4095}, {piece - 100, piece + 5000}, {piece - 1, piece}, {size - 1, size - 1},
		{12345, 12345 + 65535}, {1000, 2*piece + 999}, {0, size - 1}, {size - 4096, size - 1}} {
		got, firstCap := read(rg)
		if !bytes.Equal(got, want[rg.start:rg.end+1]) {
			t.Fatalf("range %v differs", rg)
		}
		// A short range gets a buffer of its own size, not a whole piece. One that runs in a window (DF131) may get
		// a recycled buffer, of at most authLongFree.
		n := min(piece, rg.end-rg.start+1)
		if n >= authLongMin {
			n = authLongFree
		}
		if int64(firstCap) > n {
			t.Fatalf("range %v: first piece buffer holds %d bytes for %d", rg, firstCap, n)
		}
	}
	// A served read reuses its own record; any other content still loads its own.
	rec, _ := l.s.authLoad(sha)
	ctx := l.s.newAuthCtx()
	ctx.topRec = rec
	if got, err := ctx.record(sha); err != nil || got != rec {
		t.Fatalf("own record not reused: %v", err)
	}
	other, _ := decodeHexSHA256(l.man("base").ObjectSHA256)
	got, err := ctx.record(other)
	if err != nil || got == rec || got != nil && got.SHA != other {
		t.Fatalf("another content resolved to the served record: %v", err)
	}
	l.exact("df36")
}

// FuzzDF36DecodeHexSHA256 checks the allocation-free decode against the previous implementation, error text included.
func FuzzDF36DecodeHexSHA256(f *testing.F) {
	f.Add("f316520790d4db220a10d890c5f85310e26a1bd3c104b8d3b5eb62ba0491651b")
	f.Add("F316520790D4DB220A10D890C5F85310E26A1BD3C104B8D3B5EB62BA0491651B")
	f.Add("f316520790d4db220a10d890c5f85310e26a1bd3c104b8d3b5eb62ba0491651")
	f.Add("g316520790d4db220a10d890c5f85310e26a1bd3c104b8d3b5eb62ba0491651b")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		got, gerr := decodeHexSHA256(s)
		want, werr := df36DecodeRef(s)
		if got != want || (gerr == nil) != (werr == nil) || gerr != nil && gerr.Error() != werr.Error() {
			t.Fatalf("%q: got %x %v, want %x %v", s, got, gerr, want, werr)
		}
	})
}

// FuzzDF36AuthRange reads arbitrary ranges of an authority-served delta and compares them with the bytes put.
func FuzzDF36AuthRange(f *testing.F) {
	l, want := df36AuthLab(f)
	man := l.man("delta")
	size := int64(len(want))
	for _, r := range [][2]int64{{0, 4095}, {int64(authReadPiece) - 1, 2}, {size - 1, 1}, {0, size}, {123457, 300000}} {
		f.Add(r[0], r[1])
	}
	f.Fuzz(func(t *testing.T, off, n int64) {
		if off < 0 || n <= 0 || off >= size {
			return
		}
		end := off + min(n, size-off) - 1
		rd, err := l.s.authOpenReader(man, byteRange{off, end})
		if err != nil || rd == nil {
			t.Fatalf("%d-%d: %v", off, end, err)
		}
		defer rd.close()
		var got []byte
		for {
			b, err := rd.next()
			got = append(got, b...)
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%d-%d: %v", off, end, err)
			}
		}
		if !bytes.Equal(got, want[off:end+1]) {
			t.Fatalf("%d-%d differs", off, end)
		}
	})
}
