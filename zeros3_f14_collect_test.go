package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F14-001: remote collect must not delete the body of a pack that live records
// still reference when its stub and sidecar are both gone from the cold
// directory (file loss, a partial restore). Each case removes local files,
// expects a refusal that deletes nothing, puts the files back and reads every
// object.
func TestF14RemoteCollectLostStub(t *testing.T) {
	r := newDF22Remote(t)
	for _, c := range []struct {
		name string
		all  bool // empty the whole cold packs directory, not one pack
	}{{"one-pack", false}, {"emptied-cold-dir", true}} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies := df22Store(t, 6, 1_200_000)
			df22Init(t, dir, r, "f14/"+c.name)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply, opt.BundleBelow = true, 0 // one object per pack
			if rep, err := s.remoteOffload(opt); err != nil || rep.Packs < 2 {
				t.Fatalf("offload: %+v %v", rep, err)
			}
			s.Close()
			cold := tierPackDir(dir, tierCold)
			sides, _ := filepath.Glob(filepath.Join(cold, "*"+remoteSidecarSuffix))
			if len(sides) < 2 {
				t.Fatalf("sidecars: %v", sides)
			}
			var moved []string
			if c.all {
				ents, err := os.ReadDir(cold)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range ents {
					moved = append(moved, e.Name())
				}
			} else {
				id := strings.TrimSuffix(filepath.Base(sides[0]), remoteSidecarSuffix)
				moved = []string{id + packFileSuffix, id + remoteSidecarSuffix}
			}
			aside := t.TempDir()
			for _, n := range moved {
				mustRename(t, filepath.Join(cold, n), filepath.Join(aside, n))
			}
			before := f8RemoteKeys(t, dir)
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			rep, err := s.remoteCollect(0, true)
			s.Close()
			if err == nil || len(rep.Deleted) != 0 {
				t.Fatalf("collect with %s: %+v %v; want a refusal that deletes nothing", c.name, rep, err)
			}
			if after := f8RemoteKeys(t, dir); after != before {
				t.Fatalf("remote objects changed: %d -> %d", before, after)
			}
			t.Logf("refused: %v", err)
			for _, n := range moved {
				mustRename(t, filepath.Join(aside, n), filepath.Join(cold, n))
			}
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			df22ReadAll(t, s, bodies)
			if rep, err := s.remoteCollect(0, true); err != nil || len(rep.Deleted) != 0 || rep.LiveObjects != before {
				t.Fatalf("collect after repair: %+v %v", rep, err)
			}
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %+v %v", res, err)
			}
		})
	}
}
