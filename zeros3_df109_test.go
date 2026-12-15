package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

// df109ReadAll decodes [off, off+n) of a normalized image through the production region readers.
func df109ReadAll(t *testing.T, tb *exeTables, canon []byte, body *bytes.Reader, off, n int64) []byte {
	t.Helper()
	var w bytes.Buffer
	pos := off
	for ri, r := range tb.regions {
		if r.off+r.size <= pos || r.off >= off+n {
			continue
		}
		if pos < r.off {
			w.Write(canon[pos:r.off])
			pos = r.off
		}
		hi := min(off+n, r.off+r.size) - r.off
		mustOK(t, tb.readRegion(ri, body, pos-r.off, hi, &w))
		pos = r.off + hi
	}
	w.Write(canon[pos : off+n])
	return w.Bytes()
}

// df109Exact normalizes raw, round-trips its table through marshal/parse and checks the whole image and
// ranges around every region, block and checkpoint edge decode exactly; it returns the parsed table.
func df109Exact(t *testing.T, name string, raw []byte, seed uint64) *exeTables {
	t.Helper()
	im, err := exeParse(raw)
	mustOK(t, err)
	canon := slices.Clone(raw)
	tb, err := exeNormalize(canon, im)
	mustOK(t, err)
	ut := exeUnitTable(im.units)
	t2, err := exeParseTables(tb.marshal(), int64(len(raw)))
	mustOK(t, err)
	t2.hashes, t2.units, err = exeParseUnits(ut)
	mustOK(t, err)
	body := bytes.NewReader(append(slices.Clone(canon), ut...))
	if got := df109ReadAll(t, t2, canon, body, 0, int64(len(raw))); !bytes.Equal(got, raw) {
		t.Fatalf("%s: whole decode differs", name)
	}
	var edges []int64
	for ri, r := range t2.regions {
		edges = append(edges, r.off, r.off+r.size)
		for blk := int64(0); blk < r.size; blk += exeBlock {
			edges = append(edges, r.off+blk)
		}
		for _, cp := range t2.pcp[ri] {
			edges = append(edges, r.off+cp.off)
		}
	}
	rng := rand.New(rand.NewPCG(seed, 109))
	for i := range len(edges) + 300 {
		var a int64
		if i < len(edges) {
			a = max(0, edges[i]-int64(rng.IntN(9)))
		} else {
			a = int64(rng.IntN(len(raw)))
		}
		a = min(a, int64(len(raw))-1)
		n := min(int64(1+rng.IntN([]int{1, 8, 4096, 70000, 1 << 21}[i%5])), int64(len(raw))-a)
		if got := df109ReadAll(t, t2, canon, body, a, n); !bytes.Equal(got, raw[a:a+n]) {
			t.Fatalf("%s: range %d+%d differs", name, a, n)
		}
	}
	return t2
}

// TestDF109PclnExact: real ELF and PE Go builds get a function-table region whose column coding round-trips
// exactly, whole and at ranges around every checkpoint; the table is version 2 and the coded cells differ.
func TestDF109PclnExact(t *testing.T) {
	bins := b9GoBinaries(t)
	for goos, pair := range bins {
		for v, raw := range pair {
			tb := df109Exact(t, goos, raw, uint64(v))
			n, pd := 0, 0
			for _, r := range tb.regions {
				if r.pcln > 0 {
					n++
				}
				if r.pdata {
					pd++
				}
			}
			if want := map[bool]int{true: 1}[goos == "windows"]; n != 1 || pd != want || tb.version() != exeFormatV2 || len(tb.secs) == 0 {
				t.Fatalf("%s v%d: %d function-table and %d exception-table regions (want 1, %d), %d sections, table version %d", goos, v, n, pd, want, len(tb.secs), tb.version())
			}
		}
	}
}

