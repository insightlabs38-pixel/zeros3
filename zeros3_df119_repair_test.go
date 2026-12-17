package main

import (
	"maps"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// DF119+DF120 interaction: a store restored locally from a linked artifact
// (a generation captured with -base, sharing inodes with its base) is an
// ordinary independent store. Losing any one of its packs is repaired from a
// peer to its exact protected closure, and the repair never touches either
// artifact: their bytes, link counts and full remote verification stay as
// they were.

// df119Links records each regular file's link count under dir.
func df119Links(t *testing.T, dir string) map[string]uint64 {
	t.Helper()
	out := map[string]uint64{}
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil || !fi.Mode().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = uint64(fi.Sys().(*syscall.Stat_t).Nlink)
		return nil
	})
	mustOK(t, err)
	return out
}

func TestDF119RepairRestoredLinkedArtifact(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df119/repair", 9, 0)
	root := t.TempDir()
	a0, a1 := filepath.Join(root, "a0"), filepath.Join(root, "a1")
	df38Backup(t, dir, a0)
	df38Churn(t, dir, bodies, 2)
	b1, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a1, Base: a0})
	if err != nil || b1.LinkedFiles == 0 {
		t.Fatalf("linked capture: %+v %v", b1, err)
	}
	trees := map[string]map[string]string{a0: df119Tree(t, a0), a1: df119Tree(t, a1)}
	links := map[string]map[string]uint64{a0: df119Links(t, a0), a1: df119Links(t, a1)}
	shared := 0
	for _, n := range links[a1] {
		if n > 1 {
			shared++
		}
	}
	if shared == 0 {
		t.Fatal("a1 shares no inode with a0")
	}

	rl := filepath.Join(root, "rl")
	df38Restore(t, a1, rl, "local")
	df38Read(t, rl, bodies)
	peerDir := filepath.Join(root, "peer")
	if out, err := exec.Command("cp", "-a", rl, peerDir).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	peer, err := OpenStore(peerDir)
	mustOK(t, err)
	defer peer.Close()
	ts := httptest.NewServer(NewServer(peer, df120Creds, "us-east-1"))
	defer ts.Close()
	cfg := mustPeerConfig(ts, df120Creds, "us-east-1")

	packs := df120Packs(t, rl)
	if len(packs) < 2 {
		t.Fatalf("restored store has %d packs", len(packs))
	}
	manifests := 0
	for i, p := range packs {
		d := filepath.Join(root, "case-"+filepath.Base(p))
		if out, err := exec.Command("cp", "-a", rl, d).CombinedOutput(); err != nil {
			t.Fatalf("cp: %v %s", err, out)
		}
		mustOK(t, os.Remove(filepath.Join(d, p)))
		s, err := OpenStoreShared(d)
		mustOK(t, err)
		st, err := s.repairFromPeer(repairConfig{Peer: cfg})
		s.Close()
		if err != nil || st.Unresolved != 0 || len(st.Failures) != 0 || st.ManifestsRepaired != st.BadManifests || len(st.ManifestFailures) != 0 || !st.PostRepairOK {
			t.Fatalf("pack %d %s: repair %+v %v", i, p, st, err)
		}
		manifests += st.BadManifests
		df38Read(t, d, bodies)
	}
	if manifests == 0 {
		t.Fatal("no lost pack held manifest records: the fixture does not exercise manifest repair")
	}

	for _, a := range []string{a0, a1} {
		if !maps.Equal(df119Tree(t, a), trees[a]) {
			t.Fatalf("%s changed", a)
		}
		if !maps.Equal(df119Links(t, a), links[a]) {
			t.Fatalf("%s link counts changed", a)
		}
		if _, err := RemoteBackupVerify(a, true); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
}
