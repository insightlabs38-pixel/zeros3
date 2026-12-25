package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dfPackDeflate keeps DEFLATE for the records a test's fixture packs (its assertions name that codec, or equate the
// store with a plan priced in it).
func dfPackDeflate(t testing.TB) {
	packStaticRecords, packNumeric, packTables, packCode = false, false, false, false
	t.Cleanup(func() { packStaticRecords, packNumeric, packTables, packCode = true, true, true, true })
}

// dfDenseCold makes a store without a remote write LZRC cold packs, as every store did before DF135.
func dfDenseCold(t testing.TB) {
	nativeColdLocal = true
	t.Cleanup(func() { nativeColdLocal = false })
}

func df135Block(b []byte) []byte { return new(scEncoder).block(nil, b) }

// df135Inputs covers the coder's shapes: every short length, one symbol, two, long runs, overlapping matches, far
// matches, long literal runs, structured numbers, text and opaque bytes, across the parser's segment size.
func df135Inputs() map[string][]byte {
	in := map[string][]byte{}
	r := rand.New(rand.NewPCG(135, 1))
	for n := 1; n < 70; n++ {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.IntN(3))
		}
		in["short"+string(rune('0'+n%10))+string(rune('0'+n/10))] = b
	}
	in["zeros"] = make([]byte, 300<<10)
	in["period3"] = bytes.Repeat([]byte("abc"), 20000)
	in["period9"] = bytes.Repeat([]byte("abcdefghi"), 9000)
	in["random"] = genRandomBytes(1, 100<<10)
	in["text"] = b5Text(7, 200<<10)
	in["far"] = slices.Concat(in["random"][:60<<10], genRandomBytes(2, 700<<10), in["random"][:60<<10], []byte("x"))
	st := make([]byte, 0, 160<<10)
	for i := range 20000 {
		st = binary.LittleEndian.AppendUint64(st, uint64(i*24+r.IntN(4)))
	}
	in["structs"] = st
	sk := genRandomBytes(3, 90<<10)
	for i := range sk {
		sk[i] = byte(min(int(sk[i])>>1, r.IntN(9)))
	}
	in["skewed"] = sk
	for _, n := range []int{scNodes - 1, scNodes, scNodes + 1, 2*scNodes + 3, 511, 512, 513, 24, 23} {
		in["edge"+string(rune('a'+n%26))+string(rune('a'+n/700))] = in["text"][:n]
	}
	return in
}

func TestDF135BlockRoundTrip(t *testing.T) {
	for name, b := range df135Inputs() {
		z := df135Block(b)
		out := make([]byte, len(b))
		if !scDecode(out, z) || !bytes.Equal(out, b) {
			t.Fatalf("%s: %d bytes (coded %d) do not round-trip", name, len(b), len(z))
		}
		if len(z) > len(b)+len(b)/100+24 {
			t.Fatalf("%s: %d bytes grew to %d", name, len(b), len(z))
		}
		// the declared length is part of the block's meaning
		if scDecode(make([]byte, len(b)+1), z) || len(b) > 1 && scDecode(make([]byte, len(b)-1), z) {
			t.Fatalf("%s: decoded at another length", name)
		}
		if scDecode(make([]byte, len(b)), z[:len(z)-1]) || scDecode(make([]byte, len(b)), append(slices.Clone(z), 0)) {
			t.Fatalf("%s: decoded with a byte cut or added", name)
		}
	}
	if n, d := len(df135Block(b5Text(7, 200<<10))), len(xdDeflate(b5Text(7, 200<<10), 6)); n >= d {
		t.Fatalf("text: %d bytes, DEFLATE %d", n, d)
	}
}

// Repetitive text with long matches at many distances, which cross the parser's segments: a parse that loses a match it was
// inside of codes the rest as literals (it did, at up to five times DEFLATE's size).
func TestDF135RepetitiveText(t *testing.T) {
	r := rand.New(rand.NewPCG(135, 9))
	var b []byte
	names := make([]string, 60)
	for i := range names {
		names[i] = string(b5Text(uint64(500+i), 12+r.IntN(500)))
	}
	for len(b) < 220<<10 {
		b = append(b, `{"browser":{"version_added":"`...)
		b = append(b, byte('0'+r.IntN(10)))
		b = append(b, `","notes":"`...)
		b = append(b, names[r.IntN(len(names))]...)
		b = append(b, "\"},\n                "...)
	}
	z, d := df135Block(b), xdDeflate(b, 6)
	if out := make([]byte, len(b)); !scDecode(out, z) || !bytes.Equal(out, b) {
		t.Fatal("does not round-trip")
	}
	if len(z) > len(d)*9/10 {
		t.Fatalf("%d bytes: static %d, DEFLATE %d", len(b), len(z), len(d))
	}
}

