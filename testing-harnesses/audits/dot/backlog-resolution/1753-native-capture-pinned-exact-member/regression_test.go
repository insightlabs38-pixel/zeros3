package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeCapturePinnedMember1753(t *testing.T) {
	for _, catalog := range []bool{false, true} {
		t.Run(fmt.Sprint("catalog-", catalog), func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			s.writeSnapCatalogs = catalog
			src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
			ok(e)
			ok(s.CreateBucket("fixture"))
			n := 8192
			for i := range n {
				off := (i % 512) * 4096
				_, e = s.PutObject("fixture", fmt.Sprintf("key/%05d", i), src[off:off+4096], "", nil)
				ok(e)
			}
			h, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			tree, e := s.FileTreeCreate()
			ok(e)
			series := newUUIDv7()
			r, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "exact", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: h.Volume}, {Name: "files", Kind: "tree", ID: tree.Tree}}}, func() {})
			ok(e)
			id := r.Members[0].ID
			for _, m := range r.Members {
				if m.Kind == "snapshot" {
					id = m.ID
				}
			}
			// Native snapshot identity must match in both storage profiles.
			cat, e := s.snapCatalogAt(id)
			ok(e)
			if (cat != nil) != catalog {
				t.Fatal("profile", catalog, cat != nil)
			}
			want, e := s.captureSideAtStock1753(series, r.Generation)
			ok(e)
			got, e := s.captureSideAt(series, r.Generation)
			ok(e)
			if !want.same(got) || !got.same(want) {
				t.Fatal("side mismatch")
			}
			if e = s.deleteSnapshot(id); e == nil {
				t.Fatal("pinned snapshot deleted")
			}
			want.hold.close()
			got.hold.close()
			for trial := range 3 {
				for _, candidate := range []bool{trial%2 == 0, trial%2 != 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var c *captureSide
					if candidate {
						c, e = s.captureSideAt(series, r.Generation)
					} else {
						c, e = s.captureSideAtStock1753(series, r.Generation)
					}
					ok(e)
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if !c.same(want) {
						t.Fatal("semantic difference")
					}
					c.hold.close()
					t.Logf("capture1753 catalog=%t trial=%d candidate=%t ns=%d alloc=%d", catalog, trial, candidate, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			d, e := s.CaptureDiff(series, r.Generation, fmt.Sprint(r.Generation), 7)
			ok(e)
			if !d.Equal {
				t.Fatal(d)
			}
			kept, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
			ok(e)
			c, e := s.CaptureAt(kept.Series, kept.Generation, true)
			ok(e)
			if len(c.Missing) != 0 {
				t.Fatal(c.Missing)
			}
			desc, frame, e := s.readSnapshotFrame(id)
			ok(e)
			ok(s.deleteSnapshot(id))
			if _, e = s.captureSideAt(series, r.Generation); !errors.Is(e, errVolumeConflict) {
				t.Fatal("missing refused", e)
			}
			s.snapshotMu.RLock()
			pins := s.snapPins[id]
			s.snapshotMu.RUnlock()
			if pins != 0 {
				t.Fatal("leaked pin", pins)
			}
			// Same ID with a different valid stored native descriptor cannot satisfy
			// the original capture, even though it can be opened as a snapshot.
			changed := desc
			changed.CreatedAt = desc.CreatedAt.Add(time.Second)
			ok(s.publishSnapshot(changed))
			if _, e = s.captureSideAt(series, r.Generation); !errors.Is(e, errVolumeConflict) {
				t.Fatal("changed refused", e)
			}
			s.snapshotMu.RLock()
			pins = s.snapPins[id]
			s.snapshotMu.RUnlock()
			if pins != 0 {
				t.Fatal("leaked pin", pins)
			}
			ok(s.deleteSnapshot(id))
			ok(s.publishSnapshot(desc))
			_, actual, e := s.readSnapshotFrame(id)
			ok(e)
			if !bytes.Equal(frame, actual) {
				t.Fatal("restored frame")
			}
			c, e = s.CaptureAt(series, r.Generation, true)
			ok(e)
			if len(c.Missing) != 0 {
				t.Fatal(c.Missing)
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
func (s *Store) captureSideAtStock1753(series string, gen uint64) (*captureSide, error) {
	c, err := s.CaptureAt(series, gen, true)
	if err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s@%d", c.Series, c.Generation)
	if len(c.Missing) > 0 {
		return nil, fmt.Errorf("%w: not all of capture %s is there: %s", errVolumeConflict, name, strings.Join(c.Missing, "; "))
	}
	x := &captureSide{name: name, members: c.Members, hold: newArchivePinned(), entries: make([][]snapshotEntryV1, len(c.Members)), open: make([]bool, len(c.Members))}
	for i := range x.members {
		m := &x.members[i]
		root := m.root()
		if _, err = x.hold.open(s, &root); err == nil && m.Kind == "snapshot" {
			var d snapshotDescriptorV1
			d, err = s.readSnapshot(m.ID)
			x.entries[i] = d.Entries
		}
		if err != nil {
			x.hold.close()
			return nil, fmt.Errorf("member %s: %w", m.Name, err)
		}
	}
	return x, nil
}
