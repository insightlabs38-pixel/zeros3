package main

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
)

func TestMA2971StatsContinuesAfterEntryDisappears(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "ma2971-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("requires native ext4")
	}
	for _, arm := range []string{"ordered_same_dir", "ordered_nested"} {
		t.Run(arm, func(t *testing.T) {
			dir := filepath.Join(root, arm)
			mustOK(t, os.MkdirAll(dir, 0755))
			mustOK(t, os.WriteFile(filepath.Join(dir, "a"), make([]byte, 2), 0644))
			mustOK(t, os.WriteFile(filepath.Join(dir, "b"), make([]byte, 3), 0644))
			tail := filepath.Join(dir, "z")
			if arm == "ordered_nested" {
				mustOK(t, os.MkdirAll(tail, 0755))
				tail = filepath.Join(tail, "z")
			}
			mustOK(t, os.WriteFile(tail, make([]byte, 5), 0644))
			var visited []string
			report, e := walkFileBytes(dir, func(name string) bool {
				visited = append(visited, name)
				if name == "a" {
					mustOK(t, os.Remove(filepath.Join(dir, "b")))
				}
				return name == "a"
			})
			mustOK(t, e)
			if !reflect.DeepEqual(visited, []string{"a", "z"}) ||
				report != (fileScanTotals{totalBytes: 7, totalCount: 2, unreachableBytes: 2, unreachableCount: 1}) {
				t.Fatalf("partial report %+v after %v", report, visited)
			}
			t.Logf("MA2971 exact arm=%s files=%d bytes=%d unreachable=%d", arm, report.totalCount, report.totalBytes, report.unreachableBytes)
		})
	}
	t.Log("MA2971 clean disappearance exact=2")
}
