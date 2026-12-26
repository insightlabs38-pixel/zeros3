package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func captureRetireFixture1742(t *testing.T, s *Store) (string, *CaptureResult, *CaptureResult) {
	t.Helper()
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, b := range []string{"left", "right"} {
		ok(s.CreateBucket(b))
		_, e := s.PutObject(b, "file", []byte("old "+b), "", nil)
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
	return series, old, newer
}
func captureExact1742(t *testing.T, s *Store, r *CaptureResult, prefix string) {
	t.Helper()
	c, e := s.CaptureAt(r.Series, r.Generation, true)
	if e != nil || c.Commitment != r.Commitment || len(c.Missing) != 0 {
		t.Fatal("capture not exact", c, e)
	}
	for _, m := range c.Members {
		if m.Kind != "snapshot" {
			continue
		}
		f, e := s.SnapshotOpenFile(m.ID, "file")
		if e != nil {
			t.Fatal(e)
		}
		want := []byte(prefix + " " + m.Name)
		got := make([]byte, len(want))
		n, e := f.ReadAt(got, 0)
		if e != nil || n != len(want) || !bytes.Equal(got, want) {
			t.Fatal("body", m.Name)
		}
	}
}
func deep1742(t *testing.T, s *Store) {
	t.Helper()
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
func TestBacklogNativeCaptureRecordFirstPrune1742(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_RETIRE_NATIVE_CUT_1742"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_RETIRE_NATIVE_STORE_1742"))
		ok(e)
		_, e = s.CapturePrune(os.Getenv("ZS_RETIRE_NATIVE_SERIES_1742"), 1)
		ok(e)
		t.Fatal("missing cut")
	}
	t.Run("held-before", func(t *testing.T) {
		ok := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		s, e := OpenStore(t.TempDir())
		ok(e)
		defer s.Close()
		series, old, newer := captureRetireFixture1742(t, s)
		h, e := s.SnapshotOpenView(old.Members[1].ID)
		ok(e)
		r, e := s.CapturePrune(series, 1)
		ok(e)
		if r.Kept != 1 || r.Snapshots != 0 || r.Captures != 0 || r.Pending != 0 {
			t.Fatal("retained count", r)
		}
		captureExact1742(t, s, old, "old")
		captureExact1742(t, s, newer, "new")
		ok(h.Close())
		r, e = s.CapturePrune(series, 1)
		ok(e)
		if r.Captures != 1 || r.Snapshots != 2 || r.Pending != 0 {
			t.Fatal("retry", r)
		}
		captureExact1742(t, s, newer, "new")
		deep1742(t, s)
	})
	for _, mode := range []string{hookCaptureRetireIntent, hookCaptureRetireRecord, hookCaptureRetireMember} {
		t.Run("process-"+mode, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			defer func() { s.Close() }()
			series, old, newer := captureRetireFixture1742(t, s)
			ok(s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureRecordFirstPrune1742$")
			cmd.Env = append(os.Environ(), "ZS_RETIRE_NATIVE_CUT_1742="+mode, "ZS_RETIRE_NATIVE_STORE_1742="+root, "ZS_RETIRE_NATIVE_SERIES_1742="+series)
			out, e := cmd.CombinedOutput()
			var x *exec.ExitError
			if !errors.As(e, &x) || x.ExitCode() != 73 {
				t.Fatalf("child %s %v", out, e)
			}
			s, e = OpenStore(root)
			ok(e)
			if mode == hookCaptureRetireIntent {
				captureExact1742(t, s, old, "old")
			} else if _, e = s.CaptureAt(series, old.Generation, false); !errors.Is(e, errNoSuchFileTree) {
				t.Fatal("record still exists", e)
			}
			r, e := s.CapturePrune(series, 1)
			ok(e)
			want := 2
			if mode == hookCaptureRetireMember {
				want = 1
			}
			if r.Snapshots != want || r.Pending != 0 {
				t.Fatal("process retry", mode, r)
			}
			captureExact1742(t, s, newer, "new")
			deep1742(t, s)
			if _, e = os.Stat(s.captureRetireName(series, old.Generation)); !os.IsNotExist(e) {
				t.Fatal("intent remains", e)
			}
			t.Logf("prune1742 process cut=%s recovered snapshots=%d", mode, want)
		})
	}
	t.Run("late-pin-and-incarnation", func(t *testing.T) {
		ok := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		for _, mode := range []string{"pin", "recreate"} {
			root := t.TempDir()
			var s *Store
			var e error
			var old *CaptureResult
			var held *SnapshotView
			fired := false
			testHook = func(p string) {
				if p != hookCaptureRetireRecord || fired {
					return
				}
				fired = true
				m := old.Members[1]
				if mode == "pin" {
					held, e = s.SnapshotOpenView(m.ID)
					ok(e)
				} else {
					d, frame, e := s.readSnapshotFrame(m.ID)
					ok(e)
					ok(s.deleteSnapshot(m.ID))
					o, e := s.snapshotImport(d, frame, nil)
					ok(e)
					if o.Status != "imported" {
						t.Fatal(o)
					}
				}
			}
			s, e = OpenStore(root)
			ok(e)
			var series string
			var newer *CaptureResult
			series, old, newer = captureRetireFixture1742(t, s)
			r, e := s.CapturePrune(series, 1)
			ok(e)
			if !fired || r.Captures != 1 || r.Snapshots != 1 {
				t.Fatal("logical retirement", mode, r)
			}
			if mode == "pin" {
				if r.Pending != 1 {
					t.Fatal("pending held", r)
				}
				ok(held.Close())
				ok(s.Close())
				testHook = nil
				s, e = OpenStore(root)
				ok(e)
				r, e = s.CapturePrune(series, 1)
				ok(e)
				if r.Pending != 0 || r.Snapshots != 1 {
					t.Fatal("pending retry", r)
				}
			} else {
				if r.Changed != 1 || r.Pending != 0 {
					t.Fatal("new incarnation retained", r)
				}
				f, e := s.SnapshotOpenFile(old.Members[1].ID, "file")
				ok(e)
				b := make([]byte, len("old right"))
				_, e = f.ReadAt(b, 0)
				ok(e)
				if string(b) != "old right" {
					t.Fatal("new identity lost")
				}
			}
			captureExact1742(t, s, newer, "new")
			deep1742(t, s)
			ok(s.Close())
			testHook = nil
		}
	})
	t.Run("late-alias", func(t *testing.T) {
		var s *Store
		var e error
		var series string
		var old, newer, alias *CaptureResult
		testHook = func(p string) {
			if p != hookCaptureRetireIntent || alias != nil {
				return
			}
			alias, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
			ok(e)
		}
		s, e = OpenStore(t.TempDir())
		ok(e)
		defer func() { s.Close(); testHook = nil }()
		series, old, newer = captureRetireFixture1742(t, s)
		_, e = s.CapturePrune(series, 1)
		if !errors.Is(e, errCaptureInventoryMoved) {
			t.Fatal("late alias not fenced", e)
		}
		captureExact1742(t, s, old, "old")
		captureExact1742(t, s, alias, "old")
		r, e := s.CapturePrune(series, 1)
		ok(e)
		if r.Captures != 1 || r.Snapshots != 0 || r.Pending != 0 {
			t.Fatal("shared roots", r)
		}
		captureExact1742(t, s, alias, "old")
		captureExact1742(t, s, newer, "new")
		deep1742(t, s)
	})
	t.Run("mixed-made-roots", func(t *testing.T) {
		ok := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		s, e := OpenStore(t.TempDir())
		ok(e)
		defer s.Close()
		ok(s.CreateBucket("fixture"))
		h, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		tree, e := s.FileTreeCreate()
		ok(e)
		edit := func(text string) {
			_, e := s.PutObject("fixture", "file", []byte(text), "", nil)
			ok(e)
			w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
			ok(e)
			_, e = w.WriteAt([]byte(text), 0)
			ok(e)
			h, e = w.Commit()
			ok(e)
			ok(w.Close())
			w2, e := s.FileTreeOpen(tree.Tree, tree.Gen)
			ok(e)
			f, e := w2.OpenFile("file", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
			ok(e)
			_, e = f.WriteAt([]byte(text), 0)
			ok(e)
			ok(f.Close())
			tree, e = w2.Commit()
			ok(e)
			ok(w2.Close())
		}
		edit("one")
		series := newUUIDv7()
		req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "mixed", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: h.Volume}, {Name: "files", Kind: "tree", ID: tree.Tree}}}
		one, e := s.CaptureTake(req, func() {})
		ok(e)
		edit("two")
		req.New = false
		req.Members = nil
		req.Operation = newUUIDv7()
		two, e := s.CaptureTake(req, func() {})
		ok(e)
		first, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, Commitment: one.Commitment, Expect: two.Generation}}, 100)
		ok(e)
		second, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: two.Generation, Commitment: two.Commitment, Expect: first.Capture.Generation}}, 100)
		ok(e)
		var disk CaptureMember
		var files CaptureMember
		for _, m := range first.Capture.Members {
			if m.Kind == "volume" {
				disk = m
			}
			if m.Kind == "tree" {
				files = m
			}
		}
		if !disk.Made || !files.Made {
			t.Fatal("native made roots")
		}
		held, e := s.VolumeOpenReader(disk.ID, disk.Generation)
		ok(e)
		r, e := s.CapturePrune(series, 1)
		ok(e)
		if r.Kept != 1 || r.Generations != 0 {
			t.Fatal("mixed kept", r)
		}
		c, e := s.CaptureAt(series, first.Capture.Generation, true)
		ok(e)
		if len(c.Missing) != 0 {
			t.Fatal(c.Missing)
		}
		ok(held.Close())
		r, e = s.CapturePrune(series, 1)
		ok(e)
		if r.Captures != 1 || r.Generations != 2 || r.Pending != 0 {
			t.Fatal("mixed cleanup", r)
		}
		if _, e = s.VolumeRootAt(disk.ID, disk.Generation); !errors.Is(e, errNoSuchVolume) {
			t.Fatal("made volume remains", e)
		}
		if _, e = s.FileTreeRootAt(files.ID, files.Generation); !errors.Is(e, errNoSuchFileTree) {
			t.Fatal("made tree remains", e)
		}
		c, e = s.CaptureAt(series, second.Capture.Generation, true)
		ok(e)
		if len(c.Missing) != 0 {
			t.Fatal(c.Missing)
		}
		_, body, e := s.GetObject("fixture", "file")
		ok(e)
		if string(body) != "two" {
			t.Fatal("newest body")
		}
		deep1742(t, s)
		t.Log(fmt.Sprintf("mixed cleanup typed=%d", r.Generations))
	})
}

