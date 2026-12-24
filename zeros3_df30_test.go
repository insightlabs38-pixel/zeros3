package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// df30Encode is the windowed record of target over base with 64 KiB frames and 16 KiB segments: ZW2, or
// ZW3 (coded) with or without residual copies.
func df30Encode(t testing.TB, base, target []byte, coded, resid bool) ([]byte, dwDcoreWParams) {
	t.Helper()
	wp := configuredAuthWParams(2, int64(len(base)), authWindowTuning{windowKiB: 64, segmentKiB: 16})
	wp.Coded, wp.Resid, wp.Demote = coded, resid, resid
	idx, err := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), wp.Anchor, wp.Workers, nil)
	mustOKTB(t, err)
	var rec bytes.Buffer
	_, err = dwDcoreWEncode(&rec, bytes.NewReader(target), int64(len(target)), bytes.NewReader(base), int64(len(base)), idx, wp)
	mustOKTB(t, err)
	return rec.Bytes(), wp
}

// df30Decode opens rec and decodes it whole over base.
func df30Decode(rec, base []byte, wp dwDcoreWParams) ([]byte, *dwDcoreWRecord, error) {
	w, err := dwDcoreOpenWRecord(bytes.NewReader(rec), int64(len(rec)))
	if err != nil {
		return nil, nil, err
	}
	var out bytes.Buffer
	_, err = w.Decode(&out, bytes.NewReader(base), wp)
	return out.Bytes(), w, err
}

// TestDF30ZW3RoundTrip: ZW3 records (with and without residual copies) decode exactly, whole and by range
// across segment and frame boundaries; on relocated code they are much smaller than ZW2; the publish-time
// LZRC recode keeps the target, frame digests and every range exact, and refuses ZW2 and unpaid segments.
func TestDF30ZW3RoundTrip(t *testing.T) {
	base, target := df25Reloc(30, 600<<10)
	target = append(target, make([]byte, 3000)...) // a zero run and a short last segment
	sizes := map[string]int{}
	recs := map[string][]byte{}
	var wp dwDcoreWParams
	for _, v := range []struct {
		name         string
		coded, resid bool
	}{{"zw2", false, false}, {"zw3", true, false}, {"zw3r", true, true}} {
		rec, p := df30Encode(t, base, target, v.coded, v.resid)
		wp = p
		got, w, err := df30Decode(rec, base, p)
		if err != nil || !bytes.Equal(got, target) {
			t.Fatalf("%s: decode: %v", v.name, err)
		}
		if w.coded != v.coded || !w.segmented || w.Frames() < 8 {
			t.Fatalf("%s: coded %v segmented %v frames %d", v.name, w.coded, w.segmented, w.Frames())
		}
		sizes[v.name], recs[v.name] = len(rec), rec
	}
	if sizes["zw3r"]*5 > sizes["zw2"]*3 || sizes["zw3"] > sizes["zw2"] {
		t.Fatalf("record sizes %v: residual copies should save at least 40%% of ZW2 on relocated code", sizes)
	}
	r := rand.New(rand.NewPCG(30, 1))
	checkRanges := func(name string, rec []byte) {
		w, err := dwDcoreOpenWRecord(bytes.NewReader(rec), int64(len(rec)))
		mustOKTB(t, err)
		v := dwDcore_newPageView(bytes.NewReader(base), int64(len(base)), wp.PageSize, wp.CachePages)
		var scratch []byte
		for k := 0; k < 200; k++ {
			off := r.Int64N(int64(len(target)))
			if k%4 == 0 { // straddle a segment boundary
				off = max(0, min(int64(len(target))-1, (off/(16<<10))*(16<<10)-int64(r.IntN(40))))
			}
			n := min(int64(len(target))-off, 1+r.Int64N([]int64{64, 4 << 10, 100 << 10}[k%3]))
			got, err := w.DecodeRangeInto(nil, &scratch, v, off, n)
			if err != nil || !bytes.Equal(got, target[off:off+n]) {
				t.Fatalf("%s: range [%d,+%d): %v", name, off, n, err)
			}
		}
	}
	checkRanges("zw3r", recs["zw3r"])
	var lz bytes.Buffer
	ok, err := dwDcoreWRecode(&lz, recs["zw3r"], xdCoders{lzrc: true}, 0, 0)
	if err != nil || !ok || lz.Len() >= len(recs["zw3r"]) {
		t.Fatalf("LZRC recode: ok %v err %v, %d -> %d bytes", ok, err, len(recs["zw3r"]), lz.Len())
	}
	got, w, err := df30Decode(lz.Bytes(), base, wp)
	if err != nil || !bytes.Equal(got, target) {
		t.Fatalf("LZRC record: %v", err)
	}
	w0, _ := dwDcoreOpenWRecord(bytes.NewReader(recs["zw3r"]), int64(len(recs["zw3r"])))
	lzSegs := 0
	for i := range w.Frames() {
		if w.frames[i].sum != w0.frames[i].sum || w.frames[i].tlen != w0.frames[i].tlen {
			t.Fatalf("frame %d identity changed by the recode", i)
		}
		segs, err := w.segments(i)
		mustOKTB(t, err)
		for _, sg := range segs {
			if sg.mode&xdModeLZRC != 0 {
				lzSegs++
			}
		}
	}
	if lzSegs == 0 {
		t.Fatal("no LZRC segment")
	}
	checkRanges("zw3r+lzrc", lz.Bytes())
	var again bytes.Buffer
	if ok, err := dwDcoreWRecode(&again, lz.Bytes(), xdCoders{lzrc: true}, 0, 0); ok || err != nil || again.Len() != 0 {
		t.Fatalf("recoding an LZRC record again: ok %v err %v", ok, err)
	}
	if ok, err := dwDcoreWRecode(&again, recs["zw2"], xdCoders{lzrc: true}, 0, 0); ok || err != nil || again.Len() != 0 {
		t.Fatalf("recoding a ZW2 record: ok %v err %v", ok, err)
	}
	if ok, err := dwDcoreWRecode(&again, recs["zw3r"], xdCoders{lzrc: true}, 1e9, 1e9); ok || err != nil {
		t.Fatalf("a recode that cannot pay for its decode changed the record: ok %v err %v", ok, err)
	}
	// The in-memory residual program and the windowed one read the same base bytes the same way.
	if sizes["zw3r"] > len(df25Encode(t, [][]byte{base}, target, true))*3/2 {
		t.Fatalf("ZW3 %d bytes is far above the in-memory residual envelope", sizes["zw3r"])
	}
}

