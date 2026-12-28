package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type recoveryScopeFixture3297 struct {
	planFile, src, bucketCopy, ownerCopy, ownerID, snapshotID string
	plan                                                      *RecoveryPlan
}

func makeRecoveryScopeFixture3297(t *testing.T) recoveryScopeFixture3297 {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "source")
	s, e := OpenStore(src)
	must(e)
	for _, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
	}
	must(s.KeepVersions("alpha"))
	l, e := parseLifecycleXML([]byte(`<LifecycleConfiguration><Rule><ID>r</ID><Status>Enabled</Status><Filter><Prefix>old/</Prefix></Filter><Expiration><Days>30</Days></Expiration></Rule></LifecycleConfiguration>`))
	must(e)
	must(s.SetLifecycle("alpha", l))
	data, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-alp-actual3175/airports.csv")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3" {
		t.Fatal("actual source")
	}
	_, e = s.PutObject("alpha", "old/airports", data[:len(data)/2], "text/csv", nil)
	must(e)
	_, e = s.PutObject("alpha", "old/airports", data, "text/csv", nil)
	must(e)
	_, e = s.PutObject("beta", "other", []byte("unrelated actual copy"), "text/plain", nil)
	must(e)
	snap := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "alpha"}, s.publishSnapshotData)
	must(e)
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "team"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:alpha"}})
	must(e)
	p, e := s.recoveryState()
	must(e)
	planFile := filepath.Join(dir, "plan.json")
	wire, e := p.seal()
	must(e)
	must(os.WriteFile(planFile, wire, 0600))
	archive := func(name string, whole []string) string {
		roots, e := s.archiveSelect(false, nil, whole)
		must(e)
		f, e := os.Create(filepath.Join(dir, name))
		must(e)
		_, e = writeArchive(s, nil, roots, f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
		return f.Name()
	}
	a := archive("bucket.tar", []string{"s3://alpha"})
	b := archive("owner.tar", []string{"s3://alpha", "tree" + owner.ID})
	must(s.Close())
	bucketCopy := filepath.Join(dir, "bucket-copy")
	_, e = importArchiveFiles(bucketCopy, []string{a}, nil)
	must(e)
	ownerCopy := filepath.Join(dir, "owner-copy")
	_, e = importArchiveFiles(ownerCopy, []string{b}, nil)
	must(e)
	os_, e := openStoreWith(ownerCopy, true, true, false)
	must(e)
	ok, e := os_.ownRehome(owner.ID)
	must(e)
	if !ok {
		t.Fatal("actual owner rehome")
	}
	must(os_.Close())
	return recoveryScopeFixture3297{planFile, src, bucketCopy, ownerCopy, owner.ID, snap, p}
}
