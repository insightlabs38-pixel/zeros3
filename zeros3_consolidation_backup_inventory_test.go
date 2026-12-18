package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func consolidationInventoryPathReference(p string) bool {
	if p == "" || len(p) > 4096 || p[0] == '/' {
		return false
	}
	for _, c := range strings.Split(p, "/") {
		if c == "" || c == "." || c == ".." {
			return false
		}
	}
	for i := range len(p) {
		if p[i] <= ' ' || p[i] > '~' || p[i] == '\\' {
			return false
		}
	}
	return true
}

func TestConsolidationBackupInventoryPathParity(t *testing.T) {
	check := func(p string) {
		t.Helper()
		if backupPathOK(p) != consolidationInventoryPathReference(p) {
			t.Fatalf("path verdict differs for %q", p)
		}
	}
	for a := 0; a < 256; a++ {
		x := string([]byte{byte(a)})
		check(x)
		check("kept" + x)
		check("root/" + x)
		check("root/" + x + "/leaf")
	}
	for _, p := range []string{"", "segments/p1/manifest.dat", "root/.hidden", "r/.", "r/..", "r//leaf", "r/", "r/_", strings.Repeat("a", 4096), strings.Repeat("a", 4097)} {
		check(p)
	}
}

func TestConsolidationBackupInventoryNumberAndDigest(t *testing.T) {
	for i, c := range []struct {
		head, size string
		ok         bool
	}{
		{strings.Repeat("a", 64), "0", true}, {strings.Repeat("f", 64), "9223372036854775807", true},
		{strings.Repeat("a", 64), "9223372036854775808", false}, {strings.Repeat("a", 64), "01", false},
		{strings.Repeat("a", 64), "+1", false}, {strings.Repeat("A", 64), "1", false},
		{strings.Repeat("a", 63), "1", false}, {"dir", "0", true}, {"dir", "1", false},
	} {
		name := filepath.Join(t.TempDir(), fmt.Sprint(i))
		mustOK(t, os.WriteFile(name, []byte(backupInventoryHeader+c.head+" "+c.size+" stable/path\n"), 0600))
		seen := 0
		_, _, err := readBackupInventory(name, func(backupInventoryLine) error { seen++; return nil })
		if (err == nil) != c.ok || c.ok && seen != 1 || !c.ok && seen != 0 {
			t.Fatalf("record %d: seen=%d err=%v", i, seen, err)
		}
	}
}

func TestConsolidationBackupInventoryVerifyOnly(t *testing.T) {
	for _, paths := range [][]string{
		{"a", "a/child", "a-file"},
		{"a-file", "a/child"},
		{"same", "same"},
	} {
		name := filepath.Join(t.TempDir(), "fixture")
		data := backupInventoryHeader
		for _, path := range paths {
			data += strings.Repeat("a", 64) + " 12 " + path + "\n"
		}
		mustOK(t, os.WriteFile(name, []byte(data), 0600))
		got, lenGot, err := readBackupInventory(name, nil)
		want, lenWant, wantErr := readBackupInventory(name, func(backupInventoryLine) error { return nil })
		if got != want || lenGot != lenWant || fmt.Sprint(err) != fmt.Sprint(wantErr) {
			t.Fatalf("verify-only verdict differs for %v: %v versus %v", paths, err, wantErr)
		}
	}
}
