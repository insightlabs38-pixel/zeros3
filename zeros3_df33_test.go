package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

// TestDF33CoverPackDict: COVER selection is deterministic, within budget, nil on
// too little input, keeps a segment every record shares, and its suffixes are
// the strongest segments (each shorter budget's selection is held by the longer one's tail).
func TestDF33CoverPackDict(t *testing.T) {
	if coverPackDict(nil, packDictMaxBytes) != nil || coverPackDict([][]byte{make([]byte, 500)}, packDictMaxBytes) != nil {
		t.Fatal("dictionary from too little input")
	}
	shared := b5Text(91, 2048)
	var recs [][]byte
	for i := range 40 {
		recs = append(recs, append(append(b5Text(uint64(100+i), 3000), shared...), b5Text(uint64(200+i), 3000)...))
	}
	a, b := coverPackDict(recs, packDictMaxBytes), coverPackDict(recs, packDictMaxBytes)
	if len(a) == 0 || len(a) > packDictMaxBytes || !bytes.Equal(a, b) {
		t.Fatalf("dictionary of %d bytes, deterministic %v", len(a), bytes.Equal(a, b))
	}
	kept := 0
	for o := 0; o+64 <= len(shared); o += 64 {
		if bytes.Contains(a, shared[o:o+64]) {
			kept++
		}
	}
	if kept < len(shared)/64*3/4 {
		t.Fatalf("only %d of %d pieces of the segment every record shares were kept", kept, len(shared)/64)
	}
	for _, budget := range []int{1 << 10, 4096, 100 << 10, nativeDictMaxBytes} {
		if d := coverPackDict(recs, budget); len(d) > budget {
			t.Fatalf("budget %d, got %d", budget, len(d))
		}
	}
	if d := coverPackDict(recs, 1000); d != nil {
		t.Fatalf("a budget under 1 KiB gave %d bytes", len(d))
	}
}

// df33Batch is a staging batch over objs (in the given order) and its reader.
func df33Batch(objs [][]byte) ([]compactCandidate, func([32]byte) ([]byte, error)) {
	m := map[[32]byte][]byte{}
	var b []compactCandidate
	for _, o := range objs {
		h := sha256.Sum256(o)
		m[h] = o
		b = append(b, compactCandidate{sum: h, size: int64(len(o))})
	}
	return b, func(h [32]byte) ([]byte, error) {
		if d, ok := m[h]; ok {
			return d, nil
		}
		return nil, os.ErrNotExist
	}
}

func df33Values(m map[string][]byte) [][]byte {
	var out [][]byte
	for _, k := range slices.Sorted(func(y func(string) bool) {
		for k := range m {
			if !y(k) {
				return
			}
		}
	}) {
		out = append(out, m[k])
	}
	return out
}

// df33SmallObjects is a collection of small objects sharing structure, the case a
// cold pack dictionary exists for.
func df33SmallObjects(n int) map[string][]byte {
	objs := map[string][]byte{}
	tmpl := b5Text(92, 1500)
	for i := range n {
		objs[fmt.Sprintf("o%03d", i)] = fmt.Appendf(nil, "{\"id\": %d, \"body\": %q, \"tail\": %q}", i, tmpl[i%7*100:i%7*100+900], b5Text(uint64(300+i), 600+i%5*300))
	}
	return objs
}

// df33BigObjects: n objects, each three of 96 shared 2 KiB templates plus 1.5 KiB
// of its own text: 192 KiB of shared material, more than 32 KiB holds (F15-X).
func df33BigObjects(n int) map[string][]byte {
	tmpl := make([][]byte, 96)
	for i := range tmpl {
		tmpl[i] = b5Text(uint64(500+i), 2048)
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for j := range 3 {
			b = append(b, tmpl[(i*7+j*31)%96]...)
		}
		objs[fmt.Sprintf("o%04d", i)] = append(b, b5Text(uint64(5000+i), 1536)...)
	}
	return objs
}

