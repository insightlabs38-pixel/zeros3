package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogDetachedBackupNative2638(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2638", SecretAccessKey: "SyntheticOwnedArtifact"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "offline2638", Region: "us-east-1"}))
	_, e = RemoteManage(root, RemoteManageOptions{Init: true, Apply: true, ConfirmNoCopies: true})
	must(e)
	s, e = openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	bodies := map[string][]byte{}
	for p := 0; p < 3; p++ {
		b, e := s.newPackBuilder(tierCold, nil, 8)
		must(e)
		for j := 0; j < 8; j++ {
			i := p*8 + j
			v := raw[i*32768 : (i+1)*32768]
			b.Add(sha256.Sum256(v), v)
			bodies[fmt.Sprintf("p%d/k%d", p, j)] = v
		}
		path, ents, e := b.Finish()
		must(e)
		info, e := s.publishPack(tierCold, path, ents)
		must(e)
		for _, q := range s.packSnap().packs {
			if q.id == info.id && q.tier == tierCold {
				at := time.Now().Add(-64*time.Hour + time.Duration(p)*time.Second)
				must(os.Chtimes(q.path, at, at))
			}
		}
		for j := 0; j < 8; j++ {
			k := fmt.Sprintf("p%d/k%d", p, j)
			v := bodies[k]
			id := sha256.Sum256(v)
			md := md5.Sum(v)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(id[:]), Length: int64(len(v))}}, int64(len(v)), id, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "actual", key: k, man: m})
			must(e)
		}
	}
	snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "actual"}, s.publishSnapshotData)
	must(e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.online = true
	off, e := s.remoteOffload(opt)
	must(e)
	if off.Packs != 3 || off.Objects == 0 {
		t.Fatal(off)
	}
	must(s.Close())
	home := t.TempDir()
	original := filepath.Join(home, "managed")
	local := filepath.Join(home, "local")
	br, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: original})
	must(e)
	vr, e := RemoteBackupVerify(original, true)
	must(e)
	if !vr.Registered {
		t.Fatal(vr)
	}
	rr, e := RemoteBackupRestore(RemoteRestoreOptions{Artifact: original, Dest: local, Mode: "local"})
	must(e)
	if rr.RecalledPacks != 3 {
		t.Fatal(rr)
	}
	check := func(dir string) {
		t.Helper()
		ls, e := OpenStore(dir)
		must(e)
		defer ls.Close()
		for k, v := range bodies {
			_, got, e := ls.GetObject("actual", k)
			must(e)
			if !bytes.Equal(got, v) {
				t.Fatal(k, "body differs")
			}
		}
		for k, v := range bodies {
			f, e := ls.SnapshotOpenFile(snap.SnapshotID, k)
			must(e)
			got := make([]byte, len(v))
			n, e := f.ReadAt(got, 0)
			must(e)
			if n != len(v) || !bytes.Equal(got, v) {
				t.Fatal("snapshot", k)
			}
		}
		v, e := ls.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		t.Logf("local %s objects=%d native deep=%+v", filepath.Base(dir), len(bodies), v)
	}
	check(local)
	for _, n := range []string{remoteManagedName, remoteConfigName} {
		if _, e := os.Stat(filepath.Join(local, n)); !os.IsNotExist(e) {
			t.Fatal("local config remains", n, e)
		}
	}
	detached := filepath.Join(home, "detached")
	hashTree := func(root string) map[string][32]byte {
		out := map[string][32]byte{}
		must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				r, e := filepath.Rel(root, p)
				if e != nil {
					return e
				}
				out[r] = sha256.Sum256(v)
			}
			return nil
		}))
		return out
	}
	equalTree := func(a, b map[string][32]byte) bool {
		if len(a) != len(b) {
			return false
		}
		for k, v := range a {
			if b[k] != v {
				return false
			}
		}
		return true
	}
	before := hashTree(original)
	if _, e = RemoteBackupDetach(original, filepath.Join(original, "bad")); e == nil {
		t.Fatal("nested destination accepted")
	}
	r, e := RemoteBackupDetach(original, detached)
	must(e)
	if r.Backup != br.Backup || r.Repository != br.Repository || r.Files == 0 || r.Bytes == 0 {
		t.Fatal(r)
	}
	if !equalTree(before, hashTree(original)) {
		t.Fatal("original changed")
	}
	if _, e = RemoteBackupDetach(original, detached); e == nil {
		t.Fatal("existing destination accepted")
	}
	vr, e = RemoteBackupVerify(detached, true)
	must(e)
	if !vr.Detached || vr.Registered || vr.RemoteChecked {
		t.Fatal(vr)
	}
	// Genuine native copy verification of the newly built inventory.
	must(checkBackupImage(detached, r.InventorySHA256, r.InventoryBytes, nil))
	if _, e = RemoteBackupRestore(RemoteRestoreOptions{Artifact: detached, Dest: filepath.Join(home, "reader"), Mode: "reader"}); e == nil {
		t.Fatal("detached reader accepted")
	}
	if _, e = RemoteBackupRestore(RemoteRestoreOptions{Artifact: detached, Dest: filepath.Join(home, "owner"), Mode: "owner", PreviousOwnerStopped: true}); e == nil {
		t.Fatal("detached owner accepted")
	}
	// Actual owner-native external protection configuration in isolated fixture.
	domains := []string{filepath.Join(home, "d0"), filepath.Join(home, "d1"), filepath.Join(home, "d2")}
	for _, d := range domains {
		must(os.Mkdir(d, 0755))
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	c, e := readProtectConfig(root)
	must(e)
	if c == nil || c.local() {
		t.Fatal("external config fixture")
	}
	domainBefore := map[string]map[string][32]byte{}
	for _, d := range domains {
		domainBefore[d] = hashTree(d)
	}
	external := filepath.Join(home, "external-artifact")
	ext, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: external})
	must(e)
	extDest := filepath.Join(home, "external-refused")
	if _, e = RemoteBackupDetach(external, extDest); e == nil {
		t.Fatal("external protection accepted as independent")
	}
	if _, e = os.Stat(extDest); !os.IsNotExist(e) {
		t.Fatal("external destination published")
	}
	for _, d := range domains {
		if !equalTree(domainBefore[d], hashTree(d)) {
			t.Fatal("external domain changed", d)
		}
	}
	// Release only the second synthetic registered root; original still pinned.
	_, e = RemoteBackupRelease(root, ext.Backup, true)
	must(e)
	rel, e := RemoteBackupRelease(root, br.Backup, true)
	must(e)
	if rel.Remaining != 0 {
		t.Fatal(rel)
	}
	_, e = RemoteBackupVerify(original, true)
	if e == nil {
		t.Fatal("old root still registered")
	}
	srv.Close()
	vr, e = RemoteBackupVerify(detached, true)
	must(e)
	if !vr.Detached || vr.RemoteChecked {
		t.Fatal(vr)
	}
	detachedBefore := hashTree(detached)
	for i := 0; i < 2; i++ {
		dest := filepath.Join(home, fmt.Sprintf("offline-%d", i))
		rr, e := RemoteBackupRestore(RemoteRestoreOptions{Artifact: detached, Dest: dest, Mode: "local"})
		must(e)
		if rr.Files != r.Files || rr.Bytes != r.Bytes || rr.RecalledPacks != 0 {
			t.Fatal(rr)
		}
		check(dest)
	}
	if !equalTree(detachedBefore, hashTree(detached)) {
		t.Fatal("detached altered")
	}
	// Accidental additional private output and inventory truncation each refuse.
	extra := filepath.Join(detached, backupImageDir, "unexpected.txt")
	must(os.WriteFile(extra, []byte("unlisted"), 0600))
	if _, e = RemoteBackupVerify(detached, true); e == nil {
		t.Fatal("unlisted file accepted")
	}
	failDest := filepath.Join(home, "bad-restore")
	if _, e = RemoteBackupRestore(RemoteRestoreOptions{Artifact: detached, Dest: failDest, Mode: "local"}); e == nil {
		t.Fatal("damaged restore accepted")
	}
	if _, e = os.Stat(failDest); !os.IsNotExist(e) {
		t.Fatal("failed destination published")
	}
	must(os.Remove(extra))
	invpath := filepath.Join(detached, backupInventoryName)
	orig, e := os.ReadFile(invpath)
	must(e)
	must(os.WriteFile(invpath, orig[:len(orig)-1], 0600))
	if _, e = RemoteBackupVerify(detached, false); e == nil {
		t.Fatal("truncated inventory accepted")
	}
	must(os.WriteFile(invpath, orig, 0600))
	_, e = RemoteBackupVerify(detached, false)
	must(e)
	t.Logf("actual native detached source=%s files=%d bytes=%d inventory=%d original local restore=%+v; two offline exact current/snapshot reads each, extra/truncated controls refused", r.Backup, r.Files, r.Bytes, r.InventoryBytes, rr)
}
