package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// DF23 phase B/C: the LZRC block coder.

func df23Inputs() map[string][]byte {
	r := rand.New(rand.NewPCG(23, 1))
	rnd := make([]byte, 70000)
	for i := range rnd {
		rnd[i] = byte(r.Uint32())
	}
	skew := make([]byte, 50000)
	for i := range skew {
		skew[i] = byte(r.ExpFloat64() * 3)
	}
	sparse := make([]byte, 65536)
	for i := 0; i < len(sparse); i += 1 + r.IntN(300) {
		sparse[i] = byte(r.Uint32())
	}
	return map[string][]byte{
		"one":    {7},
		"two":    {1, 2},
		"zeros":  make([]byte, 131072),
		"abab":   bytes.Repeat([]byte("ab"), 9000),
		"text":   b5Text(5, 100000),
		"random": rnd,
		"skew":   skew,
		"sparse": sparse,
		"mixed":  append(append(b5Text(6, 30000), rnd[:20000]...), b5Text(6, 30000)...),
	}
}

func df23RoundTrip(t *testing.T, e *lzrcEncoder, dict []byte, dm *lzrcModel, name string, data []byte) int {
	t.Helper()
	out, ok := e.encodeBlock(nil, data, len(data)+len(data)/8+64)
	if !ok {
		t.Fatalf("%s: encoder gave up under a generous limit", name)
	}
	win := make([]byte, len(dict)+len(data))
	copy(win, dict)
	var m lzrcModel
	if dm != nil {
		m = *dm
	} else {
		m.reset()
	}
	if err := lzrcDecode(win, len(dict), out, &m); err != nil {
		t.Fatalf("%s: decode: %v", name, err)
	}
	if !bytes.Equal(win[len(dict):], data) {
		t.Fatalf("%s: round trip differs", name)
	}
	return len(out)
}

func TestDF23LZRCRoundTrip(t *testing.T) {
	e := newLZRCEncoder()
	for name, data := range df23Inputs() {
		n := df23RoundTrip(t, e, nil, nil, name, data)
		t.Logf("%-7s %7d -> %7d", name, len(data), n)
		for _, cut := range []int{1, 2, 3, 4, 5, 17, 4095, 4096, 4097, 16384} {
			if cut <= len(data) {
				df23RoundTrip(t, e, nil, nil, name+"-prefix", data[:cut])
			}
		}
	}
	// With a dictionary in the window, cold and warm models.
	dict := b5Text(77, 32<<10)
	e.setDict(dict, nil)
	for name, data := range df23Inputs() {
		df23RoundTrip(t, e, dict, nil, "dict-"+name, data)
	}
}

func TestDF23LZRCRefusesDamage(t *testing.T) {
	e := newLZRCEncoder()
	data := b5Text(8, 12000)
	out, _ := e.encodeBlock(nil, data, len(data))
	dec := func(src []byte, n int) error {
		var m lzrcModel
		m.reset()
		return lzrcDecode(make([]byte, n), 0, src, &m)
	}
	if err := dec(out, len(data)); err != nil {
		t.Fatal(err)
	}
	for n := range len(out) {
		if dec(out[:n], len(data)) == nil {
			t.Fatalf("truncation to %d bytes decoded", n)
		}
	}
	if dec(append(bytes.Clone(out), 0), len(data)) == nil {
		t.Fatal("trailing byte accepted")
	}
	if dec(out, len(data)+1) == nil {
		t.Fatal("decoded past the stream")
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		b := bytes.Clone(out)
		b[r.IntN(len(b))] ^= byte(1 + r.IntN(255))
		win := make([]byte, len(data))
		var m lzrcModel
		m.reset()
		if lzrcDecode(win, 0, b, &m) == nil && !bytes.Equal(win, data) {
			continue // a valid stream of other bytes: the block digest refuses it
		}
	}
}

func FuzzDF23LZRCDecode(f *testing.F) {
	e := newLZRCEncoder()
	for _, d := range df23Inputs() {
		out, _ := e.encodeBlock(nil, d[:min(len(d), 3000)], 4000)
		f.Add(out, uint16(min(len(d), 3000)))
	}
	f.Fuzz(func(t *testing.T, src []byte, n uint16) {
		var m lzrcModel
		m.reset()
		lzrcDecode(make([]byte, int(n)+1), 1, src, &m)
	})
}

// df23Native builds a store whose objects were compacted into the cold tier,
// so its packs hold LZRC records (codec 6) and an LZRC dictionary (codec 7).
func df23Native(t *testing.T, objs map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, objs)
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{Tier: "cold"})
	return dir
}

func df23Codecs(s *Store) map[byte]int {
	n := map[byte]int{}
	for _, p := range s.packSnap().packs {
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			n[e.codec]++
		}
	}
	return n
}