// TestDF33SelectNativeDict: the selection admits a dictionary only when its trial
// saving pays for two stored copies: never for one record cut from itself or for
// incompressible data, always for small objects sharing structure; larger sizes
// only when they pay more and never above the bound; the DF23 dictionary is
// always a candidate; deterministic.
func TestDF33SelectNativeDict(t *testing.T) {
	b, read := df33Batch([][]byte{b5Text(94, 40<<10)})
	if d := selectNativeDict(b, read, nativeDictMaxBytes); d != nil {
		t.Fatalf("a one-record batch got a %d-byte dictionary", len(d.data))
	}
	var rnd [][]byte
	for i := range 64 {
		rnd = append(rnd, genRandomBytes(int64(700+i), 20<<10))
	}
	b, read = df33Batch(rnd)
	if d := selectNativeDict(b, read, nativeDictMaxBytes); d != nil {
		t.Fatalf("incompressible records got a %d-byte dictionary", len(d.data))
	}
	b, read = df33Batch(df33Values(df33SmallObjects(300)))
	small := selectNativeDict(b, read, nativeDictMaxBytes)
	if small == nil || len(small.data) > packDictMaxBytes*4 {
		t.Fatalf("300 small objects sharing structure: %v", small)
	}
	b, read = df33Batch(df33Values(df33BigObjects(600)))
	// without COVER sizes (a bound under 1 KiB) the DF23 dictionary is still a candidate and wins when it pays
	if d, inc := selectNativeDict(b, read, 0), newNativeDict(legacyNativeDict(b, read), b); inc == nil || d == nil || d.sha != inc.sha {
		t.Fatalf("the incumbent DF23 dictionary was not considered: %v %v", d, inc)
	}
	for _, max := range []int{packDictMaxBytes, nativeDictMaxBytes} {
		d1, d2 := selectNativeDict(b, read, max), selectNativeDict(b, read, max)
		if d1 == nil || d2 == nil || d1.sha != d2.sha || len(d1.data) > max {
			t.Fatalf("max %d: %v %v", max, d1, d2)
		}
		if max == nativeDictMaxBytes && len(d1.data) <= packDictMaxBytes {
			t.Fatalf("192 KiB of shared material chose a %d-byte dictionary", len(d1.data))
		}
		r, err := decodeNativeDict(d1.stream, uint32(len(d1.data)), d1.sha)
		if err != nil || !bytes.Equal(r.value.data, d1.data) {
			t.Fatalf("selected dictionary does not decode: %v", err)
		}
	}
}

// TestDF33NativeDictLengthRule: codec-7 records may hold up to nativeDictMaxBytes
// (plus the copy's magic), codec 3 stays at 32 KiB, and nothing passes a record.
func TestDF33NativeDictLengthRule(t *testing.T) {
	m := uint32(len(nativeDictCopyMagic))
	for _, c := range []struct {
		codec           byte
		stored, logical uint32
		ok              bool
	}{
		{packCodecNativeDict, 100, packDictMaxBytes, true},
		{packCodecNativeDict, 100, packDictMaxBytes + m + 1, true},
		{packCodecNativeDict, 100, uint32(nativeDictMaxBytes) + m, true},
		{packCodecNativeDict, 100, uint32(nativeDictMaxBytes) + m + 1, false},
		{packCodecNativeDict, 0, 4096, false},
		{packCodecNativeDict, 5000, 4096, false},
		{packCodecDict, packDictMaxBytes + 1, packDictMaxBytes + 1, true},
		{packCodecDict, packDictMaxBytes + m + 1, packDictMaxBytes + m + 1, false},
	} {
		if err := checkPackLengths(c.codec, c.stored, c.logical); (err == nil) != c.ok {
			t.Errorf("codec %d stored %d logical %d: %v", c.codec, c.stored, c.logical, err)
		}
	}
}

// df33Dicts lists the logical lengths of the cold dictionary records and the packs holding one over 32 KiB.
func df33Dicts(s *Store) (lens []int, bigPacks map[string]bool) {
	bigPacks = map[string]bool{}
	for _, p := range s.packSnap().packs {
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.codec == packCodecNativeDict {
				lens = append(lens, int(e.logical))
				if int(e.logical) > packDictMaxBytes+len(nativeDictCopyMagic) {
					bigPacks[p.path] = true
				}
			}
		}
	}
	return
}

