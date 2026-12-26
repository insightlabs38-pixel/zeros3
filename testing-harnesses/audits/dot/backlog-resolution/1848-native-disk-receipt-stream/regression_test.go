package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func streamDiskReceipt1848(w io.Writer, r *diskReceipt) error {
	head := *r
	head.Edits = nil
	b, e := json.Marshal(&head)
	if e != nil {
		return e
	}
	h := sha256.New()
	bw := bufio.NewWriterSize(io.MultiWriter(w, h), 32<<10)
	put := func(p []byte) error { _, e := bw.Write(p); return e }
	if len(r.Edits) == 0 {
		if e = put(b); e != nil {
			return e
		}
	} else {
		if e = put(b[:len(b)-1]); e != nil {
			return e
		}
		if e = put([]byte(`,"edits":[`)); e != nil {
			return e
		}
		var scratch [128]byte
		for i, x := range r.Edits {
			b := scratch[:0]
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, `{"offset":`...)
			b = strconv.AppendInt(b, x.Off, 10)
			b = append(b, `,"length":`...)
			b = strconv.AppendInt(b, x.Len, 10)
			if x.At != 0 {
				b = append(b, `,"at":`...)
				b = strconv.AppendInt(b, x.At, 10)
			}
			b = append(b, '}')
			if e = put(b); e != nil {
				return e
			}
		}
		if e = put([]byte("]}")); e != nil {
			return e
		}
	}
	if e = bw.Flush(); e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "\n%x\n", h.Sum(nil))
	return e
}
func writeStreamDiskReceipt1848(path string, r *diskReceipt) (err error) {
	f, e := os.CreateTemp(filepath.Dir(path), "zs3-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer func() {
		f.Close()
		if err != nil {
			os.Remove(name)
		}
	}()
	if err = streamDiskReceipt1848(f, r); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}
func TestBacklogNativeDiskReceiptStream1848(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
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
			ok(streamDiskReceipt1848(&b, r))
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
						ok(r.write(p))
					} else {
						ok(writeStreamDiskReceipt1848(p, r))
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
