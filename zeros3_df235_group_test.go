package main

// DF235 integration of DF232-DF235: one store with mixed roots and settings, protected by class (DF232), damaged and mended in
// place (DF233), archived to offline media of which one does not come back (DF234), and recovered into a fresh store by its plan
// (DF235), exactly, with its settings.

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDF235GroupMedia(t *testing.T) {
	src, _ := df235Make(t, nil)
	arch := df235Archive(t, src.root)
	var dirs []string
	for i := range 3 {
		d := filepath.Join(t.TempDir(), fmt.Sprintf("medium%d", i))
		mustOK(t, os.Mkdir(d, 0o755))
		dirs = append(dirs, d)
	}
	st, err := writeMedia(arch, 2, 1, dirs, "df235")
	mustOK(t, err)
	mustOK(t, os.Remove(arch)) // only the media are kept
	// One medium is enough to plan: its catalog names every root.
	planFile, p := df235Plan(t, src.root, st.Media[2:], nil)
	if len(p.Uncovered) > 0 || len(p.Sources) != 1 {
		t.Fatalf("plan from one medium: %q %+v", p.Uncovered, p.Sources)
	}
	// Medium 0 does not come back: the other two are the archive.
	dest := filepath.Join(t.TempDir(), "fresh")
	c, err := runRecovery(planFile, dest, recoveryOptions{Archives: st.Media[1:]})
	if err != nil || !c.Same {
		t.Fatalf("run from two media: %+v %v", c, err)
	}
	df235Same(t, src, dest)
	// With one medium alone the content is not there: refused before anything is published, the staged store stays.
	dest2 := filepath.Join(t.TempDir(), "short")
	if _, err := runRecovery(planFile, dest2, recoveryOptions{Archives: st.Media[2:]}); err == nil {
		t.Fatal("one medium of three restored a store")
	}
	if _, err := os.Stat(dest2); !os.IsNotExist(err) {
		t.Fatal("a store appeared")
	}
	mustOK(t, discardRecovery(dest2))
}
