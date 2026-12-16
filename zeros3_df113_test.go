package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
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
		r.Segs[i].Frags, r.Segs[i].Ckpt = nil, nil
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

// Store adoption: a Parquet representation with fragment directories raises "pqfrag" before it is published, reads
// exactly through the store after reopen and reclaim, passes deep verify, and the feature is negotiated for transfer.
func TestDF113FragmentStore(t *testing.T) {
	l := newAuthLab(t)
	for _, n := range []string{"pa_frag_v1.parquet", "pa_frag_v2.parquet"} {
		b, err := os.ReadFile(filepath.Join("testdata", "df113", n))
		mustOK(t, err)
		l.put(n, b)
	}
	rep := l.migrate(AuthPolicy{AllowRep: true, MinSaving: -100})
	forms := map[string]int{}
	for _, p := range rep.Plans {
		forms[p.Form]++
	}
	if forms["rep"] != 2 {
		t.Fatalf("forced migration forms %v", forms)
	}
	if !slices.Contains(l.s.formatSnapshot().Features, parquetFragFeature) {
		t.Fatal("pqfrag not raised")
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
	if x := (storeFormat{Features: []string{parquetFragFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == parquetFragFeature })
	src := caps
	src.Features = []string{parquetFragFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("pqfrag is not negotiated")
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
