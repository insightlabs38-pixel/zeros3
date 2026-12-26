package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type retireIntent1717 struct {
	Series     string
	Generation uint64
	Commitment string
	Members    []CaptureMember
}

func saveIntent1717(path string, r *CaptureResult) error {
	b, e := json.Marshal(retireIntent1717{r.Series, r.Generation, r.Commitment, r.Members})
	if e != nil {
		return e
	}
	return writeFileDurable(filepath.Dir(path), path, b)
}
func loadIntent1717(path string) (i retireIntent1717, e error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return i, e
	}
	e = json.Unmarshal(b, &i)
	return i, e
}

// Single-caller reference: an existing record always means no cleanup. Once
// absent, check actual capture membership and member commitment before the
// ordinary native deletion helper. Production needs a shared epoch and
// incarnation reservation for the entire check/delete interval.
func cleanIntent1717(s *Store, i retireIntent1717, limit int) (int, error) {
	if _, e := s.CaptureAt(i.Series, i.Generation, false); e == nil {
		return 0, nil
	} else if !errors.Is(e, errNoSuchFileTree) {
		return 0, e
	}
	ids, e := s.rootIDs(fileTreeKind)
	if e != nil {
		return 0, e
	}
	named := map[archiveRoot]bool{}
	for _, id := range ids {
		gens, e := s.FileTreeGenerations(id)
		if e != nil {
			return 0, e
		}
		for _, g := range gens {
			c, e := s.CaptureAt(id, g, false)
			if errors.Is(e, errVolumeArgument) {
				continue
			}
			if e != nil {
				return 0, e
			}
			for _, m := range c.Members {
				named[m.root()] = true
			}
		}
	}
	n := 0
	for _, m := range i.Members {
		if !m.Made || named[m.root()] {
			continue
		}
		if e := s.captureHas(&m); e != nil {
			if errors.Is(e, errNoSuchSnapshot) {
				continue
			}
			return n, e
		}
		e := s.captureDrop(&m)
		if errors.Is(e, errSnapshotBusy) || errors.Is(e, errVolumeBusy) {
			continue
		}
		if e != nil {
			return n, e
		}
		n++
		if limit > 0 && n >= limit {
			break
		}
	}
	return n, nil
}
func TestBacklogNativeCaptureRecordFirstReference1717(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"intent-cut", "record-cut", "member-cut", "held-reader", "aliased"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "store")
			ok(os.Mkdir(root, 0700))
			s, e := OpenStore(root)
			ok(e)
			defer func() { s.Close() }()
			reopen := func() { ok(s.Close()); s, e = OpenStore(root); ok(e) }
			for _, b := range []string{"left", "right"} {
				ok(s.CreateBucket(b))
				_, e = s.PutObject(b, "file", []byte("old "+b), "", nil)
				ok(e)
			}
			series := newUUIDv7()
			req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "retire", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "left", Kind: "snapshot", Bucket: "left"}, {Name: "right", Kind: "snapshot", Bucket: "right"}}}
			old, e := s.CaptureTake(req, func() {})
			ok(e)
			for _, b := range []string{"left", "right"} {
				_, e = s.PutObject(b, "file", []byte("new "+b), "", nil)
				ok(e)
			}
			req.New = false
			req.Operation = newUUIDv7()
			req.Members = nil
			newer, e := s.CaptureTake(req, func() {})
			ok(e)
			var alias *CaptureResult
			if mode == "aliased" {
				alias, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
				ok(e)
			}
			path := filepath.Join(dir, "intent.json")
			ok(saveIntent1717(path, old))
			if mode == "intent-cut" {
				reopen()
			}
			i, e := loadIntent1717(path)
			ok(e)
			if i.Commitment != old.Commitment {
				t.Fatal("intent commitment")
			}
			n, e := cleanIntent1717(s, i, 0)
			ok(e)
			if n != 0 {
				t.Fatal("cleanup before logical retirement")
			}
			c, e := s.CaptureAt(series, old.Generation, true)
			ok(e)
			if len(c.Missing) != 0 {
				t.Fatal("retained record incomplete")
			}
			var held *SnapshotView
			if mode == "held-reader" {
				held, e = s.SnapshotOpenView(old.Members[1].ID)
				ok(e)
			}
			// Revalidate original record immediately before retiring it. This test
			// is serial except for the existing ordinary reader.
			if c.Commitment != i.Commitment {
				t.Fatal("changed record")
			}
			ok(s.removeRoots(fileTreeKind, series, []uint64{old.Generation}, false))
			if mode == "record-cut" {
				reopen()
			}
			if mode == "member-cut" {
				n, e = cleanIntent1717(s, i, 1)
				ok(e)
				if n != 1 {
					t.Fatal("first member", n)
				}
				reopen()
			}
			n, e = cleanIntent1717(s, i, 0)
			ok(e)
			if mode == "held-reader" {
				if n != 1 {
					t.Fatal("held extra root and reclaimed sibling", n)
				}
				ok(held.Close())
				reopen()
				n, e = cleanIntent1717(s, i, 0)
				ok(e)
				if n != 1 {
					t.Fatal("retry", n)
				}
			}
			if mode == "aliased" {
				if n != 0 {
					t.Fatal("alias members retired")
				}
				a, e := s.CaptureAt(alias.Series, alias.Generation, true)
				ok(e)
				if len(a.Missing) != 0 {
					t.Fatal("alias damaged")
				}
			} else {
				for _, m := range old.Members {
					if _, e = s.SnapshotOpenFile(m.ID, "file"); !errors.Is(e, errNoSuchSnapshot) {
						t.Fatal("old member remains", e)
					}
				}
			}
			n, e = cleanIntent1717(s, i, 0)
			ok(e)
			if n != 0 {
				t.Fatal("non-idempotent cleanup")
			}
			c, e = s.CaptureAt(series, newer.Generation, true)
			ok(e)
			if len(c.Missing) != 0 {
				t.Fatal("newest missing")
			}
			for _, m := range c.Members {
				f, e := s.SnapshotOpenFile(m.ID, "file")
				ok(e)
				want := []byte("new " + m.Name)
				got := make([]byte, len(want))
				n, e := f.ReadAt(got, 0)
				if e != nil || n != len(want) || !bytes.Equal(got, want) {
					t.Fatal("newest bytes")
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
			t.Logf("retire1717 mode=%s retained-before-retire exact, post-retire cleanup idempotent, newest exact/deep", mode)
		})
	}
}
