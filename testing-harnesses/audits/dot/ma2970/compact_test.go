package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMA2970VanishedDirectoryEntry(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "ma2970-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("not native ext4: %x", fs.Type)
	}
	defer func() { ma2970BeforeInfo = nil; ma2970Continue.Store(false) }()
	for _, lane := range []string{"chunk", "manifest", "generic"} {
		t.Run(lane, func(t *testing.T) {
			s := &Store{root: filepath.Join(root, lane)}
			var paths [3]string
			live := newDigestTable(1)
			for i, n := range []byte{0x11, 0x22, 0x33} {
				var d [32]byte
				d[0] = n
				if i == 2 {
					live.add(d, 5)
				}
				switch lane {
				case "chunk":
					paths[i] = s.chunkPath(d)
				case "manifest":
					paths[i] = filepath.Join(s.root, "manifests", fmt.Sprintf("%c.json", 'a'+i))
				default:
					paths[i] = filepath.Join(s.root, hex.EncodeToString(d[:]))
				}
			}
			read := func() (fileScanTotals, error) {
				switch lane {
				case "chunk":
					return s.scanChunkFilesTbl(live)
				case "manifest":
					return s.scanManifestFiles(map[string]bool{"c": true})
				default:
					return walkFileBytes(s.root, func(string) bool { return false })
				}
			}
			for mode := range 2 {
				for i, p := range paths {
					mustOK(t, os.MkdirAll(filepath.Dir(p), 0755))
					mustOK(t, os.WriteFile(p, make([]byte, []int{2, 3, 5}[i]), 0644))
				}
				ma2970Continue.Store(mode == 1)
				normal, e := read()
				mustOK(t, e)
				if normal.totalCount != 3 || normal.totalBytes != 10 {
					t.Fatalf("full control %+v", normal)
				}
				n := 0
				ma2970BeforeInfo = func(p string) {
					if p == paths[1] {
						n++
						mustOK(t, os.Remove(p))
					}
				}
				got, e := read()
				ma2970BeforeInfo = nil
				mustOK(t, e)
				want := fileScanTotals{totalBytes: 2, totalCount: 1}
				if mode == 1 {
					want.totalBytes, want.totalCount = 7, 2
				}
				if lane != "generic" {
					want.unreachableBytes, want.unreachableCount = 2, 1
				}
				if n != 1 || got != want {
					t.Fatalf("%s mode %d fired %d got %+v want %+v", lane, mode, n, got, want)
				}
				t.Logf("MA2970 exact lane=%s mode=%d files=%d bytes=%d unreachable=%d",
					lane, mode, got.totalCount, got.totalBytes, got.unreachableBytes)
			}
		})
	}
	x, e := walkFileBytes(filepath.Join(root, "absent"), func(string) bool { return false })
	mustOK(t, e)
	if x != (fileScanTotals{}) {
		t.Fatalf("absent returned %+v", x)
	}
	t.Log("MA2970 complete exact=6")
}