// TestDF109PclnCorpus (DF109_EXE_FILES, comma-separated paths): the same exactness on release binaries.
func TestDF109PclnCorpus(t *testing.T) {
	files := os.Getenv("DF109_EXE_FILES")
	if files == "" {
		t.Skip("DF109_EXE_FILES")
	}
	for i, f := range strings.Split(files, ",") {
		raw, err := os.ReadFile(f)
		mustOK(t, err)
		tb := df109Exact(t, f, raw, uint64(i))
		for ri, r := range tb.regions {
			if r.columns() {
				t.Logf("%s: column region %d bytes (functions %d, exception table %v), %d checkpoints, %d sections, %d exceptions total", f, r.size, r.pcln, r.pdata, len(tb.pcp[ri]), len(tb.secs), len(tb.except))
			}
		}
	}
}

func df109ExeKinds(t *testing.T, l *authLab) (v1, v2 int) {
	t.Helper()
	files, _ := l.s.authFiles()
	for _, f := range files {
		r := mustLoad(t, l.s, f)
		if r.Form != authFormRep || r.Root == nil {
			continue
		}
		env := &repEnv{Src: l.s.newRepSource(r.Root.Descs, nil), Limits: repProdLimits}
		reach, err := env.reachable(r.Root.Rep)
		mustOK(t, err)
		for id, role := range reach.Role {
			if role != repDepRep {
				continue
			}
			obj, err := env.loadRep(id)
			mustOK(t, err)
			if obj.Kind != repKindExe {
				continue
			}
			switch _, v, ok := exeRecipe(obj.Recipe); {
			case !ok:
				t.Fatalf("kind-15 recipe %x does not parse", obj.Recipe)
			case v == exeFormatV1:
				v1++
			default:
				v2++
			}
		}
	}
	return v1, v2
}

