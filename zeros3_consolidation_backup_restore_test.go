package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func consolidationBackupRestoreFile(i int) (string, []byte) {
	return fmt.Sprintf("image/f%06d", i), bytes.Repeat([]byte(fmt.Sprintf("contents:%06d;", i)), i%25)
}

func consolidationBackupRestoreFixture(t testing.TB, n int) (string, *backupRecord) {
	t.Helper()
	a := t.TempDir()
	var inv bytes.Buffer
	inv.WriteString(backupInventoryHeader)
	img := filepath.Join(a, backupImageDir, "image")
	mustOKTB(t, os.MkdirAll(img, 0700))
	fmt.Fprintln(&inv, "dir 0 image")
	for i := 0; i < n; i++ {
		path, body := consolidationBackupRestoreFile(i)
		mustOKTB(t, os.WriteFile(filepath.Join(a, backupImageDir, path), body, 0600))
		fmt.Fprintf(&inv, "%x %d %s\n", sha256.Sum256(body), len(body), path)
	}
	rec := &backupRecord{Backup: "exercise-backup", Sum: "exercise-record", InventorySHA256: fmt.Sprintf("%x", sha256.Sum256(inv.Bytes())), InventoryBytes: int64(inv.Len())}
	mustOKTB(t, os.WriteFile(filepath.Join(a, backupInventoryName), inv.Bytes(), 0600))
	return a, rec
}

func consolidationBackupRestoreMark(t testing.TB, dir string, rec *backupRecord, lines int) {
	t.Helper()
	p := &restoreProgress{Format: 1, Lines: int64(lines), Backup: rec.Backup, Record: rec.Sum, Inventory: rec.InventorySHA256}
	data, err := sealJSON(p, &p.Sum)
	mustOKTB(t, err)
	mustOKTB(t, os.WriteFile(filepath.Join(dir, restoreProgressName), data, 0600))
}

func TestConsolidationBackupRestoreHashReuse(t *testing.T) {
	const files = 129
	a, rec := consolidationBackupRestoreFixture(t, files)
	dir := filepath.Join(t.TempDir(), "staging")
	var first RemoteRestoreReport
	mustOKTB(t, restoreCopy(a, dir, rec, &first))
	if first.Files != files || first.Resumed || first.ReusedFiles != 0 {
		t.Fatalf("first: %+v", first)
	}
	consolidationBackupRestoreMark(t, dir, rec, files+1)
	for _, i := range []int{0, 57, 128} {
		path, body := consolidationBackupRestoreFile(i)
		// Missing entry and same-size ordinary corruption must both force a recopy.
		if len(body) == 0 {
			mustOKTB(t, os.Remove(filepath.Join(dir, path)))
		} else {
			body[0] ^= 1
			mustOKTB(t, os.WriteFile(filepath.Join(dir, path), body, 0600))
		}
	}
	mustOKTB(t, os.WriteFile(filepath.Join(dir, "unexpected"), []byte("purge"), 0600))
	var resumed RemoteRestoreReport
	mustOKTB(t, restoreCopy(a, dir, rec, &resumed))
	if resumed.Files != files || !resumed.Resumed || resumed.ReusedFiles != files-3 || resumed.Bytes != first.Bytes {
		t.Fatalf("recovery: %+v", resumed)
	}
	for i := 0; i < files; i++ {
		path, want := consolidationBackupRestoreFile(i)
		got, err := os.ReadFile(filepath.Join(dir, path))
		mustOKTB(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("different file %s", path)
		}
	}
	for _, key := range []string{"unexpected", restoreProgressName} {
		if _, err := os.Stat(filepath.Join(dir, key)); !os.IsNotExist(err) {
			t.Fatalf("%s: not cleaned: %v", key, err)
		}
	}
}

func TestConsolidationBackupRestoreTinySparseParity(t *testing.T) {
	a := t.TempDir()
	image := filepath.Join(a, backupImageDir)
	mustOKTB(t, os.MkdirAll(image, 0700))
	inv := backupInventoryHeader
	for idx, n := range []int{1, 4095, 4096, 4097, 2 << 20} {
		name := fmt.Sprintf("file-%02d", idx)
		path := filepath.Join(image, name)
		f, err := os.Create(path)
		mustOKTB(t, err)
		mustOKTB(t, f.Truncate(int64(n)))
		mustOKTB(t, f.Close())
		inv += fmt.Sprintf("%x %d %s\n", sha256.Sum256(make([]byte, n)), n, name)
	}
	rec := &backupRecord{Backup: "test", Sum: "record", InventorySHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(inv))), InventoryBytes: int64(len(inv))}
	mustOKTB(t, os.WriteFile(filepath.Join(a, backupInventoryName), []byte(inv), 0600))
	dst := filepath.Join(t.TempDir(), "restoring")
	var initial RemoteRestoreReport
	mustOKTB(t, restoreCopy(a, dst, rec, &initial))
	if initial.Files != 5 {
		t.Fatal(initial)
	}
	consolidationBackupRestoreMark(t, dst, rec, 5)
	f, err := os.OpenFile(filepath.Join(dst, "file-02"), os.O_WRONLY, 0)
	mustOKTB(t, err)
	_, err = f.WriteAt([]byte{1}, 4095)
	mustOKTB(t, err)
	mustOKTB(t, f.Close())
	var rep RemoteRestoreReport
	mustOKTB(t, restoreCopy(a, dst, rec, &rep))
	if rep.ReusedFiles != 4 || rep.Bytes != initial.Bytes || rep.Files != initial.Files {
		t.Fatal(rep)
	}
	for idx, n := range []int{1, 4095, 4096, 4097, 2 << 20} {
		data, err := os.ReadFile(filepath.Join(dst, fmt.Sprintf("file-%02d", idx)))
		mustOKTB(t, err)
		if len(data) != n || sha256.Sum256(data) != sha256.Sum256(make([]byte, n)) {
			t.Fatalf("sparse output changed at %d", n)
		}
	}
}
