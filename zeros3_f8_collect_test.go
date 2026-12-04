package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F8-001: remote collect must not delete the body of a stub it cannot
// classify. Each case damages local state of one offloaded pack, expects
// collect to refuse with nothing deleted, undoes the damage and reads every
// object back.
func TestF8RemoteCollectFailsClosed(t *testing.T) {
	r := newDF22Remote(t)
	for _, c := range []struct {
		name         string
		damage, undo func(t *testing.T, stub string)
	}{
		{"missing-sidecar", func(t *testing.T, stub string) {
			mustRename(t, remoteSidecarPath(stub), stub+".saved")
		}, func(t *testing.T, stub string) {
			mustRename(t, stub+".saved", remoteSidecarPath(stub))
		}},
		{"damaged-magic", func(t *testing.T, stub string) { flipFirstByte(t, stub) },
			func(t *testing.T, stub string) { flipFirstByte(t, stub) }},
		{"unreadable-stub", func(t *testing.T, stub string) {
			mustRename(t, stub, stub+".saved")
			if err := os.Mkdir(stub, 0o755); err != nil { // open succeeds, read fails
				t.Fatal(err)
			}
		}, func(t *testing.T, stub string) {
			if err := os.Remove(stub); err != nil {
				t.Fatal(err)
			}
			mustRename(t, stub+".saved", stub)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies := df22Store(t, 6, 1_200_000)
			df22Init(t, dir, r, "f8/"+c.name)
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
			stubs, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*"+remoteSidecarSuffix))
			if len(stubs) < 2 {
				t.Fatalf("stubs: %v", stubs)
			}
			stub := strings.TrimSuffix(stubs[0], remoteSidecarSuffix) + packFileSuffix
			before := f8RemoteKeys(t, dir)
			c.damage(t, stub)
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
			c.undo(t, stub)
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

func mustRename(t *testing.T, from, to string) {
	t.Helper()
	if err := os.Rename(from, to); err != nil {
		t.Fatal(err)
	}
}

func flipFirstByte(t *testing.T, path string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b [1]byte
	if _, err := f.ReadAt(b[:], 0); err != nil {
		t.Fatal(err)
	}
	b[0] ^= 0x20
	if _, err := f.WriteAt(b[:], 0); err != nil {
		t.Fatal(err)
	}
}

func f8RemoteKeys(t *testing.T, dir string) int {
	t.Helper()
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	objs, err := rs.list(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, o := range objs {
		if remoteObjectKeyOK(o.Key) { // payload only; a managed repository also holds meta/ (DF38)
			n++
		}
	}
	return n
}