// TestDF30ZW3Malformed: damaged ZW3 records are refused (or, where a damaged byte is not authenticated by
// structure, caught by the frame digest), never decoded to other bytes and never a panic.
func TestDF30ZW3Malformed(t *testing.T) {
	base, target := df25Reloc(31, 200<<10)
	rec, wp := df30Encode(t, base, target, true, true)
	var lz bytes.Buffer
	if ok, err := dwDcoreWRecode(&lz, rec, xdCoders{lzrc: true}, 0, 0); !ok || err != nil {
		t.Fatalf("recode: %v %v", ok, err)
	}
	for _, src := range [][]byte{rec, lz.Bytes()} {
		w, err := dwDcoreOpenWRecord(bytes.NewReader(src), int64(len(src)))
		mustOKTB(t, err)
		segs, err := w.segments(0)
		mustOKTB(t, err)
		// the directory's first mode byte: after the directory length, count and first target length
		_, k := binaryUvarint(src[w.pstart[0]:])
		_, k2 := binaryUvarint(src[w.pstart[0]+int64(k):])
		_, k3 := binaryUvarint(src[w.pstart[0]+int64(k+k2):])
		at := w.pstart[0] + int64(k+k2+k3)
		if src[at] != segs[0].mode {
			t.Fatalf("mode byte at %d is %d, directory says %d", at, src[at], segs[0].mode)
		}
		for _, m := range []byte{xdModeDict | xdModeDeflate, 64, xdModeDeflate | xdModeLZRC, 128, xdModeResid | xdModeLZRC ^ segs[0].mode} {
			bad := slices.Clone(src)
			bad[at] = m
			if got, _, err := df30Decode(bad, base, wp); err == nil && !bytes.Equal(got, target) {
				t.Fatalf("mode %d decoded to other bytes", m)
			} else if err == nil && m != segs[0].mode {
				t.Fatalf("mode %d (was %d) decoded", m, segs[0].mode)
			}
		}
		r := rand.New(rand.NewPCG(31, 2))
		for k := 0; k < 400; k++ {
			bad := slices.Clone(src)
			i := r.IntN(len(bad))
			bad[i] ^= byte(1 + r.IntN(255))
			if got, _, err := df30Decode(bad, base, wp); err == nil && !bytes.Equal(got, target) {
				t.Fatalf("byte %d damaged: decoded to other bytes", i)
			}
		}
		for _, cut := range []int{len(src) - 1, len(src) / 2, 8} {
			if _, _, err := df30Decode(src[:cut], base, wp); err == nil {
				t.Fatalf("a record cut to %d bytes decoded", cut)
			}
		}
		// a wrong base (one byte changed under a copied range) fails the frame digest
		wrong := slices.Clone(base)
		wrong[len(wrong)/2] ^= 1
		if _, _, err := df30Decode(src, wrong, wp); err == nil {
			t.Fatal("decoded over a changed base")
		}
	}
}

