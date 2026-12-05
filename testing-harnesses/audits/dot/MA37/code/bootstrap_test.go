//go:build linux && amd64

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ma37Compare(t *testing.T, ref, got *packState, n int) {
	t.Helper()
	ident := func(s *packState, l packLoc) string {
		p := s.packs[l.pack]
		return fmt.Sprintf("%s/%s:%d:%d:%d", p.tier, p.id, l.off, l.stored, l.logical)
	}
	ties := 0
	for i := 0; i < n; i += 41 {
		sum := df18Digest(i)
		var want, actual []string
		for _, l := range ref.appendLocs(nil, sum) {
			want = append(want, ident(ref, l))
		}
		for _, l := range got.appendLocs(nil, sum) {
			actual = append(actual, ident(got, l))
		}
		slices.Sort(want)
		slices.Sort(actual)
		a, ok := ref.lookup(sum)
		b, bok := got.lookup(sum)
		if !ok || !bok || !slices.Equal(want, actual) || a.tier != b.tier || !slices.Contains(actual, ident(got, b)) {
			t.Fatalf("physical copies or primary tier differ at record %d: %v %v", i, want, actual)
		}
		if ident(ref, a) != ident(got, b) {
			ties++
		}
	}
	t.Logf("MA37EXACT samples=%d completeCopiesAndPrimaryTier=true equalTierDifferentPhysical=%d", (n+40)/41, ties)
}

func TestMA37BootstrapInventory(t *testing.T) {
	n := df18Env("MA37_N", 131072)
	per := df18Env("MA37_PER", 1024)
	limit := df18Env("MA37_LIMIT", 512)
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 125, Seed: 3729})
	refdir := filepath.Join(t.TempDir(), "ref")
	if e := lr26Copy(dir, refdir); e != nil {
		t.Fatal(e)
	}
	df21Resident(t, limit)
	s, base, peak := lr26PeakOpen(t, dir)
	one := s.LocatorStats()
	lr26Meta(t, s, "build")
	t.Logf("MA37PEAK case=inventory n=%d per=%d limit=%d before=%d sampledPeak=%d", n, per, limit, base, peak)
	ref := df21Native(t, refdir)
	ma37Compare(t, ref, s.packSnap(), n)
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	s, _ = lr26Single(t, dir)
	defer s.Close()
	two := s.LocatorStats()
	lr26Meta(t, s, "reopen")
	if one.RunFileBytes != two.RunFileBytes || one.Runs != two.Runs || two.Builds != 0 || two.BytesWritten != 0 {
		t.Fatal("healthy sidecars were not reused")
	}
	ma37Compare(t, ref, s.packSnap(), n)
	if e := s.CreateBucket("verified"); e != nil {
		t.Fatal(e)
	}
	b := df18Payload(799)
	if _, e := s.PutObject("verified", "exact", b, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	lr26Signed(t, s, "verified", map[string][]byte{"exact": b})
}

func TestMA37ArchiveBootstrap(t *testing.T) {
	root := os.Getenv("MA37_CORPUS")
	if root == "" {
		t.Skip("set MA37_CORPUS")
	}
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fs []lr24File
	if e = json.Unmarshal(raw, &fs); e != nil || len(fs) != 3 {
		t.Fatalf("fixture list %v", e)
	}
	low := df18Env("MA37_LIMIT", 512)
	every := df18Env("MA37_SEAL_EVERY", 256)
	df21Resident(t, 0)
	from, capture := os.Getenv("MA37_IMPORT_DIR"), os.Getenv("MA37_EXPORT_DIR")
	if from != "" && capture != "" {
		t.Fatal("choose import or export")
	}
	var l *repLab
	if from == "" {
		l = newRepLab(t, repModeOff)
	} else {
		l = &repLab{t: t, dir: filepath.Join(t.TempDir(), "copy"), mode: repModeOff, want: map[string][]byte{}}
		if e := lr26Copy(from, l.dir); e != nil {
			t.Fatal(e)
		}
		t.Cleanup(l.close)
	}
	keep := make(map[string][]byte)
	for epoch, f := range fs {
		b, e := os.ReadFile(filepath.Join(root, f.Name))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
			t.Fatalf("pinned file %s: %v", f.Name, e)
		}
		n := min(len(b), 4<<20) / (2 << 10)
		for i := 0; i < n; i++ {
			key := fmt.Sprintf("e%d-k%06d", epoch, i)
			data := b[i*(2<<10) : (i+1)*(2<<10)]
			if from == "" {
				l.put(key, data)
			} else {
				l.want[key] = data
			}
			if i%141 == 0 {
				keep[key] = data
			}
			if from == "" && (i+1)%every == 0 {
				l.s.sealSegments()
			}
		}
		if from == "" {
			l.s.sealSegments()
		}
	}
	if from == "" {
		if l.s.LocatorStats().Runs != 0 {
			t.Fatal("bootstrap test already has locators")
		}
		l.close()
		if capture != "" {
			if e := lr26Copy(l.dir, capture); e != nil {
				t.Fatal(e)
			}
			t.Logf("MA37CAPTURE sealEvery=%d objects=%d", every, len(l.want))
			return
		}
	}
	locResidentRecords = low
	s, base, peak := lr26PeakOpen(t, l.dir)
	l.s = s
	lr26Meta(t, s, "archive-build")
	t.Logf("MA37PEAK case=archive limit=%d sealEvery=%d objects=%d before=%d sampledPeak=%d", low, every, len(l.want), base, peak)
	a := s.LocatorStats()
	l.close()
	l.s, _ = lr26Single(t, l.dir)
	z := l.s.LocatorStats()
	if z.Runs != a.Runs || z.RunFileBytes != a.RunFileBytes || z.Builds != 0 || z.BytesWritten != 0 {
		t.Fatal("startup did not reuse its locator")
	}
	// Repeat stock verifier and freshly signed reads of the exact stored bytes.
	lr26Meta(t, l.s, "archive-reopen")
	lr26Signed(t, l.s, "b", keep)
	vr, e := l.s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatalf("deep verify %v", e)
	}
	if low != locResidentRecords {
		t.Fatal("runtime limit changed")
	}
	t.Logf("MA37ARCHIVE verified=true requestedRuntimeLimit=%d currentRuntimeLimit=%d", low, locResidentRecords)
}
