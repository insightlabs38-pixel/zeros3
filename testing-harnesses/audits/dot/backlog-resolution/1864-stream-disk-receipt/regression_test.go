package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeDiskReceiptStream1864(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Exact small/threshold paths, optional fields and encoding escapes.
	for _, n := range []int{0, 1, 1023, 1024} {
		r := &diskReceipt{Format: 1, Volume: "vol\"<&", Generation: 7, Commitment: "sum", Size: 1 << 30, New: n == 0}
		if n == 0 {
			r.File = &diskStamp{Ino: 5, Size: r.Size, Mtime: 7, Ctime: 9}
		}
		for i := range n {
			r.Edits = append(r.Edits, diskEdit{VolumeRange: VolumeRange{Off: int64(i) * 4096, Len: 4096}, At: int64(i%3) * 4096})
		}
		dir := t.TempDir()
		a, b := filepath.Join(dir, "stock"), filepath.Join(dir, "new")
		ok(r.stockWrite1864(a))
		ok(r.write(b))
		x, e := os.ReadFile(a)
		ok(e)
		y, e := os.ReadFile(b)
		ok(e)
		if !bytes.Equal(x, y) {
			t.Fatal("schema bytes", n)
		}
		got, e := readDiskReceipt(b)
		ok(e)
		if !reflect.DeepEqual(r, got) {
			t.Fatal("receipt roundtrip", n)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	for _, n := range []int{4096, 16384, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			v, e := s.VolumeCreate(int64(n)*8192, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			out := filepath.Join(t.TempDir(), "disk.raw")
			run := func(g uint64) (DiskCheckoutResult, error) {
				source := &volStoreSource{treeStore: treeStore{s: s}}
				defer source.close()
				return checkoutDisk(t.Context(), DiskCheckout{Volume: v.Volume, Gen: g, Out: out, Source: source})
			}
			_, e = run(v.Gen)
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			for i := range n {
				p := src[(i%16)*4096 : (i%16+1)*4096]
				_, e = w.WriteAt(p, int64(i)*8192)
				ok(e)
			}
			next, e := w.Commit()
			ok(e)
			ok(w.Close())
			stop := errors.New("native announced reference boundary")
			diskTestHook = func(pt string) error {
				if pt == "announced" {
					return stop
				}
				return nil
			}
			_, e = run(next.Gen)
			diskTestHook = nil
			if !errors.Is(e, stop) {
				t.Fatal("native pending receipt", e)
			}
			path := filepath.Join(filepath.Dir(out), "."+filepath.Base(out)+".zeros3")
			r, e := readDiskReceipt(path)
			ok(e)
			if r.File != nil || len(r.Edits) < n {
				t.Fatal("native edit vector", len(r.Edits), n)
			}
			actual, e := os.ReadFile(path)
			ok(e)
			var b bytes.Buffer
			ok(streamDiskReceipt(&b, r))
			if !bytes.Equal(b.Bytes(), actual) {
				t.Fatal("stream differs from actual native receipt")
			}
			for trial := range 3 {
				for arm := range 2 {
					stock := (trial+arm)%2 == 0
					p := filepath.Join(filepath.Dir(out), "receipt-cost")
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					if stock {
						ok(r.stockWrite1864(p))
					} else {
						ok(r.write(p))
					}
					ns := time.Since(st).Nanoseconds()
					runtime.ReadMemStats(&z)
					q, e := os.ReadFile(p)
					ok(e)
					if !bytes.Equal(q, actual) {
						t.Fatal("durable bytes unequal")
					}
					got, e := readDiskReceipt(p)
					ok(e)
					if !reflect.DeepEqual(got, r) {
						t.Fatal("native parse differs")
					}
					t.Logf("native_extents=%d receipt_edits=%d receipt_bytes=%d stock=%t trial=%d wall_ns=%d alloc=%d", n, len(r.Edits), len(actual), stock, trial, ns, z.TotalAlloc-a.TotalAlloc)
				}
			}
			// On the smallest actual fixture resume native checkout and verify both
			// every data block and every zero range without retaining the whole disk.
			if n == 4096 {
				_, e = run(next.Gen)
				ok(e)
				f, e := os.Open(out)
				ok(e)
				buf := make([]byte, 8192)
				zero := make([]byte, 4096)
				for i := range n {
					_, e = f.ReadAt(buf, int64(i)*8192)
					ok(e)
					if !bytes.Equal(buf[:4096], src[(i%16)*4096:(i%16+1)*4096]) || !bytes.Equal(buf[4096:], zero) {
						t.Fatal("native resumed range", i)
					}
				}
				ok(f.Close())
			}
			verify, e := s.Verify(true)
			ok(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
		})
	}
}
