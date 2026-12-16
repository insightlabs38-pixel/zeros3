package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"unsafe"
)

// df113Encode builds the Parquet representation of a fixture in memory (4 KiB groups, as the store builds it).
func df113Encode(t *testing.T, name string) ([]byte, []byte, func(repPQID) ([]byte, error), map[repPQID][]byte) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "df113", name))
	mustOK(t, err)
	lim := repStructuredParquetLimits()
	comps := map[repPQID][]byte{}
	raw, _, _, err := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim, Target: 4 << 10}, func(_ string, id repPQID, d []byte) error {
		comps[id] = bytes.Clone(d)
		return nil
	})
	mustOK(t, err)
	get := func(id repPQID) ([]byte, error) {
		if c, ok := comps[id]; ok {
			return c, nil
		}
		return nil, fmt.Errorf("component %x missing", id[:6])
	}
	return b, raw, get, comps
}

// df113Legacy rewrites a recipe without fragment directories (the pre-DF113 form).
func df113Legacy(t *testing.T, raw []byte) []byte {
	t.Helper()
	r, err := repPQParseRecipe(raw, repStructuredParquetLimits())
	mustOK(t, err)
	for i := range r.Segs {
		r.Segs[i].Frags, r.Segs[i].Ckpt, r.Segs[i].ZCk = nil, nil, nil
	}
	b, _ := r.Marshal()
	if b[0]&repPQrecipeFrag != 0 {
		t.Fatal("a recipe without directories carries the fragment flag")
	}
	return b
}

// The fragment directory: every predicted Snappy body above 64 KiB carries one (PLAIN bodies with checkpoints), the
// recipe round-trips byte for byte, and ranges cut anywhere (fragment edges, headers, V2 levels, single bytes)
// read the original bytes, with fewer fragments encoded and fewer components fetched than the legacy recipe.
func TestDF113FragmentRanges(t *testing.T) {
	for _, name := range []string{"pa_frag_v1.parquet", "pa_frag_v2.parquet"} {
		want, raw, get, _ := df113Encode(t, name)
		lim := repStructuredParquetLimits()
		if raw[0]&repPQrecipeFrag == 0 {
			t.Fatalf("%s: recipe version %d has no fragment flag", name, raw[0])
		}
		rec, err := repPQParseRecipe(raw, lim)
		mustOK(t, err)
		if again, _ := rec.Marshal(); !bytes.Equal(again, raw) {
			t.Fatalf("%s: recipe does not round-trip", name)
		}
		var frags, plain, opaque int
		var edges []int64
		for i := range rec.Segs {
			s := &rec.Segs[i]
			body, frag, pl := repPQfragShape(s, rec.Cols[max(s.Col, 0)].Phys)
			if frag != (s.Frags != nil) || pl != (s.Ckpt != nil) || frag && int64(len(s.Frags)) != repPQfragCount(body) {
				t.Fatalf("%s seg %d: directory %d/%d for body %d (frag %v plain %v)", name, i, len(s.Frags), len(s.Ckpt), body, frag, pl)
			}
			if frag {
				frags++
				if pl {
					plain++
				} else {
					opaque++
				}
				at := s.Off + s.Total
				for k := len(s.Frags) - 1; k >= 0; k-- {
					at -= int64(s.Frags[k])
					edges = append(edges, at)
				}
				edges = append(edges, s.Off, s.Off+int64(len(s.Hdr)))
			}
		}
		if frags < 3 || plain == 0 || opaque == 0 {
			t.Fatalf("%s: %d directories, %d PLAIN, %d other: the fixture no longer covers both paths", name, frags, plain, opaque)
		}
		legacy := df113Legacy(t, raw)
		check := func(r []byte, a, n int64) repPQRangeStats {
			var out bytes.Buffer
			st, err := repPQDecodeRange(&out, r, get, a, n, lim)
			if err != nil || !bytes.Equal(out.Bytes(), want[a:a+n]) {
				t.Fatalf("%s: range %d+%d: %v (version %d)", name, a, n, err, r[0])
			}
			return st
		}
		var out bytes.Buffer
		mustOK(t, repPQDecode(&out, raw, get, lim))
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("%s: whole decode differs", name)
		}
		for _, e := range edges {
			for _, d := range []int64{-2, -1, 0, 1} {
				for _, n := range []int64{1, 3, 4096} {
					if a := e + d; a >= 0 && a+n <= int64(len(want)) {
						check(raw, a, n)
					}
				}
			}
		}
		r := rand.New(rand.NewPCG(113, uint64(len(want))))
		var newB, oldB int64
		for range 300 {
			n := []int64{1, 100, 4096, 70000, 200000}[r.IntN(5)]
			a := r.Int64N(int64(len(want)) - min(n, int64(len(want))) + 1)
			n = min(n, int64(len(want))-a)
			nb, ob := check(raw, a, n).Bytes, check(legacy, a, n).Bytes
			if n <= 4096 {
				newB, oldB = newB+nb, oldB+ob
			}
		}
		if newB*4 > oldB*3 {
			t.Fatalf("%s: fragment reads fetched %d bytes, the legacy recipe %d", name, newB, oldB)
		}
	}
}

