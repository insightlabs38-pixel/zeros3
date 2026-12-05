//go:build df41

package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
)

// TestDF41Diag dumps the planner's view of a store: per node options, the incumbent and the
// searches from the incumbent and from a virtual all-CDC start over the same candidate set.
func TestDF41Diag(t *testing.T) {
	root := os.Getenv("DF41_STORE")
	if root == "" {
		t.Skip()
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pol := defaultServeOptimizePolicy()
	pol.Apply = false
	pol = pol.norm()
	ctx := context.Background()
	g, err := s.rgBuild(ctx, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer g.close()
	if err := g.generate(ctx); err != nil {
		t.Fatal(err)
	}
	g.markSurvivors()
	g.partition()
	cdc := g.currentSel()
	for i, nd := range g.nodes {
		for o, opt := range nd.opts {
			if opt.kind == rgCDC {
				cdc[i] = int32(o)
			}
		}
	}
	for i, nd := range g.nodes {
		k := ""
		if nd.obj != nil {
			k = nd.obj.key
		}
		fmt.Printf("node %d %s key=%s size=%d live=%v fixed=%v newest=%v ext=%d surv=%v cur=%d\n", i, hex.EncodeToString(nd.sha[:4]), k, nd.size, nd.live, nd.fixed, nd.newest, nd.extDep, g.survivorMask()[i], nd.curOpt)
		for o, opt := range nd.opts {
			var phys int64
			for _, c := range opt.comps {
				phys += g.cphys[c]
			}
			fmt.Printf("   opt %d kind=%d %s bases=%v phys=%d write=%d meta=%d depth=%d cur=%v\n", o, opt.kind, opt.label, opt.bases, phys, opt.write, opt.meta, opt.depth, opt.cur)
		}
	}
	show := func(name string, e *rgEval) {
		fmt.Printf("%s: obj=%.0f bytes=%d writes=%d retained=%d sel=%v\n", name, e.objective(), e.bytes, e.writes, e.retainedBytes(), e.sel)
	}
	show("current", newRGEval(g, g.currentSel()))
	show("cdc", newRGEval(g, cdc))
	e, _ := g.solve("global", pol.ReadWeight)
	show("planned", e)
	// virtual all-CDC start, same candidates and real inventory
	ev := newRGEval(g, cdc)
	for _, part := range g.parts {
		saved := snapshotSel(ev, part)
		_ = saved
		g.searchB7(ev, part, cdc)
		g.searchGroups(ev, part)
	}
	show("fromCDC", ev)
	for _, part := range g.parts {
		eo := newRGEval(g, g.currentSel())
		if eo.oracle(part, 1<<20) {
			show(fmt.Sprintf("oracle part %v", part), eo)
		}
	}
}
