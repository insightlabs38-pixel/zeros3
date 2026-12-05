//go:build linux && amd64

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA37LeavesExistingSidecarAppendGrouping(t *testing.T) {
	d := t.TempDir()
	df18Fixture(t, d, df18Spec{Records: 8192, PackRecords: 1024, DupPermille: 125, Seed: 3729})
	df21Resident(t, 512)
	s := df21Open(t, d)
	if s.LocatorStats().Runs == 0 {
		t.Fatal("existing sidecar test needs a bound manifest")
	}
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	extra := t.TempDir()
	// Independently built, byte-valid sealed pack inventory. This is a normal
	// healthy uncovered-file attach, not an alteration of published metadata.
	df18Fixture(t, extra, df18Spec{Records: 8192, PackRecords: 256, DupPermille: 125, Seed: 3730})
	dir := tierPackDir(extra, tierHot)
	rows, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, r := range rows {
		if !strings.HasSuffix(r.Name(), packFileSuffix) {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, r.Name()))
		if e != nil {
			t.Fatal(e)
		}
		dest := filepath.Join(tierPackDir(d, tierHot), r.Name())
		if _, e = os.Stat(dest); !os.IsNotExist(e) {
			t.Fatal("incoming inventory isn't distinct")
		}
		if e = os.WriteFile(dest, b, 0o600); e != nil {
			t.Fatal(e)
		}
		n++
	}
	if n <= locRunMaxRuns {
		t.Fatal("negative control doesn't cross group limit")
	}
	s = df21Open(t, d)
	defer s.Close()
	l := s.LocatorStats()
	if l.Builds != int64(n) {
		t.Fatalf("existing run path changed grouping: %d builds for %d files", l.Builds, n)
	}
	lr26Meta(t, s, "existing-uncovered")
	t.Logf("MA37EXISTING files=%d births=%d", n, l.Builds)
	for i := 0; i < 8192; i += 67 {
		sum := df18Digest(i)
		got := s.packSnap().appendLocs(nil, sum)
		if len(got) < 2 {
			t.Fatalf("expected old and newly covered physical record %d", i)
		}
	}
	if e = s.CreateBucket("verified"); e != nil {
		t.Fatal(e)
	}
	b := df18Payload(7919)
	if _, e = s.PutObject("verified", "existing", b, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	lr26Signed(t, s, "verified", map[string][]byte{"existing": b})
}
