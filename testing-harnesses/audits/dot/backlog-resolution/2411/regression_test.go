package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogPartialRecoveryCheck2411(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	s, e := OpenStore(source)
	must(e)
	var snaps []string
	for i, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
		must(s.KeepVersions(b))
		prefix := ""
		days := 30 + i
		l := &lifecycleConfig{Rules: []lifecycleSpec{{ID: "retention", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}}
		encoded, e := json.Marshal(l)
		must(e)
		rules, e := parseLifecycleJSON(encoded)
		must(e)
		must(s.SetLifecycle(b, rules))
		for j := range 8 {
			for k := range 2 {
				at := (i*50 + j*2 + k) * 4096
				_, e = s.PutObject(b, fmt.Sprintf("source/%d", j), raw[at:at+4096], "application/octet-stream", nil)
				must(e)
			}
		}
		snap := newUUIDv7()
		_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: b}, s.publishSnapshotData)
		must(e)
		snaps = append(snaps, snap)
	}
	_, e = s.FileTreeCreate()
	must(e)
	_, e = s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	p, e := s.recoveryState()
	must(e)
	pb, e := p.seal()
	must(e)
	plan := filepath.Join(dir, "plan.json")
	must(os.WriteFile(plan, pb, 0600))
	roots, e := s.scopeRoots(scopeName("alpha", ""), nil)
	must(e)
	roots = append(roots, archiveRoot{Kind: "snapshot", ID: snaps[0]})
	arch := filepath.Join(dir, "alpha.tar")
	f, e := os.Create(arch)
	must(e)
	_, e = writeArchive(s, nil, roots, f, archiveOptions{codec: archRaw, workers: 2})
	must(e)
	must(f.Close())
	must(s.Close())
	dest := filepath.Join(dir, "partial")
	_, e = importArchiveFiles(dest, []string{arch}, nil)
	must(e)
	whole, e := checkRecovery(plan, dest)
	must(e)
	if whole.Same || len(whole.Missing) < 3 || len(whole.ScopeBuckets) != 0 {
		t.Fatal("whole is not partial", whole)
	}
	scoped, e := checkRecoveryBuckets(plan, dest, []string{"alpha", "alpha"})
	must(e)
	if !scoped.Same || scoped.Plan != p.Sum || !slices.Equal(scoped.ScopeBuckets, []string{"alpha"}) || scoped.Roots != 2 || len(scoped.NotChecked) != 5 {
		t.Fatal("exact partial", scoped)
	}
	beforeExtra := slices.Clone(scoped.Extra)
	if _, e = checkRecoveryBuckets(plan, dest, []string{"unknown"}); e == nil {
		t.Fatal("unknown scope accepted")
	}
	if _, e = checkRecoveryBuckets(plan, dest, nil); e == nil {
		t.Fatal("empty scope accepted")
	}
	both, e := checkRecoveryBuckets(plan, dest, []string{"beta", "alpha"})
	must(e)
	if both.Same || len(both.Missing) == 0 || !slices.Equal(both.ScopeBuckets, []string{"alpha", "beta"}) {
		t.Fatal("missing selected scope", both)
	}
	x, e := OpenStore(dest)
	must(e)
	must(x.CreateBucket("extra"))
	_, e = x.PutObject("extra", "unrelated", raw[:1024], "application/octet-stream", nil)
	must(e)
	must(x.Close())
	scoped, e = checkRecoveryBuckets(plan, dest, []string{"alpha"})
	must(e)
	if !scoped.Same || !slices.Equal(scoped.Extra, beforeExtra) {
		t.Fatal("outside scope", scoped)
	}
	// Actual CLI selection verifies the same original sealed plan.
	runRecoveryCmd([]string{"check", "-plan", plan, "-store", dest, "-bucket", "alpha"})
	x, e = OpenStore(dest)
	must(e)
	_, e = x.PutObject("alpha", "source/0", raw[1<<20:(1<<20)+4096], "application/octet-stream", nil)
	must(e)
	v, e := x.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(x.Close())
	bad, e := checkRecoveryBuckets(plan, dest, []string{"alpha"})
	must(e)
	if bad.Same || len(bad.Different) == 0 {
		t.Fatal("actual source mismatch", bad)
	}
	t.Logf("whole_missing=%d scoped_roots=%d exact=%v omitted=%v selected_change_different=%v", len(whole.Missing), scoped.Roots, scoped.Same, scoped.NotChecked, bad.Different)
}
