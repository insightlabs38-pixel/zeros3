package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"slices"
	"testing"
)

// DF174: exact DEFLATE matchers.

func df174Plain(n int) []byte {
	x := uint64(174)
	rnd := func(k int) int { x = x*6364136223846793005 + 1442695040888963407; return int((x >> 33) % uint64(k)) }
	var words [600][]byte
	for i := range words {
		w := make([]byte, 2+rnd(9))
		for j := range w {
			w[j] = "etaoinshrdlucmfwypvbgkjqxz_ .(){}"[min(rnd(33), rnd(33))]
		}
		words[i] = w
	}
	var out []byte
	for len(out) < n {
		switch k := rnd(100); {
		case k < 60:
			for range 1 + rnd(40) {
				out = append(append(out, words[min(rnd(600), rnd(600))]...), ' ')
			}
		case k < 75: // an earlier stretch again, a little changed
			if len(out) > 100 {
				from, l := len(out)-1-rnd(min(len(out)-1, 60000)), 20+rnd(900)
				for i := range l {
					c := out[from+i]
					if rnd(200) == 0 {
						c++
					}
					out = append(out, c)
				}
			}
		case k < 88: // machine words
			for range 1 + rnd(200) {
				out = append(out, byte(rnd(4)*16), 0x48, byte(0x80+rnd(12)), byte(rnd(256)), 0, 0)
			}
		case k < 94:
			c := byte(rnd(3))
			for range rnd(1500) {
				out = append(out, c)
			}
		default:
			for range rnd(600) {
				out = append(out, byte(rnd(256)))
			}
		}
	}
	return out[:n]
}

// df174Golden are the raw streams of df174Plain(400000) by real compressors, as SHA-256 prefixes: zlib 1.3 (CPython),
// Node.js 22 (Chromium zlib), Go 1.25 compress/flate and miniz_oxide 0.9.1 (flate2); DF174/code/golden.sh made them.
var df174Golden = []struct {
	family byte
	level  uint8
	sha    string
}{
	{dfxZlib, 4, "00358dbced58e71170ed95347cdc7843"},
	{dfxZlib, 5, "a56968bcb058bb4c55b79dc9b25fcc3b"},
	{dfxZlib, 6, "f13394d6a1048115dcc1f52a7d094d7f"},
	{dfxZlib, 7, "f359900c44a71f7a494071b9f479089e"},
	{dfxZlib, 8, "9b764c1545f6fd59cc890319a223955b"},
	{dfxZlib, 9, "4b71c680c3c3dfc8594a4cc60f7bac19"},
	{dfxChromium, 4, "82af98ec76a2dfd20a10fef84040f773"},
	{dfxChromium, 5, "dac0e239d99ec30c31a7ceb17e97f01c"},
	{dfxChromium, 6, "d26f54a366ed3f43be484ea47295530e"},
	{dfxChromium, 7, "02005f6af69710f41cfd195ab700cc64"},
	{dfxChromium, 8, "8e4d7dae2b065d5ca575c01ee755aa4c"},
	{dfxChromium, 9, "fe783cbf642dad070d762ed855364fa8"},
	{dfxGo, 4, "63de4b1c85ceb231bf653385ae3f9641"},
	{dfxGo, 5, "555fcf8f29065b099b9c13a734a1b270"},
	{dfxGo, 6, "015f2fa4336c3167cf297c9fd0ca5e7e"},
	{dfxGo, 7, "4a371cefc72f280f443e054c92d7649d"},
	{dfxGo, 8, "9eada36f42a95ad854930e7e7b8cc13d"},
	{dfxGo, 9, "20c839fe930d9aaada30a9bdc360bffc"},
	{dfxMiniz, 2, "1c8a47664201ab74332bc12e5324b75e"},
	{dfxMiniz, 3, "d1abf81c30e89bc00774f5e25d000617"},
	{dfxMiniz, 4, "191d8912d4a155e42846d953064cbe98"},
	{dfxMiniz, 5, "441f5dc7def3c12be0246c6b29bfb23f"},
	{dfxMiniz, 6, "1331a610f1ec6732aef31a87e7c3651d"},
	{dfxMiniz, 7, "3547c5944effa662ebc5040e4c2675d7"},
	{dfxMiniz, 8, "99d3e38152169fabe755b8c672a2df57"},
	{dfxMiniz, 9, "f7e6d014b1d9ea12b44916379910b32b"},
	{dfxMiniz, 10, "dfd7140f5e9687069885dd281a1db6cd"},
}

