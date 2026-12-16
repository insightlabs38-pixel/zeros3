package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DF119: incremental capture from a verified base artifact, batched copy
// durability, and a single-pass, resumable restore. Every test uses the
// in-process DF22 remote and disposable directories.

// df119Flip changes one byte of a file in place (same size).
func df119Flip(t *testing.T, name string) {
	t.Helper()
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	mustOK(t, err)
	defer f.Close()
	b := make([]byte, 1)
	_, err = f.ReadAt(b, 0)
	mustOK(t, err)
	b[0] ^= 0xff
	_, err = f.WriteAt(b, 0)
	mustOK(t, err)
}

// df119Packs lists an artifact image's local pack files (bodies or stubs).
func df119Packs(t *testing.T, art string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(filepath.Join(art, backupImageDir), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, packFileSuffix) {
			out = append(out, p)
		}
		return nil
	})
	if len(out) == 0 {
		t.Fatal("no packs in the artifact")
	}
	return out
}

func TestDF119BaseCapture(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df119/base", 6, 0)
	acked := map[string][]byte{}
	for k, v := range bodies {
		acked[k] = v
	}
	root := t.TempDir()
	a0 := filepath.Join(root, "a0")
	df38Backup(t, dir, a0)

	// A quiet generation links every unchanged file and still verifies whole.
	a1 := filepath.Join(root, "a1")
	b1, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a1, Base: a0})
	if err != nil || b1.LinkedFiles == 0 || b1.LinkedFiles != b1.Files-1 || b1.BaseMismatches != 0 {
		t.Fatalf("quiet base capture: %+v %v", b1, err)
	}
	for _, p := range df119Packs(t, a1) {
		rel, _ := filepath.Rel(a1, p)
		x, _ := os.Stat(p)
		y, _ := os.Stat(filepath.Join(a0, rel))
		if !os.SameFile(x, y) {
			t.Fatalf("%s was copied, not linked", rel)
		}
	}
	if _, err := RemoteBackupVerify(a1, true); err != nil {
		t.Fatal(err)
	}

	// Refusals: each before anything is written at dest.
	bad := filepath.Join(root, "bad")
	refuse := func(what, base string) {
		t.Helper()
		if rep, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: bad, Base: base}); err == nil || !strings.Contains(err.Error(), "-base") {
			t.Fatalf("%s accepted: %+v %v", what, rep, err)
		}
		if _, err := os.Lstat(bad); !os.IsNotExist(err) {
			t.Fatalf("%s wrote dest", what)
		}
	}
	refuse("the destination itself", bad)
	refuse("a missing base", filepath.Join(root, "nothing"))
	refuse("a staging directory", t.TempDir())
	other, _ := df38Setup(t, r, "df119/other", 3, 0)
	foreign := filepath.Join(root, "foreign")
	df38Backup(t, other, foreign)
	refuse("another repository's artifact", foreign)
	altered := filepath.Join(root, "altered")
	df38Backup(t, dir, altered)
	inv, err := os.ReadFile(filepath.Join(altered, backupInventoryName))
	mustOK(t, err)
	mustOK(t, os.WriteFile(filepath.Join(altered, backupInventoryName), append(inv, inv[len(inv)-2:]...), 0o644))
	refuse("an altered inventory", altered)

	// Churn, then capture on a base whose copy of one pack is damaged (same
	// size) and another is missing: those are copied from the store, the
	// rest linked, and the result restores exactly.
	df38Churn(t, dir, bodies, 2)
	ind := filepath.Join(root, "independent")
	df38Backup(t, dir, ind)
	packs := df119Packs(t, ind)
	if len(packs) < 2 {
		t.Fatalf("need two packs, have %d", len(packs))
	}
	df119Flip(t, packs[0])
	mustOK(t, os.Remove(packs[1]))
	if _, err := RemoteBackupVerify(ind, false); err == nil {
		t.Fatal("damaged base verifies")
	}
	a2 := filepath.Join(root, "a2")
	b2, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a2, Base: ind})
	if err != nil || b2.BaseMismatches < 2 || b2.LinkedFiles == 0 {
		t.Fatalf("capture on a damaged base: %+v %v", b2, err)
	}
	if _, err := RemoteBackupVerify(a2, true); err != nil {
		t.Fatal(err)
	}
	rd := filepath.Join(root, "r2")
	df38Restore(t, a2, rd, remoteRoleReader)
	df38Read(t, rd, bodies)

	// Released base: refused. Its released artifact's links survive its
	// deletion, and the generations built on it still verify and restore.
	_, err = RemoteBackupRelease(dir, b1.Backup, true)
	mustOK(t, err)
	refuse("a released base", a1)
	mustOK(t, os.RemoveAll(a0))
	mustOK(t, os.RemoveAll(a1))
	if _, err := RemoteBackupVerify(a2, true); err != nil {
		t.Fatal(err)
	}

	// Linked generations are one local copy: damage to a shared file is
	// damage to both, and verify reports it in each.
	a3 := filepath.Join(root, "a3")
	b3, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a3, Base: a2})
	if err != nil || b3.LinkedFiles == 0 {
		t.Fatalf("%+v %v", b3, err)
	}
	df119Flip(t, df119Packs(t, a3)[0])
	for _, a := range []string{a2, a3} {
		if _, err := RemoteBackupVerify(a, false); err == nil {
			t.Fatalf("%s verifies after its shared file was damaged", a)
		}
		if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: a, Dest: filepath.Join(root, "x"), Mode: remoteRoleReader}); err == nil {
			t.Fatalf("%s restored after its shared file was damaged", a)
		}
		if _, err := os.Lstat(filepath.Join(root, "x")); !os.IsNotExist(err) {
			t.Fatal("a refused restore left its destination")
		}
	}
	_ = acked
}

