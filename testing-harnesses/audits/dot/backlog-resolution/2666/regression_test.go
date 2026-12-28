package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogPairPriceFactoring2666(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	markers := []string{"func (s *Store) rgBuild(", "func (s *Store) AuthorityOptimize(", "func (s *Store) FileTreeCreate("}
	var mans []manifestV1
	var bodies [][]byte
	for _, owner := range []int{207, 215, 223, 231, 235} {
		raw, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", owner))
		must(e)
		for i, m := range markers {
			at := bytes.Index(raw, []byte(m))
			if at < 0 || at+1<<20 > len(raw) {
				t.Fatal(m, owner)
			}
			v := bytes.Clone(raw[at : at+(1<<20)])
			en, e := s.PutObject("fixture", fmt.Sprintf("family/%02d/source", i), v, "", nil)
			must(e)
			man, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
			must(e)
			mans = append(mans, man)
			bodies = append(bodies, v)
		}
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Candidates: 6, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 4096, noPlanCache: true, RetainDeltaPlans: true}.norm()
	g, e := s.rgBuild(t.Context(), pol)
	must(e)
	defer g.close()
	must(g.generate(t.Context()))
	g.markSurvivors()
	g.partition()
	ev, _ := g.solve(pol.Algorithm, pol.ReadWeight)
	compress := func(b []byte) int {
		var out bytes.Buffer
		w, e := flate.NewWriter(&out, flate.BestSpeed)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return out.Len()
	}
	var eligible, recorded, selected int
	var rawP, compP, prices, rawEnvelope, compressedEnvelope int64
	var reencode time.Duration
	count := 0
	for i, nd := range g.nodes {
		for j, o := range nd.opts {
			if o.kind != rgDelta || o.rep != nil || o.compiled != nil || o.canon || o.splice || o.structured || o.replay != 0 || o.win || o.zn7 || o.stack != nil || o.joint != nil {
				continue
			}
			eligible++
			plan := g.plans[o.sum]
			if len(plan) == 0 {
				continue
			}
			if sha256.Sum256(plan) != o.sum {
				t.Fatal("exact retained native envelope")
			}
			p, ok := g.encodeOptions([]*rgOpt{o})
			if !ok {
				continue
			}
			decoded, ok := g.decodeOptions(nd, p)
			if !ok || len(decoded) != 1 || decoded[0].sum != o.sum || !slices.Equal(decoded[0].bases, o.bases) || !slices.Equal(decoded[0].pieces, o.pieces) {
				t.Fatal("exact native P replay")
			}
			rawP += int64(len(p))
			compP += int64(compress(p))
			rawEnvelope += int64(len(plan))
			compressedEnvelope += int64(compress(plan))
			for _, id := range o.pieces {
				prices += int64(len(binary.AppendVarint(nil, g.cphys[id])))
			}
			recorded++
			if int32(j) == ev.sel[i] && count < 12 {
				at := time.Now()
				blob, e := g.encodeBlob(t.Context(), nd, o, &OptimizeReport{})
				must(e)
				reencode += time.Since(at)
				if len(blob) == 0 {
					t.Fatal("empty selected reencode")
				}
				count++
				selected++
			}
		}
	}
	if recorded == 0 {
		t.Fatal("actual retained eligible plan absent")
	}
	t.Logf("actual options=%d exact retained sampled=%d selected ordinary reencode=%d raw P=%d compressed P=%d price varints=%d raw envelopes=%d compressed envelopes=%d reencode=%s current cache total=%d tight=%t", eligible, recorded, selected, rawP, compP, prices, rawEnvelope, compressedEnvelope, reencode, g.planBytes, g.planTight)
	for i, m := range mans {
		p, e := s.manifestBytes(m)
		must(e)
		if !bytes.Equal(p, bodies[i]) {
			t.Fatal("actual native histories", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
}
