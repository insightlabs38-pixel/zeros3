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

func TestBacklogDetachedBackupReference2635(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2635", SecretAccessKey: "SyntheticOwnedArtifact"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "offline2635", Region: "us-east-1"}))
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
		v, e := ls.Verify(true)
		must(e)
		t.Logf("local %s objects=%d native deep=%+v", filepath.Base(dir), len(bodies), v)
	}
	check(local)
	for _, n := range []string{remoteManagedName, remoteConfigName} {
		if _, e := os.Stat(filepath.Join(local, n)); !os.IsNotExist(e) {
			t.Fatal("local config remains", n, e)
		}
	}
	detached := filepath.Join(home, "detached")
	image := filepath.Join(detached, backupImageDir)
	must(os.MkdirAll(detached, 0755))
	var inv bytes.Buffer
	inv.WriteString(backupInventoryHeader)
	st, e := captureStore(local, image, &inv, nil, nil)
	must(e)
	invPath := filepath.Join(detached, backupInventoryName)
	must(os.WriteFile(invPath, inv.Bytes(), 0644))
	sum, sz, e := readBackupInventory(invPath, nil)
	must(e)
	shex := hex.EncodeToString(sum[:])
	census := func() error {
		named := map[string]bool{}
		_, _, err := readBackupInventory(invPath, func(l backupInventoryLine) error { named[l.path] = true; return nil })
		if err != nil {
			return err
		}
		return filepath.WalkDir(image, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(image, path)
			if e != nil {
				return e
			}
			if rel == "." {
				return nil
			}
			if !named[filepath.ToSlash(rel)] {
				return fmt.Errorf("unlisted path %s", rel)
			}
			return nil
		})
	}
	must(checkBackupImage(detached, shex, sz, nil))
	must(census())
	t.Logf("actual detached native capture files=%d bytes=%d allocated=%d inventory=%d sha=%s managed backup=%s original=%+v recall=%+v", st.Files, st.Bytes, st.Allocated, sz, shex, br.Backup, br, rr)
	rel, e := RemoteBackupRelease(root, br.Backup, true)
	must(e)
	t.Logf("synthetic fixture released %+v", rel)
	_, e = RemoteBackupVerify(original, true)
	if e == nil {
		t.Fatal("managed root still registered unexpectedly")
	}
	srv.Close()
	rec := &backupRecord{Backup: br.Backup, Sum: shex, InventorySHA256: shex, InventoryBytes: sz}
	for i := 0; i < 2; i++ {
		dest := filepath.Join(home, fmt.Sprintf("offline-%d", i))
		var rp RemoteRestoreReport
		must(restoreCopy(detached, dest, rec, &rp))
		check(dest)
		t.Logf("offline repeat %d files=%d bytes=%d", i, rp.Files, rp.Bytes)
	}
	must(checkBackupImage(detached, shex, sz, nil))
	must(census())
}