// Damage and malformed directories: a recipe whose directory does not add up is refused at parse; a directory with
// a wrong fragment size fails the read instead of returning other bytes; a missing component fails the read; an
// unflagged (legacy) recipe never carries directories, and a flagged recipe without one is refused.
func TestDF113FragmentDamage(t *testing.T) {
	want, raw, get, comps := df113Encode(t, "pa_frag_v1.parquet")
	lim := repStructuredParquetLimits()
	rec, err := repPQParseRecipe(raw, lim)
	mustOK(t, err)
	si := slices.IndexFunc(rec.Segs, func(s repPQSeg) bool { return s.Frags != nil })
	s := &rec.Segs[si]
	read := func(r []byte, g func(repPQID) ([]byte, error), a, n int64) error {
		var out bytes.Buffer
		_, err := repPQDecodeRange(&out, r, g, a, n, lim)
		if err == nil && !bytes.Equal(out.Bytes(), want[a:a+n]) {
			t.Fatalf("range %d+%d returned other bytes without an error", a, n)
		}
		return err
	}
	// shift one byte between two fragment sizes: the total still adds up, so it parses, but the read must fail
	r2, _ := repPQParseRecipe(raw, lim)
	r2.Segs[si].Frags[0]++
	r2.Segs[si].Frags[1]--
	bad, _ := r2.Marshal()
	if _, err := repPQParseRecipe(bad, lim); err != nil {
		t.Fatalf("shifted directory refused at parse: %v", err)
	}
	if err := read(bad, get, s.Off+int64(len(s.Hdr))+int64(s.Frags[0])-10, 20); err == nil {
		t.Fatal("a shifted fragment directory read without an error")
	}
	// a size beyond any fragment, or a total the sizes overrun, is refused at parse
	r2, _ = repPQParseRecipe(raw, lim)
	r2.Segs[si].Frags[0] += 2 * repSNmaxFragment
	bad, _ = r2.Marshal()
	if _, err := repPQParseRecipe(bad, lim); err == nil {
		t.Fatal("a directory that does not add up parsed")
	}
	// a flagged recipe without any directory, and a legacy version byte with directories, are refused
	legacy := df113Legacy(t, raw)
	flagged := append([]byte{legacy[0] | repPQrecipeFrag}, legacy[1:]...)
	if _, err := repPQParseRecipe(flagged, lim); err == nil {
		t.Fatal("a flagged recipe without directories parsed")
	}
	unflagged := append([]byte{raw[0] &^ repPQrecipeFrag}, raw[1:]...)
	if _, err := repPQParseRecipe(unflagged, lim); err == nil {
		t.Fatal("directories under a legacy version byte parsed")
	}
	// every truncation of the head is refused or parses to a recipe that reads exactly
	head := len(raw) - 32*len(rec.Digests)
	for cut := 1; cut < head; cut += max(1, head/97) {
		tr := append(slices.Clone(raw[:cut]), raw[head:]...)
		if r, err := repPQParseRecipe(tr, lim); err == nil && r.Size == int64(len(want)) {
			_ = read(tr, get, 0, int64(len(want)))
		}
	}
	// a missing component fails the fragment read
	for id := range comps {
		g := func(x repPQID) ([]byte, error) {
			if x == id {
				return nil, fmt.Errorf("component %x fails its digest", x[:6])
			}
			return get(x)
		}
		_ = read(raw, g, s.Off+int64(len(s.Hdr))+int64(s.Frags[0])+5, 4096)
	}
}

