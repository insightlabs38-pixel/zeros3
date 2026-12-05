//go:build linux

package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func lr29Bytes(t *testing.T, dir string) (logical, allocated int64) {
	t.Helper()
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		s, e := os.Stat(path)
		if e != nil {
			return e
		}
		logical += s.Size()
		allocated += s.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}

// Actual native record creation in a fresh ext4 store, normal exact proof and
// economic budget. The delta is construction I/O footprint, not post-GC space.
func TestLR29StorePrices(t *testing.T) {
	for _, name := range []string{"lua", "nginx", "zstd-src-fragment"} {
		raw := lr29Load(t, name+".tar.zst")
		for _, explicit := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "/model", true: "/explicit"}[explicit], func(t *testing.T) {
				l := newAuthLab(t)
				key := name + ".tar.zst"
				l.put(key, raw)
				a, b := lr29Bytes(t, l.dir)
				root, components, e := l.s.repConstructOpt(l.man(key), bytes.NewReader(raw), nil, 0, true, nil, nil, explicit)
				c, d := lr29Bytes(t, l.dir)
				if e != nil {
					if !errors.Is(e, errRepUnsupported) {
						t.Fatal(e)
					}
					t.Logf("LR29STORE %s explicit=%t status=unsupported logicalDelta=%d allocatedDelta=%d reason=%v", name, explicit, c-a, d-b, e)
					return
				}
				sk, ok := seekOf(t, l.s, root).(*zsSeek)
				if !ok {
					t.Fatal("native seek not admitted")
				}
				for _, i := range []int{len(sk.segs) / 4, 3 * len(sk.segs) / 4} {
					off := sk.segs[i].off
					n := min(int64(4096), int64(len(raw))-off)
					got, e := seekRead(t, l.s, root, off, n)
					if e != nil || !bytes.Equal(raw[off:off+n], got) {
						t.Fatalf("native read: %v", e)
					}
				}
				var whole bytes.Buffer
				src := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: src, Limits: repProdLimits}
				n, _, e := env.reconstruct(root.Rep, io.Writer(&whole))
				src.close()
				if e != nil || n != int64(len(raw)) || !bytes.Equal(whole.Bytes(), raw) {
					t.Fatalf("production whole proof: %v", e)
				}
				t.Logf("LR29STORE %s explicit=%t status=admitted logicalDelta=%d allocatedDelta=%d components=%d", name, explicit, c-a, d-b, components)
			})
		}
	}
}
