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

// df29Encode is the envelope the default policy publishes, with DF29's LZRC frames or without
// (the planned envelope, residual copies on).
func df29Encode(t testing.TB, bases [][]byte, target []byte, lzrc bool) []byte {
	t.Helper()
	p := (AuthPolicy{}).norm()
	p.noLZRCFrames, p.noStaticFrames = !lzrc, true
	srcs := df16Srcs(bases)
	blob, _, err := xdEncodeOpsPol(srcs, df16Match(t, bases, target), target, sha256.Sum256(target), p.xdOpts())
	mustOKTB(t, err)
	return p.xdPublish(blob, srcs, 0, 0)
}

// LZRC frames are chosen frame by frame only where smaller: nothing grows, an envelope without one is
// the version-3 (or older) envelope byte for byte, every envelope decodes exactly (whole and ranges),
// and the hot and warm tiers never write them.
func TestDF29LZRCFrameRoundTrip(t *testing.T) {
	older, base, target := df16History(29, 1<<20)
	b0, b1 := df25Reloc(29, 600<<10)
	rnd := genRandomBytes(29, 600<<10)
	cases := []struct {
		name   string
		bases  [][]byte
		target []byte
		want4  bool
	}{
		{"json", [][]byte{base, older}, target, true},
		{"reloc", [][]byte{b0}, b1, true},
		{"random", [][]byte{rnd}, slices.Concat(rnd[:200<<10], genRandomBytes(30, 5000), rnd[200<<10:]), false},
		{"unrelated", [][]byte{rnd}, genRandomBytes(31, 300<<10), false},
	}
	for _, c := range cases {
		old := df29Encode(t, c.bases, c.target, false)
		blob := df29Encode(t, c.bases, c.target, true)
		n := df25ModeCount(t, blob, xdModeLZRC)
		if len(blob) > len(old) || n == 0 && !bytes.Equal(blob, old) || (n > 0) != (blob[4] == xdVersionLZRC) {
			t.Fatalf("%s: %d LZRC frames, version %d, %d bytes vs %d without", c.name, n, blob[4], len(blob), len(old))
		}
		if c.want4 && n == 0 {
			t.Fatalf("%s: no LZRC frame", c.name)
		}
		hb := df16HeaderBases(t, blob, c.bases)
		if got, err := df16EngineDecode(blob, hb); err != nil || !bytes.Equal(got, c.target) {
			t.Fatalf("%s: decode: %v", c.name, err)
		}
		r := rand.New(rand.NewPCG(29, uint64(len(c.target))))
		for k := 0; k < 60; k++ {
			a := r.Int64N(int64(len(c.target)))
			m := min(int64(len(c.target))-a, 1+r.Int64N(int64([]int{17, 4 << 10, 200 << 10}[k%3])))
			if part, err := df25EngineRead(blob, hb, a, m); err != nil || !bytes.Equal(part, c.target[a:a+m]) {
				t.Fatalf("%s: range [%d,+%d): %v", c.name, a, m, err)
			}
		}
		t.Logf("%s: %d -> %d bytes (%d LZRC frames)", c.name, len(old), len(blob), n)
	}
	srcs := df16Srcs([][]byte{base, older})
	planned, _, err := xdEncodeOpsPol(srcs, df16Match(t, [][]byte{base, older}, target), target, sha256.Sum256(target), (AuthPolicy{}).norm().xdOpts())
	mustOK(t, err)
	for _, tier := range []string{"hot", "warm"} {
		if blob := (AuthPolicy{Tier: tier, noStaticFrames: true}).norm().xdPublish(planned, srcs, 0, 0); !bytes.Equal(blob, planned) {
			t.Fatalf("%s tier wrote LZRC frames", tier)
		}
	}
	// Read rates price each frame's added decode: prohibitive rates keep every DEFLATE frame, and the
	// mixed profile's rates keep a subset of the archive profile's LZRC frames.
	if blob, err := xdRecodeFrames(planned, srcs, xdCoders{lzrc: true}, 1e9, 0); err != nil || !bytes.Equal(blob, planned) {
		t.Fatalf("prohibitive whole-read rate still recoded: %v", err)
	}
	archive, err := xdRecodeFrames(planned, srcs, xdCoders{lzrc: true}, 0, 0)
	mustOK(t, err)
	mp := OptimizePolicy{Profile: "mixed"}.norm()
	mixed, err := xdRecodeFrames(planned, srcs, xdCoders{lzrc: true}, mp.WholeWeight, mp.ReadWeight)
	mustOK(t, err)
	if !(len(archive) <= len(mixed) && len(mixed) <= len(planned)) || df25ModeCount(t, mixed, xdModeLZRC) > df25ModeCount(t, archive, xdModeLZRC) {
		t.Fatalf("archive %d bytes (%d LZRC frames), mixed %d (%d), planned %d", len(archive), df25ModeCount(t, archive, xdModeLZRC), len(mixed), df25ModeCount(t, mixed, xdModeLZRC), len(planned))
	}
	// Primed frames (DF16 dictionaries) recode with their dictionary, and without the bases they are kept.
	dp := (AuthPolicy{DeltaDict: true, DeltaCoding: true, noResidual: true}).norm() // DF30: residual frames outcode primed ones here
	primed, _, err := xdEncodeOpsPol(srcs, df16Match(t, [][]byte{base, older}, target), target, sha256.Sum256(target), dp.xdOpts())
	mustOK(t, err)
	if df25ModeCount(t, primed, xdModeDict) == 0 {
		t.Fatal("no primed frame")
	}
	for _, s := range [][]xdSrc{srcs, nil} {
		blob, err := xdRecodeFrames(primed, s, xdCoders{lzrc: true}, 0, 0)
		mustOK(t, err)
		lz, dict := 0, 0
		h, _, _ := xdParseHeader(blob)
		for _, f := range h.frames {
			if f.mode&(xdModeLZRC|xdModeDict) == xdModeLZRC|xdModeDict {
				lz++
			} else if f.mode&xdModeDict != 0 {
				dict++
			}
		}
		if s != nil && lz == 0 || s == nil && lz != 0 || len(blob) > len(primed) {
			t.Fatalf("bases %d: %d primed LZRC frames, %d primed DEFLATE, %d vs %d bytes", len(s), lz, dict, len(blob), len(primed))
		}
		if got, err := df16EngineDecode(blob, df16HeaderBases(t, blob, [][]byte{base, older})); err != nil || !bytes.Equal(got, target) {
			t.Fatalf("bases %d: primed recode: %v", len(s), err)
		}
		t.Logf("primed: %d -> %d bytes (%d primed LZRC frames)", len(primed), len(blob), lz)
	}
}

