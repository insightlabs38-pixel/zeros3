package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBacklogTreeMemo1617(t *testing.T) {
	src, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{1024, 128 << 10} {
		host := filepath.Join(t.TempDir(), "file")
		a, b := src[:n], src[n:2*n]
		stamp := time.Unix(1700000000, 123456000)
		if e = os.WriteFile(host, a, 0644); e != nil {
			t.Fatal(e)
		}
		if e = os.Chtimes(host, stamp, stamp); e != nil {
			t.Fatal(e)
		}
		fi, e := os.Lstat(host)
		if e != nil {
			t.Fatal(e)
		}
		d := &treeSend{ctx: context.Background(), memo: map[string]*treeWork{}, known: map[[32]byte]bool{}, places: map[[32]byte]treePlace{}}
		read := func(fi os.FileInfo) *treeWork {
			w := &treeWork{host: host, fi: fi, op: ftAttrOp("file", ftHostAttr(fi))}
			w.op.Op = "put"
			if e := d.content(w); e != nil {
				t.Fatal(e)
			}
			return w
		}
		first := read(fi)
		if first.changing || first.read != int64(n) {
			t.Fatal("stable initial", first.read)
		}
		// Ensure ctime is distinguishable without changing mtime or inode.
		time.Sleep(2 * time.Millisecond)
		if e = os.WriteFile(host, b, 0644); e != nil {
			t.Fatal(e)
		}
		if e = os.Chtimes(host, stamp, stamp); e != nil {
			t.Fatal(e)
		}
		now, e := os.Lstat(host)
		if e != nil {
			t.Fatal(e)
		}
		if !os.SameFile(fi, now) || fi.Size() != now.Size() || !fi.ModTime().Equal(now.ModTime()) || fi.Sys().(*syscall.Stat_t).Ctim == now.Sys().(*syscall.Stat_t).Ctim {
			t.Fatal("fixture same inode/size/mtime but new ctime")
		}
		second := read(now)
		if second.changing || second.read != int64(n) {
			t.Fatal("stale retry memo reused", n, second.read)
		}
		third := read(now)
		if third.read != 0 || third.changing {
			t.Fatal("stable retry no longer reused", n, third.read)
		}
		check := func(w *treeWork, want []byte) {
			if n == 1024 {
				if !bytes.Equal(w.op.Data, want) {
					t.Fatal("inline memo stale")
				}
				return
			}
			at := int64(0)
			for _, p := range w.pieces {
				part := want[at : at+p.Length]
				at += p.Length
				if p.SHA256 == "" {
					if !volIsZero(part) {
						t.Fatal("nonzero hole")
					}
					continue
				}
				h := sha256.Sum256(part)
				if p.SHA256 != hex.EncodeToString(h[:]) {
					t.Fatal("chunked memo stale")
				}
			}
			if at != int64(len(want)) {
				t.Fatal("piece coverage")
			}
		}
		check(first, a)
		check(second, b)
		check(third, b)
		t.Logf("tree1617 bytes=%d changed ctime forced exact reread=%d stable retry reread=%d", n, second.read, third.read)
	}
}
