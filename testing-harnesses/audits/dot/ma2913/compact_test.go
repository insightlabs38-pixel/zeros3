package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2913NativeSealScratch(t *testing.T) {
	src := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "reload-seal-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	for _, cycles := range []int{1, 16} {
		lane := fmt.Sprint(cycles * 2)
		s, e := OpenStore(filepath.Join(root, lane))
		mustOK(t, e)
		func() {
			defer s.Close()
			mustOK(t, os.MkdirAll(s.agDir(), 0755))
			for i := range 2*cycles + 1 {
				from := i%2 + 1
				if i == 2*cycles {
					from = 3
				}
				a, e := os.Open(filepath.Join(src, fmt.Sprintf("%016x%s", from, agSuffix)))
				mustOK(t, e)
				b, e := os.Create(s.agPath(uint64(i + 1)))
				mustOK(t, e)
				_, e = io.Copy(b, a)
				mustOK(t, e)
				mustOK(t, a.Close())
				head := binary.LittleEndian.AppendUint64(nil, uint64(i+1))
				_, e = b.WriteAt(head, 8)
				mustOK(t, e)
				mustOK(t, b.Sync())
				mustOK(t, b.Close())
			}
			tree := hashTree(t, s.agDir())
			x := &s.auth.ag
			reload := func() error { x.mu.Lock(); defer x.mu.Unlock(); return s.agReloadLocked() }
			ma2913Mode.Store(0)
			mustOK(t, reload())
			win := maps.Clone(x.win)
			wide := maps.Clone(x.wide)
			old := make(map[[32]byte][]uint64, len(x.older))
			live := make(map[uint64]int64, len(x.groups))
			for k, q := range x.older {
				old[k] = append([]uint64(nil), q...)
			}
			for q, g := range x.groups {
				live[q] = g.live
			}
			if len(win)+len(wide) != 24000 || len(live) != 2*cycles+1 {
				t.Fatal("wrong native cohort size", len(win), len(wide), len(live))
			}
			tail := append([]agEnt(nil), x.groups[x.last].ents...)
			check := func() {
				if len(tail) == 0 || !reflect.DeepEqual(tail, x.groups[x.last].ents) || !maps.Equal(win, x.win) || !maps.Equal(wide, x.wide) || !reflect.DeepEqual(old, x.older) {
					t.Fatal("scratch changed index or active append tail", lane)
				}
				for q, w := range live {
					if x.groups[q] == nil || x.groups[q].live != w {
						t.Fatal("live accounting changed", lane, q)
					}
				}
			}
			for arm := range 4 {
				ma2913Mode.Store(uint32(arm))
				mustOK(t, reload())
				check()
			}
			for pair := range 7 {
				for order := range 4 {
					mode := (pair + order) % 4
					name := []string{"stock", "raw", "typed", "both"}[mode]
					ma2913Mode.Store(uint32(mode))
					n := 7
					if cycles > 1 {
						n = 2
					}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					for range n {
						mustOK(t, reload())
					}
					cpu, wall := df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&z)
					t.Logf("MA2913 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", lane, pair, name, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
			check()
			if hashTree(t, s.agDir()) != tree {
				t.Fatal("read-only group bytes changed", lane)
			}
			t.Logf("MA2913 exact lane=%s groups=%d keys=%d tail=%d tree=%s", lane, len(live), len(win)+len(wide), len(tail), tree)
		}()
	}
	ma2913Mode.Store(0)
}