func TestDF119RestoreResume(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df119/resume", 6, 0)
	root := t.TempDir()
	art := filepath.Join(root, "a")
	b := df38Backup(t, dir, art)
	old := durableBatchFiles
	durableBatchFiles = 2
	t.Cleanup(func() { durableBatchFiles = old })
	staging := func(dest string) string { return dest + ".restoring-" + b.Backup }

	for _, mode := range []string{remoteRoleReader, "local"} {
		dest := filepath.Join(root, "r-"+mode)
		df22Crash(t, hookRestoreCheckpoint, 3, func() {
			RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: mode})
		})
		if _, err := os.Lstat(dest); !os.IsNotExist(err) {
			t.Fatal("an interrupted restore exposed its destination")
		}
		if readRestoreProgress(staging(dest), &backupRecord{}) != 0 {
			t.Fatal("progress accepted for another artifact")
		}
		rep, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: mode})
		if err != nil || !rep.Resumed || rep.ReusedFiles < 3 || rep.Files != b.Files {
			t.Fatalf("resumed %s restore: %+v %v", mode, rep, err)
		}
		for _, p := range []string{staging(dest), staging(dest) + ".lock", filepath.Join(dest, restoreProgressName)} {
			if _, err := os.Lstat(p); !os.IsNotExist(err) {
				t.Fatalf("%s left behind", p)
			}
		}
		df38Read(t, dest, bodies)
	}

	// A tampered staging directory: a kept file changed (re-copied), an
	// extra entry (removed), all before the checkpoint.
	dest := filepath.Join(root, "r-tamper")
	df22Crash(t, hookRestoreCheckpoint, 4, func() {
		RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader})
	})
	df119Flip(t, filepath.Join(staging(dest), "FORMAT.json"))
	mustOK(t, os.WriteFile(filepath.Join(staging(dest), "planted"), []byte("x"), 0o644))
	mustOK(t, os.MkdirAll(filepath.Join(staging(dest), "journal", "planted-dir"), 0o755))
	rep, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader})
	if err != nil || !rep.Resumed {
		t.Fatalf("%+v %v", rep, err)
	}
	for _, p := range []string{"planted", "journal/planted-dir"} {
		if _, err := os.Lstat(filepath.Join(dest, p)); !os.IsNotExist(err) {
			t.Fatalf("%s survived the resume", p)
		}
	}
	if _, err := RemoteBackupVerify(art, false); err != nil {
		t.Fatal(err)
	}
	df38Read(t, dest, bodies)

	// A destination whose parent does not exist yet.
	nested := filepath.Join(root, "new", "parent", "r")
	df38Restore(t, art, nested, remoteRoleReader)
	df38Read(t, nested, bodies)

	// A damaged checkpoint means nothing is kept.
	dest = filepath.Join(root, "r-ckpt")
	df22Crash(t, hookRestoreCheckpoint, 3, func() {
		RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader})
	})
	df119Flip(t, filepath.Join(staging(dest), restoreProgressName))
	rep, err = RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader})
	if err != nil || rep.Resumed || rep.ReusedFiles != 0 {
		t.Fatalf("%+v %v", rep, err)
	}
	df38Read(t, dest, bodies)

	// Two restores never share a staging directory.
	dest = filepath.Join(root, "r-lock")
	unlock, err := lockRestore(staging(dest))
	mustOK(t, err)
	if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader}); err == nil || !strings.Contains(err.Error(), "another restore") {
		t.Fatalf("concurrent restore: %v", err)
	}
	unlock()

	// A damaged artifact file fails the single pass and leaves nothing.
	df119Flip(t, df119Packs(t, art)[0])
	dest = filepath.Join(root, "r-bad")
	if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: remoteRoleReader}); err == nil {
		t.Fatal("a damaged artifact restored")
	}
	for _, p := range []string{dest, staging(dest), staging(dest) + ".lock"} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("%s left by a refused restore", p)
		}
	}
}