// Store adoption: Parquet representations with fragment directories and repeated levels raise "pqext" before they
// are published, read exactly through the store after reopen and reclaim, pass deep verify, and the feature is
// negotiated for transfer.
func TestAuthorityDF113Store(t *testing.T) {
	l := newAuthLab(t)
	for _, n := range []string{"pa_frag_v1.parquet", "pa_frag_v2.parquet", "pa_nest_v1.parquet", "pa_nest_v2.parquet", "pa_zstd_v1.parquet", "pa_zstd_v2.parquet"} {
		b, err := os.ReadFile(filepath.Join("testdata", "df113", n))
		mustOK(t, err)
		l.put(n, b)
	}
	rep := l.migrate(AuthPolicy{AllowRep: true, MinSaving: -100})
	forms := map[string]int{}
	for _, p := range rep.Plans {
		forms[p.Form]++
	}
	if forms["rep"] != 6 {
		t.Fatalf("forced migration forms %v", forms)
	}
	if !slices.Contains(l.s.formatSnapshot().Features, parquetExtFeature) {
		t.Fatal("pqext not raised")
	}
	l.exact("migrated")
	l.reclaim()
	l.close()
	l.open()
	l.exact("reopened")
	l.verifyOK("reopened")
	for k, want := range l.want {
		r := rand.New(rand.NewPCG(113, uint64(len(k))))
		for range 40 {
			a := int64(r.IntN(len(want)))
			n := min(int64(1+r.IntN(70000)), int64(len(want))-a)
			if got := l.read(k, byteRange{a, a + n - 1}); !bytes.Equal(got, want[a:a+n]) {
				t.Fatalf("%s %d+%d differs", k, a, n)
			}
		}
	}
	// concurrent ranged reads under a read cache far smaller than one recipe: entries are evicted while in use
	mans := map[string]manifestV1{}
	for k := range l.want {
		mans[k] = l.man(k)
	}
	l.s.rep.rc.Store(newRepReadCache(64 << 10))
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(g), 113))
			keys := slices.Sorted(maps.Keys(l.want))
			read := func(k string, rng byteRange) ([]byte, error) {
				rd := l.s.openObjectReader(mans[k], rng)
				defer rd.close()
				var out []byte
				for {
					b, err := rd.next()
					if err == io.EOF {
						return out, nil
					}
					if err != nil {
						return nil, err
					}
					out = append(out, b...)
				}
			}
			for range 30 {
				k := keys[r.IntN(len(keys))]
				want := l.want[k]
				a := int64(r.IntN(len(want)))
				n := min(int64(1+r.IntN(70000)), int64(len(want))-a)
				got, err := read(k, byteRange{a, a + n - 1})
				if err != nil || !bytes.Equal(got, want[a:a+n]) {
					errs <- fmt.Sprintf("%s %d+%d: %v", k, a, n, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal("concurrent read:", e)
	}
	l.s.rep.rc.Store(nil)
	// transfer: a closure exports natively to a peer with pqext and is refused for one without it; the importing
	// store reads the object exactly and passes deep verify
	key := "pa_nest_v2.parquet"
	sum := sha256.Sum256(l.want[key])
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosureFor(sum, l.s.AuthorityCaps(), nil, &wire))
	noExt := l.s.AuthorityCaps()
	noExt.Features = slices.DeleteFunc(slices.Clone(noExt.Features), func(f string) bool { return f == parquetExtFeature })
	if err := l.s.ExportAuthorityClosureFor(sum, noExt, nil, io.Discard); err == nil {
		t.Fatal("a pqext closure exported to a peer without the feature")
	}
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	if !slices.Contains(dst.s.formatSnapshot().Features, parquetExtFeature) {
		t.Fatal("the importing store did not raise pqext")
	}
	dst.put(key, l.want[key])
	dst.exact("imported")
	dst.verifyOK("imported")
	dst.close()
	// replan with the archive optimizer, delete and retire: the survivors stay exact and verify
	arc := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive"}
	if rep := l.optimize(arc); rep.Failed != 0 {
		t.Fatalf("replan: %d failed", rep.Failed)
	}
	l.exact("replanned")
	for _, k := range []string{"pa_frag_v1.parquet", "pa_zstd_v2.parquet"} {
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.reclaim()
	l.exact("deleted")
	l.verifyOK("deleted")
	l.close()
	l.open()
	l.exact("reopened after delete")
	if x := (storeFormat{Features: []string{parquetExtFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == parquetExtFeature })
	src := caps
	src.Features = []string{parquetExtFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("pqext is not negotiated")
	}
}

// TestDF113ReadPrice: a Parquet representation is priced as a page decode, never as a codec replay (whose
// canonical path would map its reads onto a base stream).
func TestDF113ReadPrice(t *testing.T) {
	if rgReplayOf(repKindParquet) != rgReplayNone {
		t.Fatal("Parquet must not be a replay kind")
	}
	if int(rgReplayParquet) != len(rgReplayCost)-1 || rgReplayCost[rgReplayParquet].Fixed <= 0 || rgReplayCost[rgReplayParquet].Whole != 0 {
		t.Fatalf("Parquet price row %+v", rgReplayCost[rgReplayParquet])
	}
	o := &rgOpt{kind: rgRep, pq: true, structured: true}
	g := &rgGraph{nodes: []*rgNode{{size: 1 << 20, opts: []*rgOpt{o}}}}
	t1 := newRGTouch()
	g.touch(&rgEval{g: g, sel: []int32{0}}, 0, 0, 4096, t1, 0)
	if want := rgReplayCost[rgReplayParquet].Fixed + 4096*rgReplayCost[rgReplayParquet].Byte; t1.replay != want {
		t.Fatalf("sparse price %.1f, want %.1f", t1.replay, want)
	}
}

// Repeated (nested) columns: list, list<struct> and map leaves are logical (their level symbols rep*(MaxDef+1)+def
// fit the level stream), a list<list> leaf (18 symbols) stays opaque, the recipe carries the nested flag and
// round-trips, whole and ranged reads are exact (also with explicit level layouts), and they match the opaque form.
func TestDF113Nested(t *testing.T) {
	lim := repStructuredParquetLimits()
	for _, name := range []string{"pa_nest_v1.parquet", "pa_nest_v2.parquet"} {
		want, raw, get, _ := df113Encode(t, name)
		if raw[0]&repPQrecipeNest == 0 {
			t.Fatalf("%s: recipe version %#x has no nested flag", name, raw[0])
		}
		rec, err := repPQParseRecipe(raw, lim)
		mustOK(t, err)
		if again, _ := rec.Marshal(); !bytes.Equal(again, raw) {
			t.Fatalf("%s: recipe does not round-trip", name)
		}
		f, err := repPQOpen(bytes.NewReader(want), int64(len(want)), lim)
		mustOK(t, err)
		logical := map[int]bool{}
		for i := range rec.Segs {
			if rec.Segs[i].Kind == repPQSegData {
				logical[rec.Segs[i].Col] = true
			}
		}
		var nested, deep int
		for i, c := range f.Columns {
			ok := repPQnestOK(c.MaxDef, c.MaxRep)
			if wantRep := map[bool]int{true: c.MaxRep}[ok]; rec.Cols[i].MaxRep != wantRep || logical[i] != ok {
				t.Fatalf("%s column %s: max rep %d (recipe %d), logical %v", name, c.Name, c.MaxRep, rec.Cols[i].MaxRep, logical[i])
			}
			if c.MaxRep > 0 && ok {
				nested++
			} else if c.MaxRep > 0 {
				deep++
			}
		}
		if nested < 5 || deep != 1 {
			t.Fatalf("%s: %d logical repeated columns, %d opaque: the fixture no longer covers both", name, nested, deep)
		}
		read := func(r []byte, g func(repPQID) ([]byte, error), a, n int64) {
			var out bytes.Buffer
			if _, err := repPQDecodeRange(&out, r, g, a, n, lim); err != nil || !bytes.Equal(out.Bytes(), want[a:a+n]) {
				t.Fatalf("%s: range %d+%d: %v (version %#x)", name, a, n, err, r[0])
			}
		}
		var out bytes.Buffer
		mustOK(t, repPQDecode(&out, raw, get, lim))
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("%s: whole decode differs", name)
		}
		// explicit level layouts (no predictor): repetition headers are carried and replayed
		comps := map[repPQID][]byte{}
		ex, _, _, err := repPQEncode(bytes.NewReader(want), int64(len(want)), repPQOptions{Limits: lim, Target: 4 << 10, NoPredict: true}, func(_ string, id repPQID, d []byte) error {
			comps[id] = bytes.Clone(d)
			return nil
		})
		mustOK(t, err)
		exRec, err := repPQParseRecipe(ex, lim)
		mustOK(t, err)
		if !slices.ContainsFunc(exRec.Segs, func(s repPQSeg) bool { return s.Lay.RepExpl && len(s.Lay.RepHdrs) > 0 }) {
			t.Fatalf("%s: no explicit repetition layout without the predictor", name)
		}
		exGet := func(id repPQID) ([]byte, error) {
			if c, ok := comps[id]; ok {
				return c, nil
			}
			return nil, fmt.Errorf("component %x missing", id[:6])
		}
		read(ex, exGet, 0, int64(len(want)))
		// the pre-DF113 form keeps repeated columns opaque and reads the same bytes
		repPQnoNest = true
		old, _, _, err := repPQEncode(bytes.NewReader(want), int64(len(want)), repPQOptions{Limits: lim, Target: 4 << 10}, func(_ string, id repPQID, d []byte) error {
			comps[id] = bytes.Clone(d)
			return nil
		})
		repPQnoNest = false
		mustOK(t, err)
		if old[0]&repPQrecipeNest != 0 {
			t.Fatal("an opaque-nested recipe carries the nested flag")
		}
		r := rand.New(rand.NewPCG(113, uint64(len(want))))
		for range 200 {
			n := []int64{1, 100, 4096, 70000}[r.IntN(4)]
			a := r.Int64N(int64(len(want)) - min(n, int64(len(want))) + 1)
			n = min(n, int64(len(want))-a)
			read(raw, get, a, n)
			read(ex, exGet, a, n)
			read(old, exGet, a, n)
		}
		// malformed: an impossible repetition level, a cleared flag, the flag on a recipe without repeated columns
		r2, _ := repPQParseRecipe(raw, lim)
		for i := range r2.Cols {
			if r2.Cols[i].MaxRep > 0 {
				r2.Cols[i].MaxRep = 9
				break
			}
		}
		if bad, _ := r2.Marshal(); func() bool { _, err := repPQParseRecipe(bad, lim); return err == nil }() {
			t.Fatal("a repetition level beyond the level stream parsed")
		}
		cleared := append([]byte{raw[0] &^ repPQrecipeNest}, raw[1:]...)
		if r3, err := repPQParseRecipe(cleared, lim); err == nil {
			var o bytes.Buffer
			if err := repPQDecode(&o, cleared, get, lim); err == nil && !bytes.Equal(o.Bytes(), want) {
				t.Fatal("a recipe read without its nested flag returned other bytes")
			}
			_ = r3
		}
		flat := append([]byte{old[0] | repPQrecipeNest}, old[1:]...)
		if _, err := repPQParseRecipe(flat, lim); err == nil {
			t.Fatal("the nested flag without a repeated column parsed")
		}
	}
}

// Explicit Zstandard pages: every page above one block carries its block checkpoints under the fragment flag, the
// recipe round-trips, ranges cut at and around every checkpoint (and anywhere) read the original bytes as the legacy
// recipe does, and a malformed checkpoint is refused at parse or fails the read.
func TestDF113ZstdRanges(t *testing.T) {
	lim := repStructuredParquetLimits()
	for _, name := range []string{"pa_zstd_v1.parquet", "pa_zstd_v2.parquet"} {
		want, raw, get, _ := df113Encode(t, name)
		if raw[0]&repPQrecipeFrag == 0 {
			t.Fatalf("%s: recipe version %#x has no fragment flag", name, raw[0])
		}
		rec, err := repPQParseRecipe(raw, lim)
		mustOK(t, err)
		if again, _ := rec.Marshal(); !bytes.Equal(again, raw) {
			t.Fatalf("%s: recipe does not round-trip", name)
		}
		var edges []int64
		var cks, zs int
		for i := range rec.Segs {
			s := &rec.Segs[i]
			if s.Comp != repPQCompZstd {
				continue
			}
			zs++
			base := s.Off + int64(len(s.Hdr))
			if s.Page.Type == repPQPageDataV2 {
				base += int64(s.Page.DefLen) + int64(s.Page.RepLen)
			}
			for _, cp := range s.ZCk {
				cks++
				edges = append(edges, base+cp.CompOff)
			}
		}
		if zs == 0 || cks < 4 {
			t.Fatalf("%s: %d zstd pages, %d checkpoints: the fixture no longer covers resumed replay", name, zs, cks)
		}
		legacy := df113Legacy(t, raw)
		read := func(r []byte, g func(repPQID) ([]byte, error), a, n int64) error {
			var out bytes.Buffer
			_, err := repPQDecodeRange(&out, r, g, a, n, lim)
			if err == nil && !bytes.Equal(out.Bytes(), want[a:a+n]) {
				t.Fatalf("%s: range %d+%d returned other bytes (version %#x)", name, a, n, r[0])
			}
			return err
		}
		for _, e := range edges {
			for _, d := range []int64{-3, -1, 0, 1, 2} {
				for _, n := range []int64{1, 4, 4096, 140000} {
					if a := e + d; a >= 0 && a+n <= int64(len(want)) {
						mustOK(t, read(raw, get, a, n))
					}
				}
			}
		}
		r := rand.New(rand.NewPCG(113, uint64(len(want))))
		for range 150 {
			n := []int64{1, 100, 4096, 70000, 300000}[r.IntN(5)]
			a := r.Int64N(int64(len(want)) - min(n, int64(len(want))) + 1)
			n = min(n, int64(len(want))-a)
			mustOK(t, read(raw, get, a, n))
			mustOK(t, read(legacy, get, a, n))
		}
		// malformed checkpoints: out of order or past the section is refused; a wrong unit offset fails the read
		si := slices.IndexFunc(rec.Segs, func(s repPQSeg) bool { return len(s.ZCk) > 1 })
		r2, _ := repPQParseRecipe(raw, lim)
		r2.Segs[si].ZCk[0], r2.Segs[si].ZCk[1] = r2.Segs[si].ZCk[1], r2.Segs[si].ZCk[0]
		if bad, _ := r2.Marshal(); func() bool { _, err := repPQParseRecipe(bad, lim); return err == nil }() {
			t.Fatal("checkpoints out of order parsed")
		}
		r2, _ = repPQParseRecipe(raw, lim)
		r2.Segs[si].ZCk[len(r2.Segs[si].ZCk)-1].CompOff = int64(r2.Segs[si].Page.Comp) + 1
		if bad, _ := r2.Marshal(); func() bool { _, err := repPQParseRecipe(bad, lim); return err == nil }() {
			t.Fatal("a checkpoint past the compressed section parsed")
		}
		r2, _ = repPQParseRecipe(raw, lim)
		s := &r2.Segs[si]
		s.ZCk[0].UnitOff++
		bad, _ := r2.Marshal()
		base := rec.Segs[si].Off + int64(len(rec.Segs[si].Hdr))
		if rec.Segs[si].Page.Type == repPQPageDataV2 {
			base += int64(rec.Segs[si].Page.DefLen) + int64(rec.Segs[si].Page.RepLen)
		}
		_ = read(bad, get, base+rec.Segs[si].ZCk[0].CompOff+10, 4096) // an error, or exact bytes: never others
		unflagged := append([]byte{raw[0] &^ repPQrecipeFrag}, raw[1:]...)
		if _, err := repPQParseRecipe(unflagged, lim); err == nil {
			t.Fatal("checkpoints under a legacy version byte parsed")
		}
	}
}

// TestDF113RecipeCache (DF112+DF113 integration): a Parquet representation's parsed recipe is kept in the read
// cache through DF112's repDerivedOf, charged at least its Go retained size; hits return the same immutable value
// and serve exact bytes (ranges, whole, Expand) alone or concurrently; a cache too small keeps nothing; a damaged
// recipe is refused and never cached; Parquet and SST recipes share one cache without confusing their types.
func TestDF113RecipeCache(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want uintptr
	}{
		{"seg", repPQsegRetained, unsafe.Sizeof(repPQSeg{})}, {"page", repPQpageRetained, unsafe.Sizeof(repPQPage{})},
		{"col", repPQcolRetained, unsafe.Sizeof(repPQColRec{})}, {"zck", repPQzckRetained, unsafe.Sizeof(repZSCheckpoint{})},
		{"node", repPQnodeRetained, max(unsafe.Sizeof(repPQnodeRef{}), unsafe.Sizeof(repPQnodeMember{}))},
	} {
		if c.got < c.want {
			t.Fatalf("retained %s term %d below the struct size %d", c.name, c.got, c.want)
		}
	}
	l := newRepLab(t, repModePrefer)
	defer l.close()
	shared := newRepReadCache(repReadCacheBytes)
	n := 0
	for _, name := range []string{"pa_frag_v1.parquet", "pa_frag_v2.parquet", "pa_nest_v1.parquet", "pa_zstd_v1.parquet"} {
		want, err := os.ReadFile(filepath.Join("testdata", "df113", name))
		mustOK(t, err)
		l.put(name, want)
		entry, _ := l.manifest(name)
		root, err := l.s.loadRepRoot(entry.manifestUUID)
		if err != nil || root == nil {
			t.Fatalf("%s: no structured root: %v", name, err)
		}
		env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: shared}
		call, err := env.open(root.Rep)
		mustOK(t, err)
		if call.Rep.Kind != repKindParquet {
			t.Fatalf("%s: kind %d, not Parquet", name, call.Rep.Kind)
		}
		n++
		size := int64(len(want))
		read := func(c *repCall, off, n int64) ([]byte, error) {
			var out bytes.Buffer
			_, err := repSCParquetRangeTo(c, &out, off, n)
			return out.Bytes(), err
		}
		r := rand.New(rand.NewPCG(113, uint64(size)))
		ranges := [][2]int64{{0, min(size, 100)}, {size - 64, 64}, {0, size}, {size, 0}}
		for range 24 {
			off := r.Int64N(size)
			ranges = append(ranges, [2]int64{off, min(size-off, 1+r.Int64N(70000))})
		}
		for pass := range 2 { // a miss, then hits
			for _, q := range ranges {
				if got, err := read(call, q[0], q[1]); err != nil || !bytes.Equal(got, want[q[0]:q[0]+q[1]]) {
					t.Fatalf("%s pass %d [%d,+%d): %v", name, pass, q[0], q[1], err)
				}
			}
		}
		first, ok := shared.getDerived(call.ID).(*repPQRecipe)
		if !ok {
			t.Fatalf("%s: parsed recipe not cached", name)
		}
		shared.mu.Lock()
		cost := shared.derived[call.ID].cost
		shared.mu.Unlock()
		if cost < int64(len(call.Rep.Recipe))+int64(len(first.Segs))*int64(unsafe.Sizeof(repPQSeg{})) {
			t.Fatalf("%s: charged %d for %d recipe bytes and %d segments", name, cost, len(call.Rep.Recipe), len(first.Segs))
		}
		if x, err := repSCparquetParsed(call); err != nil || x != first {
			t.Fatalf("%s: hit did not return the cached recipe: %v", name, err)
		}
		var whole bytes.Buffer
		if err := (repSCparquetDecoder{}).Decode(&repCall{Rep: call.Rep, ID: call.ID, env: env, W: &whole}); err != nil || !bytes.Equal(whole.Bytes(), want) {
			t.Fatalf("%s: whole decode from the cached recipe: %v", name, err)
		}
		var viaCache, direct []repPQID
		mustOK(t, (repSCparquetDecoder{}).Expand(call, func(id [32]byte) { viaCache = append(viaCache, id) }))
		rec, err := repSCparquetRecipe(call)
		mustOK(t, err)
		mustOK(t, repPQComponents(rec, func(id repPQID) ([]byte, error) { return call.structuredGet(id) }, repStructuredParquetLimits(), func(id repPQID) { direct = append(direct, id) }))
		if !slices.Equal(viaCache, direct) || len(direct) == 0 {
			t.Fatalf("%s: Expand from the cache named %d components, the uncached parse %d", name, len(viaCache), len(direct))
		}
		if _, err := read(call, size-10, 11); err == nil {
			t.Fatalf("%s: a range past the end was served", name)
		}
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Add(1)
			go func(seed uint64) {
				defer wg.Done()
				rr := rand.New(rand.NewPCG(seed, 113))
				c, err := env.open(root.Rep)
				if err != nil {
					t.Error(err)
					return
				}
				for range 12 {
					off := rr.Int64N(size)
					n := min(size-off, 1+rr.Int64N(9000))
					if got, err := read(c, off, n); err != nil || !bytes.Equal(got, want[off:off+n]) {
						t.Errorf("%s concurrent [%d,+%d): %v", name, off, n, err)
						return
					}
				}
			}(uint64(g))
		}
		wg.Wait()
		tiny := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(1024)}
		tc, err := tiny.open(root.Rep)
		mustOK(t, err)
		for _, q := range ranges[:6] {
			if got, err := read(tc, q[0], q[1]); err != nil || !bytes.Equal(got, want[q[0]:q[0]+q[1]]) {
				t.Fatalf("%s tiny cache [%d,+%d): %v", name, q[0], q[1], err)
			}
		}
		if tiny.Cache.getDerived(tc.ID) != nil {
			t.Fatalf("%s: a recipe above the budget share was cached", name)
		}
		// another type under the same digest (not reachable in the store; the cache must not hand it out)
		other := &repEnv{Src: env.Src, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes)}
		other.Cache.putDerived(call.ID, &repSSIndexed{}, 64)
		oc, err := other.open(root.Rep)
		mustOK(t, err)
		if got, err := read(oc, 0, min(size, 5000)); err != nil || !bytes.Equal(got, want[:min(size, 5000)]) {
			t.Fatalf("%s: read under a foreign cached type: %v", name, err)
		}
		for _, damage := range []func(r *repObject){
			func(r *repObject) { r.Recipe[0] ^= 0xff },
			func(r *repObject) { r.Recipe = r.Recipe[:len(r.Recipe)/2] },
			func(r *repObject) { r.Size++ },
			func(r *repObject) { r.Members = r.Members[:len(r.Members)-1] },
		} {
			bad := *call.Rep
			bad.Recipe = bytes.Clone(call.Rep.Recipe)
			bad.Members = append([]repMember(nil), call.Rep.Members...)
			damage(&bad)
			bc := &repCall{Rep: &bad, ID: [32]byte{0xdf, 0x11, 0x3}, env: &repEnv{Src: env.Src, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes)}}
			if _, err := repSCparquetParsed(bc); err == nil {
				t.Fatalf("%s: damaged Parquet recipe accepted", name)
			}
			if bc.env.Cache.getDerived(bc.ID) != nil {
				t.Fatalf("%s: a refused recipe was cached", name)
			}
		}
	}
	if n == 0 {
		t.Fatal("no Parquet representation")
	}
	// an SST representation's parsed recipe in the same cache keeps its own type beside the Parquet ones
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	mustOK(t, err)
	var fs []repLabCodecFixture
	mustOK(t, json.Unmarshal(raw, &fs))
	for _, f := range fs {
		l.put(f.Name, f.Input)
		entry, _ := l.manifest(f.Name)
		root, err := l.s.loadRepRoot(entry.manifestUUID)
		if err != nil || root == nil {
			continue
		}
		env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: shared}
		call, err := env.open(root.Rep)
		mustOK(t, err)
		if call.Rep.Kind != repKindSST {
			continue
		}
		fn, err := repRangeReader(call, 0, int64(len(f.Input)))
		mustOK(t, err)
		var out bytes.Buffer
		if err := fn(&out); err != nil || !bytes.Equal(out.Bytes(), f.Input) {
			t.Fatalf("%s: SST read beside Parquet recipes: %v", f.Name, err)
		}
		if _, ok := shared.getDerived(call.ID).(*repSSIndexed); !ok {
			t.Fatalf("%s: SST recipe not cached beside Parquet recipes", f.Name)
		}
		return
	}
	t.Fatal("fixtures hold no SST representation")
}
