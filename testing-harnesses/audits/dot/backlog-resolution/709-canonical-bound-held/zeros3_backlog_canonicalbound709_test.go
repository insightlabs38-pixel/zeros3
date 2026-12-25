package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type bound709Stats struct {
	wrappers, postReject, strictReject, strictUnknown, streams, selectedStream, otherStream, selectedWrappers int
	replay, cdc                                                                                               []float64
}

var backlog709 bound709Stats

func backlog709Observe(g *rgGraph, e *rgEval) {
	st := bound709Stats{}
	infeasible := map[int32]bool{}
	for i, n := range g.nodes {
		if !n.live || n.obj == nil {
			continue
		}
		for oi, o := range n.opts {
			if !o.canon || o.replay == rgReplayNone || len(o.bases) != 1 {
				continue
			}
			st.wrappers++
			lower := g.model.Fixed + rgReplayCost[o.replay].Whole*float64(n.size)
			st.replay = append(st.replay, lower)
			st.cdc = append(st.cdc, n.cdcWhole)
			if e.sel[i] == int32(oi) {
				st.selectedWrappers++
			}
			if g.pol.WholeBudget <= 0 {
				continue
			}
			if lower > g.pol.WholeBudget*n.cdcWhole {
				st.postReject++
				infeasible[o.bases[0]] = true
			}
			// A conservative bound for these exact complete ordinary manifest
			// chunk lists, before graph analysis, allowing any component type.
			var total int64
			for _, c := range n.obj.man.Chunks {
				total += c.Length
			}
			if total != n.size {
				st.strictUnknown++
				continue
			}
			w := g.model.Whole
			upper := g.model.Fixed
			if w.Out > 0 {
				upper += float64(len(n.obj.man.Chunks))*w.Rec + float64(n.size)*(w.Out+max(w.Raw, w.Infl, w.Prog, w.LZRC))
			} else {
				upper += float64(len(n.obj.man.Chunks))*max(g.model.WRec, rgSSTMemberWholeUS) + float64(n.size)*g.model.WByte
			}
			if lower > g.pol.WholeBudget*upper {
				st.strictReject++
			}
		}
	}
	st.streams = len(infeasible)
	for id := range infeasible {
		if e.req[id] > 0 || g.nodes[id].live {
			st.selectedStream++
		}
	}
	for i, n := range g.nodes {
		if !n.live && e.req[i] == 0 {
			continue
		}
		o := e.opt(int32(i))
		if o.canon {
			continue
		}
		for _, b := range o.bases {
			if infeasible[b] {
				st.otherStream++
			}
		}
	}
	backlog709 = st
}
func TestBacklogNativeCanonicalBound709(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_709_ROOT")
	ts := os.Getenv("ZEROS3_BACKLOG_709_TS")
	get := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	a, b := get(filepath.Join(ts, "2.0.9.tgz")), get(filepath.Join(ts, "2.0.10.tgz"))
	c, d := get(filepath.Join(w, "canon126/fixtures/ersst-dev.npy.gz")), get(filepath.Join(w, "canon126/fixtures/ersst-hold.npy.gz"))
	z, e := gzip.NewReader(bytes.NewReader(a))
	if e != nil {
		t.Fatal(e)
	}
	un, e := io.ReadAll(z)
	z.Close()
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range []struct {
		name string
		data [][]byte
	}{{"released", [][]byte{a, b}}, {"cross-format", [][]byte{a, b, un}}, {"scientific", [][]byte{c, d}}} {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			for i, p := range f.data {
				done := s.beginOp()
				in, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), in, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, x := range []struct {
				name           string
				rw, ww, rb, wb float64
			}{{"hard-hot", 400, 20, 2.5, 2}, {"hard-whole", 0, 0, 0, 2}, {"archive", 0, 0, 0, 0}} {
				p := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: true, Order: "oldest", MaxBases: 3, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Locality: []int{0, 32}, FastReencode: true, Canonical: true, ReadWeight: x.rw, WholeWeight: x.ww, ReadBudget: x.rb, WholeBudget: x.wb}
				backlog709 = bound709Stats{}
				at := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), p)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Failed)
				}
				t.Logf("bound709 family=%s policy=%s wall=%s planned=%d options=%d canon_stats=%+v observed=%+v", f.name, x.name, time.Since(at), r.Planned.Bytes, r.Options, r.Canon, backlog709)
			}
			for i, b := range f.data {
				_, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(b)))
				if e != nil || !bytes.Equal(got, b) {
					t.Fatal("exact original", e)
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
