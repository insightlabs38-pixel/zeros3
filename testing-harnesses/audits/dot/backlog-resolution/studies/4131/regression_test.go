package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativePacedCompiledApply4131(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("source"))
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		p := bytes.Clone(raw[117903 : 117903+(128<<10)])
		for j := i * 193; j < len(p); j += 4096 {
			p[j] ^= byte(i + 1)
		}
		_, e := s.PutObject("source", fmt.Sprintf("v%d", i), p, "application/octet-stream", nil)
		must(e)
	}
	pol := (OptimizePolicy{AuthPolicy: AuthPolicy{Order: "archive", AllowRep: true, MinObject: 1, Candidates: 2}, CompiledTransforms: true, WorkBudget: 1 << 30, Profile: "archive"}).norm()
	makeGraph := func() *rgGraph {
		g, e := s.rgBuild(ctx, pol)
		must(e)
		must(g.generate(ctx))
		if g.pc == nil {
			t.Fatal("cache")
		}
		return g
	}
	first := makeGraph()
	if first.pc.st.CompiledMisses == 0 {
		t.Fatal("no compiled analysis")
	}
	// A malformed analysis payload with an otherwise valid native cache
	// entry must be treated as a miss, never as publication content.
	var corruptKey [32]byte
	for _, nd := range first.nodes {
		for _, o := range nd.opts {
			if o.compiledReceipt != nil {
				bn := first.nodes[o.compiledReceipt.Base]
				a, e := json.Marshal(bn.obj.man)
				must(e)
				b, e := json.Marshal(nd.obj.man)
				must(e)
				corruptKey = first.pc.key('V', []byte(fmt.Sprintf("compiled-pair-receipt-v1/static=%t/small=%t", packStaticRecords, pdSmallRecords)), a, b)
				break
			}
		}
		if corruptKey != ([32]byte{}) {
			break
		}
	}
	if corruptKey == ([32]byte{}) || first.pc.get('V', corruptKey) == nil {
		t.Fatal("missing analysis cache")
	}
	first.pc.put('V', corruptKey, []byte("{"))
	if !bytes.Equal(first.pc.get('V', corruptKey), []byte("{")) {
		t.Fatal("fixture cache write")
	}
	first.pc.finish(false)
	first.close()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	repaired := makeGraph()
	if repaired.pc.st.Corrupt == 0 || repaired.pc.st.CompiledMisses == 0 || repaired.pc.st.CompiledHits == 0 {
		t.Fatal("invalid cache did not recover", repaired.pc.st.Corrupt, repaired.pc.st.CompiledMisses, repaired.pc.st.CompiledHits)
	}
	repaired.pc.finish(false)
	repaired.close()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	g := makeGraph()
	defer func() {
		if g != nil {
			g.close()
		}
	}()
	if g.pc.st.CompiledHits == 0 || g.pc.st.CompiledMisses != 0 {
		t.Fatal("expected warm compiled cache", g.pc.st.CompiledHits, g.pc.st.CompiledMisses)
	}
	sel := g.currentSel()
	ev := newRGEval(g, sel)
	vi, oi := int32(-1), int32(-1)
	for i, nd := range g.nodes {
		for j, o := range nd.opts {
			if o.compiledReceipt != nil && o.compiled != nil && len(o.compiled.records) == 0 && int32(j) != nd.curOpt && ev.allowed(int32(i), int32(j)) {
				vi, oi = int32(i), int32(j)
				break
			}
		}
		if vi >= 0 {
			break
		}
	}
	if vi < 0 {
		t.Fatal("no admissible warm compiled option")
	}
	nd := g.nodes[vi]
	selected := nd.opts[oi]
	prior, e := s.authLoad(nd.sha)
	must(e)
	if prior != nil {
		t.Fatal("unexpected existing authority")
	}
	src, e := s.manifestBytes(nd.obj.man)
	must(e)
	if sha256.Sum256(src) != nd.sha {
		t.Fatal("source")
	}
	sel[vi] = oi
	exact := selected.compiledReceipt
	altered := *exact
	altered.Receipt.Records = append([]rgCompiledRecordReceipt(nil), exact.Receipt.Records...)
	altered.Receipt.Records[0].Price++
	selected.compiledReceipt = &altered
	rep := &OptimizeReport{}
	must(g.apply(ctx, newRGEval(g, sel), rep))
	after, e := s.authLoad(nd.sha)
	must(e)
	if rep.Failed != 1 || rep.Applied != 0 || after != nil {
		t.Fatal("altered plan published", rep.Applied, rep.Failed)
	}
	selected.compiledReceipt = exact
	rep = &OptimizeReport{}
	must(g.apply(ctx, newRGEval(g, sel), rep))
	after, e = s.authLoad(nd.sha)
	must(e)
	if rep.Applied != 1 || rep.Failed != 0 || after == nil || after.Form != authFormRep || after.Root.Rep != selected.compiled.root.Rep {
		t.Fatal("ordinary selected publication", rep.Applied, rep.Failed)
	}
	got, e := s.manifestBytes(nd.obj.man)
	must(e)
	if !bytes.Equal(got, src) {
		t.Fatal("native object after apply")
	}
	g.pc.finish(false)
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	g.close()
	g = nil
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	after, e = s.authLoad(nd.sha)
	must(e)
	if after == nil || after.Root.Rep != selected.compiled.root.Rep {
		t.Fatal("published authority lost on reopen")
	}
	got, e = s.manifestBytes(nd.obj.man)
	must(e)
	if !bytes.Equal(got, src) {
		t.Fatal("reopened native source")
	}
	z, e = s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Log("actual warm graph normal apply rejected altered metadata without publication, fresh exact receipt published ordinary verified authority, original native bytes exact")
}