// df174Deflate is the raw stream compressor family writes for p: its matcher's tokens in its blocks under its headers.
func df174Deflate(t *testing.T, family byte, level uint8, p []byte) []byte {
	t.Helper()
	var carry repIRcarry
	runs, err := dfxDecode([]byte{byte(repIRExact), family*32 + level, 0}, p, 0, 0, &carry)
	mustOK(t, err)
	carry.release()
	var toks []repDFToken
	pos := 0
	for _, r := range runs {
		for range r.Lits {
			toks = append(toks, repDFLiteral(p[pos]))
			pos++
		}
		if r.M != 0 {
			toks = append(toks, r.M)
			pos += r.M.Length()
		}
	}
	var out bytes.Buffer
	w := repDFNewStreamWriter(&out)
	by := []uint8{repIRhZlib, repIRhZlib, repIRhGo, repIRhMiniz}[family]
	block := func(toks []repDFToken, n int, final bool) {
		kind, m, ok := repIRpredictBlock(by, toks, n)
		if len(toks) == 0 { // Go ends with an empty block when the last one was full
			kind, m, ok = repDFFixed, repIRBlockMeta{}, true
		}
		if !ok {
			t.Fatalf("no header for %d tokens", len(toks))
		}
		b := &repDFBlock{Final: final, Kind: kind, HLIT: m.HLIT, HDIST: m.HDIST, HCLEN: m.HCLEN, CLLens: m.CLLens, CLSyms: m.CLSyms}
		if kind == repDFDynamic {
			b.LitLens, b.DistLens = repIRExpandLengths(&m)
		}
		mustOK(t, w.Begin(b))
		for _, x := range toks {
			mustOK(t, w.Token(x))
		}
		mustOK(t, w.End())
	}
	from, n, codes := 0, 0, 1
	flags := 0
	for i, x := range toks {
		n += repIRtokenPlain(x)
		cut := false
		switch family {
		case dfxMiniz: // 64 KiB of LZ codes, or 31 KiB of plaintext that does not shrink
			if codes++; !x.IsLiteral() {
				codes += 2
			}
			if flags++; flags == 8 {
				codes, flags = codes+1, 0
			}
			cut = codes > 64<<10-8 || n > 31<<10 && codes*115>>7 >= n
		case dfxGo:
			cut = i+1-from == 1<<14
		default:
			cut = i+1-from == 1<<14-1
		}
		if cut && (family == dfxGo || i+1 < len(toks)) {
			block(toks[from:i+1], n, false)
			from, n, codes, flags = i+1, 0, 1, 0
		}
	}
	if family == dfxGo { // Close writes an empty final stored block
		if from < len(toks) {
			block(toks[from:], n, false)
		}
		b := &repDFBlock{Final: true, Kind: repDFStored, AutoPad: true}
		mustOK(t, w.Begin(b))
		mustOK(t, w.Stored(b, nil))
	} else {
		block(toks[from:], n, true)
	}
	mustOK(t, w.Finish(0, uint8((8-w.BitPos()%8)%8)))
	return out.Bytes()
}

func df174Gzip(raw, p []byte) []byte {
	out := append([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0xff}, raw...)
	c, n := crc32.ChecksumIEEE(p), uint32(len(p))
	return append(out, byte(c), byte(c>>8), byte(c>>16), byte(c>>24), byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
}

func TestDF174GoldenCompressors(t *testing.T) {
	p := df174Plain(400000)
	for _, g := range df174Golden {
		t.Run(fmt.Sprintf("%d.%d", g.family, g.level), func(t *testing.T) {
			raw := df174Deflate(t, g.family, g.level, p)
			if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:16]) != g.sha {
				t.Fatalf("stream of %d bytes is not the compressor's", len(raw))
			}
		})
	}
}

func df174Encode(t *testing.T, raw []byte, exact bool, workers int) (*repIRStreamStats, *zipPlainSink) {
	t.Helper()
	sink := &zipPlainSink{}
	st, _, err := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Profile: repIRAutoProfile, Workers: workers, Exact: exact}, sink)
	mustOK(t, err)
	for _, w := range []int{1, 4} {
		var out bytes.Buffer
		mustOK(t, repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: w}))
		if !bytes.Equal(out.Bytes(), raw) {
			t.Fatalf("replay with %d workers differs", w)
		}
	}
	return st, sink
}

