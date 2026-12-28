package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeRecoveryScopedCheck3310(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	x := makeRecoveryScopeFixture3297(t)
	full, e := checkRecovery(x.planFile, x.bucketCopy)
	must(e)
	if full.Same || full.Scope != nil {
		t.Fatal("full comparison unchanged", full)
	}
	c, e := checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Buckets: []string{"alpha", "alpha"}})
	must(e)
	if !c.Same || c.Roots != 1 || c.Scope == nil || !slices.Equal(c.Scope.Buckets, []string{"alpha"}) || len(c.Scope.Owners) != 0 || c.Scope.StoreWideSettings || len(c.Missing)+len(c.Different) != 0 {
		t.Fatal("actual bucket partial", c)
	}
	c, e = checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Buckets: []string{"alpha"}, IncludeSnapshots: true})
	must(e)
	if !c.Same || !slices.Contains(c.Scope.SnapshotIDs, x.snapshotID) || c.Roots < 2 {
		t.Fatal("actual named snapshot partial", c)
	}
	c, e = checkRecoveryScoped(x.planFile, x.ownerCopy, RecoveryCheckScope{Owners: []string{"team", x.ownerID}, IncludeSnapshots: true})
	must(e)
	if !c.Same || !slices.Equal(c.Scope.Owners, []string{x.ownerID}) || !slices.Equal(c.Scope.Buckets, []string{"alpha"}) || c.Roots < 3 {
		t.Fatal("actual owner partial", c)
	}
	c, e = checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Owners: []string{x.ownerID}})
	must(e)
	if c.Same || !slices.Contains(c.Missing, "owner team") {
		t.Fatal("missing owner not hidden", c)
	}
	c, e = checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Buckets: []string{"beta"}})
	must(e)
	if c.Same || !slices.Contains(c.Missing, "bucket:beta") {
		t.Fatal("missing selected bucket", c)
	}
	for _, q := range []RecoveryCheckScope{{Buckets: []string{"absent"}}, {Owners: []string{"absent"}}, {IncludeSnapshots: true}} {
		if _, e = checkRecoveryScoped(x.planFile, x.bucketCopy, q); e == nil {
			t.Fatal("unknown plan selector accepted", q)
		}
	}
	// Owner names are part of the recorded setting, not only its identity/state.
	got := *x.plan
	got.Settings.Owners = slices.Clone(x.plan.Settings.Owners)
	got.Settings.Owners[0].Name = "renamed"
	c = x.plan.compare(&got)
	if c.Same || !slices.ContainsFunc(c.Different, func(d string) bool { return strings.HasPrefix(d, "owner team name:") }) {
		t.Fatal("owner name difference not reported", c)
	}
	dup := *x.plan
	dup.Settings.Owners = append(slices.Clone(x.plan.Settings.Owners), RecoveryOwner{ID: "another", Name: "team"})
	if _, _, e = dup.selectRecoveryScope(RecoveryCheckScope{Owners: []string{"team"}}); e == nil {
		t.Fatal("ambiguous owner name")
	}
	// Invoke the actual read-only CLI dispatch on an exact partial copy.
	runRecoveryCmd([]string{"check", "-plan", x.planFile, "-store", x.bucketCopy, "-bucket", "alpha"})
	// Unrelated typed-root directory damage/extra is not traversed by a
	// bucket-only comparison. The full check still refuses the unrelated error.
	s, e := OpenStore(x.src)
	must(e)
	v, e := s.VolumeCreate(4096, VolumeGeometry{})
	must(e)
	bad := filepath.Join(s.rootDir(volumeKind, v.Volume), "unrelated-extra")
	must(s.Close())
	must(os.WriteFile(bad, []byte("not a generation"), 0600))
	if _, e = checkRecovery(x.planFile, x.src); e == nil {
		t.Fatal("full comparison failed to notice unrelated root directory issue")
	}
	c, e = checkRecoveryScoped(x.planFile, x.src, RecoveryCheckScope{Buckets: []string{"alpha"}})
	must(e)
	if !c.Same {
		t.Fatal("partial walked unrelated volume", c)
	}
	// The selected copy's settings and content still detect real changes.
	s, e = OpenStore(x.bucketCopy)
	must(e)
	must(s.SetLifecycle("alpha", nil))
	must(s.Close())
	c, e = checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Buckets: []string{"alpha"}})
	must(e)
	if c.Same || !slices.ContainsFunc(c.Different, func(d string) bool { return strings.HasPrefix(d, "bucket alpha lifecycle:") }) {
		t.Fatal("scoped rules difference", c)
	}
	s, e = OpenStore(x.bucketCopy)
	must(e)
	_, e = s.PutObject("alpha", "new", []byte("changed selected bucket"), "", nil)
	must(e)
	must(s.Close())
	c, e = checkRecoveryScoped(x.planFile, x.bucketCopy, RecoveryCheckScope{Buckets: []string{"alpha"}})
	must(e)
	if c.Same || !slices.ContainsFunc(c.Different, func(d string) bool { return strings.HasPrefix(d, "bucket:alpha: commitment") }) {
		t.Fatal("scoped history difference", c)
	}
}