func binaryUvarint(b []byte) (uint64, int) {
	var v uint64
	for i, c := range b {
		v |= uint64(c&0x7f) << (7 * i)
		if c < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

// FuzzDF30ZW3: any record opens, decodes and range-decodes over the fixed base without a panic, and a
// record that decodes yields its declared length and digest.
func FuzzDF30ZW3(f *testing.F) {
	base, target := df25Reloc(32, 40<<10)
	wp := configuredAuthWParams(1, int64(len(base)), authWindowTuning{windowKiB: 4, segmentKiB: 1})
	for _, resid := range []bool{false, true} {
		wp.Coded, wp.Resid, wp.Demote = true, resid, resid
		idx, _ := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), wp.Anchor, 1, nil)
		var rec bytes.Buffer
		if _, err := dwDcoreWEncode(&rec, bytes.NewReader(target[:12<<10]), 12<<10, bytes.NewReader(base), int64(len(base)), idx, wp); err != nil {
			f.Fatal(err)
		}
		f.Add(rec.Bytes())
		var lz bytes.Buffer
		if ok, _ := dwDcoreWRecode(&lz, rec.Bytes(), xdCoders{lzrc: true}, 0, 0); ok {
			f.Add(lz.Bytes())
		}
	}
	f.Fuzz(func(t *testing.T, rec []byte) {
		got, w, err := df30Decode(rec, base, wp)
		if err == nil && (int64(len(got)) != w.Size || sha256.Sum256(got) != w.SHA) {
			t.Fatalf("decoded %d bytes, record declares %d", len(got), w.Size)
		}
		if w == nil || w.Size == 0 {
			return
		}
		v := dwDcore_newPageView(bytes.NewReader(base), int64(len(base)), wp.PageSize, wp.CachePages)
		var scratch []byte
		_, _ = w.DecodeRangeInto(nil, &scratch, v, w.Size/3, min(w.Size-w.Size/3, 5000))
	})
}

