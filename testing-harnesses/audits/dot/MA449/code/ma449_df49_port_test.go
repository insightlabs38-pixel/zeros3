package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA449PortUUIDMembership(t *testing.T) {
	r := reachabilityResult{ManifestSHA: map[string][32]byte{"full-only": {}}}
	if !r.refManifest("full-only") || !r.referencesManifest341("full-only") || r.refManifest("missing") {
		t.Fatal("full-scan UUID membership")
	}
	r.graphRefs = func(id string) bool { return id == "graph-only" }
	if !r.refManifest("graph-only") || !r.referencesManifest341("graph-only") || r.refManifest("full-only") {
		t.Fatal("advanced graph must define membership")
	}
}

func TestMA449PortPackWindowHandleIdentity(t *testing.T) {
	dir := t.TempDir()
	st := &packState{packs: make([]packInfo, packHandleSlots+1)}
	for i := range st.packs {
		p := filepath.Join(dir, fmt.Sprint(i))
		if e := os.WriteFile(p, []byte{byte(i)}, 0600); e != nil {
			t.Fatal(e)
		}
		st.packs[i].path = p
	}
	h := &packHandles{}
	defer h.close()
	f0, e := h.open(st, 0)
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i < packHandleSlots; i++ {
		if _, e := h.open(st, int32(i)); e != nil {
			t.Fatal(e)
		}
		if !h.holds(st, 0, f0) || h.holds(st, int32(i), f0) {
			t.Fatal("wrong held pointer", i)
		}
	}
	if h.holds(&packState{}, 0, f0) {
		t.Fatal("other locator snapshot incorrectly holds file")
	}
	if _, e = h.open(st, packHandleSlots); e != nil {
		t.Fatal(e)
	}
	if h.holds(st, 0, f0) {
		t.Fatal("evicted descriptor held")
	}
	f1, e := h.open(st, 0)
	if e != nil || f0 == f1 || !h.holds(st, 0, f1) {
		t.Fatal("reopen", e)
	}
	next := &packState{packs: st.packs}
	f2, e := h.open(next, 0)
	if e != nil || f2 == f1 || h.holds(st, 0, f1) || !h.holds(next, 0, f2) {
		t.Fatal("snapshot switch", e)
	}
	h.close()
	if h.holds(next, 0, f2) {
		t.Fatal("closed descriptor held")
	}
}