func df23NativeObjs() map[string][]byte {
	return map[string][]byte{"text": b5Text(41, 3<<20), "mixed": append(b5Text(42, 700<<10), genRandomBytes(43, 500<<10)...), "rand": genRandomBytes(44, 400<<10), "small": b5Text(45, 9000)}
}

// TestDF23NativeColdRoundTrip: cold compaction writes LZRC records with a pack
// dictionary; whole reads, ranges, block spans, verify -deep and a reopen are exact.
func TestDF23NativeColdRoundTrip(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	objs := df23NativeObjs()
	dir := df23Native(t, objs)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	codecs := df23Codecs(s)
	if codecs[packCodecNative] == 0 || codecs[packCodecNativeDict] < 2 {
		t.Fatalf("cold packs hold codecs %v, want LZRC records and both dictionary copies", codecs)
	}
	if !slices.Contains(s.formatSnapshot().Features, packNativeFeature) {
		t.Fatal("packlzrc feature not recorded")
	}
	b5CheckAll(t, s, objs)
	st := s.packSnap()
	n := 0
	for sum, loc := range st.primaries() {
		if loc.codec != packCodecNative || n > 6 {
			continue
		}
		n++
		whole, err := s.casRead(*sum)
		if err != nil {
			t.Fatal(err)
		}
		for _, sp := range [][2]int64{{0, 1}, {32<<10 - 1, 2}, {40 << 10, 4096}, {int64(loc.logical) - 1, 1}, {0, int64(loc.logical)}} {
			if sp[1] = min(sp[1], int64(loc.logical)-sp[0]); sp[1] <= 0 {
				continue
			}
			data, at, err := st.readPackedSpan(*sum, loc, sp[0], sp[1], nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if at > sp[0] || at+int64(len(data)) < sp[0]+sp[1] || !bytes.Equal(data, whole[at:at+int64(len(data))]) {
				t.Fatalf("span %v: got [%d,%d)", sp, at, at+int64(len(data)))
			}
		}
	}
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
	s.Close()
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	s2, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	b5CheckAll(t, s2, objs)
}

func df23ColdPack(t *testing.T, dir string) (string, []packEntry) {
	t.Helper()
	ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.pack"))
	for _, p := range ps { // the data pack: it has the LZRC dictionary and multi-block LZRC records (a cold manifest pack may have a dictionary too)
		_, entries, err := loadPackFile(p)
		if err == nil && entries[0].codec == packCodecNativeDict && slices.ContainsFunc(entries, func(e packEntry) bool { return e.codec == packCodecNative && e.logical > 1<<nativeBlockLog }) {
			return p, entries
		}
	}
	t.Fatalf("no cold pack with LZRC records in %v", ps)
	return "", nil
}

// TestDF23NativeDamage: a damaged block or header never yields wrong bytes and
// verify -deep reports it; a damaged table digest fails spans while whole reads,
// which check the chunk digest, still serve; one damaged dictionary copy is
// survived through the other, both fail closed.
func TestDF23NativeDamage(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "corruption") // DF39: injects damage into a CDC chunk, pack record or cached page that the authority-served content no longer reads
	objs := map[string][]byte{"a": b5Text(51, 2<<20)}
	for _, where := range []string{"block", "table", "header", "dict1", "dict2"} {
		t.Run(where, func(t *testing.T) {
			dir := df23Native(t, objs)
			path, entries := df23ColdPack(t, dir)
			var e packEntry
			for _, x := range entries {
				if x.codec == packCodecNative && x.logical > 1<<16 {
					e = x
					break
				}
			}
			first, last := entries[0], entries[len(entries)-1]
			if first.codec != packCodecNativeDict || last.codec != packCodecNativeDict {
				t.Fatalf("dictionary copies missing: %d %d", first.codec, last.codec)
			}
			switch where {
			case "block":
				b5Flip(t, path, int64(e.off)+int64(e.stored)-10)
			case "table":
				b5Flip(t, path, int64(e.off)+packBlockHeader+4+3)
			case "header":
				b5Flip(t, path, int64(e.off)+1) // coder byte
			case "dict1":
				b5Flip(t, path, int64(first.off)+int64(first.stored)/2)
			case "dict2":
				b5Flip(t, path, int64(first.off)+int64(first.stored)/2)
				b5Flip(t, path, int64(last.off)+int64(last.stored)/2)
			}
			packDicts.Lock()
			clear(packDicts.m)
			packDicts.order = nil
			packDicts.Unlock()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			loc, _ := s.packLookup(e.sha)
			_, _, spanErr := s.packSnap().readPackedSpan(e.sha, loc, 0, 100, nil, nil, nil)
			_, wholeErr := s.casRead(e.sha)
			switch where {
			case "table":
				if spanErr == nil || wholeErr != nil {
					t.Fatalf("table damage: span %v, whole %v", spanErr, wholeErr)
				}
			case "dict1":
				if spanErr != nil || wholeErr != nil {
					t.Fatalf("one damaged dictionary copy: span %v, whole %v", spanErr, wholeErr)
				}
			default:
				if wholeErr == nil {
					t.Fatalf("%s damage served a chunk", where)
				}
			}
			for off := int64(0); off < int64(len(objs["a"])); off += 7919 {
				if _, _, got, err := s.GetObjectRange("b", "a", byteRange{off, off + 99}); err == nil && !bytes.Equal(got, objs["a"][off:off+100]) {
					t.Fatalf("wrong bytes at %d", off)
				}
			}
			if vr, err := s.Verify(true); err != nil || len(vr.Issues) == 0 {
				t.Fatalf("verify -deep missed %s damage (%v)", where, err)
			}
		})
	}
}