// TestDF109ExeLifecycle: a store whose kind-15 tables are version 1 (written before DF109) reads exactly and
// does not raise "exepcln"; new normalization writes version-2 tables that raise it before use; both read
// exactly whole and by ranges through reclamation, reopen, deep verify, deletion and convergence; transfer
// negotiates the feature and this build accepts it.
func TestDF109ExeLifecycle(t *testing.T) {
	bins := b9GoBinaries(t)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive", Canonical: true, Executables: true}
	defer func() { exePclnOff = false }()
	for _, legacy := range []bool{true, false} {
		exePclnOff = legacy
		l := newAuthLab(t)
		for v := range 3 {
			l.put("tool", bins["linux"][v])
			l.put("tool.exe", bins["windows"][v])
		}
		l.reclaim()
		if rep := l.optimize(pol); rep.Failed != 0 {
			t.Fatalf("legacy=%v: apply failed: %+v", legacy, rep.Changes)
		}
		exePclnOff = false
		v1, v2 := df109ExeKinds(t, l)
		feats := l.s.formatSnapshot().Features
		if legacy && (v1 == 0 || v2 != 0 || slices.Contains(feats, authExePclnFeature)) || !legacy && (v2 == 0 || v1 != 0 || !slices.Contains(feats, authExePclnFeature)) {
			t.Fatalf("legacy=%v: %d v1 and %d v2 tables, features %v", legacy, v1, v2, feats)
		}
		if !slices.Contains(feats, authExeFeature) {
			t.Fatalf("legacy=%v: exenorm not raised", legacy)
		}
		l.exact("normalized")
		df109RangedBase(t, l)
		l.reclaim()
		l.exact("reclaimed")
		l.verifyOK("reclaimed")
		l.close()
		l.open()
		l.exact("reopened")
		for k, want := range l.want {
			r := rand.New(rand.NewPCG(109, uint64(len(k))))
			for range 80 {
				a := int64(r.IntN(len(want)))
				n := min(int64(1+r.IntN(200000)), int64(len(want))-a)
				if got := l.read(k, byteRange{a, a + n - 1}); !bytes.Equal(got, want[a:a+n]) {
					t.Fatalf("legacy=%v: %s %d+%d differs", legacy, k, a, n)
				}
			}
		}
		if again := l.optimize(pol); again.Applied != 0 {
			t.Fatalf("legacy=%v: not converged: %+v", legacy, again.Changes)
		}
		if v1b, v2b := df109ExeKinds(t, l); v1b != v1 || v2b != v2 {
			t.Fatalf("legacy=%v: a converged pass rewrote tables (%d/%d -> %d/%d)", legacy, v1, v2, v1b, v2b)
		}
		mustOK(t, l.s.DeleteObject("b", "tool"))
		delete(l.want, "tool")
		l.reclaim()
		l.exact("deleted")
		l.verifyOK("deleted")
		l.close()
	}
	if x := (storeFormat{Features: []string{authExeFeature, authExePclnFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	if !slices.Contains(caps.Features, authExePclnFeature) {
		t.Fatal("transfer capabilities omit exepcln")
	}
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == authExePclnFeature })
	src := caps
	src.Features = []string{authCanonFeature, authExeFeature, authExePclnFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("exepcln is not negotiated")
	}
}

// TestDF109ExeTableBounds: version-2 tables round-trip; damaged ones, a function-table region in a version-1
// table and recipes with an unknown version are refused without panicking.
func TestDF109ExeTableBounds(t *testing.T) {
	bins := b9GoBinaries(t)
	for _, goos := range []string{"linux", "windows"} {
		df109TableBounds(t, bins[goos][0])
	}
	for _, c := range []struct {
		r  []byte
		ok bool
		v  byte
	}{{[]byte{1}, true, exeFormatV1}, {[]byte{1, exeFormatV2}, true, exeFormatV2}, {[]byte{1, 3}, false, 0}, {[]byte{1, 2, 2}, false, 0}, {[]byte{0x80}, false, 0}, {nil, false, 0}} {
		if _, v, ok := exeRecipe(c.r); ok != c.ok || v != c.v {
			t.Fatalf("recipe %x: %v %d", c.r, ok, v)
		}
	}
}

func df109TableBounds(t *testing.T, raw []byte) {
	im, err := exeParse(raw)
	mustOK(t, err)
	tb, err := exeNormalize(slices.Clone(raw), im)
	mustOK(t, err)
	b := tb.marshal()
	if b[0] != exeFormatV2 {
		t.Fatalf("table version %d", b[0])
	}
	t2, err := exeParseTables(b, int64(len(raw)))
	mustOK(t, err)
	if !bytes.Equal(t2.marshal(), b) {
		t.Fatal("table does not round-trip")
	}
	v1 := slices.Clone(b)
	v1[0] = exeFormatV1
	if _, err := exeParseTables(v1, int64(len(raw))); err == nil {
		t.Fatal("a function-table region in a version-1 table parsed")
	}
	rng := rand.New(rand.NewPCG(109, 2))
	for range 3000 {
		d := slices.Clone(b)
		switch rng.IntN(3) {
		case 0:
			d = d[:rng.IntN(len(d))]
		default:
			for range 1 + rng.IntN(4) {
				d[rng.IntN(len(d))] = byte(rng.IntN(256))
			}
		}
		if t3, err := exeParseTables(d, int64(len(raw))); err == nil {
			for ri, r := range t3.regions { // whatever parses is bounded: decode its regions over zeros
				buf := make([]byte, min(r.size, 1<<20))
				if r.columns() && len(t3.pcp[ri]) > 0 {
					_ = t3.restorePcln(ri, buf, t3.pcp[ri][0], int64(len(buf)))
				}
			}
		}
	}
}

// TestDF109PclnCoding: the cell coding is a bijection for every column state (exhaustive over values near the
// reserved and colliding points, random elsewhere), and a repeat codes as 1.
func TestDF109PclnCoding(t *testing.T) {
	rng := rand.New(rand.NewPCG(109, 3))
	ps := []uint32{0, 1, 2, 3, 4, 0x7fffffff, 0x80000000, 0xfffffffd, 0xfffffffe}
	for range 200 {
		ps = append(ps, rng.Uint32())
	}
	for _, p := range ps {
		if p == 0xffffffff {
			continue // never a column state
		}
		seen := map[uint32]uint32{}
		vs := []uint32{0, 1, 2, 3, 0xffffffff, 0xfffffffe, p, p - 1, p - 2, p - 3, p + 1, p + 2, 1 - p, -p, 2 - p}
		for range 2000 {
			vs = append(vs, rng.Uint32())
		}
		for _, v := range vs {
			c := exePclnEnc(v, p)
			if exePclnDec(c, p) != v {
				t.Fatalf("p=%#x v=%#x: code %#x decodes to %#x", p, v, c, exePclnDec(c, p))
			}
			if w, dup := seen[c]; dup && w != v {
				t.Fatalf("p=%#x: %#x and %#x share code %#x", p, v, w, c)
			}
			seen[c] = v
			if (v == 0 || v == 0xffffffff) && c != v || p > 2 && v == p && c != 1 {
				t.Fatalf("p=%#x v=%#x: code %#x", p, v, c)
			}
		}
	}
}

// TestDF109ExeCandidates: discovery pairs normalized streams only with streams, raw images only with raw
// objects; multi-base sets mixing the two are dropped; the input list is not modified.
func TestDF109ExeCandidates(t *testing.T) {
	g := &rgGraph{}
	mk := func(key string, norm bool) int32 {
		g.nodes = append(g.nodes, &rgNode{obj: &authObj{key: key}, exeNorm: norm})
		return int32(len(g.nodes) - 1)
	}
	_, a1, a2, a3, b1, r1 := mk("a#canon", true), mk("a#canon", true), mk("a#canon", true), mk("a#canon", true), mk("b#canon", true), mk("a", false)
	cs := rgCandSet{singles: []int32{a1, r1, a2, a3, b1}, multi: [][]int32{{a1, r1}, {a1, a2}}}
	got := cs.pairedWith(g, true)
	if !slices.Equal(got.singles, []int32{a1, a2, a3, b1}) || len(got.multi) != 1 || !slices.Equal(cs.singles, []int32{a1, r1, a2, a3, b1}) {
		t.Fatalf("stream target: %v %v (input %v)", got.singles, got.multi, cs.singles)
	}
	if raw := cs.pairedWith(g, false); !slices.Equal(raw.singles, []int32{r1}) || len(raw.multi) != 0 {
		t.Fatalf("raw target: %v %v", raw.singles, raw.multi)
	}
}

// df109RangedBase reads every kind-15 record as an authority body by ranges, as a delta over it does, and
// checks the bytes and that the object was not materialized (DF109: it was, for every base read).
func df109RangedBase(t *testing.T, l *authLab) {
	t.Helper()
	byLen := map[int64][]byte{}
	for _, want := range l.want {
		byLen[int64(len(want))] = want
	}
	files, _ := l.s.authFiles()
	n := 0
	for _, f := range files {
		r := mustLoad(t, l.s, f)
		if r.Form != authFormRep || r.Root == nil {
			continue
		}
		obj, err := (&repEnv{Src: l.s.newRepSource(r.Root.Descs, nil), Limits: repProdLimits}).loadRep(r.Root.Rep)
		mustOK(t, err)
		want := byLen[r.Size]
		if obj.Kind != repKindExe || want == nil || sha256.Sum256(want) != r.SHA {
			continue
		}
		ctx := l.s.newAuthCtx()
		body := authRepBody{c: ctx, rec: r, depth: 1}
		for _, off := range []int64{0, r.Size / 3, r.Size / 2, r.Size - 4096} {
			buf := make([]byte, 4096)
			k, err := body.ReadAt(buf, off)
			mustOK(t, err)
			if k != len(buf) || !bytes.Equal(buf, want[off:off+4096]) || body.data != nil {
				t.Fatalf("kind-15 base read at %d: %d bytes, exact %v, materialized %v", off, k, bytes.Equal(buf, want[off:off+int64(k)]), body.data != nil)
			}
		}
		ctx.close()
		n++
	}
	if n == 0 {
		t.Fatal("no kind-15 record to read")
	}
}
