package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type readOwner1182 struct {
	*bytes.Reader
	h        hash.Hash
	calls, n int64
}

func (r *readOwner1182) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.Reader.ReadAt(b, off)
	r.calls++
	r.n += int64(n)
	var row [24]byte
	binary.LittleEndian.PutUint64(row[:], uint64(off))
	binary.LittleEndian.PutUint64(row[8:], uint64(len(b)))
	binary.LittleEndian.PutUint64(row[16:], uint64(n))
	r.h.Write(row[:])
	return n, e
}
func ownerCPU1182() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func ownerEqual1182(a, b *repCLCtx) bool {
	return slices.Equal(a.fieldOwner, b.fieldOwner) && slices.Equal(a.methodOwner, b.methodOwner) && slices.Equal(a.paramOwner, b.paramOwner) && slices.Equal(a.nestedOf, b.nestedOf)
}
func TestBacklogCLROwners1182(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1182_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.dll"))
	if e != nil || len(files) != 5 {
		t.Fatal("five actual assemblies", e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("input1182 file=%s sha=%x typedef=%d methods=%d fields=%d params=%d", filepath.Base(p), sha256.Sum256(raw), f.Rows(repCLTTypeDef), f.Rows(repCLTMethodDef), f.Rows(repCLTField), f.Rows(repCLTParam))
			for _, mode := range []string{"source", "memory"} {
				var oracle *repCLCtx
				var oracleCalls, oracleBytes int64
				var oracleRead []byte
				for rot := 0; rot < 12; rot++ {
					for j := 0; j < 2; j++ {
						arm := (rot + j) % 2
						r := &readOwner1182{Reader: bytes.NewReader(raw), h: sha256.New()}
						c := &repCLCtx{F: f, D: raw}
						if mode == "source" {
							c.source = &repCLclrSource{r: r, size: int64(len(raw)), lo: -1}
						}
						// Exact ordered physical receipt and owner rows in unamplified native control.
						if arm == 0 {
							e = buildOwnersStock1182(c)
						} else {
							e = c.BuildOwners()
						}
						if e != nil || c.err != nil {
							t.Fatal(e, c.err)
						}
						if oracle == nil {
							oracle = c
							oracleCalls, oracleBytes, oracleRead = r.calls, r.n, r.h.Sum(nil)
						}
						if !ownerEqual1182(c, oracle) || oracleCalls != r.calls || oracleBytes != r.n || !bytes.Equal(oracleRead, r.h.Sum(nil)) {
							t.Fatal("exact owners/physical source sequence")
						}
						// 80 independent owner constructions; physical instrumentation disabled in timing, normal ReaderAt retained.
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						cpu, at := ownerCPU1182(), time.Now()
						for k := 0; k < 80; k++ {
							c = &repCLCtx{F: f, D: raw}
							if mode == "source" {
								c.source = &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
							}
							if arm == 0 {
								e = buildOwnersStock1182(c)
							} else {
								e = c.BuildOwners()
							}
							if e != nil || c.err != nil {
								t.Fatal(e, c.err)
							}
						}
						elapsed, cp := time.Since(at), ownerCPU1182()-cpu
						runtime.ReadMemStats(&m1)
						if !ownerEqual1182(c, oracle) {
							t.Fatal("timed owner exact")
						}
						t.Logf("owners1182 file=%s mode=%s rot=%d arm=%d source_calls=%d source_bytes=%d source_sha=%x cpu_ns=%d wall_ns=%d alloc=%d", filepath.Base(p), mode, rot, arm, r.calls, r.n, r.h.Sum(nil), cp, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
					}
				}
			}
			for rot := 0; rot < 2; rot++ {
				r := &readOwner1182{Reader: bytes.NewReader(raw), h: sha256.New()}
				var out bytes.Buffer
				var lens []int
				cpu, at := ownerCPU1182(), time.Now()
				rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { lens = append(lens, len(b)); _, e := out.Write(b); return e }})
				elapsed, cp := time.Since(at), ownerCPU1182()-cpu
				if e != nil {
					t.Fatal(e)
				}
				offsets := []int{0}
				var geom []byte
				for _, n := range lens {
					offsets = append(offsets, offsets[len(offsets)-1]+n)
					geom = binary.AppendUvarint(geom, uint64(n))
				}
				back, e := repCLDecodeFrom(rep.Meta, len(lens), func(i int) ([]byte, error) { return out.Bytes()[offsets[i]:offsets[i+1]:offsets[i+1]], nil })
				if e != nil || !bytes.Equal(back, raw) {
					t.Fatal("exact native roundtrip", e)
				}
				t.Logf("full1182 file=%s rot=%d meta=%x stream=%x geom=%x original=%x calls=%d bytes=%d source_sha=%x cpu_ns=%d wall_ns=%d", filepath.Base(p), rot, sha256.Sum256(rep.Meta), sha256.Sum256(out.Bytes()), sha256.Sum256(geom), sha256.Sum256(back), r.calls, r.n, r.h.Sum(nil), cp, elapsed.Nanoseconds())
			}
		})
	}
}
func buildOwnersStock1182(c *repCLCtx) error {
	f := c.F
	spread := func(parent, list, child int) ([]uint32, error) {
		out := make([]uint32, f.Rows(child))
		np := f.Rows(parent)
		for p := uint32(1); p <= np; p++ {
			lo := c.col(parent, p, list)
			hi := uint32(f.Rows(child)) + 1
			if p < np {
				hi = c.col(parent, p+1, list)
			}
			if lo < 1 || hi < lo || hi > f.Rows(child)+1 {
				return nil, repCLunsup("%s list %d..%d of %d", repCLTableName(parent), lo, hi, f.Rows(child))
			}
			for x := lo; x < hi; x++ {
				out[x-1] = p
			}
		}
		return out, nil
	}
	var err error
	if c.fieldOwner, err = spread(repCLTTypeDef, 4, repCLTField); err != nil {
		return err
	}
	if c.methodOwner, err = spread(repCLTTypeDef, 5, repCLTMethodDef); err != nil {
		return err
	}
	if c.paramOwner, err = spread(repCLTMethodDef, 5, repCLTParam); err != nil {
		return err
	}
	c.nestedOf = make([]uint32, f.Rows(repCLTTypeDef))
	for r := uint32(1); r <= f.Rows(repCLTNestedClass); r++ {
		n, e := c.col(repCLTNestedClass, r, 0), c.col(repCLTNestedClass, r, 1)
		if n == 0 || n > f.Rows(repCLTTypeDef) || e == 0 || e > f.Rows(repCLTTypeDef) || c.nestedOf[n-1] != 0 {
			return repCLunsup("NestedClass row %d", r)
		}
		c.nestedOf[n-1] = e
	}
	return nil
}