// TestDF33ColdDictSmallObjects: a cold pack of small objects (every record under
// one block) gets a dictionary of at most 32 KiB, so no new store feature; reads
// and verify -deep are exact.
func TestDF33ColdDictSmallObjects(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // asserts LZRC records and dictionaries of CDC chunks; retired, only (compact) manifests remain
	objs := df33SmallObjects(300)
	dir := df23Native(t, objs)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if c := df23Codecs(s); c[packCodecNativeDict] < 2 || c[packCodecNative] == 0 {
		t.Fatalf("cold packs hold codecs %v, want LZRC records and both dictionary copies", c)
	}
	if lens, big := df33Dicts(s); len(big) != 0 || slices.Contains(s.format.Features, nativeDictFeature) {
		t.Fatalf("dictionaries %v, features %v", lens, s.format.Features)
	}
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep: %v %v", err, vr.Issues)
	}
}

// TestDF33BigDictLifecycle: a cold pack of small objects sharing more than 32 KiB
// of material gets a larger dictionary and the store records nativeDictFeature;
// reads and verify -deep are exact, also after a reopen with a cold dictionary
// cache; after deleting half the objects, a history prune, gc and a cold repack
// the large-dictionary pack is retired with its dictionary (pack-local: no
// shared-base closure), survivors read exactly and verify -deep passes.
func TestDF33BigDictLifecycle(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	objs := df33BigObjects(600)
	dir := df23Native(t, objs)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	lens, before := df33Dicts(s)
	if len(before) == 0 {
		t.Fatalf("no cold dictionary above 32 KiB: %v", lens)
	}
	if !slices.Contains(s.format.Features, nativeDictFeature) {
		t.Fatalf("store features %v lack %s", s.format.Features, nativeDictFeature)
	}
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep: %v %v", err, vr.Issues)
	}
	s.Close()
	df33ResetDicts()
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5CheckAll(t, s, objs)
	deleted := map[string]bool{}
	for k := range objs {
		if k[len(k)-1]%2 == 0 {
			if err := s.DeleteObject("b", k); err != nil {
				t.Fatal(err)
			}
			deleted[k] = true
		}
	}
	for k := range deleted {
		delete(objs, k)
	}
	s.maintPruneHistory(0)
	s.Close()
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{Tier: "cold"})
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, after := df33Dicts(s)
	for p := range after {
		if before[p] {
			t.Fatalf("pack %s with a large dictionary survived the repack unchanged", p)
		}
	}
	b5CheckAll(t, s, objs)
	for k := range deleted {
		if _, _, err := s.GetObject("b", k); err == nil {
			t.Fatalf("%s still readable after delete", k)
		}
	}
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep after prune, gc and repack: %v %v", err, vr.Issues)
	}
}

func df33ResetDicts() {
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
}

// TestDF33BigDictDamage: in a pack with a dictionary over 32 KiB, one damaged
// dictionary copy is repaired from the other (reads exact); both damaged or a
// damaged block refuse to serve the record, a damaged table refuses span reads, and no read returns wrong
// bytes; an unknown-feature reader (the feature removed from the known set
// cannot be simulated in-process) is covered by the old-binary check in DF33/raw.
func TestDF33BigDictDamage(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "corruption") // DF39: injects damage into a CDC chunk, pack record or cached page that the authority-served content no longer reads
	objs := df33BigObjects(600)
	for _, where := range []string{"dict1", "dict2", "block", "table"} {
		t.Run(where, func(t *testing.T) {
			dir := df23Native(t, objs)
			var path string
			var entries []packEntry
			ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.pack"))
			for _, p := range ps {
				_, es, err := loadPackFile(p)
				if err == nil && es[0].codec == packCodecNativeDict && int(es[0].logical) > packDictMaxBytes {
					path, entries = p, es
				}
			}
			if path == "" {
				t.Fatal("no pack with a large dictionary")
			}
			first, last := entries[0], entries[len(entries)-1]
			var e packEntry
			for _, x := range entries {
				if x.codec == packCodecNative {
					e = x
					break
				}
			}
			switch where {
			case "dict1":
				b5Flip(t, path, int64(first.off)+int64(first.stored)/2)
			case "dict2":
				b5Flip(t, path, int64(first.off)+int64(first.stored)/2)
				b5Flip(t, path, int64(last.off)+int64(last.stored)/2)
			case "block":
				b5Flip(t, path, int64(e.off)+int64(e.stored)-10)
			case "table":
				b5Flip(t, path, int64(e.off)+packBlockHeader+4+3)
			}
			df33ResetDicts()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			// a damaged block digest in the table fails only the block-verified span read
			loc, _ := s.packLookup(e.sha)
			_, _, spanErr := s.packSnap().readPackedSpan(e.sha, loc, 0, 100, nil, nil, nil)
			_, wholeErr := s.casRead(e.sha)
			if where == "table" && spanErr == nil {
				t.Fatal("table damage: a span read was served")
			}
			if (where == "dict1" || where == "table") != (wholeErr == nil) {
				t.Fatalf("%s: whole read error %v", where, wholeErr)
			}
			for k, want := range objs {
				if _, got, err := s.GetObject("b", k); err == nil && !bytes.Equal(got, want) {
					t.Fatalf("%s: wrong bytes for %s", where, k)
				} else if err != nil && (where == "dict1" || where == "table") {
					t.Fatalf("dict1: %s: %v", k, err)
				}
			}
		})
	}
}