// TestDF174Units: streams of the known compressors take exact units and headers, a hundredth of what the generic
// profiles need; the description does not depend on the workers; ranges restart in them; a stream that departs from
// its compressor here and there keeps exact units with exceptions, and one of nobody's keeps the generic ones.
func TestDF174Units(t *testing.T) {
	p := df174Plain(400000)
	for _, g := range []struct {
		family byte
		level  uint8
	}{{dfxZlib, 6}, {dfxZlib, 9}, {dfxChromium, 9}, {dfxGo, 6}, {dfxMiniz, 6}, {dfxMiniz, 9}} {
		raw := df174Deflate(t, g.family, g.level, p)
		st, sink := df174Encode(t, raw, true, 1)
		st4, sink4 := df174Encode(t, raw, true, 4)
		if !bytes.Equal(st.Skeleton, st4.Skeleton) || !slices.EqualFunc(sink.units, sink4.units, bytes.Equal) {
			t.Fatalf("%v: the description depends on the workers", g)
		}
		old, _ := df174Encode(t, raw, false, 4)
		if old.Exact || old.ExactUnits != 0 {
			t.Fatalf("%v: exact units without being asked", g)
		}
		if !st.Exact || st.ExactUnits != st.Units || st.UnitBytes > int64(5*st.Units) || st.PredictedHdrs < st.Blocks-1 {
			t.Fatalf("%v: %d of %d units exact in %d bytes, %d of %d headers predicted", g, st.ExactUnits, st.Units, st.UnitBytes, st.PredictedHdrs, st.Blocks)
		}
		if a, b := int64(len(st.Skeleton))+st.UnitBytes, int64(len(old.Skeleton))+old.UnitBytes; 10*a > b {
			t.Fatalf("%v: %d bytes against %d", g, a, b)
		}
		ix, err := st.Index()
		mustOK(t, err)
		r := rand.New(rand.NewPCG(174, uint64(g.level)))
		for range 25 {
			a := int64(r.IntN(len(raw)))
			b := min(a+int64(1+r.IntN(20000)), int64(len(raw)))
			got, _, err := repIRMaterializeRange(st.Skeleton, ix, 1, func(i int) ([]byte, error) { return sink.units[i], nil },
				func(from, to int64) ([]byte, error) { return sink.plain[from:to], nil }, a, b)
			if err != nil || !bytes.Equal(got, raw[a:b]) {
				t.Fatalf("%v: range %d-%d: %v", g, a, b, err)
			}
		}
	}
	// every 700th token of a zlib stream split into literals
	var carry repIRcarry
	runs, err := dfxDecode([]byte{byte(repIRExact), 6, 0}, p, 0, 0, &carry)
	mustOK(t, err)
	carry.release()
	var out bytes.Buffer
	w := repDFNewStreamWriter(&out)
	mustOK(t, w.Begin(&repDFBlock{Final: true, Kind: repDFFixed}))
	pos := 0
	for i, r := range runs {
		n := int(r.Lits)
		if r.M != 0 && i%700 == 0 {
			n += r.M.Length()
		}
		for range n {
			mustOK(t, w.Token(repDFLiteral(p[pos])))
			pos++
		}
		if n == int(r.Lits) && r.M != 0 {
			mustOK(t, w.Token(r.M))
			pos += r.M.Length()
		}
	}
	mustOK(t, w.End())
	mustOK(t, w.Finish(0, uint8((8-w.BitPos()%8)%8)))
	st, _ := df174Encode(t, out.Bytes(), true, 2)
	if st.ExactUnits < st.Units/2 || st.UnitBytes < int64(3*st.Units) {
		t.Fatalf("altered stream: %d of %d units exact, %d bytes", st.ExactUnits, st.Units, st.UnitBytes)
	}
	unknown := b8Gzip(t, p, 6)
	st, _ = df174Encode(t, unknown[10:len(unknown)-8], true, 2) // the deflate of Go 1.27 is not one of the matchers
	if st.ExactUnits > st.Units/2 {
		t.Fatalf("%d of %d units of an unknown compressor exact", st.ExactUnits, st.Units)
	}
}

