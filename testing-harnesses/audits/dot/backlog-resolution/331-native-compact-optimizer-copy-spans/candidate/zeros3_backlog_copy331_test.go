package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func c331Panel(t *testing.T, name string, bodies [][]byte) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		if _, e = seal199Put(s, "b", fmt.Sprintf("v/%03d", i), b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	var graph *rgGraph
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
	report, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || report.Failed != 0 || graph == nil || report.Applied == 0 {
		t.Fatal("actual native plan", e, report.Failed, report.Applied)
	}
	g := graph
	var arrayBytes int64
	var spans, narrow, options int
	h := sha256.New()
	model := sha256.New()
	eval := newRGEval(g, g.currentSel())
	order := make([]int, len(g.nodes))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]) })
	for _, v := range order {
		nd := g.nodes[v]
		h.Write(nd.sha[:])
		original := eval.sel[v]
		for k, o := range nd.opts {
			cs, n, mem := c331view(o)
			if len(cs) == 0 {
				continue
			}
			options++
			spans += len(cs)
			narrow += n
			arrayBytes += mem
			var w rgPW
			w.layout(o)
			h.Write(w.b)
			h.Write(o.sum[:])
			other := &rgOpt{pieces: o.pieces, bases: o.bases}
			r := rgPR{b: w.b}
			if !r.layout(other) || !r.done() {
				t.Fatal("native layout cache roundtrip", name, k)
			}
			cs2, _, _ := c331view(other)
			if !slices.Equal(cs, cs2) {
				t.Fatal("copy spans changed by cache roundtrip")
			}
			var w2 rgPW
			w2.layout(other)
			if !bytes.Equal(w.b, w2.b) {
				t.Fatal("exact native serialized layout")
			}
			eval.set(int32(v), int32(k))
			a, b := g.sparseCost(eval, int32(v)), g.wholeCost(eval, int32(v))
			var x [16]byte
			binary.LittleEndian.PutUint64(x[:8], math.Float64bits(a))
			binary.LittleEndian.PutUint64(x[8:], math.Float64bits(b))
			model.Write(x[:])
			eval.set(int32(v), original)
		}
	}
	if spans == 0 {
		t.Fatal("no actual native spans")
	}
	t.Logf("family=%s nodes=%d options=%d spans=%d narrow=%d retained_copy_bytes=%d exact_layout=%x exact_read_model=%x applied=%d planned=%d meta=%d writes=%d", name, len(g.nodes), options, spans, narrow, arrayBytes, h.Sum(nil), model.Sum(nil), report.Applied, report.Planned.ComponentBytes, report.Planned.MetaBytes, report.Planned.WriteBytes)
	for i, b := range bodies {
		ent, m, e := s.headServed("b", fmt.Sprintf("v/%03d", i))
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal("native root", e)
		}
		out, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(out, b) {
			t.Fatal("native exact whole", i, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
func TestBacklogCopy331Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	t.Run("source", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "8ac0aa78d7a14b41367e2120a29530ae62e2fdc3"} {
			b = append(b, read("wholetrace47/corpus/"+id+".go.txt"))
		}
		c331Panel(t, "source", b)
	})
	t.Run("elf", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"} {
			p := read("exe71/" + id + "/zeros3")
			b = append(b, bytes.Clone(p[1<<20:9<<20]))
		}
		c331Panel(t, "elf", b)
	})
	t.Run("crd", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"01", "02", "03", "05"} {
			b = append(b, p316Dir(t, filepath.Join(root, "ref72-structured/gateway-crd", id), ".yaml"))
		}
		c331Panel(t, "crd", b)
	})
}