// Damaged blocks: any verdict but a panic or a write outside the output is allowed (the caller's digest decides).
func TestDF135BlockDamage(t *testing.T) {
	r := rand.New(rand.NewPCG(135, 2))
	for _, b := range [][]byte{b5Text(8, 40<<10), df135Inputs()["structs"][:50<<10], bytes.Repeat([]byte("abc"), 3000), []byte("a short block, a short block")} {
		z := df135Block(b)
		buf := make([]byte, len(b)+64)
		for k := range 3000 {
			d := slices.Clone(z)
			for range 1 + k%3 {
				p := r.IntN(len(d))
				if k%2 == 0 {
					p = r.IntN(min(len(d), 200)) // sizes and code lengths
				}
				d[p] ^= byte(1 << r.IntN(8))
			}
			if k%5 == 0 {
				d = d[:r.IntN(len(d))]
			}
			for i := len(b); i < len(buf); i++ {
				buf[i] = 0xa5
			}
			scDecode(buf[:len(b):len(b)], d)
			for _, c := range buf[len(b):] {
				if c != 0xa5 {
					t.Fatal("a damaged block wrote past its output")
				}
			}
		}
	}
}

func FuzzDF135Block(f *testing.F) {
	for _, b := range [][]byte{[]byte("a"), b5Text(3, 3000), bytes.Repeat([]byte{1, 2}, 400), genRandomBytes(4, 600)} {
		f.Add(df135Block(b), uint32(len(b)))
	}
	f.Fuzz(func(t *testing.T, z []byte, n uint32) {
		out := make([]byte, n%(1<<17))
		if scDecode(out, z) && len(out) > 0 {
			back := make([]byte, len(out))
			if !scDecode(back, df135Block(out)) || !bytes.Equal(back, out) {
				t.Fatal("re-encode does not round-trip")
			}
		}
	})
}

func TestDF135StaticFrames(t *testing.T) {
	older, base, target := df16History(135, 1<<20)
	b0, b1 := df25Reloc(135, 600<<10)
	rnd := genRandomBytes(135, 600<<10)
	mp := OptimizePolicy{Profile: "mixed"}.norm()
	for _, c := range []struct {
		name   string
		bases  [][]byte
		target []byte
		want   bool
	}{
		{"json, two bases", [][]byte{base, older}, target, true},
		{"relocated code", [][]byte{b0}, b1, true},
		{"random", [][]byte{rnd}, slices.Concat(rnd[:200<<10], genRandomBytes(30, 5000), rnd[200<<10:]), false},
	} {
		for _, tier := range []string{"", "hot"} {
			p := (AuthPolicy{Tier: tier}).norm()
			srcs := df16Srcs(c.bases)
			planned, _, err := xdEncodeOpsPol(srcs, df16Match(t, c.bases, c.target), c.target, sha256.Sum256(c.target), p.xdOpts())
			mustOK(t, err)
			blob := p.xdPublish(planned, srcs, mp.WholeWeight, mp.ReadWeight)
			n := df25ModeCount(t, blob, xdModeStatic)
			if len(blob) > len(planned) || c.want && (n == 0 || blob[4] != xdVersionStat) || n == 0 && blob[4] == xdVersionStat {
				t.Fatalf("%s: %d static frames, version %d, %d bytes, planned %d", c.name, n, blob[4], len(blob), len(planned))
			}
			if tier == "hot" && df25ModeCount(t, blob, xdModeLZRC) != 0 {
				t.Fatalf("%s: an LZRC frame in the hot tier", c.name)
			}
			hb := df16HeaderBases(t, blob, c.bases)
			if got, err := df16EngineDecode(blob, hb); err != nil || !bytes.Equal(got, c.target) {
				t.Fatalf("%s: decode: %v", c.name, err)
			}
			r := rand.New(rand.NewPCG(135, uint64(len(c.target))))
			for k := range 60 {
				a := r.Int64N(int64(len(c.target)))
				m := min(int64(len(c.target))-a, 1+r.Int64N(int64([]int{17, 4 << 10, 200 << 10}[k%3])))
				if part, err := df25EngineRead(blob, hb, a, m); err != nil || !bytes.Equal(part, c.target[a:a+m]) {
					t.Fatalf("%s: range [%d,+%d): %v", c.name, a, m, err)
				}
			}
			// recoding a published envelope again changes nothing more than a smaller frame would
			if again, err := xdRecodeFrames(blob, srcs, p.xdCoders(), mp.WholeWeight, mp.ReadWeight); err != nil || !bytes.Equal(again, blob) {
				t.Fatalf("%s: recoding is not idempotent: %v", c.name, err)
			}
			t.Logf("%s %q: %d -> %d bytes, %d static frames", c.name, tier, len(planned), len(blob), n)
		}
	}
}