// A failed fsync or close fails the batch, stays failed, and closes the rest.
func TestDF119DurableBatchError(t *testing.T) {
	dir := t.TempDir()
	b := &durableBatch{}
	var opened []*os.File
	for i := range 3 {
		f, err := os.Create(filepath.Join(dir, string(rune('a'+i))))
		mustOK(t, err)
		opened = append(opened, f)
	}
	opened[1].Close() // its Sync fails
	for _, f := range opened {
		mustOK(t, b.add(f))
	}
	if err := b.flush(); err == nil {
		t.Fatal("flush hid a failed fsync")
	}
	f, err := os.Create(filepath.Join(dir, "d"))
	mustOK(t, err)
	if _, err := copyFileBatched(f.Name(), filepath.Join(dir, "e"), nil, b); err == nil {
		t.Fatal("a failed batch accepted more work")
	}
	f.Close()
	if err := b.flush(); err == nil {
		t.Fatal("the batch error was not sticky")
	}
}

// An interrupted capture on a base: the rerun discards the unregistered
// staging (its links), the base is untouched, and the rerun links again.
func TestDF119BaseCaptureCrash(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df119/bcrash", 6, 0)
	root := t.TempDir()
	a0 := filepath.Join(root, "a0")
	df38Backup(t, dir, a0)
	a1 := filepath.Join(root, "a1")
	for _, point := range []string{hookBackupCaptured, hookBackupStaged, hookBackupCommitted} {
		df22Crash(t, point, 1, func() { RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a1, Base: a0}) })
		if _, err := RemoteBackupVerify(a0, true); err != nil {
			t.Fatalf("base after a crash at %s: %v", point, err)
		}
		rep, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: a1, Base: a0})
		if err != nil || point == hookBackupCommitted && !rep.Resumed || point != hookBackupCommitted && rep.LinkedFiles == 0 {
			t.Fatalf("rerun after %s: %+v %v", point, rep, err)
		}
		if _, err := RemoteBackupVerify(a1, true); err != nil {
			t.Fatal(err)
		}
		rec, err := readBackupRecord(a1)
		mustOK(t, err)
		if point != hookBackupCommitted {
			_, err = RemoteBackupRelease(dir, rec.Backup, true)
			mustOK(t, err)
			mustOK(t, os.RemoveAll(a1))
		}
	}
	rd := filepath.Join(root, "r")
	df38Restore(t, a1, rd, remoteRoleReader)
	df38Read(t, rd, bodies)
}