// df29LZRCFrame returns an envelope with an LZRC frame and that frame's index.
func df29LZRCFrame(t testing.TB) (blob []byte, fi int, bases [][]byte, target []byte) {
	older, base, target := df16History(30, 600<<10)
	bases = [][]byte{base, older}
	blob = df29Encode(t, bases, target, true)
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	for i, f := range h.frames {
		if f.mode&xdModeLZRC != 0 {
			return blob, i, df16HeaderBases(t, blob, bases), target
		}
	}
	t.Fatal("no LZRC frame")
	return
}

// df29Repayload returns blob with frame fi's payload and mode replaced, header lengths fixed.
func df29Repayload(t testing.TB, blob []byte, fi int, payload []byte, mode byte) []byte {
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	out := append([]byte(nil), blob[:5]...)
	out = binary.AppendUvarint(out, uint64(h.size))
	out = append(out, h.sha[:]...)
	out = append(out, byte(len(h.bases)))
	for _, b := range h.bases {
		out = append(out, b.SHA[:]...)
		out = binary.AppendUvarint(out, uint64(b.Size))
	}
	out = binary.AppendUvarint(out, uint64(len(h.frames)))
	var pays [][]byte
	for i, f := range h.frames {
		p, m := blob[f.poff:f.poff+f.plen], f.mode
		if i == fi {
			p, m = payload, mode
		}
		out = binary.AppendUvarint(out, uint64(f.span))
		out = append(out, m)
		out = binary.AppendUvarint(out, uint64(len(p)))
		pays = append(pays, p)
	}
	for _, p := range pays {
		out = append(out, p...)
	}
	return out
}