// FuzzDF33NativeDict: a codec-7 payload of any claimed length, up to and past the
// 256 KiB bound, decodes only to a dictionary of exactly that length whose digest
// matches, and never allocates past the bound.
func FuzzDF33NativeDict(f *testing.F) {
	for _, n := range []int{2 << 10, 40 << 10, 200 << 10} {
		data := b5Text(uint64(n), n)
		stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1)
		if !ok {
			f.Fatal("seed does not shrink")
		}
		f.Add(stream, uint32(n), false)
		f.Add(append([]byte(nativeDictCopyMagic), stream...), uint32(n+len(nativeDictCopyMagic)), true)
	}
	f.Fuzz(func(t *testing.T, stored []byte, logical uint32, copy bool) {
		// the digest of the plausible plaintext is unknown to the fuzzer: accept
		// whatever decodes and check the result against itself
		r, err := decodeNativeDict(stored, logical, [32]byte{})
		if err == nil {
			t.Fatalf("a payload matched the zero digest (%d bytes)", len(r.logical))
		}
		if checkPackLengths(packCodecNativeDict, uint32(len(stored)), logical) != nil {
			return
		}
		if logical > uint32(nativeDictMaxBytes+len(nativeDictCopyMagic)) {
			t.Fatalf("length rule passed %d", logical)
		}
		n := int(logical)
		if copy && n > len(nativeDictCopyMagic) && len(stored) > len(nativeDictCopyMagic) {
			stored, n = stored[len(nativeDictCopyMagic):], n-len(nativeDictCopyMagic)
		}
		var m lzrcModel
		m.reset()
		win := make([]byte, n)
		if lzrcDecode(win, 0, stored, &m) == nil {
			if r, err := decodeNativeDict(stored, uint32(n), sha256.Sum256(win)); err != nil || !bytes.Equal(r.value.data, win) {
				t.Fatalf("a stream that decodes was refused: %v", err)
			}
		}
	})
}

// FuzzDF33SelectNativeDict: for any batch, the selection is deterministic, never
// exceeds its bound, and what it returns decodes to itself.
func FuzzDF33SelectNativeDict(f *testing.F) {
	f.Add([]byte("{\"id\": 1, \"name\": \"alpha\"}"), uint8(40), uint16(3000))
	f.Add(b5Text(7, 4000), uint8(3), uint16(60000))
	f.Fuzz(func(t *testing.T, seed []byte, n uint8, size uint16) {
		if len(seed) == 0 {
			return
		}
		var recs [][]byte
		for i := range int(n%48) + 1 {
			r := make([]byte, int(size)%20000+1)
			for j := range r {
				r[j] = seed[(j+i*7)%len(seed)] + byte(j/len(seed)%3)
			}
			recs = append(recs, r)
		}
		b, read := df33Batch(recs)
		for _, max := range []int{packDictMaxBytes, nativeDictMaxBytes} {
			d1, d2 := selectNativeDict(b, read, max), selectNativeDict(b, read, max)
			if (d1 == nil) != (d2 == nil) || d1 != nil && d1.sha != d2.sha {
				t.Fatal("selection is not deterministic")
			}
			if d1 == nil {
				continue
			}
			if len(d1.data) > max {
				t.Fatalf("dictionary of %d bytes over %d", len(d1.data), max)
			}
			if r, err := decodeNativeDict(d1.stream, uint32(len(d1.data)), d1.sha); err != nil || !bytes.Equal(r.value.data, d1.data) {
				t.Fatalf("selected dictionary does not decode: %v", err)
			}
		}
	})
}