// TestDF174LongSearch: the search over the longer chains finds what the walk of the compressor's own chain finds.
func TestDF174LongSearch(t *testing.T) {
	p := df174Plain(260000)
	copy(p[200000:], make([]byte, 9000)) // a run longer than any match
	for i := range dfxMatchers {
		m := &dfxMatchers[i]
		if !m.long {
			continue
		}
		walk := *m
		walk.long = false
		for _, abs := range []int64{0, 100000, 1<<16 + 5} {
			start := min(int(abs), 70000)
			plain := p[:start+150000]
			var c1, c2 repIRcarry
			a, b := dfxStart(m, plain, start, abs, &c1), dfxStart(&walk, plain, start, abs, &c2)
			beat := 0
			for q := start; q < len(plain); q++ {
				l, d := a.find(q, beat)
				wl, wd := b.find(q, beat)
				if l != wl || d != wd {
					t.Fatalf("matcher %d from %d: at %d over %d found %d,%d, the walk %d,%d", m.id, abs, q, beat, l, d, wl, wd)
				}
				beat = l
			}
			c1.release()
			c2.release()
		}
	}
}

func FuzzDF174Unit(f *testing.F) {
	p := df174Plain(90000)
	f.Add([]byte{byte(repIRExact), 6, 0}, uint16(40000), uint16(3000), uint32(0))
	f.Add([]byte{byte(repIRExact), dfxMiniz*32 + 9, 5, 3, 0, 9, 4, 200, 1}, uint16(50000), uint16(20000), uint32(1<<16))
	f.Add([]byte{byte(repIRExact), dfxGo*32 + 9, 0, 1, 3, 1}, uint16(0), uint16(100), uint32(0))
	f.Fuzz(func(t *testing.T, data []byte, at, n uint16, before uint32) {
		start, end := int(at), min(int(at)+int(n), len(p))
		runs, err := repIRnewPredictor(p[:end], 0).decodeUnitCarry(data, start, end-start, false, &repIRcarry{}, int64(start)+int64(before))
		if err != nil || len(data) == 0 || repIRCodec(data[0]) != repIRExact {
			return
		}
		pos := start
		for _, r := range runs {
			pos += r.plainLen()
		}
		if pos != end {
			t.Fatalf("a unit of %d bytes decodes to %d", end-start, pos-start)
		}
	})
}

