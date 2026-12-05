package main

import (
	"fmt"
	"testing"
)

func TestMA68DenseGuardInputs(t *testing.T) {
	valid := agGroup{sealed: true, live: 910, frameBytes: 910, sealAt: agHeaderLen + 910}
	if !valid.allLiveDense() {
		t.Fatal("ordinary packed, fully live group not identified")
	}
	for _, e := range []struct {
		name   string
		adjust func(*agGroup)
	}{
		{"unknown seal", func(g *agGroup) { g.sealAt = 0 }},
		{"unsealed", func(g *agGroup) { g.sealed = false }},
		{"has gap", func(g *agGroup) { g.sealAt += 64 }},
		{"dead frames", func(g *agGroup) { g.live-- }},
		{"has a tomb", func(g *agGroup) { g.sawTomb = true }},
	} {
		t.Run(e.name, func(t *testing.T) {
			g := valid
			e.adjust(&g)
			if g.allLiveDense() {
				t.Fatal("group with uncertain or reclaimable work skipped")
			}
		})
	}
}
func TestMA68DensityAfterReopen(t *testing.T) {
	prev, want := agTargetBytes, agWanted
	agTargetBytes, agWanted = 32<<10, true
	defer func() { agTargetBytes, agWanted = prev, want }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ma68OK(t, e)
	ma68OK(t, s.ensureFeature(agFeature))
	data := make([][]byte, 0, 1800)
	for i := range 1800 {
		data = append(data, ma68Record(t, i, 1, 1))
	}
	ma68OK(t, s.agAppend(data, nil))
	s.Close()
	s, e = OpenStore(dir)
	ma68OK(t, e)
	defer s.Close()
	ma68OK(t, s.agRefresh())
	dense := 0
	for _, g := range s.auth.ag.groups {
		if g.allLiveDense() {
			dense++
		}
	}
	if dense == 0 {
		t.Fatal("trailer did not establish fully live sealed spans")
	}
	old, phys := ma68GroupFootprint(t, s)
	x, e := s.agCompact(false)
	ma68OK(t, e)
	if x.Compacted != 0 {
		t.Fatalf("reopened group unnecessarily rewritten: %+v", x)
	}
	current, allocated := ma68GroupFootprint(t, s)
	if old != current || phys != allocated {
		t.Fatal("physical group extent changed")
	}
	fmtHash := ma68Verify(t, s, data)
	t.Log(fmt.Sprintf("sealed=%d logical=%d allocated=%d fingerprint=%x", dense, old, phys, fmtHash))
}