func captureSingle1748(t *testing.T, s *Store) (string, *CaptureResult) {
	t.Helper()
	for _, b := range []string{"left", "right"} {
		if e := s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
		if _, e := s.PutObject(b, "file", []byte("old "+b), "", nil); e != nil {
			t.Fatal(e)
		}
	}
	series := newUUIDv7()
	r, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "final", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "left", Kind: "snapshot", Bucket: "left"}, {Name: "right", Kind: "snapshot", Bucket: "right"}}}, func() {})
	if e != nil {
		t.Fatal(e)
	}
	return series, r
}
func TestBacklogNativeCaptureFinalDelete1748(t *testing.T) {
	if cut := os.Getenv("ZS_FINAL_CUT_1748"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_FINAL_STORE_1748"))
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.CaptureDelete(os.Getenv("ZS_FINAL_SERIES_1748"))
		if e != nil {
			t.Fatal(e)
		}
		t.Fatal("missing cut")
	}
	for _, which := range []string{"old", "head"} {
		t.Run("held-"+which, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			series, old, head := captureRetireFixture1742(t, s)
			target := old
			if which == "head" {
				target = head
			}
			h, e := s.SnapshotOpenView(target.Members[1].ID)
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.CaptureDelete(series)
			if !errors.Is(e, errVolumeBusy) {
				t.Fatal("held delete", r, e)
			}
			captureExact1742(t, s, head, "new")
			if which == "old" {
				captureExact1742(t, s, old, "old")
				if r.Captures != 0 || r.Snapshots != 0 {
					t.Fatal(r)
				}
			} else if r.Captures != 1 || r.Snapshots != 2 {
				t.Fatal(r)
			}
			if e = h.Close(); e != nil {
				t.Fatal(e)
			}
			r, e = s.CaptureDelete(series)
			if e != nil || r.Pending != 0 {
				t.Fatal(r, e)
			}
			want := 1
			if which == "old" {
				want = 2
			}
			if r.Captures != want || r.Snapshots != 2*want {
				t.Fatal(r)
			}
			if _, e = s.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
				t.Fatal("series remains", e)
			}
			deep1742(t, s)
		})
	}
	for _, cut := range []string{hookCaptureRetireIntent, hookCaptureRetireRecord, hookCaptureRetireMember} {
		t.Run("process-"+cut, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			series, head := captureSingle1748(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureFinalDelete1748$")
			cmd.Env = append(os.Environ(), "ZS_FINAL_CUT_1748="+cut, "ZS_FINAL_STORE_1748="+root, "ZS_FINAL_SERIES_1748="+series)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if cut == hookCaptureRetireIntent {
				captureExact1742(t, s, head, "old")
			} else if _, e = s.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
				t.Fatal("record remains", e)
			}
			r, e := s.CaptureDelete(series)
			want := 2
			if cut == hookCaptureRetireMember {
				want = 1
			}
			if e != nil || r.Snapshots != want || r.Pending != 0 {
				t.Fatal(cut, r, e)
			}
			if cut == hookCaptureRetireIntent {
				if r.Captures != 1 || r.Recovered != 0 {
					t.Fatal(r)
				}
			} else if r.Captures != 0 || r.Recovered != 1 {
				t.Fatal(r)
			}
			if _, e = os.Stat(s.captureRetireName(series, head.Generation)); !os.IsNotExist(e) {
				t.Fatal(e)
			}
			if _, e = s.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
				t.Fatal(e)
			}
			deep1742(t, s)
		})
	}
	t.Run("late-pin", func(t *testing.T) {
		var s *Store
		var held *SnapshotView
		var head *CaptureResult
		var e error
		fired := false
		testHook = func(p string) {
			if p == hookCaptureRetireRecord && !fired {
				fired = true
				held, e = s.SnapshotOpenView(head.Members[1].ID)
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		root := t.TempDir()
		s, e = OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		var series string
		series, head = captureSingle1748(t, s)
		r, e := s.CaptureDelete(series)
		if !errors.Is(e, errVolumeBusy) || r.Captures != 1 || r.Snapshots != 1 || r.Pending != 1 || !fired {
			t.Fatal(r, e)
		}
		if _, e = s.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
			t.Fatal(e)
		}
		f, e := s.SnapshotOpenFile(head.Members[1].ID, "file")
		if e != nil {
			t.Fatal(e)
		}
		buf := make([]byte, len("old right"))
		_, e = f.ReadAt(buf, 0)
		if e != nil || string(buf) != "old right" {
			t.Fatal(string(buf), e)
		}
		if e = held.Close(); e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		testHook = nil
		s, e = OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		r, e = s.CaptureDelete(series)
		if e != nil || r.Recovered != 1 || r.Snapshots != 1 || r.Pending != 0 {
			t.Fatal(r, e)
		}
		deep1742(t, s)
	})
	t.Run("late-alias", func(t *testing.T) {
		var s *Store
		var series string
		var head, alias *CaptureResult
		var e error
		testHook = func(p string) {
			if p == hookCaptureRetireIntent && alias == nil {
				alias, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		s, e = OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer func() { s.Close(); testHook = nil }()
		series, head = captureSingle1748(t, s)
		r, e := s.CaptureDelete(series)
		if !errors.Is(e, errCaptureInventoryMoved) || r.Captures != 0 || r.Snapshots != 0 {
			t.Fatal(r, e)
		}
		captureExact1742(t, s, head, "old")
		captureExact1742(t, s, alias, "old")
		r, e = s.CaptureDelete(series)
		if e != nil || r.Captures != 1 || r.Snapshots != 0 || r.Pending != 0 {
			t.Fatal(r, e)
		}
		captureExact1742(t, s, alias, "old")
		deep1742(t, s)
	})
	t.Run("late-writer", func(t *testing.T) {
		var s *Store
		var series string
		var head *CaptureResult
		var e error
		var closeWriter func() error
		fired := false
		testHook = func(p string) {
			if p == hookCaptureRetireFinalReleased && !fired {
				fired = true
				w, e := s.FileTreeOpen(series, 0)
				if e != nil {
					t.Fatal(e)
				}
				closeWriter = w.Close
			}
		}
		s, e = OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer func() { s.Close(); testHook = nil }()
		series, head = captureSingle1748(t, s)
		r, e := s.CaptureDelete(series)
		if !errors.Is(e, errVolumeBusy) || r.Captures != 0 || r.Snapshots != 0 || closeWriter == nil {
			t.Fatal(r, e)
		}
		captureExact1742(t, s, head, "old")
		if e = closeWriter(); e != nil {
			t.Fatal(e)
		}
		r, e = s.CaptureDelete(series)
		if e != nil || r.Captures != 1 || r.Snapshots != 2 {
			t.Fatal(r, e)
		}
		deep1742(t, s)
	})
}
func (s *Store) captureRetireInventoryStock1763() (map[archiveRoot]int, uint64, error) {
	s.vols.mu.Lock()
	epoch := s.vols.published
	s.vols.mu.Unlock()
	ids, e := s.rootIDs(fileTreeKind)
	if e != nil {
		return nil, 0, e
	}
	named := map[archiveRoot]int{}
	for _, id := range ids {
		gens, e := s.FileTreeGenerations(id)
		if errors.Is(e, errNoSuchFileTree) {
			continue
		}
		if e != nil {
			return nil, 0, e
		}
		for _, g := range gens {
			r, e := s.CaptureAt(id, g, false)
			if errors.Is(e, errVolumeArgument) || errors.Is(e, errNoSuchFileTree) {
				continue
			}
			if e != nil {
				return nil, 0, e
			}
			for _, m := range r.Members {
				named[m.root()]++
			}
		}
	}
	s.vols.mu.Lock()
	same := epoch == s.vols.published
	s.vols.mu.Unlock()
	if !same {
		return nil, 0, errCaptureInventoryMoved
	}
	return named, epoch, nil
}

func TestBacklogNativeCaptureIncidenceMemo1763(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("fixture"))
	var series []string
	for i := range 64 {
		id := newUUIDv7()
		series = append(series, id)
		for g := range 4 {
			_, e = s.PutObject("fixture", "file", []byte(fmt.Sprint(i, "-", g)), "", nil)
			ok(e)
			q := CaptureRequest{Version: captureVersion, Series: id, Operation: newUUIDv7()}
			if g == 0 {
				q.New = true
				q.Name = "memo"
				q.Members = []CaptureMember{{Name: "object", Kind: "snapshot", Bucket: "fixture"}}
			}
			_, e = s.CaptureTake(q, func() {})
			ok(e)
		}
		_, e = s.FileTreeCreate()
		ok(e)
	}
	check := func(label string) {
		runtime.GC()
		var a, b, c, d runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		want, at, e := s.captureRetireInventoryStock1763()
		ok(e)
		stock := time.Since(start)
		runtime.ReadMemStats(&b)
		runtime.GC()
		runtime.ReadMemStats(&c)
		start = time.Now()
		got, bt, e := s.captureRetireInventory()
		ok(e)
		memo := time.Since(start)
		runtime.ReadMemStats(&d)
		if at != bt || !maps.Equal(want, got) {
			t.Fatal("incidence differs", label)
		}
		t.Logf("memo1763 phase=%s stock_ns=%d memo_ns=%d stock_alloc=%d memo_alloc=%d cached=%d", label, stock.Nanoseconds(), memo.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, d.TotalAlloc-c.TotalAlloc, len(s.captureRetireMemo))
	}
	check("cold")
	check("warm")
	check("warm-repeat")
	for range 16 {
		_, e = s.FileTreeCreate()
		ok(e)
	}
	check("ordinary")
	alias, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series[0] + "@1"}, func() {})
	ok(e)
	check("alias")
	r, e := s.CapturePrune(series[0], 1)
	ok(e)
	if r.Captures != 3 {
		t.Fatal(r)
	}
	check("prune")
	c, e := s.CaptureAt(alias.Series, 1, true)
	ok(e)
	if len(c.Missing) != 0 {
		t.Fatal(c)
	}
	prior := s.captureRetireMemo[volKey(series[2], 1)].stamp
	_, e = s.CaptureDelete(series[2])
	ok(e)
	_, e = s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series[2], New: true, Name: "recreated", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "object", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
	ok(e)
	check("same-id")
	if s.captureRetireMemo[volKey(series[2], 1)].stamp == prior {
		t.Fatal("stale incarnation")
	}
	// Cache cap changes only reuse, never completeness or authority.
	old := captureRetireMemoBudget
	defer func() { captureRetireMemoBudget = old }()
	captureRetireMemoBudget = 1024
	check("tiny-budget")
	var charge int64
	for k, row := range s.captureRetireMemo {
		charge += row.charge(k)
	}
	if charge > captureRetireMemoBudget {
		t.Fatal(charge)
	}
	captureRetireMemoBudget = old
	check("restored-budget")
	// Actual valid root containing a malformed capture file must fail closed.
	before, e := s.CaptureAt(series[3], 1, true)
	ok(e)
	tree, e := s.FileTreeCreate()
	ok(e)
	bad := before.CaptureRecord
	bad.Series = tree.Tree
	bad.Generation = tree.Gen + 1
	bad.Members = append(append([]CaptureMember(nil), bad.Members...), bad.Members[0])
	raw, e := json.Marshal(bad)
	ok(e)
	w, e := s.FileTreeOpen(tree.Tree, tree.Gen)
	ok(e)
	f, e := w.OpenFile(captureFile, os.O_RDWR|os.O_CREATE, 0644)
	ok(e)
	_, e = f.WriteAt(raw, 0)
	ok(e)
	ok(f.Close())
	invalid, e := w.Commit()
	ok(e)
	ok(w.Close())
	if _, e = s.CapturePrune(series[3], 1); e == nil {
		t.Fatal("malformed present record was ignored")
	}
	c, e = s.CaptureAt(series[3], 1, true)
	ok(e)
	if c.Commitment != before.Commitment || len(c.Missing) != 0 {
		t.Fatal(c)
	}
	w, e = s.FileTreeOpen(tree.Tree, invalid.Gen)
	ok(e)
	ok(w.Remove(captureFile))
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	ok(s.FileTreeDeleteGeneration(tree.Tree, invalid.Gen))
	check("valid-again")
	r, e = s.CapturePrune(series[3], 1)
	ok(e)
	if r.Captures != 3 {
		t.Fatal(r)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
