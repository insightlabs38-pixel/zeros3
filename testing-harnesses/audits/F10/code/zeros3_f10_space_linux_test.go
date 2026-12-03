//go:build linux

package main

// F10 audit overlay (not part of the engine): does disposable plan-cache
// state give its space back when the store's filesystem reaches the DF26
// free-space floor? Run on a small dedicated filesystem (a tmpfs mounted for
// the test), never on a user's store:
//
//	ZEROS3_F10_SPACE_DIR  a directory on that filesystem (required)
//	ZEROS3_F10_OUT        JSONL output (rows also printed as F10_SPACE)
//
// Three simulated executables leave two stale plan-cache generations. A filler
// file then leaves the filesystem at floor + need/2 bytes free, and a signed
// PUT of need bytes is refused (507) by the space gate. The test records what
// the plan cache holds, whether an optimizer pass at that point gives any of
// it back (an unchanged pass, then a pass after one more upgrade, which room()
// refuses at the cache floor), and whether the same PUT is admitted once the
// cache directory alone is deleted.
import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestF10SpacePressure(t *testing.T) {
	base := os.Getenv("ZEROS3_F10_SPACE_DIR")
	if base == "" {
		t.Skip("set ZEROS3_F10_SPACE_DIR to a directory on a small dedicated filesystem")
	}
	orig := rgExecSum
	t.Cleanup(func() { rgExecSum = orig })
	exe := func(k int) {
		rgExecSum = func() ([32]byte, error) { return sha256.Sum256([]byte(fmt.Sprint("f10 space executable ", k))), nil }
	}
	exe(0)
	dir, err := os.MkdirTemp(base, "store-")
	mustOK(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	s.writeBinaryManifests = true
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.ensureFeature(agFeature))
	c, stop := newDF20Client(t, s, 1)
	defer stop()
	for fam := range 40 {
		v := b5Text(uint64(9000+fam), 192<<10)
		for i := range 3 {
			mustOK(t, c.put(fmt.Sprintf("f%03d", fam), v, 0))
			v = b5Mutate(v, uint64(fam*100+i), 10)
		}
	}
	pol := df15DeltaPolicy()
	pol.AuthPolicy.Apply = true
	cacheDir := filepath.Join(dir, rgPlanCacheDir)
	row := func(step string, rep *OptimizeReport, extra map[string]any) {
		avail, total, err := statfsSpace(dir)
		mustOK(t, err)
		led := f10Ledger(t, dir)
		r := map[string]any{"step": step, "avail": avail, "total": total, "floor": spaceFloorAuto(total),
			"plan_cache_alloc": led[rgPlanCacheDir].Blocks, "plan_cache_files": led[rgPlanCacheDir].Files,
			"packs_alloc": led["packs"].Blocks, "refused": s.space.refused.Load()}
		if rep != nil {
			r["reuse"] = rep.Reuse
		}
		for k, v := range extra {
			r[k] = v
		}
		f10Emit(t, "F10_SPACE", r)
	}
	optimize := func(step string) *OptimizeReport {
		rep, err := s.AuthorityOptimize(t.Context(), pol)
		mustOK(t, err)
		row(step, &rep, nil)
		return &rep
	}
	for k := range 3 {
		exe(k)
		for i := range 3 {
			optimize(fmt.Sprintf("exe%d pass%d", k, i+1))
		}
	}
	// Leave floor + need/2 free.
	const need = 2 << 20
	avail, total, err := statfsSpace(dir)
	mustOK(t, err)
	filler := avail - (spaceFloorAuto(total) + need/2)
	if filler <= 0 {
		t.Fatalf("filesystem too small: %d free, floor %d", avail, spaceFloorAuto(total))
	}
	ff, err := os.Create(filepath.Join(base, "filler-"+filepath.Base(dir)))
	mustOK(t, err)
	t.Cleanup(func() { os.Remove(ff.Name()) })
	mustOK(t, syscall.Fallocate(int(ff.Fd()), 0, 0, filler))
	mustOK(t, ff.Close())
	payload := b5Text(424242, need)
	put := func(step string) error {
		err := c.put("pressure/obj", payload, 0)
		row(step, nil, map[string]any{"put_bytes": need, "put_err": fmt.Sprint(err)})
		return err
	}
	if put("put at floor") == nil {
		t.Fatalf("the PUT was admitted; the scenario did not reach the floor")
	}
	optimize("unchanged pass at floor")
	if err := put("put after unchanged pass"); err == nil {
		t.Logf("PUT admitted after an unchanged pass")
	} else if os.Getenv("ZEROS3_F10_SPACE_EXPECT") == "yield" {
		// Regression mode for patches/F10-002: the pass must give back the stale generations.
		t.Errorf("an optimizer pass at the floor gave back no plan-cache space and the PUT is still refused: %v", err)
	}
	exe(3)
	optimize("upgrade pass at floor")
	if put("put after upgrade pass") == nil {
		t.Logf("PUT admitted after an upgrade pass")
		return
	}
	// The disposable cache alone is deleted; nothing else changes.
	mustOK(t, os.RemoveAll(cacheDir))
	if err := put("put after deleting plan-cache"); err != nil {
		t.Logf("still refused with the cache deleted: %v", err)
	}
}