// TestDF174UnitDamage: an exact unit that is cut, extended or names no matcher is refused.
func TestDF174UnitDamage(t *testing.T) {
	p := df174Plain(60000)
	bad := func(what string, data []byte) {
		t.Helper()
		if _, err := repIRnewPredictor(p, 0).decodeUnitCarry(data, 40000, 20000, false, &repIRcarry{}, 40000); !errors.Is(err, repIRErrCorrupt) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	id := byte(repIRExact)
	bad("empty", nil)
	bad("no matcher", []byte{id})
	bad("unknown matcher", []byte{id, 31, 0})
	bad("no length to beat", []byte{id, 6})
	bad("length to beat", []byte{id, 6, 0x83, 0x02})
	bad("long varint", []byte{id, 6, 0x80, 0x00})
	bad("exception without a token", []byte{id, 6, 0, 1})
	bad("length 2", []byte{id, 6, 0, 1, 2, 1})
	bad("distance 0", []byte{id, 6, 0, 1, 3, 0})
	bad("distance out of the window", []byte{id, 6, 0, 1, 3, 0x81, 0x80, 0x02})
	bad("exception after the end", []byte{id, 6, 0, 0xff, 0xff, 0x02, 0})
	bad("past the unit", append([]byte{id, 6, 0}, 0xa0, 0x9c, 0x01, 0, 0))
	if _, err := repIRnewPredictor(p, 0).decodeUnitCarry([]byte{id, 6, 0}, 59000, 2000, false, &repIRcarry{}, 59000); !errors.Is(err, repIRErrCorrupt) {
		t.Fatalf("unit outside its plaintext: %v", err)
	}
}

// df174Releases are releases of one tree as each compressor would ship it.
func df174Releases(t *testing.T) map[string][]byte {
	out := map[string][]byte{}
	files := []b8File{{"pkg/a.txt", df174Plain(150000)}, {"pkg/b.txt", b5Text(174, 90000)}}
	for v := range 3 {
		files[0].data = b5Mutate(files[0].data, uint64(v), 4)
		tar := b8Tar(t, files, 1700000000+int64(v))
		out[fmt.Sprintf("npm/v%d.tgz", v)] = df174Gzip(df174Deflate(t, dfxChromium, 9, tar), tar)
		out[fmt.Sprintf("oci/v%d.tar.gz", v)] = df174Gzip(df174Deflate(t, dfxGo, 6, tar), tar)
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		for _, f := range files {
			raw := df174Deflate(t, dfxMiniz, 6, f.data)
			fw, err := w.CreateRaw(&zip.FileHeader{Name: f.name, Method: zip.Deflate, CRC32: crc32.ChecksumIEEE(f.data), CompressedSize64: uint64(len(raw)), UncompressedSize64: uint64(len(f.data))})
			mustOK(t, err)
			fw.Write(raw)
		}
		mustOK(t, w.Close())
		out[fmt.Sprintf("whl/v%d.whl", v)] = buf.Bytes()
	}
	return out
}

// TestDF174Store: an archive of releases takes exact recipes, raises the feature before them, serves exact ranges
// before and after reclaim and reopen, and is negotiated for transfers; recipes written before DF174 read as before.
func TestDF174Store(t *testing.T) {
	rel := df174Releases(t)
	for _, exact := range []bool{true, false} {
		t.Run(fmt.Sprintf("exact=%v", exact), func(t *testing.T) {
			defer func(v bool) { dfxWrite = v }(dfxWrite)
			dfxWrite = exact
			l := newAuthLab(t)
			for _, k := range []string{"npm/v0.tgz", "npm/v1.tgz", "npm/v2.tgz", "oci/v0.tar.gz", "oci/v1.tar.gz", "oci/v2.tar.gz", "whl/v0.whl", "whl/v1.whl", "whl/v2.whl"} {
				l.put(k, rel[k])
			}
			rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"})
			if rep.Failed != 0 {
				t.Fatalf("failed %d: %+v", rep.Failed, rep.Changes)
			}
			dfxWrite = true // what follows only reads
			kinds := map[repKind]int{}
			for key, r := range b8Forms(t, l) {
				if r == nil || r.Form != authFormRep {
					continue
				}
				need, err := l.s.repRootReplay(r.Root)
				mustOK(t, err)
				if need.exact != exact {
					t.Fatalf("%s: needs exact matchers: %v", key, need.exact)
				}
				features, err := l.s.authRecordFeatures(r)
				mustOK(t, err)
				if slices.Contains(features, dfxFeature) != exact {
					t.Fatalf("%s: features %v", key, features)
				}
				kinds[canonKind(bytes.NewReader(rel[key]), int64(len(rel[key])))]++
			}
			if kinds[repKindGzip] == 0 || kinds[repKindZip] == 0 {
				t.Fatalf("representations: %v", kinds)
			}
			if got := slices.Contains(l.s.formatSnapshot().Features, dfxFeature); got != exact {
				t.Fatalf("store features %v", l.s.formatSnapshot().Features)
			}
			ranges := func(stage string) {
				r := rand.New(rand.NewPCG(174, 7))
				for key, want := range l.want {
					for range 12 {
						a := int64(r.IntN(len(want)))
						n := min(int64(1+r.IntN(30000)), int64(len(want))-a)
						_, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + n - 1})
						if err != nil || !bytes.Equal(got, want[a:a+n]) {
							t.Fatalf("%s: %s range %d+%d inexact: %v", stage, key, a, n, err)
						}
					}
				}
			}
			ranges("applied")
			l.offline(func() {})
			ranges("reopened")
			l.reclaim()
			ranges("reclaimed")
			l.exact("whole")
			l.verifyOK("exact matchers")
		})
	}
	if x := (storeFormat{Features: []string{dfxFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == dfxFeature })
	src := caps
	src.Features = []string{authCanonFeature, dfxFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("the feature is not negotiated")
	}
}

