package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type retireIntent1735 struct {
	Series     string
	Generation uint64
	Commitment string
	Members    []CaptureMember
}

func saveIntent1735(path string, r *CaptureResult) error {
	b, e := json.Marshal(retireIntent1735{r.Series, r.Generation, r.Commitment, r.Members})
	if e != nil {
		return e
	}
	if e := writeFileDurable(filepath.Dir(path), path, b); e != nil {
		return e
	}
	return syncDir(filepath.Dir(path))
}
func loadIntent1735(path string) (i retireIntent1735, e error) {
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
func cleanIntent1735(s *Store, i retireIntent1735, limit int) (int, error) {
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

func TestBacklogNativeCaptureRetirementProcessCuts1735(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if mode := os.Getenv("ZS_RETIRE_CUT_1735"); mode != "" {
		s, e := OpenStore(os.Getenv("ZS_RETIRE_STORE_1735"))
		ok(e)
		series := os.Getenv("ZS_RETIRE_SERIES_1735")
		c, e := s.CaptureAt(series, 1, true)
		ok(e)
		if len(c.Missing) != 0 {
			t.Fatal("fixture incomplete")
		}
		intent := os.Getenv("ZS_RETIRE_INTENT_1735")
		ok(saveIntent1735(intent, c))
		if mode == "intent" {
			os.Exit(73)
		}
		i, e := loadIntent1735(intent)
		ok(e)
		ok(s.removeRoots(fileTreeKind, series, []uint64{1}, false))
		if mode == "record" {
			os.Exit(73)
		}
		if mode == "member" {
			n, e := cleanIntent1735(s, i, 1)
			ok(e)
			if n != 1 {
				t.Fatal("first member", n)
			}
			os.Exit(73)
		}
		t.Fatal("unknown cut")
	}
	for _, mode := range []string{"intent", "record", "member"} {
		t.Run(mode, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			dir := t.TempDir()
			root := filepath.Join(dir, "store")
			s, e := OpenStore(root)
			ok(e)
			defer func() { s.Close() }()
			for _, b := range []string{"left", "right"} {
				ok(s.CreateBucket(b))
				_, e = s.PutObject(b, "file", []byte("old "+b), "", nil)
				ok(e)
			}
			series := newUUIDv7()
			req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "cut", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "left", Kind: "snapshot", Bucket: "left"}, {Name: "right", Kind: "snapshot", Bucket: "right"}}}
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
			ok(s.Close())
			path := filepath.Join(dir, "intent.json")
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureRetirementProcessCuts1735$")
			cmd.Env = append(os.Environ(), "ZS_RETIRE_CUT_1735="+mode, "ZS_RETIRE_STORE_1735="+root, "ZS_RETIRE_SERIES_1735="+series, "ZS_RETIRE_INTENT_1735="+path)
			out, e := cmd.CombinedOutput()
			var x *exec.ExitError
			if !errors.As(e, &x) || x.ExitCode() != 73 {
				t.Fatalf("cut %s: %s %v", mode, out, e)
			}
			s, e = OpenStore(root)
			ok(e)
			i, e := loadIntent1735(path)
			ok(e)
			if i.Commitment != old.Commitment {
				t.Fatal("intent")
			}
			if mode == "intent" {
				c, e := s.CaptureAt(series, old.Generation, true)
				ok(e)
				if len(c.Missing) != 0 {
					t.Fatal("retained record incomplete")
				}
				n, e := cleanIntent1735(s, i, 0)
				ok(e)
				if n != 0 {
					t.Fatal("cleanup before record")
				}
				ok(s.removeRoots(fileTreeKind, series, []uint64{old.Generation}, false))
			} else {
				if _, e = s.CaptureAt(series, old.Generation, false); !errors.Is(e, errNoSuchFileTree) {
					t.Fatal("retired record visible", e)
				}
			}
			n, e := cleanIntent1735(s, i, 0)
			ok(e)
			want := 2
			if mode == "member" {
				want = 1
			}
			if n != want {
				t.Fatal("cleanup", mode, n, want)
			}
			n, e = cleanIntent1735(s, i, 0)
			ok(e)
			if n != 0 {
				t.Fatal("retry")
			}
			c, e := s.CaptureAt(series, newer.Generation, true)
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
				if n != len(want) || e != nil || !bytes.Equal(got, want) {
					t.Fatal("newest bytes")
				}
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("cut1735 mode=%s child exited73 before Close, cleanup exact=%d, newest exact/deep", mode, want)
		})
	}
}