// Every damaged static payload is refused or decodes to other operations the frame's readers bound; an envelope whose
// version or mode does not allow a static frame is refused.
func TestDF135StaticFrameMalformed(t *testing.T) {
	b0, target := df25Reloc(136, 300<<10)
	p := (AuthPolicy{}).norm()
	srcs := df16Srcs([][]byte{b0})
	planned, _, err := xdEncodeOpsPol(srcs, df16Match(t, [][]byte{b0}, target), target, sha256.Sum256(target), p.xdOpts())
	mustOK(t, err)
	blob, err := xdRecodeFrames(planned, srcs, xdCoders{static: true}, 0, 0)
	mustOK(t, err)
	h, _, err := xdParseHeader(blob)
	mustOK(t, err)
	fi := slices.IndexFunc(h.frames, func(f xdFrame) bool { return f.mode == xdModeStatic })
	if fi < 0 {
		t.Fatal("no static frame")
	}
	f := h.frames[fi]
	pay := blob[f.poff : f.poff+f.plen]
	good := scLower(&h, f, pay)
	if good == nil {
		t.Fatal("the frame does not lower")
	}
	hb := df16HeaderBases(t, blob, [][]byte{b0})
	refused := func(b []byte) bool {
		if h, more, err := xdParseHeader(b); err != nil || more || h.total != int64(len(b)) {
			return true
		}
		got, err := df16EngineDecode(b, hb)
		return err != nil || !bytes.Equal(got, target)
	}
	for name, b := range map[string][]byte{
		"version 4":    func() []byte { b := slices.Clone(blob); b[4] = xdVersionLZRC; return b }(),
		"with a flag":  df29Repayload(t, blob, fi, pay, xdModeStatic|xdModeSplit),
		"with DEFLATE": df29Repayload(t, blob, fi, pay, xdModeStatic|xdModeDeflate),
		"cut":          df29Repayload(t, blob, fi, pay[:len(pay)-1], xdModeStatic),
		"longer":       df29Repayload(t, blob, fi, append(slices.Clone(pay), 0), xdModeStatic),
		"empty":        df29Repayload(t, blob, fi, nil, xdModeStatic),
	} {
		if !refused(b) {
			t.Fatalf("%s: decoded", name)
		}
	}
	r := rand.New(rand.NewPCG(136, 2))
	for range 4000 {
		d := slices.Clone(pay)
		d[r.IntN(len(d))] ^= byte(1 << r.IntN(8))
		df135Bounds(t, &h, f, scLower(&h, f, d))
	}
}

// df135Bounds checks what every reader relies on: operations tile the span, and stay inside the bases and the data.
func df135Bounds(t *testing.T, h *xdHeader, f xdFrame, p *xdProg) {
	if p == nil {
		return
	}
	at := f.tpos
	for i := range p.rel {
		tpos, n, base, off, data := p.op(i)
		if tpos != at || n <= 0 || base >= len(h.bases) || base >= 0 && (off < 0 || off+n > h.bases[base].Size) || base < 0 && int64(len(data)) != n {
			t.Fatalf("operation %d: target %d (want %d), %d bytes, base %d at %d", i, tpos, at, n, base, off)
		}
		at += n
	}
	if at != f.tpos+f.span {
		t.Fatalf("operations end at %d, not %d", at, f.tpos+f.span)
	}
}

