package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// DF118: remote physical lifecycle. Every test uses the in-process DF22
// remote (disposable loopback endpoint) and its test credentials.

// df118Backdate sets the mtime of every cold-tier sidecar and stub to t, as if
// the offload had happened then.
func df118Backdate(t *testing.T, dir string, at time.Time) {
	t.Helper()
	ents, err := os.ReadDir(tierPackDir(dir, tierCold))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if err := os.Chtimes(filepath.Join(tierPackDir(dir, tierCold), e.Name()), at, at); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDF118RetireGraceFromRetirement: a stub retired now keeps its object for
// the grace measured from the retirement, however long ago the object was
// offloaded. The rename that retires a sidecar keeps the offload's mtime, so
// collect would otherwise read an old retirement and delete the object of a
// stub that readers opened moments ago.
func TestDF118RetireGraceFromRetirement(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df118/grace", 6, 0)
	before := df38PayloadKeys(t, dir)
	const grace = 1500 * time.Millisecond
	time.Sleep(2 * grace) // every object's LastModified is older than grace
	df118Backdate(t, dir, time.Now().Add(-time.Hour))
	df38Churn(t, dir, bodies, 2)
	retired, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*"+remoteRetiredSuffix))
	if len(retired) == 0 {
		t.Fatal("churn retired no sidecar")
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := s.remoteCollect(grace, true)
	s.Close()
	if err != nil || len(rep.Deleted) != 0 || rep.Kept != len(retired) {
		t.Fatalf("collect right after retirement: deleted %v kept %d (retired %d) err %v; want everything kept for the grace", rep.Deleted, rep.Kept, len(retired), err)
	}
	time.Sleep(2 * grace)
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err = s.remoteCollect(grace, true)
	s.Close()
	if err != nil || len(rep.Deleted) != len(retired) {
		t.Fatalf("collect after the grace: deleted %v err %v; want %d", rep.Deleted, err, len(retired))
	}
	if after := df38PayloadKeys(t, dir); len(after) != len(before)-len(retired) {
		t.Fatalf("objects %d -> %d, retired %d", len(before), len(after), len(retired))
	}
	df38Read(t, dir, bodies)
}