func TestDF29LZRCFrameRejectsMalformed(t *testing.T) {
	blob, fi, hb, target := df29LZRCFrame(t)
	h, _, err := xdParseHeader(blob)
	mustOK(t, err)
	f := h.frames[fi]
	pay, mode := blob[f.poff:f.poff+f.plen], f.mode
	decodes := func(b []byte) bool {
		if h, more, err := xdParseHeader(b); err != nil || more || h.total != int64(len(b)) {
			return false
		}
		got, err := df16EngineDecode(b, hb)
		return err == nil && bytes.Equal(got, target)
	}
	if !decodes(df29Repayload(t, blob, fi, pay, mode)) {
		t.Fatal("identity rewrite does not decode")
	}
	// The LZRC section: after a dictionary descriptor when the frame is primed.
	head := 0
	if mode&xdModeDict != 0 {
		_, rest, err := xdParseDictDesc(&h, pay)
		mustOK(t, err)
		head = len(pay) - len(rest)
	}
	n, w := binary.Uvarint(pay[head:])
	stream := pay[head+w:]
	withLen := func(m uint64, s []byte) []byte {
		return slices.Concat(pay[:head], binary.AppendUvarint(nil, m), s)
	}
	cases := map[string][]byte{
		"v3 envelope":    func() []byte { b := slices.Clone(blob); b[4] = xdVersionResid; return b }(),
		"deflate too":    df29Repayload(t, blob, fi, pay, mode|xdModeDeflate),
		"unknown flag":   df29Repayload(t, blob, fi, pay, mode|64),
		"flag dropped":   df29Repayload(t, blob, fi, pay, mode&^xdModeLZRC),
		"length short":   df29Repayload(t, blob, fi, withLen(n-1, stream), mode),
		"length long":    df29Repayload(t, blob, fi, withLen(n+1, stream), mode),
		"length zero":    df29Repayload(t, blob, fi, withLen(0, stream), mode),
		"length huge":    df29Repayload(t, blob, fi, withLen(1<<40, stream), mode),
		"stream short":   df29Repayload(t, blob, fi, withLen(n, stream[:len(stream)-1]), mode),
		"stream long":    df29Repayload(t, blob, fi, withLen(n, append(slices.Clone(stream), 0)), mode),
		"stream damaged": df29Repayload(t, blob, fi, withLen(n, func() []byte { s := slices.Clone(stream); s[len(s)/2] ^= 0x10; return s }()), mode),
		"empty payload":  df29Repayload(t, blob, fi, nil, mode),
	}
	if mode&xdModeDict == 0 {
		cases["dict flag without descriptor"] = df29Repayload(t, blob, fi, pay, mode|xdModeDict)
	} else {
		cases["descriptor dropped"] = df29Repayload(t, blob, fi, pay[head:], mode&^xdModeDict)
	}
	for name, b := range cases {
		if decodes(b) {
			t.Fatalf("%s: decoded", name)
		}
	}
}