func FuzzDF135Program(f *testing.F) {
	b0, target := df25Reloc(137, 20<<10)
	h := xdHeader{ver: xdVersionStat, size: 1 << 20, bases: []xdBaseRef{{Size: 1 << 20}, {Size: 5000}}}
	mk := func(ops []xdOp, nb int) []byte { return new(scEncoder).program(nil, ops, nb) }
	f.Add(mk([]xdOp{{tpos: 100, n: 10, base: -1, lit: target[:10]}, {tpos: 110, n: 70, off: 500}}, 2), uint32(80))
	f.Add(mk([]xdOp{{tpos: 100, n: 3000, off: 77, res: b0[:3000]}, {tpos: 3100, n: 1, base: 1}}, 2), uint32(3001))
	f.Fuzz(func(t *testing.T, z []byte, span uint32) {
		fr := xdFrame{tpos: 100, span: int64(span%(1<<16)) + 1, mode: xdModeStatic, plen: int64(len(z))}
		for nb := 1; nb <= 2; nb++ {
			g := h
			g.bases = h.bases[:nb]
			p := scLower(&g, fr, z)
			df135Bounds(t, &g, fr, p)
			if p != nil {
				ops := p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel))
				if q := scLower(&g, fr, mk(ops, nb)); q == nil || !xdProgSame(p, q) {
					t.Fatal("re-encode does not round-trip")
				}
			}
		}
	})
}

// TestDF135ZW4 recodes windowed records: the same frames and target, a magic older builds refuse, damage never panics.
func TestDF135ZW4(t *testing.T) {
	base, target := df25Reloc(138, 700<<10)
	rec, wp := df30Encode(t, base, target, true, true)
	var out bytes.Buffer
	if ok, err := dwDcoreWRecode(&out, rec, xdCoders{static: true}, 0, 0); !ok || err != nil || out.Len() >= len(rec) {
		t.Fatalf("recode: %v %v, %d -> %d bytes", ok, err, len(rec), out.Len())
	}
	z := out.Bytes()
	if string(z[:4]) != wMagicZW4 {
		t.Fatalf("magic %q", z[:4])
	}
	got, w, err := df30Decode(z, base, wp)
	if err != nil || !bytes.Equal(got, target) || !w.static || !w.coded {
		t.Fatalf("decode: %v", err)
	}
	r := rand.New(rand.NewPCG(138, 1))
	v := dwDcore_newPageView(bytes.NewReader(base), int64(len(base)), wp.PageSize, wp.CachePages)
	var scratch []byte
	for k := range 150 {
		off := r.Int64N(int64(len(target)))
		n := min(int64(len(target))-off, 1+r.Int64N([]int64{64, 4 << 10, 100 << 10}[k%3]))
		if got, err := w.DecodeRangeInto(nil, &scratch, v, off, n); err != nil || !bytes.Equal(got, target[off:off+n]) {
			t.Fatalf("range [%d,+%d): %v", off, n, err)
		}
	}
	// a static segment under the ZW3 magic is not a ZW3 record
	old := slices.Clone(z)
	copy(old, wMagicZW3)
	copy(old[len(old)-dwDcore_wTrailerLen:], dwDcore_w3TrailerMagic)
	if got, _, err := df30Decode(old, base, wp); err == nil && bytes.Equal(got, target) {
		t.Fatal("static segments decoded as ZW3")
	}
	for range 300 {
		d := slices.Clone(z)
		d[r.IntN(len(d))] ^= byte(1 << r.IntN(8))
		if got, _, err := df30Decode(d, base, wp); err == nil && !bytes.Equal(got, target) {
			t.Fatal("damage decoded to other bytes")
		}
	}
	var again bytes.Buffer
	if ok, err := dwDcoreWRecode(&again, z, xdCoders{static: true, lzrc: true}, 0, 0); ok || err != nil {
		t.Fatalf("recoding a ZW4 record: %v %v", ok, err)
	}
}

