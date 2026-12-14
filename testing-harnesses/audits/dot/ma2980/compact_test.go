package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2980NativeInventory(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df92-inventory-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	defer ma2978FastPaths.Store(false)
	var fsType syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fsType))
	if uint64(fsType.Bavail)*uint64(fsType.Bsize) < 1700<<20 {
		t.Fatal("112k holdout requires at least 1,700 MiB free")
	}
	if fsType.Type != 0xef53 {
		t.Fatal("requires native ext4")
	}
	const n = 112000
	digests := make([][32]byte, n)
	pathStore := &Store{root: root}
	for i := range digests {
		body := []byte(fmt.Sprintf("df92-loose-fragment-%08d", i))
		digests[i] = sha256.Sum256(body)
		p := pathStore.chunkPath(digests[i])
		mustOK(t, os.MkdirAll(filepath.Dir(p), 0755))
		mustOK(t, os.WriteFile(p, body, 0644))
	}
	t0 := time.Now()
	type observed struct {
		dirs  int
		paths []string
	}
	for _, lane := range []string{"quiet", "reclaim"} {
		t.Run(lane, func(t *testing.T) {
			tbl := newDigestTable(n)
			for i, d := range digests {
				if lane != "quiet" && i%8 == 0 {
					continue
				}
				tbl.add(d, 24)
			}
			live := &liveSet{chunks: tbl, manifests: newDigestTable(0)}
			var ref [9]observed
			for pair := 0; pair < 6; pair++ {
				for order := 0; order < 3; order++ {
					mode := (pair + order) % 3
					ma2978FastPaths.Store(mode == 1)
					store := &Store{root: root}
					runtime.GC()
					var base, post runtime.MemStats
					runtime.ReadMemStats(&base)
					fullC, fullW := time.Duration(0), time.Duration(0)
					for pass := 0; pass < 9; pass++ {
						var rep MaintReport
						var names []string
						old := func(fi fs.FileInfo) bool { return fi.ModTime().Before(t0) }
						add := func(f doomedFile) bool { names = append(names, f.path); return true }
						w, c := time.Now(), df72CPU()
						e := store.looseDead(pass != 0, live, old, add, &rep)
						wall, cpu := time.Since(w), df72CPU()-c
						mustOK(t, e)
						if pass == 0 {
							fullC, fullW = cpu, wall
							if rep.InventoryMode != "full" || store.linv.count() != n {
								t.Fatalf("bad full capture %+v count %d", rep, store.linv.count())
							}
							runtime.GC()
							runtime.ReadMemStats(&post)
						} else if rep.InventoryMode != "delta" {
							t.Fatalf("unexpected scheduled mode %q", rep.InventoryMode)
						}
						want := 0
						if lane == "reclaim" {
							want = n / 8
						}
						if len(names) != want {
							t.Fatalf("candidate count %s %d, want %d", lane, len(names), want)
						}
						got := observed{rep.InventoryDirs, names}
						if pair == 0 && order == 0 {
							ref[pass] = got
						} else if !reflect.DeepEqual(got, ref[pass]) {
							t.Fatalf("rotation/candidate order changed %s arm %d pass %d: dirs %d/%d", lane, mode, pass, got.dirs, ref[pass].dirs)
						}
						if pass > 0 {
							t.Logf("MA2980 lane=%s pair=%d arm=%d pass=%d cpu=%d wall=%d dirs=%d", lane, pair, mode, pass, cpu.Nanoseconds(), wall.Nanoseconds(), rep.InventoryDirs)
						}
					}
					t.Logf("MA2980 heap lane=%s pair=%d arm=%d delta=%d fullcpu=%d fullwall=%d", lane, pair, mode, int64(post.HeapAlloc)-int64(base.HeapAlloc), fullC.Nanoseconds(), fullW.Nanoseconds())
					runtime.KeepAlive(store)
				}
			}
		})
	}
	t.Log("MA2980 complete exact=324")
}

func TestMA2980CandidateOracle(t *testing.T) {
	ma2978FastPaths.Store(true)
	defer ma2978FastPaths.Store(false)
	t.Run("scheduled_explicit_restart", TestDF92LooseInventoryMatchesWalk)
	t.Run("concurrent", TestDF92LooseInventoryConcurrentPublish)
}
