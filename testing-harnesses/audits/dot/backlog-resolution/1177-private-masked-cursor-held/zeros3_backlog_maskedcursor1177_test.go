package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type maskedReceipt1177 struct {
	r            io.ReaderAt
	h            hash.Hash
	calls, bytes int64
}

func (m *maskedReceipt1177) ReadAt(b []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(b, off)
	var rec [24]byte
	binary.LittleEndian.PutUint64(rec[:8], uint64(off))
	binary.LittleEndian.PutUint64(rec[8:16], uint64(len(b)))
	binary.LittleEndian.PutUint64(rec[16:24], uint64(n))
	m.h.Write(rec[:])
	m.calls++
	m.bytes += int64(n)
	if e == nil {
		m.h.Write([]byte{0})
	} else {
		m.h.Write([]byte(e.Error()))
	}
	return n, e
}
func maskCPU1177() int64 {
	var x syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
	return x.Utime.Nano() + x.Stime.Nano()
}
func TestBacklogMaskedCursor1177Direct(t *testing.T) {
	raw := make([]byte, 16384)
	for i := range raw {
		raw[i] = byte(i*19 + i/32)
	}
	patches := []repIXPatch{{Off: 9, Bytes: [5]byte{9, 8, 7, 6, 5}, Len: 5}, {Off: 1021, Bytes: [5]byte{1, 2, 3, 4, 5}, Len: 5}, {Off: 1027, Bytes: [5]byte{2, 3}, Len: 2}, {Off: 7000, Bytes: [5]byte{3, 4, 5}, Len: 3}}
	exc := []repIXSpan{{Off: 0, Len: 3}, {Off: 1024, Len: 2}, {Off: 4096, Len: 100}}
	v, e := repIXNewWindowView(bytes.NewReader(raw), int64(len(raw)), exc, patches)
	if e != nil {
		t.Fatal(e)
	}
	c := &repIXHashCursor{v: v}
	off := int64(0)
	for i := 0; i < 4000; i++ {
		if i%31 == 0 {
			off = int64((i * 173) % 16000)
		}
		if i%73 == 0 {
			off = -1
		}
		n := 1 + i%127
		a, b := make([]byte, n), make([]byte, n)
		na, ea := v.ReadAt(a, off)
		nb, eb := c.ReadAt(b, off)
		if na != nb || (ea == nil) != (eb == nil) || fmt.Sprint(ea) != fmt.Sprint(eb) || !bytes.Equal(a, b) {
			t.Fatal("exact cursor window parity", i, off, n, na, nb, ea, eb)
		}
		if off >= 0 {
			off += int64(na)
		} else {
			off = 0
		}
	}
}
func TestBacklogMaskedCursor1177Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1177_ROOT")
	for _, name := range []string{"kiss-228.dex", "kiss-229.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, "dex111-corpus", name)
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("fixture %s %d %x", name, len(raw), sha256.Sum256(raw))
			var meta []byte
			var comps [][]byte
			run := func(receipt bool, rot int) (digest []byte, calls, read int64) {

				f, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				var reader io.ReaderAt = f
				var rr *maskedReceipt1177
				if receipt {
					rr = &maskedReceipt1177{r: f, h: sha256.New()}
					reader = rr
				}
				p, e := repDXParse(reader, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
				if e != nil {
					t.Fatal(e)
				}
				scratch := t.TempDir()
				var c [][]byte
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at, cpu := time.Now(), maskCPU1177()
				var refCPU, hashCPU int64
				var refWall, hashWall time.Duration
				rep, e := repDXEncodeAt(p, reader, repDXStreamConfig{Auto: 12, TempDir: scratch, Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(p []byte) error { c = append(c, bytes.Clone(p)); return nil }, Observe: func(stage string) {
					if stage == "references" {
						refCPU = maskCPU1177()
						refWall = time.Since(at)
					}
					if stage == "hashes" {
						hashCPU = maskCPU1177() - refCPU
						hashWall = time.Since(at) - refWall
					}
				}})
				elapsed, used := time.Since(at), maskCPU1177()-cpu
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatal(e)
				}
				if meta == nil {
					meta = bytes.Clone(rep.Meta)
					comps = c
				} else {
					if !bytes.Equal(meta, rep.Meta) || len(c) != len(comps) {
						t.Fatal("native geometry")
					}
					for i := range c {
						if !bytes.Equal(c[i], comps[i]) {
							t.Fatal("canonical component", i)
						}
					}
				}
				got, e := repDXDecode(rep.Meta, c)
				if e != nil || !bytes.Equal(got, raw) {
					t.Fatal("original native output", e)
				}
				if receipt {
					h := sha256.New()
					var ln [8]byte
					binary.LittleEndian.PutUint64(ln[:], uint64(len(rep.Meta)))
					h.Write(ln[:])
					h.Write(rep.Meta)
					for _, x := range c {
						binary.LittleEndian.PutUint64(ln[:], uint64(len(x)))
						h.Write(ln[:])
						h.Write(x)
					}
					t.Logf("masked1177 native_receipt name=%s canonical=%x source_calls=%d source_bytes=%d source_order=%x", name, h.Sum(nil), rr.calls, rr.bytes, rr.h.Sum(nil))
					return rr.h.Sum(nil), rr.calls, rr.bytes
				}
				t.Logf("masked1177 name=%s variant=%s rot=%d cpu=%d wall=%d hash_cpu=%d hash_wall=%d alloc=%d", name, os.Getenv("ZEROS3_BACKLOG_1177_VARIANT"), rot, used, elapsed.Nanoseconds(), hashCPU, hashWall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				return nil, 0, 0
			}
			run(true, 0)
			if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") == "1" {
				return
			}
			for rot := range 3 {
				run(false, rot)
			}

		})
	}
}