// TestDF174ZipPlanCache: a second pass plans ZIPs from their cached analysis, to the same plan; the stream it
// inflates is the one the analysis built, and entries that describe another are refused.
func TestDF174ZipPlanCache(t *testing.T) {
	rel := df174Releases(t)
	l := newAuthLab(t)
	for v := range 3 {
		k := fmt.Sprintf("whl/v%d.whl", v)
		l.put(k, rel[k])
	}
	plan := func() OptimizeReport {
		rep, err := l.s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true}, Profile: "archive", Canonical: true})
		mustOK(t, err)
		return rep
	}
	first, second := plan(), plan()
	if first.Canon.Containers != 3 || first.Canon.CacheHits != 0 || second.Canon.CacheHits != 3 || second.Canon.Rejected != 0 {
		t.Fatalf("first %+v, second %+v", first.Canon, second.Canon)
	}
	if first.Planned.Bytes != second.Planned.Bytes || first.Planned.Reps != second.Planned.Reps || first.Planned.Reps == 0 {
		t.Fatalf("planned %+v, then %+v", first.Planned, second.Planned)
	}
	man := l.man("whl/v0.whl")
	_, c, err := l.s.repConstructCanon(man, nil, 0, nil, false)
	mustOK(t, err)
	defer c.close()
	again, err := l.s.canonInflate(man, c.SHA, c.Size, c.zip)
	mustOK(t, err)
	again.close()
	for i, parts := range [][]byte{nil, {}, c.zip[:len(c.zip)-1], c.zip[1:], append(slices.Clone(c.zip), 0, 1, 0), {0xff, 0xff, 0xff, 0xff, 0x7f, 1, 0}} {
		if x, err := l.s.canonInflate(man, c.SHA, c.Size, parts); err == nil {
			x.close()
			t.Fatalf("entries %d accepted", i)
		}
	}
}

// TestDF174GzipMembers: a gzip file of several members (an Alpine package, an eStargz layer) and one with bytes after
// its member share their plaintext with the plain archive through the segments of a ZIP representation: whole,
// ranged, from the cached analysis, and after a cut that leaves only part of the members readable.
func TestDF174GzipMembers(t *testing.T) {
	plain := df174Plain(300000)
	var multi []byte
	for i, n := range []int{0, 700, 90000, 90001, 299000, 300000} {
		if i > 0 {
			at := []int{0, 700, 90000, 90001, 299000}[i-1]
			multi = append(multi, df174Gzip(df174Deflate(t, dfxZlib, 9, plain[at:n]), plain[at:n])...)
		}
	}
	tail := append(slices.Clone(multi), make([]byte, 512)...)
	single := append(df174Gzip(df174Deflate(t, dfxGo, 6, plain), plain), "after"...)
	cut := multi[:len(multi)-900]
	l := newAuthLab(t)
	l.put("a/plain.tar", plain)
	l.put("a/multi.gz", multi)
	l.put("a/tail.gz", tail)
	l.put("a/single.gz", single)
	l.put("a/cut.gz", cut)
	rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"})
	if rep.Failed != 0 || rep.Canon.Rejected != 0 || rep.Canon.Streams != 1 && rep.Canon.Shared < 2 {
		t.Fatalf("failed %d, canonical %+v", rep.Failed, rep.Canon)
	}
	forms := b8Forms(t, l)
	over := 0 // near copies may also be deltas of one another
	for _, k := range []string{"a/multi.gz", "a/tail.gz", "a/single.gz"} {
		r := forms[k]
		if r == nil {
			t.Fatalf("%s stays as it was", k)
		}
		if r.Form == authFormRep && r.Bases[0].SHA == sha256.Sum256(plain) {
			over++
		}
	}
	if over < 2 {
		t.Fatalf("%d containers over the plain archive", over)
	}
	r := rand.New(rand.NewPCG(174, 8))
	for key, want := range l.want {
		for range 20 {
			a := int64(r.IntN(len(want)))
			n := min(int64(1+r.IntN(50000)), int64(len(want))-a)
			_, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + n - 1})
			if err != nil || !bytes.Equal(got, want[a:a+n]) {
				t.Fatalf("%s range %d+%d inexact: %v", key, a, n, err)
			}
		}
	}
	man := l.man("a/tail.gz")
	_, c, err := l.s.repConstructCanon(man, nil, 0, nil, false)
	mustOK(t, err)
	defer c.close()
	again, err := l.s.canonInflate(man, c.SHA, c.Size, c.zip)
	mustOK(t, err)
	again.close()
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("gzip members")
}