// TestDF30WindowedLifecycle: the default optimizer publishes ZW3 windowed bodies with residual copies and,
// in the archive profile, LZRC segments (raising zw3 first; the published store is smaller than the plan);
// reads, reopen, reclamation, transfer (and refusal to a peer without zw3), repair, tier relocation,
// retirement, prune and replanning all stay exact.
func TestDF30WindowedLifecycle(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	defer func(a, b, c int64) { authWindowMin, authWindowSize, authSegmentSize = a, b, c }(authWindowMin, authWindowSize, authSegmentSize)
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	v0, v1 := df25Reloc(33, 3<<20)
	_, v2 := df25Reloc(33, 3<<20)
	v2 = slices.Clone(v2)
	for i := 5000; i < len(v2); i += 40013 {
		v2[i] ^= 0x5a
	}
	l := newAuthLab(t)
	l.put("v0", v0)
	l.put("v1", v1)
	l.put("v2", v2)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05, noStaticFrames: true}, Profile: "archive"}
	rep := l.optimize(pol)
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	var key string
	var sha [32]byte
	lzrc := false
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		b, _, err := l.s.newAuthCtx().body(rec.SHA, 0, 1)
		mustOK(t, err)
		wb, ok := b.(*authWinBody)
		if !ok || !wb.wr.coded {
			t.Fatalf("%s: delta body is not ZW3 (%T)", k, b)
		}
		key, sha = k, rec.SHA
		for i := range wb.wr.Frames() {
			segs, err := wb.wr.segments(i)
			mustOK(t, err)
			for _, sg := range segs {
				lzrc = lzrc || sg.mode&xdModeLZRC != 0
			}
		}
	}
	if key == "" || !lzrc {
		t.Fatalf("no ZW3 body with LZRC segments (key %q)", key)
	}
	g, err := l.s.rgBuild(context.Background(), b6Policy(pol).norm())
	mustOK(t, err)
	g.partition()
	if m := newRGEval(g, g.currentSel()).state("m", false); m.Bytes >= rep.Planned.Bytes {
		t.Fatalf("materialized model %d bytes, plan %d: LZRC segments saved nothing", m.Bytes, rep.Planned.Bytes)
	}
	g.close()
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"zw3"`) || strings.Contains(string(raw), `"zw2"`) {
		t.Fatalf("FORMAT.json features: %s", raw)
	}
	l.exact("zw3")
	l.verifyOK("zw3")
	r := rand.New(rand.NewPCG(33, 30))
	for k := 0; k < 60; k++ {
		key := []string{"v0", "v1", "v2"}[k%3]
		want := l.want[key]
		a := r.Int64N(int64(len(want)) - 1)
		b := min(int64(len(want))-1, a+r.Int64N(int64([]int{4 << 10, 64 << 10, 1 << 20}[k%3])))
		if got := repReadAll(t, l.s, l.man(key), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
			t.Fatalf("%s [%d,%d] differs", key, a, b)
		}
	}
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authZW3Feature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a ZW3 closure to a peer without zw3")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported ZW3 closure")
	dst.verifyOK("imported ZW3 closure")
	if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"zw3"`) {
		t.Fatal("import did not raise zw3")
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

// TestDF30WindowedAblation: noWindowCoding keeps the DF29 behaviour (ZW2 bodies, zw2 feature, no zw3).
func TestDF30WindowedAblation(t *testing.T) {
	defer func(a, b, c int64) { authWindowMin, authWindowSize, authSegmentSize = a, b, c }(authWindowMin, authWindowSize, authSegmentSize)
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	v0, v1 := df25Reloc(34, 2<<20)
	l := newAuthLab(t)
	l.put("v0", v0)
	l.put("v1", v1)
	rep := l.optimize(OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MinSaving: .05, noWindowCoding: true}, Profile: "archive"})
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"zw2"`) || strings.Contains(string(raw), `"zw3"`) {
		t.Fatalf("FORMAT.json features: %s", raw)
	}
	l.exact("zw2 ablation")
}

// TestDF30WindowPanel (lab, DF30_PAIRS=base:target,...; DF30_OUT=jsonl) measures windowed records of authentic
// pairs: ZW2, ZW3 without and with residual copies, at several anchor densities, against the in-memory XD
// envelope of the same pair. Every record is decoded back and compared with the target.
func TestDF30WindowPanel(t *testing.T) {
	pairs := os.Getenv("DF30_PAIRS")
	if pairs == "" {
		t.Skip("DF30_PAIRS not set (lab panel)")
	}
	var out *os.File
	if p := os.Getenv("DF30_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		out = f
	}
	for _, pr := range strings.Split(pairs, ",") {
		bp, tp, _ := strings.Cut(pr, ":")
		base, err := os.ReadFile(bp)
		if err != nil {
			t.Fatal(err)
		}
		target, err := os.ReadFile(tp)
		if err != nil {
			t.Fatal(err)
		}
		emit := func(row map[string]any) {
			row["base"], row["target"] = bp[strings.LastIndex(bp, "/")+1:], tp[strings.LastIndex(tp, "/")+1:]
			b, _ := json.Marshal(row)
			t.Log(string(b))
			if out != nil {
				out.Write(append(b, '\n'))
			}
		}
		anchors := []int{8, 0, 64} // 8: the planner's default (B7); 0: authWParams (1 KiB, the migrator's)
		if a := os.Getenv("DF30_ANCHORS"); a != "" {
			anchors = nil
			for _, f := range strings.Split(a, ",") {
				n, _ := strconv.Atoi(f)
				anchors = append(anchors, n)
			}
		}
		for _, anchor := range anchors {
			for _, v := range []struct {
				name         string
				coded, resid bool
			}{{"zw2", false, false}, {"zw3", true, false}, {"zw3r", true, true}} {
				wp := configuredAuthWParams(4, int64(len(base)), authWindowTuning{anchorBytes: anchor})
				wp.Coded, wp.Resid, wp.Demote = v.coded, v.resid, v.resid
				t0 := time.Now()
				idx, err := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), wp.Anchor, wp.Workers, nil)
				if err != nil {
					t.Fatal(err)
				}
				var rec bytes.Buffer
				st, err := dwDcoreWEncode(&rec, bytes.NewReader(target), int64(len(target)), bytes.NewReader(base), int64(len(base)), idx, wp)
				if err != nil {
					t.Fatal(err)
				}
				enc := time.Since(t0)
				w, err := dwDcoreOpenWRecord(bytes.NewReader(rec.Bytes()), int64(rec.Len()))
				if err != nil {
					t.Fatal(err)
				}
				var back bytes.Buffer
				t1 := time.Now()
				if _, err := w.Decode(&back, bytes.NewReader(base), wp); err != nil || !bytes.Equal(back.Bytes(), target) {
					t.Fatalf("%s: decode mismatch: %v", v.name, err)
				}
				emit(map[string]any{"variant": v.name, "anchor": anchor, "record": rec.Len(), "literal": st.LiteralBytes,
					"copy": st.CopyBytes, "encode_s": enc.Seconds(), "decode_s": time.Since(t1).Seconds()})
			}
		}
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		if err != nil {
			t.Fatal(err)
		}
		srcs := []xdSrc{{sha256.Sum256(base), base}}
		for _, resid := range []bool{false, true} {
			t0 := time.Now()
			blob, _, err := xdEncodeOpsPol(srcs, xdFromDw(x.MatchLocal(target, 0)), target, sha256.Sum256(target),
				xdEncOpts{span: 128 << 10, coding: true, resid: resid, demote: resid})
			if err != nil {
				t.Fatal(err)
			}
			emit(map[string]any{"variant": "xd", "resid": resid, "record": len(blob), "encode_s": time.Since(t0).Seconds()})
		}
	}
}

// TestDF30CanonPasses (lab, DF30_CANON=file,file,...): two default optimize passes with canonical streams
// over the given containers, reporting per-pass CPU, the canonical stage's own report and plan-cache hits.
// Run with -test.cpuprofile to attribute the canonical analysis.
func TestDF30CanonPasses(t *testing.T) {
	files := os.Getenv("DF30_CANON")
	if files == "" {
		t.Skip("DF30_CANON not set (lab)")
	}
	l := newAuthLab(t)
	for i, f := range strings.Split(files, ",") {
		b, err := os.ReadFile(f)
		mustOK(t, err)
		l.put(fmt.Sprintf("c%d", i), b)
	}
	for pass := 0; pass < 2; pass++ {
		p := OptimizePolicy{Profile: "archive"}
		p.Canonical = true
		t0 := time.Now()
		rep, err := l.s.AuthorityOptimize(context.Background(), p)
		mustOK(t, err)
		b, _ := json.Marshal(map[string]any{"pass": pass, "wall_s": time.Since(t0).Seconds(), "canon": rep.Canon, "reuse": rep.Reuse, "planned": rep.Planned.Bytes})
		t.Log(string(b))
	}
}

// TestDF30CanonCache (F9-006): a repeated plan of gzip containers reuses the cached canonical analysis
// (no exact re-encoding) and plans the same bytes; a damaged cache is a miss with the same plan; a stream
// that does not match the cached identity is refused; publication from a cached plan constructs and proves
// the recipe again and stays exact.
func TestDF30CanonCache(t *testing.T) {
	l := newAuthLab(t)
	v1 := b8Tree(3, 18)
	v2 := b8Edit(v1, 7)
	v3 := b8Edit(v2, 11)
	for i, v := range [][]b8File{v1, v2, v3} {
		l.put(fmt.Sprintf("rel/v%d.tar.gz", i+1), b8Gzip(t, b8Tar(t, v, 1700000000+int64(i)*100), 6))
	}
	pol := OptimizePolicy{Profile: "archive"}
	pol.AllowRep, pol.Canonical, pol.MaxDepth = true, true, 2
	plan := func(stage string) OptimizeReport {
		rep := l.optimize(pol)
		if rep.Canon == nil || rep.Canon.Containers != 3 || rep.Canon.Rejected != 0 {
			t.Fatalf("%s: canonical analysis %+v", stage, rep.Canon)
		}
		return rep
	}
	first := plan("first")
	if first.Canon.CacheHits != 0 {
		t.Fatalf("first pass hit %d", first.Canon.CacheHits)
	}
	second := plan("second")
	if second.Canon.CacheHits != 3 || second.Planned.Bytes != first.Planned.Bytes || second.Canon.Streams != first.Canon.Streams {
		t.Fatalf("second pass: %d hits, planned %d vs %d", second.Canon.CacheHits, second.Planned.Bytes, first.Planned.Bytes)
	}
	if second.Canon.Seconds >= first.Canon.Seconds {
		t.Logf("canonical stage %.3f s cached vs %.3f s (timing is informative only)", second.Canon.Seconds, first.Canon.Seconds)
	}
	// damage every plan-cache entry: misses, the same plan
	ents, err := os.ReadDir(filepath.Join(l.dir, rgPlanCacheDir))
	mustOK(t, err)
	for _, e := range ents {
		p := filepath.Join(l.dir, rgPlanCacheDir, e.Name())
		b, err := os.ReadFile(p)
		if err == nil && len(b) > 60 {
			b[50] ^= 0xff
			mustOK(t, os.WriteFile(p, b, 0o644))
		}
	}
	third := plan("damaged cache")
	if third.Canon.CacheHits != 0 || third.Planned.Bytes != first.Planned.Bytes {
		t.Fatalf("damaged cache: %d hits, planned %d vs %d", third.Canon.CacheHits, third.Planned.Bytes, first.Planned.Bytes)
	}
	// the stream rebuild checks the cached identity
	man := l.man("rel/v1.tar.gz")
	tar1 := b8Tar(t, v1, 1700000000)
	c, err := l.s.canonInflate(man, sha256.Sum256(tar1), int64(len(tar1)), nil)
	mustOK(t, err)
	got := make([]byte, len(tar1))
	if _, err := c.File.ReadAt(got, 0); err != nil || !bytes.Equal(got, tar1) {
		t.Fatalf("inflated stream differs: %v", err)
	}
	c.close()
	for _, bad := range []struct {
		sha  [32]byte
		size int64
	}{{sha256.Sum256(tar1[1:]), int64(len(tar1))}, {sha256.Sum256(tar1), int64(len(tar1)) - 1}, {sha256.Sum256(tar1), int64(len(tar1)) + 1}} {
		if c, err := l.s.canonInflate(man, bad.sha, bad.size, nil); err == nil {
			c.close()
			t.Fatal("a stream that differs from the cached identity was accepted")
		}
	}
	// publish from a cached plan
	plan("rewarm")
	pol.Apply = true
	rep := plan("apply")
	if rep.Canon.CacheHits != 3 || rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("apply from a cached plan: hits %d applied %d failed %d: %+v", rep.Canon.CacheHits, rep.Applied, rep.Failed, rep.Changes)
	}
	forms := b8Forms(t, l)
	for k := range l.want {
		if r := forms[k]; r == nil || r.Form != authFormRep {
			t.Fatalf("%s: not a canonical record: %+v", k, r)
		}
	}
	l.exact("applied from cache")
	l.verifyOK("applied from cache")
	l.reclaim()
	l.close()
	l.open()
	l.exact("reopened")
}

// TestDF30ApproxProbe (lab, DF30_PAIRS=base:target,...; DF30_OUT=jsonl) screens approximate-match nomination
// beyond exact seeds. It takes the default in-memory program of each pair, removes what residual extension
// already carries (xdResidReach from both neighbouring copies, as xdResidProgram) and asks how many of the
// remaining literal runs of at least 32 bytes a transform-tolerant seed would place on a base diagonal whose
// residual is mostly zero: "wdiff" hashes eight consecutive 32-bit word differences (invariant to a constant
// added to every word, e.g. relocated addresses), "spaced" hashes the three high bytes of four words (one
// changed low byte per word). Base keys are sampled by content (1 in 8) so the table is bounded. A
// candidate is admitted only when at least half of its residual bytes are zero; the gain is the DEFLATE-6
// size of all remaining literals against the same stream with admitted runs replaced by their residuals.
// Nomination only: nothing here is a proof, and no engine path uses it (the engine prototype, rule 6 at
// 6d6a599, was removed: see testing-harnesses/deep-frontier/DF30).
func TestDF30ApproxProbe(t *testing.T) {
	pairs := os.Getenv("DF30_PAIRS")
	if pairs == "" {
		t.Skip("DF30_PAIRS not set (lab probe)")
	}
	var out *os.File
	if p := os.Getenv("DF30_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		mustOK(t, err)
		defer f.Close()
		out = f
	}
	le := func(b []byte, i int) uint32 {
		return uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24
	}
	keys := map[string]func(b []byte, i int) uint64{
		"wdiff": func(b []byte, i int) uint64 {
			h := uint64(14695981039346656037)
			for k := 0; k < 8; k++ {
				h = (h ^ uint64(le(b, i+4*k+4)-le(b, i+4*k))) * 1099511628211
			}
			return h
		},
		"spaced": func(b []byte, i int) uint64 {
			h := uint64(14695981039346656037)
			for k := 0; k < 16; k++ {
				if k%4 != 0 {
					h = (h ^ uint64(b[i+k])) * 1099511628211
				}
			}
			return h
		},
	}
	const span = 36 // bytes a key reads
	smask := uint64(7)
	if v, err := strconv.Atoi(os.Getenv("DF30_SAMPLE")); err == nil && v > 0 {
		smask = uint64(v) - 1
	}
	for _, pr := range strings.Split(pairs, ",") {
		bp, tp, _ := strings.Cut(pr, ":")
		base, err := os.ReadFile(bp)
		mustOK(t, err)
		target, err := os.ReadFile(tp)
		mustOK(t, err)
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		mustOK(t, err)
		ops := xdFromDw(x.MatchLocal(target, 0))
		srcs := []xdSrc{{sha256.Sum256(base), base}}
		rec, _, err := xdEncodeOpsPol(srcs, ops, target, sha256.Sum256(target), xdEncOpts{span: 128 << 10, coding: true, resid: true, demote: true})
		mustOK(t, err)
		// literal runs left after residual extension
		type run struct{ tpos, n int64 }
		var runs []run
		var litTotal, residCarried int64
		for i, op := range ops {
			if op.base >= 0 {
				continue
			}
			lit, lf, lb := op.lit, 0, 0
			litTotal += int64(len(lit))
			if i > 0 && ops[i-1].base >= 0 {
				if e := ops[i-1].off + ops[i-1].n; e < int64(len(base)) {
					lf = xdResidReach(lit, base[e:min(e+int64(len(lit)), int64(len(base)))], false)
				}
			}
			if i+1 < len(ops) && ops[i+1].base >= 0 {
				nx := ops[i+1]
				s := max(0, nx.off-int64(len(lit)-lf))
				lb = xdResidReach(lit[lf:], base[s:nx.off], true)
			}
			residCarried += int64(lf + lb)
			if m := len(lit) - lf - lb; m > 0 {
				runs = append(runs, run{op.tpos + int64(lf), int64(m)})
			}
		}
		var left []byte
		for _, r := range runs {
			left = append(left, target[r.tpos:r.tpos+r.n]...)
		}
		leftZ := len(xdDeflate(left, 6))
		for name, key := range keys {
			t0 := time.Now()
			tab := map[uint64]int64{}
			for i := 0; i+span <= len(base); i++ {
				if h := key(base, i); h&smask == 0 {
					tab[h] = int64(i)
				}
			}
			alt := [3][]byte{} // admission at >= 1/2 and >= 3/4 zero residual bytes, >= 3/4 explained
			var nominated, verified int64
			var admitted, admittedBytes [3]int64
			for _, r := range runs {
				tb := target[r.tpos : r.tpos+r.n]
				var res []byte
				if r.n >= 32 && r.n >= span {
					votes := map[int64]int{}
					for i := 0; i+span <= len(tb); i++ {
						if h := key(tb, i); h&smask == 0 {
							if bpos, ok := tab[h]; ok {
								votes[bpos-int64(i)]++
							}
						}
					}
					bestD, bestV := int64(0), 0
					for d, v := range votes {
						if v > bestV || v == bestV && d < bestD {
							bestD, bestV = d, v
						}
					}
					if bestV > 0 && bestD >= 0 && bestD+r.n <= int64(len(base)) {
						nominated++
						verified += r.n
						res = xdResidual(tb, base[bestD:bestD+r.n])
					}
				}
				zeros, expl := 0, 0 // zero bytes; zero or equal to the residual four bytes back
				for k, c := range res {
					if c == 0 {
						zeros++
					}
					if c == 0 || k >= 4 && c == res[k-4] {
						expl++
					}
				}
				for g, q := range []int{2, 3, 3} { // quarters of the run that must be zero (gate 2: explained)
					if res != nil && 4*[]int{zeros, zeros, expl}[g] >= q*len(res) {
						admitted[g]++
						admittedBytes[g] += r.n
						alt[g] = append(alt[g], res...)
					} else {
						alt[g] = append(alt[g], tb...)
					}
				}
			}
			altZ := [3]int{len(xdDeflate(alt[0], 6)), len(xdDeflate(alt[1], 6)), len(xdDeflate(alt[2], 6))}
			row := map[string]any{"base": filepath.Base(bp), "target": filepath.Base(tp), "seed": name, "record": len(rec),
				"literal": litTotal, "resid_carried": residCarried, "left": len(left), "left_runs": len(runs), "left_z": leftZ,
				"nominated": nominated, "verified_bytes": verified, "admitted": admitted, "admitted_bytes": admittedBytes,
				"alt_z": altZ, "gain": [3]int{leftZ - altZ[0], leftZ - altZ[1], leftZ - altZ[2]}, "table": len(tab), "sample": smask + 1, "seconds": time.Since(t0).Seconds()}
			b, _ := json.Marshal(row)
			t.Log(string(b))
			if out != nil {
				out.Write(append(b, '\n'))
			}
		}
	}
}

// TestDF30CanonRejectCache: a container without an exact recipe is analyzed once; later passes skip it on
// the cached verdict with the same plan, and a damaged verdict is a miss that analyzes it again.
func TestDF30CanonRejectCache(t *testing.T) {
	l := newAuthLab(t)
	v1 := b8Tree(5, 10)
	l.put("rel/v1.tar.gz", b8Gzip(t, b8Tar(t, v1, 1700000000), 6))
	l.put("rel/v2.tar.gz", b8Gzip(t, b8Tar(t, b8Edit(v1, 3), 1700000100), 6))
	l.put("fake.gz", append([]byte{0x1f, 0x8b, 8, 0}, b7Rand(6, 70000)...))
	pol := OptimizePolicy{Profile: "archive"}
	pol.AllowRep, pol.Canonical, pol.MaxDepth = true, true, 2
	first := l.optimize(pol)
	if first.Canon == nil || first.Canon.Containers != 3 || first.Canon.Rejected != 1 || first.Canon.RejectHits != 0 {
		t.Fatalf("first pass: %+v", first.Canon)
	}
	second := l.optimize(pol)
	if second.Canon.Rejected != 1 || second.Canon.RejectHits != 1 || second.Canon.CacheHits != 2 || second.Planned.Bytes != first.Planned.Bytes {
		t.Fatalf("second pass: %+v, planned %d vs %d", second.Canon, second.Planned.Bytes, first.Planned.Bytes)
	}
	ents, err := os.ReadDir(filepath.Join(l.dir, rgPlanCacheDir))
	mustOK(t, err)
	for _, e := range ents {
		p := filepath.Join(l.dir, rgPlanCacheDir, e.Name())
		if b, err := os.ReadFile(p); err == nil && len(b) > 40 {
			b[len(b)/2] ^= 0xff
			mustOK(t, os.WriteFile(p, b, 0o644))
		}
	}
	third := l.optimize(pol)
	if third.Canon.Rejected != 1 || third.Canon.RejectHits != 0 || third.Planned.Bytes != first.Planned.Bytes {
		t.Fatalf("damaged cache: %+v", third.Canon)
	}
	l.exact("reject cache")
}