// FuzzDF29XDLZRC drives the LZRC frame decoder with arbitrary payloads and dictionaries: it must never
// panic, never return more than its limit, and round-trip what the encoder writes.
func FuzzDF29XDLZRC(f *testing.F) {
	_, base, _ := df16History(31, 8<<10)
	for _, prog := range [][]byte{base[:4000], []byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab")} {
		if p := xdLZRCPayload(prog, nil, len(prog)); p != nil {
			f.Add(p, []byte(nil), uint16(len(prog)))
		}
		if p := xdLZRCPayload(prog, base[4000:6000], len(prog)); p != nil {
			f.Add(p, base[4000:6000], uint16(len(prog)))
		}
	}
	f.Add([]byte{5, 0, 0, 0, 0, 0}, []byte(nil), uint16(16))
	f.Fuzz(func(t *testing.T, payload, dict []byte, limit uint16) {
		dict = dict[:min(len(dict), xdDictMax)]
		prog, err := xdLZRCDecode(payload, dict, int64(limit))
		if err != nil {
			return
		}
		if len(prog) == 0 || len(prog) > int(limit) {
			t.Fatalf("decoded %d bytes, limit %d", len(prog), limit)
		}
		if p := xdLZRCPayload(prog, dict, len(prog)+len(prog)/2+64); p != nil {
			if back, err := xdLZRCDecode(p, dict, int64(len(prog))); err != nil || !bytes.Equal(back, prog) {
				t.Fatalf("re-encode does not round-trip: %v", err)
			}
		}
	})
}

// TestDF29LZRCFrameLifecycle: the default optimizer publishes LZRC-framed bodies (raising xd4 first);
// reads, reopen, reclamation, transfer (and refusal to a peer without xd4), repair, tier relocation,
// retirement, prune and replanning all stay exact.
func TestDF29LZRCFrameLifecycle(t *testing.T) {
	older, v1, v2 := df16History(32, 1<<20)
	l := newAuthLab(t)
	l.put("v0", older)
	l.put("v1", v1)
	l.put("v2", v2)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05, noStaticFrames: true}, Profile: "archive"}
	rep := l.optimize(pol)
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	if df25StoreVersions(t, l)[xdVersionLZRC] == 0 {
		t.Fatalf("no version-4 body published: %v", df25StoreVersions(t, l))
	}
	// The planner priced DEFLATE frames: the published store is smaller than the plan, never larger.
	g, err := l.s.rgBuild(context.Background(), b6Policy(pol).norm())
	mustOK(t, err)
	g.partition()
	if m := newRGEval(g, g.currentSel()).state("m", false); m.Bytes >= rep.Planned.Bytes {
		t.Fatalf("materialized model %d bytes, plan %d: LZRC frames saved nothing", m.Bytes, rep.Planned.Bytes)
	}
	g.close()
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"xd4"`) {
		t.Fatalf("FORMAT.json does not carry xd4: %s", raw)
	}
	if f := (storeFormat{Features: []string{authXD4Feature}}).unknownFeature(); f != "" {
		t.Fatalf("this build does not know %s", f)
	}
	l.exact("lzrc frames")
	l.verifyOK("lzrc frames")
	r := rand.New(rand.NewPCG(5, 29))
	for k := 0; k < 60; k++ {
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
			if first, err := l.s.casRead(rec.Pieces[0].SHA); err == nil && first[4] == xdVersionLZRC {
				key, sha = k, rec.SHA
			}
		}
	}
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authXD4Feature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a version-4 closure to a peer without xd4")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported version-4 closure")
	dst.verifyOK("imported version-4 closure")
	if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"xd4"`) {
		t.Fatal("import did not raise xd4")
	}
	l.reclaim()
	l.close()
	l.open()
	l.exact("after reclamation and reopen")
	l.verifyOK("after reopen")
	mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
	l.exact("after repair")
	l.offline(func() {
		_, err := tierMove(l.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, err)
	})
	l.exact("cold tier")
	for _, k := range []string{"v0", "v1"} {
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	l.reclaim()
	l.exact("survivor over retained bases")
	if rep := l.optimize(pol); rep.Failed != 0 {
		t.Fatalf("replan: %+v", rep)
	}
	l.reclaim()
	l.exact("after replanning")
	l.verifyOK("after replanning")
}
