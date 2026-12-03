package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestDF28PlanCacheYieldsToPayload (F10-002, real ENOSPC accounting): on a small dedicated filesystem
// (ZEROS3_DF26_FULL, e.g. a 24 MiB tmpfs) a payload the floor would refuse is admitted once the gate
// has trimmed disposable plan-cache entries, and refused when nothing disposable is left.
func TestDF28PlanCacheYieldsToPayload(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF26_FULL")
	if dir == "" {
		t.Skip("set ZEROS3_DF26_FULL to an empty small filesystem")
	}
	root, err := os.MkdirTemp(dir, "df28-")
	mustOK(t, err)
	t.Cleanup(func() { os.RemoveAll(root) })
	pc := filepath.Join(root, rgPlanCacheDir)
	mustOK(t, os.MkdirAll(pc, 0o755))
	for i := range 32 { // 8 MiB of disposable entries
		mustOK(t, os.WriteFile(filepath.Join(pc, fmt.Sprintf("%064x", i)), make([]byte, 256<<10), 0o644))
	}
	avail, total, err := statfsSpace(root)
	mustOK(t, err)
	floor := spaceFloorAuto(total)
	ballast := avail - floor - (1 << 20) // leave a MiB above the floor
	if ballast <= 0 {
		t.Skip("filesystem too small")
	}
	f, err := os.Create(filepath.Join(root, "ballast"))
	mustOK(t, err)
	_, err = f.Write(make([]byte, ballast))
	f.Close()
	mustOK(t, err)
	g := &spaceGate{floor: -1}
	a, err := g.admit(root, 2<<20)
	if err != nil {
		t.Fatalf("2 MiB refused with %d MiB of plan cache present: %v", 8, err)
	}
	a.release()
	ents, _ := os.ReadDir(pc)
	if len(ents) == 32 {
		t.Fatal("admitted without trimming: the ballast left room")
	}
	mustOK(t, os.RemoveAll(pc))
	if _, err := g.admit(root, 16<<20); err == nil {
		t.Fatal("16 MiB admitted past the floor with nothing disposable left")
	}
	t.Logf("floor %d, %d of 32 entries left after the trim", floor, len(ents))
}
