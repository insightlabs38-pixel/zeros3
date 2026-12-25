package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type p321group struct {
	c        []compactCandidate
	payload  map[[32]byte][]byte
	raw, ind int64
}

func (g *p321group) add(k [32]byte, b []byte) {
	if g.payload == nil {
		g.payload = map[[32]byte][]byte{}
	}
	if _, ok := g.payload[k]; ok {
		return
	}
	g.payload[k] = b
	g.c = append(g.c, compactCandidate{sum: k, size: int64(len(b))})
	g.raw += int64(len(b))
	g.ind += packPriceLen(b) + packRecordBytes
}
func p321stage(t *testing.T, s *Store, g *p321group, k int) (stored, raw, ind int64, refs int, cpu time.Duration) {
	t.Helper()
	if len(g.c) == 0 {
		return
	}
	var c []compactCandidate
	for _, v := range g.c {
		if k == 1 || int(v.sum[0])%k == 0 {
			c = append(c, v)
			raw += v.size
			ind += packPriceLen(g.payload[v.sum]) + packRecordBytes
		}
	}
	if len(c) == 0 {
		v := g.c[0]
		c = append(c, v)
		raw = v.size
		ind = packPriceLen(g.payload[v.sum]) + packRecordBytes
	}
	// This is a single hypothetical pack group, not the native finalizer's exact layout.
	slices.SortFunc(c, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	at := p314CPU()
	p, _, e := s.stagePack(tierHot, c, func(k [32]byte) ([]byte, error) {
		b, ok := g.payload[k]
		if !ok {
			return nil, fmt.Errorf("absent exact component")
		}
		return b, nil
	}, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	cpu = p314CPU() - at
	if e != nil {
		t.Fatal("native shadow stage", e)
	}
	defer os.Remove(p)
	seen := map[[32]byte]bool{}
	in, es, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
		if want, ok := g.payload[r.sha]; ok {
			if !bytes.Equal(want, logical) {
				return false
			}
			seen[r.sha] = true
		}
		return true
	})
	if e != nil {
		t.Fatal("actual native shadow proof", e)
	}
	for _, v := range c {
		if !seen[v.sum] {
			t.Fatal("shadow omitted component", v.sum)
		}
	}
	for _, r := range es {
		if isRefRecord(r.codec) {
			refs++
		}
	}
	return in.size, raw, ind, refs, cpu
}
func p321Panel(t *testing.T, name string, bodies [][]byte, delta bool) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		if _, e = seal199Put(s, "b", fmt.Sprintf("v/%03d", i), b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	var plan int64
	var applied int
	if delta {
		p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", PackSmall: true}
		r, e := s.AuthorityOptimize(t.Context(), p)
		if e != nil || r.Failed != 0 {
			t.Fatal(e, r.Failed)
		}
		plan = r.Planned.ComponentBytes
		applied = r.Applied
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() || rr.tbl == nil {
		t.Fatal("native closure scan", e, rr.Issues)
	}
	var groups [2]p321group
	add := func(k [32]byte, b []byte) {
		if sha256.Sum256(b) != k {
			t.Fatal("exact actual closure")
		}
		i := 0
		if _, ok := s.packLookup(k); !ok {
			i = 1
		}
		groups[i].add(k, b)
	}
	for i, k := range rr.tbl.keys {
		b, e := s.casRead(k)
		if e != nil || int64(len(b)) != rr.tbl.lens[i] {
			t.Fatal("native closure component", e)
		}
		add(k, b)
	}
	for id, k := range rr.ManifestSHA {
		if _, ok := s.packLookup(k); ok {
			b, e := s.loadManifestBytes(id, k)
			if e != nil {
				t.Fatal(e)
			}
			add(k, b)
		}
	}
	var full, half, quarter, halfInd, quarterInd, baseline, raw int64
	for i, g := range groups {
		if len(g.c) == 0 {
			continue
		}
		q := map[int]int64{}
		var cp time.Duration
		for _, k := range []int{1, 2, 4} {
			wire, sraw, sind, refs, cpu := p321stage(t, s, &g, k)
			cp += cpu
			if k == 1 {
				full += wire
				raw += g.raw
				baseline += g.ind
				q[1] = wire
			} else {
				pred := wire * g.raw / sraw
				predI := wire * g.ind / sind
				if k == 2 {
					half += pred
					halfInd += predI
				} else {
					quarter += pred
					quarterInd += predI
				}
				q[k] = pred
			}
			t.Logf("family=%s delta=%t group=%d records=%d sample=%d total_raw=%d sample_raw=%d total_ind=%d sample_ind=%d wire=%d ref_records=%d cpu=%s", name, delta, i, len(g.c), k, g.raw, sraw, g.ind, sind, wire, refs, cpu)
		}
		t.Logf("family=%s delta=%t group=%d full=%d half_raw_scale=%d quarter_raw_scale=%d stageCPU=%s", name, delta, i, q[1], q[2], q[4], cp)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	_, alloc, e := elf287Size(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	_, _, actual := s.packTotals()
	for i, b := range bodies {
		ent, m, e := s.headServed("b", fmt.Sprintf("v/%03d", i))
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal("root", e)
		}
		r := s.openBodyReaderFor(m, byteRange{0, ent.size - 1}, false)
		h := sha256.New()
		var n int64
		for {
			p, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			h.Write(p)
			n += int64(len(p))
		}
		r.close()
		w := sha256.Sum256(b)
		if n != ent.size || !bytes.Equal(h.Sum(nil), w[:]) {
			t.Fatal("full actual archive")
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
	t.Logf("RESULT family=%s delta=%t applied=%d plan=%d full_shadow=%d raw=%d independent_price=%d half_raw=%d quarter_raw=%d half_ind=%d quarter_ind=%d actual_pack=%d actual_alloc=%d", name, delta, applied, plan, full, raw, baseline, half, quarter, halfInd, quarterInd, actual, alloc)
}
func TestBacklogPack321(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path, ext string
		v               []string
	}{
		{"cert-manager", "ref64-structured/certmgr-crd", ".yaml", []string{"01", "03", "06"}},
		{"gateway", "ref72-structured/gateway-crd", ".yaml", []string{"01", "03", "05"}},
		{"formatjs", "ref64-structured/formatjs-locale", ".js", []string{"01", "02"}},
		{"cldr", "ref72-structured/cldr-numbers", ".json", []string{"01", "02"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var bodies [][]byte
			for _, v := range f.v {
				bodies = append(bodies, p316Dir(t, filepath.Join(root, f.path, v), f.ext))
			}
			for _, delta := range []bool{false, true} {
				t.Run(fmt.Sprint(delta), func(t *testing.T) { p321Panel(t, f.name, bodies, delta) })
			}
		})
	}
}