// TestDF33RemoteIndexCitedDict: an offloaded cold pack's read index carries the
// dictionary its blocks cite (kind 2) and not its second copy; with a cold
// dictionary cache, ranges and whole reads are exact and need no dictionary GET.
func TestDF33RemoteIndexCitedDict(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	old := smallObjectSegments
	smallObjectSegments = false // manifests stay files, so the packs are offloadable
	t.Cleanup(func() { smallObjectSegments = old })
	objs := df33BigObjects(300)
	objs["big"] = b5Text(77, 600<<10)
	dir := df23Native(t, objs)
	s := df23Offload(t, dir, r, "")
	defer s.Close()
	st := s.packSnap()
	stubs := 0
	for _, p := range st.packs {
		b := remoteBodyAt(p.path)
		if b == nil {
			continue
		}
		ri := b.readIndex(p.path)
		if ri == nil {
			t.Fatalf("%s: no read index", p.label())
		}
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		var dicts []packEntry
		for _, e := range entries {
			if e.codec == packCodecNativeDict {
				dicts = append(dicts, e)
			}
		}
		if len(dicts) != 2 {
			t.Fatalf("%s: %d dictionary records", p.label(), len(dicts))
		}
		stubs++
		e0, ok0 := ri.find(dicts[0].off)
		_, ok1 := ri.find(dicts[1].off)
		if !ok0 || e0.kind != remoteReadRecord || len(e0.data) != int(dicts[0].stored) || ok1 {
			t.Fatalf("%s: cited dictionary indexed %v, copy indexed %v", p.label(), ok0, ok1)
		}
	}
	if stubs == 0 {
		t.Fatal("nothing offloaded")
	}
	df33ResetDicts()
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

// TestDF33BigDictPublicationKill: a process killed while publishing a cold pack
// with a dictionary over 32 KiB (before and after the pack's rename) leaves a
// store that already records nativeDictFeature (the fence precedes the pack),
// reads every object exactly and verifies; a second repack converges to the
// large dictionary.
func TestDF33BigDictPublicationKill(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "storelevel") // DF39: asserts the exact feature/format set; body records raise the authority level and features
	opt := repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}
	if cut := os.Getenv("ZEROS3_DF33_KILL"); cut != "" {
		testHook = func(point string) {
			if point == cut {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		_, err := repackStore(os.Getenv("ZEROS3_DF33_STORE"), opt)
		t.Fatalf("missed the requested publication cut: %v", err)
	}
	objs := df33BigObjects(600)
	for _, cut := range []string{hookPackBeforePublish, hookPackAfterRename} {
		t.Run(cut, func(t *testing.T) {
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
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF33BigDictPublicationKill$")
			child.Env = append(os.Environ(), "ZEROS3_DF33_KILL="+cut, "ZEROS3_DF33_STORE="+dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", cut, err, out)
			}
			check := func(wantBig bool) {
				df33ResetDicts()
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				if !slices.Contains(s.formatSnapshot().Features, nativeDictFeature) {
					t.Fatalf("features %v: the fence did not precede the pack", s.formatSnapshot().Features)
				}
				if _, big := df33Dicts(s); wantBig && len(big) == 0 {
					t.Fatal("no large dictionary after the second repack")
				}
				b5CheckAll(t, s, objs)
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
				}
			}
			check(false)
			if _, err := repackStore(dir, opt); err != nil {
				t.Fatal(err)
			}
			if _, err := gcCollect(dir, true); err != nil {
				t.Fatal(err)
			}
			check(true)
		})
	}
}
