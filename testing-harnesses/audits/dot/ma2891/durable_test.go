package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMA2891NativeDurableSeal(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	ls, e := os.ReadDir(root)
	mustOK(t, e)
	dest, e := os.MkdirTemp(filepath.Join("..", "tmp"), "seal-append-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dest)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dest, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("requires ext4")
	}
	s := &Store{root: dest}
	mustOK(t, os.MkdirAll(s.agDir(), 0700))
	type sample struct {
		seq          uint64
		prefix, full []byte
	}
	var groups []sample
	for _, f := range ls {
		stem, ok := strings.CutSuffix(f.Name(), agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(stem, 16, 64)
		mustOK(t, e)
		path := filepath.Join(root, f.Name())
		g, e := agOpenGroup(path, seq)
		mustOK(t, e)
		mustOK(t, g.f.Close())
		if !g.sealed {
			continue
		}
		raw, e := os.ReadFile(path)
		mustOK(t, e)
		off := binary.LittleEndian.Uint64(raw[len(raw)-agTrailerLen:])
		groups = append(groups, sample{seq, raw[:off], raw})
	}
	if len(groups) < 2 {
		t.Fatal("missing genuinely sealed groups")
	}
	for pair := range 7 {
		for order := range 2 {
			candidate := (pair+order)%2 == 1
			ma2891Fused.Store(candidate)
			arm := "reserve"
			if candidate {
				arm = "fused"
			}
			var cp, wl, bb, mm int64
			for rep := range 3 {
				for _, v := range groups {
					path := s.agPath(v.seq)
					f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
					mustOK(t, e)
					_, e = f.Write(v.prefix)
					mustOK(t, e)
					mustOK(t, f.Sync())
					mustOK(t, f.Close())
					g, e := agOpenGroup(path, v.seq)
					mustOK(t, e)
					if g.sealed || g.end != int64(len(v.prefix)) {
						t.Fatal("not the genuine pre-seal prefix", rep)
					}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					e = s.agSeal(g)
					cpu, wall := df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&z)
					mustOK(t, e)
					cp += cpu.Nanoseconds()
					wl += wall.Nanoseconds()
					bb += int64(z.TotalAlloc - a.TotalAlloc)
					mm += int64(z.Mallocs - a.Mallocs)
					if !g.sealed || g.end != int64(len(v.full)) {
						t.Fatal("seal not committed")
					}
					mustOK(t, g.f.Close())
					got, e := os.ReadFile(path)
					mustOK(t, e)
					if !bytes.Equal(got, v.full) {
						t.Fatal("native synced group bytes changed", v.seq)
					}
					mustOK(t, os.Remove(path))
				}
			}
			t.Logf("MA2891 lane=ext4 pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", pair, arm, cp, wl, bb, mm)
		}
	}
	ma2891Fused.Store(false)
	t.Logf("MA2891 exact ext4 seal operations=%d", 7*2*3*len(groups))
}
