package main

import "testing"

func TestMA2853NoOpenInstall(t *testing.T) {
	base := ma2848Fixture(4096)
	p := ma2849AppendInfo(810)
	p.open = true
	open, e := base.withPack(p, nil)
	mustOK(t, e)
	if len(open.packNeedles) != 0 {
		t.Fatal("creating an open segment installed a cold duplicate prefilter")
	}
	p = ma2849AppendInfo(811)
	closed, e := open.withPack(p, nil)
	mustOK(t, e)
	if len(closed.packNeedles) != len(closed.packs) {
		t.Fatal("closed publication failed to initialize a complete column")
	}
	same, e := closed.withPack(p, nil)
	mustOK(t, e)
	if same != closed {
		t.Fatal("duplicate changed the snapshot")
	}
	next, e := closed.withPack(ma2849AppendInfo(812), nil)
	mustOK(t, e)
	if len(next.packNeedles) != len(next.packs) || len(closed.packNeedles)+1 != len(next.packNeedles) {
		t.Fatal("incremental column or old snapshot size changed")
	}
}
