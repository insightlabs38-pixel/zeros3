package main

// DF235 integration of DF232-DF235: one store with mixed roots and settings, protected by class (DF232), damaged and mended in
// place (DF233), archived to offline media of which one does not come back (DF234), and recovered into a fresh store by its plan
// (DF235), exactly, with its settings.

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func df235Size(t *testing.T, name string) int64 {
	fi, err := os.Stat(name)
	mustOK(t, err)
	return fi.Size()
}

func TestDF235GroupLifecycle(t *testing.T) {
	src, _ := df235Make(t, nil) // bucket own with versions and rules, its class m=3 (DF232), an owner, a volume, a tree, a policy
	// Local damage: a pack that the bucket's class shapes is repaired in place (DF233): only the damaged slices are written.
	packs, err := filepath.Glob(filepath.Join(src.root, "packs", "*"+packFileSuffix))
	mustOK(t, err)
	if len(packs) == 0 {
		t.Fatal("no sealed pack")
	}
	slices.SortFunc(packs, func(a, b string) int { return cmp.Compare(df235Size(t, b), df235Size(t, a)) })
	orig, err := os.ReadFile(packs[0])
	mustOK(t, err)
	hurt := bytes.Clone(orig)
	hurt[len(hurt)/2] ^= 0x5a
	mustOK(t, os.WriteFile(packs[0], hurt, 0o644))
	id := strings.TrimSuffix(filepath.Base(packs[0]), packFileSuffix)
	var rep protRepairReport
	mustOK(t, protectRepairFiles(context.Background(), src.root, map[string]bool{id: true}, true, &rep))
	if rep.RepairedPacks != 1 || rep.Staged != 0 || rep.InPlaceBytes == 0 || rep.InPlaceBytes >= int64(len(orig)) {
		t.Fatalf("repair of a classed pack: %+v (%d bytes)", rep, len(orig))
	}
	if b, _ := os.ReadFile(packs[0]); !bytes.Equal(b, orig) {
		t.Fatal("the pack is not exact")
	}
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
	if len(p.Uncovered) > 0 || len(p.Sources) != 1 || len(p.Classes) != 1 || !strings.Contains(p.Classes[0], "met=true") {
		t.Fatalf("plan from one medium: %q %+v %q", p.Uncovered, p.Sources, p.Classes)
	}
	// The media carry the bucket's versioning and rules (DF234): only the owner, policy and protection come from the plan.
	if !slices.Equal(p.FromPlan, []string{"owners", "protection", "tier_policy"}) {
		t.Fatalf("from the plan: %q", p.FromPlan)
	}
	// Medium 0 does not come back: the other two are the archive.
	dest := filepath.Join(t.TempDir(), "fresh")
	c, err := runRecovery(planFile, dest, recoveryOptions{Archives: st.Media[1:]})
	if err != nil || !c.Same {
		t.Fatalf("run from two media: %+v %v", c, err)
	}
	df235Same(t, src, dest)
	if cfg, err := readProtectConfig(dest); err != nil || len(cfg.Classes) != 1 {
		t.Fatalf("the class did not come back: %+v %v", cfg, err)
	}
	// The recovered store's own protection is the source's: after its first pass the class is met there too.
	s := b4OpenMaint(t, dest)
	s.sealSegments()
	mustOK(t, s.Close())
	df156Sync(t, dest)
	q, err := makeRecoveryPlan(dest, nil, nil)
	mustOK(t, err)
	if len(q.Classes) != 1 || !strings.Contains(q.Classes[0], "bucket:own m=3 met=true") {
		t.Fatalf("classes at the recovered store: %q", q.Classes)
	}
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
