package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogManagedBackupProcessCuts2653(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_BACKUP_CUT_2653"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		root := os.Getenv("ZS_BACKUP_ROOT_2653")
		if cut == hookBackupReleased {
			_, e := RemoteBackupRelease(root, os.Getenv("ZS_BACKUP_ID_2653"), true)
			must(e)
		} else {
			_, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: os.Getenv("ZS_BACKUP_DEST_2653")})
			must(e)
		}
		t.Fatal("process cut was not reached")
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2653", SecretAccessKey: "SyntheticOwnedArtifact"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "offline2653", Region: "us-east-1"}))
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
	control := filepath.Join(home, "control")
	controlRec, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: control})
	must(e)
	cutProcess := func(cut, dest, id string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogManagedBackupProcessCuts2653$")
		cmd.Env = append(os.Environ(), "ZS_BACKUP_CUT_2653="+cut, "ZS_BACKUP_ROOT_2653="+root, "ZS_BACKUP_DEST_2653="+dest, "ZS_BACKUP_ID_2653="+id)
		b, e := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 73 {
			t.Fatal("process cut", cut, e, string(b))
		}
	}
	checkRoots := func(n int) {
		t.Helper()
		list, e := RemoteBackupList(root)
		must(e)
		if len(list.Roots) != n {
			t.Fatal("registered root count", len(list.Roots), n)
		}
		v, e := RemoteBackupVerify(control, true)
		must(e)
		if !v.Registered || v.Backup != controlRec.Backup {
			t.Fatal("control root")
		}
	}
	checkRoots(1)
	for i, cut := range []string{hookBackupCaptured, hookBackupStaged, hookBackupManifest, hookBackupCommitted} {
		dest := filepath.Join(home, fmt.Sprintf("backup-%d", i))
		cutProcess(cut, dest, "")
		expected := 1
		if cut == hookBackupCommitted {
			expected = 2
		}
		checkRoots(expected)
		r, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: dest})
		must(e)
		checkRoots(2)
		v, e := RemoteBackupVerify(dest, true)
		must(e)
		if !v.Registered || v.Backup != r.Backup {
			t.Fatal("recovered root")
		}
		restore := filepath.Join(home, fmt.Sprintf("restore-%d", i))
		_, e = RemoteBackupRestore(RemoteRestoreOptions{Artifact: dest, Dest: restore, Mode: "local"})
		must(e)
		local, e := OpenStore(restore)
		must(e)
		for k, b := range bodies {
			_, got, e := local.GetObject("actual", k)
			must(e)
			if !bytes.Equal(got, b) {
				t.Fatal("local restore", k)
			}
		}
		vr, e := local.Verify(true)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		must(local.Close())
		if i == len([]string{hookBackupCaptured, hookBackupStaged, hookBackupManifest, hookBackupCommitted})-1 {
			cutProcess(hookBackupReleased, "", r.Backup)
			checkRoots(1)
			rel, e := RemoteBackupRelease(root, r.Backup, true)
			must(e)
			if !rel.AlreadyReleased {
				t.Fatal("release retry", rel)
			}
		} else {
			_, e = RemoteBackupRelease(root, r.Backup, true)
			must(e)
		}
		checkRoots(1)
		t.Logf("native abrupt process cut=%s initial roots=%d retry exact recovered root=%s resumed=%t already=%t local exact=%d release idempotent control retained", cut, expected, r.Backup, r.Resumed, r.AlreadyDone, len(bodies))
	}
}