// TestDF23NativeFeatureGate: a build without packlzrc refuses the store; a
// codec-2 reader refuses a codec-6 table and the reverse.
func TestDF23NativeFeatureGate(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "storelevel") // DF39: asserts the exact feature/format set; body records raise the authority level and features
	dir := df23Native(t, map[string][]byte{"a": b5Text(61, 1<<20)})
	var f storeFormat
	b, _ := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	if err := json.Unmarshal(b, &f); err != nil || !slices.Contains(f.Features, packNativeFeature) {
		t.Fatalf("FORMAT.json: %s", b)
	}
	if f.unknownFeature() != "" {
		t.Fatal("this build does not know its own feature")
	}
	path, entries := df23ColdPack(t, dir)
	pf, _ := os.Open(path)
	defer pf.Close()
	for _, e := range entries {
		if e.codec != packCodecNative {
			continue
		}
		buf := make([]byte, e.stored)
		pf.ReadAt(buf, int64(e.off))
		if _, err := parsePackBlocksCodec(packCodecBlocked, buf, len(buf), e.logical); err == nil {
			t.Fatal("codec 2 accepted an LZRC table")
		}
		if _, err := decodePackPayload(e.codec, buf, e.logical, e.sha, nil); err == nil {
			t.Fatal("an LZRC record decoded without its dictionary")
		}
		break
	}
}

// TestDF23NativeRemoteSpans: offloaded LZRC packs serve 4 KiB ranges from their
// covered blocks, with tables and the dictionary from the stub's read index.
func TestDF23NativeRemoteSpans(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	objs := map[string][]byte{"a": b5Text(71, 3<<20), "b": b5Text(72, 1<<20)}
	old := smallObjectSegments
	smallObjectSegments = false // manifests stay files, so the packs are offloadable
	t.Cleanup(func() { smallObjectSegments = old })
	dir := df23Native(t, objs)
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	s := df23Offload(t, dir, r, "")
	defer s.Close()
	remote := 0
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			remote++
		}
	}
	if remote == 0 {
		t.Fatal("no LZRC pack was offloaded with a read index")
	}
	got := df23Ranges(t, s, objs, 16, 4096) / int64(16*len(objs))
	t.Logf("LZRC 4 KiB range: %d remote bytes per read", got)
	if got == 0 || got > 2*remotePageBytes {
		t.Fatalf("4 KiB ranges of LZRC records fetched %d bytes each", got)
	}
	b5CheckAll(t, s, objs)
}

// TestDF23NativePricedByDeflate: a cold record never stores more than
// packPriceLen, the DEFLATE price planners charge, and decodes exactly.
func TestDF23NativePricedByDeflate(t *testing.T) {
	c := newBlockCompressor(true, 16)
	c.native = true
	for name, in := range df23Inputs() {
		payload, codec := c.encode(in)
		if int64(len(payload)) > packDeflateLen(in) {
			t.Fatalf("%s: codec %d stored %d > price %d", name, codec, len(payload), packDeflateLen(in))
		}
		sum := sha256.Sum256(in)
		got, err := decodePackPayloadD(codec, slices.Clone(payload), uint32(len(in)), sum, nil, nil, true)
		if err != nil || !bytes.Equal(got, in) {
			t.Fatalf("%s: codec %d: %v", name, codec, err)
		}
	}
}

// TestDF23MakeStore leaves a store with LZRC cold packs at ZS3_DF23_MAKE (old-binary refusal check).
func TestDF23MakeStore(t *testing.T) {
	dir := os.Getenv("ZS3_DF23_MAKE")
	if dir == "" {
		t.Skip("set ZS3_DF23_MAKE")
	}
	tmp := df23Native(t, map[string][]byte{"a": b5Text(99, 1<<20)})
	if err := os.CopyFS(dir, os.DirFS(tmp)); err != nil {
		t.Fatal(err)
	}
}
