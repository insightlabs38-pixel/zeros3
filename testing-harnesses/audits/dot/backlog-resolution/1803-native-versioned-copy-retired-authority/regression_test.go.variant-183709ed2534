package main

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeVersionedCopyRetiredAuthority1803(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, nsCheckpointDefault(), true)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("source"))
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	raw := append([]byte(nil), src[2<<20:5<<20]...)
	mut := append([]byte(nil), raw...)
	for i := 100; i < len(mut); i += 8192 {
		mut[i] ^= 0xa5
	}
	_, e = s.PutObject("source", "auth-old", raw, "application/octet-stream", nil)
	ok(e)
	o, e := s.PutObject("source", "auth-new", mut, "application/octet-stream", map[string]string{"meta": "auth"})
	ok(e)
	m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
	ok(e)
	present := func() (n, missing int) {
		for _, c := range m.Chunks {
			sum, e := decodeHexSHA256(c.SHA256)
			ok(e)
			n++
			length, e := s.casStat(sum)
			if os.IsNotExist(e) {
				missing++
			} else {
				ok(e)
				if length != c.Length {
					t.Fatal("physical CAS length", length, c.Length)
				}
			}

		}
		return
	}
	total, before := present()
	if before != 0 {
		t.Fatal("source already missing physical chunks", total, before)
	}
	report, e := s.AuthorityMigrate(AuthPolicy{Bucket: "source", Prefix: "auth", AllowDelta: true, MinSaving: 0.001, MinObject: 32768, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, Apply: true})
	ok(e)
	handled, e := s.authAvailable(m)
	ok(e)
	if !handled {
		t.Fatalf("not admitted: %+v", report)
	}
	_, preMaint := present()
	t.Logf("retiredCopy1803 after authority admit before maintenance unavailable=%d/%d", preMaint, total)
	var after int
	for pass := range 4 {
		_, e = s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 99, MaxSourcePacks: 128, MaxDeletes: 100000, Wait: time.Second})
		ok(e)
		_, after = present()
		t.Logf("retiredCopy1803 pass=%d source CDC count=%d ordinary CAS absent/retired=%d", pass, total, after)
		if after == total {
			break
		}
	}
	if after == 0 {
		t.Fatal("native maintenance retired no original target CDC")
	}
	old, e := s.PutObject("versioned", "key", []byte("old"), "", nil)
	ok(e)
	res, e := s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/auth-new", To: "s3://versioned/key"}}})
	ok(e)
	if len(res.Objects) != 1 || res.Objects[0].VersionID == o.manifestUUID || res.Objects[0].VersionID == old.manifestUUID {
		t.Fatal(res)
	}
	check := func() {
		co, p, e := s.GetObject("versioned", "key")
		ok(e)
		if co.manifestUUID != res.Objects[0].VersionID || !bytes.Equal(p, mut) {
			t.Fatal("copied authority body", co, len(p))
		}
		cm, e := s.readVerifiedManifest(co.manifestUUID, co.manifestSHA256)
		ok(e)
		if cm.ObjectSHA256 != m.ObjectSHA256 || len(cm.Metadata) != 1 || cm.Metadata[0].Value != "auth" {
			t.Fatal(cm)
		}
		handled, e = s.authAvailable(cm)
		ok(e)
		if !handled {
			t.Fatal("copy not authority readable")
		}
		rows, _, e := s.ListVersions("versioned", "key")
		ok(e)
		if len(rows) != 1 || rows[0].versionID != old.manifestUUID {
			t.Fatal(rows)
		}
		vr, e := s.Verify(true)
		ok(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
	}
	check()
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	check()
	t.Logf("exact authoritative copy after actual native maintenance made %d/%d original target chunks unavailable to ordinary CAS", after, total)
}