// TestDF135StaticFrameLifecycle: the serving profile publishes static frames (raising xd5 first); reads, reopen,
// reclamation, transfer (and refusal to a peer without xd5), repair, retirement and replanning stay exact.
func TestDF135StaticFrameLifecycle(t *testing.T) {
	older, v1, v2 := df16History(139, 1<<20)
	l := newAuthLab(t)
	l.put("v0", older)
	l.put("v1", v1)
	l.put("v2", v2)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "mixed"}
	if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	if df25StoreVersions(t, l)[xdVersionStat] == 0 {
		t.Fatalf("no version-5 body published: %v", df25StoreVersions(t, l))
	}
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"xd5"`) {
		t.Fatalf("FORMAT.json does not carry xd5: %s", raw)
	}
	if f := (storeFormat{Features: []string{authXD5Feature, packStaticFeature}}).unknownFeature(); f != "" {
		t.Fatalf("this build does not know %s", f)
	}
	l.exact("static frames")
	l.verifyOK("static frames")
	r := rand.New(rand.NewPCG(5, 135))
	for k := range 60 {
		key := []string{"v0", "v1", "v2"}[k%3]
		want := l.want[key]
		a := r.Int64N(int64(len(want)) - 1)
		b := min(int64(len(want))-1, a+r.Int64N(int64([]int{4 << 10, 64 << 10, 1 << 20}[k%3])))
		if got := repReadAll(t, l.s, l.man(key), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
			t.Fatalf("%s [%d,%d] differs", key, a, b)
		}
	}
	var key string
	var sha [32]byte
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec != nil && rec.Form == authFormDelta {
			if first, err := l.s.casRead(rec.Pieces[0].SHA); err == nil && first[4] == xdVersionStat {
				key, sha = k, rec.SHA
			}
		}
	}
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authXD5Feature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a version-5 closure to a peer without xd5")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported version-5 closure")
	dst.verifyOK("imported version-5 closure")
	if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"xd5"`) {
		t.Fatal("import did not raise xd5")
	}
	l.reclaim()
	l.close()
	l.open()
	l.exact("after reclamation and reopen")
	l.verifyOK("after reopen")
	mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
	l.exact("after repair")
	mustOK(t, l.s.DeleteObject("b", "v0"))
	delete(l.want, "v0")
	if rep := l.optimize(pol); rep.Failed != 0 {
		t.Fatalf("replan: %+v", rep)
	}
	l.exact("after retirement and replanning")
	l.reclaim()
	l.verifyOK("at the end")
}

// TestDF135StaticRecords: repacking writes codec 10 where it is smaller than DEFLATE, never larger than the planner's
// price, behind its feature; reads, spans, reopen, deep verify, damage, repack and the way to the cold tier are exact.
func TestDF135StaticRecords(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := df23NativeObjs()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	s.Close()
	b5Repack(t, dir, repackOptions{}) // ingest packs are raw
	open := func() {
		t.Helper()
		s, err = OpenStore(dir)
		mustOK(t, err)
		b5CheckAll(t, s, objs)
		if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
	}
	open()
	if c := df23Codecs(s); c[packCodecStatic] == 0 {
		t.Fatalf("codecs %v: no static record", c)
	}
	if !slices.Contains(s.formatSnapshot().Features, packStaticFeature) {
		t.Fatal("packstatic not recorded")
	}
	st := s.packSnap()
	var path string
	var e packEntry
	var content []byte
	for sum, loc := range st.primaries() {
		if loc.codec != packCodecStatic {
			continue
		}
		data, err := s.casRead(*sum)
		mustOK(t, err)
		if int64(loc.stored) >= packDeflateLen(data) {
			t.Fatalf("a static record of %d bytes, priced %d", loc.stored, packDeflateLen(data))
		}
		path, e, content = st.packs[loc.pack].path, st.locEntry(*sum, loc), data
	}
	fb07FlipPackByte(t, path, int64(e.off)+int64(e.stored)/2)
	plan, err := scrubSealedPacks(dir, s.formatSnapshot().StoreFormatVersion, 0, 2, "")
	mustOK(t, err)
	report, err := s.repairScrubReport(t.Context(), plan, func(context.Context, string) ([]byte, error) { return content, nil })
	mustOK(t, err)
	if report.RecordsRepaired != 1 || len(report.Unresolved) != 0 {
		t.Fatalf("repair of a static record: %+v", report)
	}
	s.Close()
	open()
	s.Close()
	b5Repack(t, dir, repackOptions{}) // static records are copied, not coded again
	open()
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	open()
	s.Close()
	b5Repack(t, dir, repackOptions{Tier: "cold"})
	open()
	if c := df23Codecs(s); c[packCodecStatic] == 0 || c[packCodecNative] != 0 {
		t.Fatalf("local cold packs hold codecs %v", c)
	}
	s.Close()
}

