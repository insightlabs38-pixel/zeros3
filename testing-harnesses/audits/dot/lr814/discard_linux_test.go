package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func lr814Allocated(f *os.File) int64 {
	s, e := f.Stat()
	if e != nil {
		panic(e)
	}
	return s.Sys().(*syscall.Stat_t).Blocks * 512
}
func TestLR814AuthorityDiscardBound(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	fsdir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "discard-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(fsdir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(fsdir, &fs))
	if fs.Type != 0xef53 || fs.Bsize != 4096 {
		t.Fatalf("requires ext4 4 KiB workspace, got %x/%d", fs.Type, fs.Bsize)
	}
	ls, e := os.ReadDir(root)
	mustOK(t, e)
	groups := 0
	for _, f := range ls {
		id, good := strings.CutSuffix(f.Name(), agSuffix)
		if !good || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(id, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, f.Name()), seq)
		mustOK(t, e)
		if !g.sealed {
			mustOK(t, g.f.Close())
			continue
		}
		groups++
		var trailer [agTrailerLen]byte
		_, e = g.f.ReadAt(trailer[:], g.size-agTrailerLen)
		mustOK(t, e)
		stop := int64(binary.LittleEndian.Uint64(trailer[:]))
		for _, shape := range []string{"scatter", "cluster"} {
			for _, dead := range []int{25, 50, 90} {
				const page int64 = 4096
				keepPage := make([]bool, (g.size+page-1)/page)
				protect := func(lo, hi int64) {
					for j := lo / page; j*page < hi; j++ {
						keepPage[j] = true
					}
				}
				protect(0, agHeaderLen)
				protect(stop, g.size)
				keep := func(i int, x agEnt) bool {
					if shape == "cluster" {
						return i >= len(g.ents)*dead/100
					}
					return int(binary.LittleEndian.Uint32(x.sha[:4])%100) >= dead
				}
				live := 0
				for i, x := range g.ents {
					if keep(i, x) {
						protect(x.loc.off, x.loc.off+x.loc.n)
						live++
					}
				}
				f, e := os.CreateTemp(fsdir, "not-a-native-group.")
				mustOK(t, e)
				n, e := io.Copy(f, io.NewSectionReader(g.f, 0, g.size))
				mustOK(t, e)
				if n != g.size {
					t.Fatal("short shadow copy")
				}
				_, e = f.WriteAt([]byte("LR814LAB"), 0)
				mustOK(t, e)
				mustOK(t, f.Sync())
				before := lr814Allocated(f)
				holes := 0
				for i := range keepPage {
					if keepPage[i] {
						continue
					}
					off := int64(i) * page
					_, _, errno := syscall.Syscall6(syscall.SYS_FALLOCATE, f.Fd(), 3, uintptr(off), uintptr(page), 0, 0)
					if errno != 0 {
						t.Fatalf("private ext4 shadow hole unsupported: %v", errno)
					}
					holes++
				}
				mustOK(t, f.Sync())
				after := lr814Allocated(f)
				for i, x := range g.ents {
					if !keep(i, x) {
						continue
					}
					a, b := make([]byte, x.loc.n), make([]byte, x.loc.n)
					_, e = f.ReadAt(a, x.loc.off)
					mustOK(t, e)
					_, e = g.f.ReadAt(b, x.loc.off)
					mustOK(t, e)
					if !bytes.Equal(a, b) {
						t.Fatal("a live frame changed", seq, i)
					}
				}
				if after > before || before-after > int64(holes)*page {
					t.Fatal("unexpected allocation delta", before, after, holes)
				}
				t.Logf("LR814 seq=%d shape=%s dead=%d live=%d entries=%d before=%d after=%d pages=%d released=%d", seq, shape, dead, live, len(g.ents), before, after, holes, before-after)
				name := f.Name()
				mustOK(t, f.Close())
				mustOK(t, os.Remove(name))
			}
		}
		mustOK(t, g.f.Close())
	}
	if groups < 2 {
		t.Fatal("requires multiple native sealed groups")
	}
	t.Logf("LR814 exact ext4 shadow survivor groups=%d", groups)
}