// TestDF135ColdCoder: cold packs are dense (LZRC) where the store has a remote; without one they are coded like the
// others, and a pack that is dense already stays dense when it is rewritten.
func TestDF135ColdCoder(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	codecs := func(dir string) map[byte]int {
		s, err := OpenStore(dir)
		mustOK(t, err)
		defer s.Close()
		return df23Codecs(s)
	}
	objs := df23NativeObjs()
	if c := codecs(df23Native(t, objs)); c[packCodecStatic] == 0 || c[packCodecNative] != 0 {
		t.Fatalf("local store: codecs %v", c)
	}
	nativeColdLocal = true
	dir := df23Native(t, objs)
	nativeColdLocal = false
	before := codecs(dir)
	if before[packCodecNative] == 0 {
		t.Fatalf("dense store: codecs %v", before)
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.DeleteObject("b", "small"))
	delete(objs, "small")
	if s.denseCold() {
		t.Fatal("a store without a remote asks for dense packs")
	}
	s.Close()
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	b5Repack(t, dir, repackOptions{Tier: "cold"})
	if c := codecs(dir); c[packCodecNative] == 0 || c[packCodecStatic] != 0 {
		t.Fatalf("a dense store after a repack: codecs %v", c)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	b5CheckAll(t, s, objs)
	mustOK(t, os.WriteFile(filepath.Join(dir, remoteConfigName), []byte("{}"), 0o644))
	if !s.denseCold() {
		t.Fatal("a store with a remote does not ask for dense packs")
	}
	mustOK(t, os.Remove(filepath.Join(dir, remoteConfigName)))
}

// Which records become static, and that damage to one is refused by its digest.
func TestDF135StaticRecordChoice(t *testing.T) {
	data := b5Text(140, 90<<10)
	c := newPackCompressor()
	c.static = true
	z, codec := c.encode(data)
	if codec != packCodecStatic {
		t.Fatalf("codec %d", codec)
	}
	sum := sha256.Sum256(data)
	if got, err := decodePackPayload(codec, z, uint32(len(data)), sum, nil); err != nil || !bytes.Equal(got, data) {
		t.Fatal(err)
	}
	for _, p := range []int{0, 1, 5, len(z) / 2, len(z) - 1} {
		d := slices.Clone(z)
		d[p] ^= 0x41
		if _, err := decodePackPayload(codec, d, uint32(len(data)), sum, nil); err == nil {
			t.Fatalf("damage at %d not refused", p)
		}
	}
	// opaque and small records keep their codecs
	if _, codec := c.encode(genRandomBytes(9, 64<<10)); codec != packCodecRaw {
		t.Fatalf("random bytes: codec %d", codec)
	}
	if _, codec := c.encode(data[:3000]); codec != packCodecDeflate {
		t.Fatalf("a small record: codec %d", codec)
	}
}

// TestDF135WithReference: in a pack with a constructed reference (DF132) every record takes the smallest of its three
// codings, and the pack reads, verifies and is repacked exactly.
func TestDF135WithReference(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := map[string][]byte{}
	shared := b5Text(1350, 14<<10)
	for i := range 40 {
		k := string(rune('a'+i%26)) + string(rune('a'+i/26))
		objs["rel/"+k] = slices.Concat(b5Text(uint64(1400+i), 700), shared, b5Text(uint64(1500+i), 700))
		if i < 12 {
			objs["own/"+k] = b5Text(uint64(1600+i), 40<<10)
		}
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	s.Close()
	for range 2 {
		b5Repack(t, dir, repackOptions{})
		s, err = OpenStore(dir)
		mustOK(t, err)
		b5CheckAll(t, s, objs)
		if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		c := df23Codecs(s)
		if c[packCodecRel2] == 0 || c[packCodecStatic] == 0 {
			t.Fatalf("codecs %v: want relative and static records", c)
		}
		for sum, loc := range s.packSnap().primaries() {
			if loc.codec == packCodecRel2 && loc.logical > packPresetMaxRecord {
				b, err := s.casRead(*sum)
				mustOK(t, err)
				if n := len(df135Block(b)); int(loc.stored) > n && loc.logical <= 12*loc.stored {
					t.Fatalf("a relative record of %d bytes, %d as a static block", loc.stored, n)
				}
			}
		}
		s.Close()
	}
}
