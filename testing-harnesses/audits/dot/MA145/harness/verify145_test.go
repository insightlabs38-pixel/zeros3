package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func compare145(t *testing.T, a, b error) {
	t.Helper()
	if (a == nil) != (b == nil) || a != nil && a.Error() != b.Error() {
		t.Fatalf("result differs: returning %v; discard %v", a, b)
	}
}
func TestMA145CheckLanes(t *testing.T) {
	for _, mode := range []string{"loose", "warm", "cold"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			tbl := newDigestTable(384)
			var keys [][32]byte
			for i := 0; i < 384; i++ {
				if mode == "loose" {
					v := bytes.Repeat([]byte{byte(i)}, 64<<10)
					binary.LittleEndian.PutUint64(v, uint64(i))
					k := sha256.Sum256(v)
					mustOK(t, s.casRepairPublish(k, v))
					keys = append(keys, k)
					tbl.put(k, int64(len(v)))
				} else if i%96 == 0 {
					d := tierWarm
					if mode == "cold" {
						d = tierCold
					}
					g := pack145(t, s, d, 100000*i, 96, 64<<10, nil)
					keys = append(keys, g...)
					for _, k := range g {
						tbl.put(k, 64<<10)
					}
				}
			}
			if len(keys) != 384 || tbl.len() != 384 {
				t.Fatal("wrong fixture cardinality", len(keys), tbl.len())
			}
			for i := 0; i < 6; i++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				errs := s.checkChunksParallel(tbl, true)
				elapsed := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				if len(errs) != 0 {
					t.Fatal("valid media rejected", errs[0])
				}
				fmt.Printf("MA145\tchunk-pass\t%s\t%d\t%d\t%d\t%d\n", mode, i, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed)
			}
		})
	}
}

func TestMA145DeepVerify(t *testing.T) {
	for _, mode := range []string{"small-loose", "many-packed"} {
		t.Run(mode, func(t *testing.T) {
			var s *Store
			var e error
			if mode == "many-packed" {
				dir, _ := df22Store(t, 12, 1200000)
				s, e = OpenStore(dir)
				mustOK(t, e)
			} else {
				t.Setenv("ZEROS3_DIRECT_PACK_MIB", "0")
				s, e = OpenStore(t.TempDir())
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				for i := 0; i < 48; i++ {
					data := bytes.Repeat([]byte{byte(i)}, 32<<10)
					binary.LittleEndian.PutUint64(data, uint64(i))
					_, e := s.PutObject("b", fmt.Sprint(i), data, "application/octet-stream", nil)
					mustOK(t, e)
				}
			}
			defer s.Close()
			var ref [32]byte
			for i := 0; i < 6; i++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				r, e := s.Verify(true)
				mustOK(t, e)
				elapsed := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				if !r.OK() {
					t.Fatal("verification of ordinary store failed", r.Issues)
				}
				j, e := json.Marshal(r)
				mustOK(t, e)
				digest := sha256.Sum256(j)
				if i == 0 {
					ref = digest
				} else if ref != digest {
					t.Fatal("report changed across identical passes")
				}
				fmt.Printf("VERIFY145\t%s\t%d\t%d\t%d\t%d\t%d\t%x\n", mode, i, r.ChunksChecked, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed, digest)
			}
		})
	}
}
func pack145(t *testing.T, s *Store, dest tier, first, n, width int, extra []byte) [][32]byte {
	t.Helper()
	b, e := s.newPackBuilder(dest, nil, n+1)
	mustOK(t, e)
	defer b.Abort()
	sums := make([][32]byte, 0, n+1)
	for i := 0; i < n; i++ {
		buf := make([]byte, width)
		for j := range buf {
			buf[j] = byte(((i*13 + first) + j*17) % 251)
		}
		binary.LittleEndian.PutUint64(buf, uint64(first+i))
		digest := sha256.Sum256(buf)
		b.Add(digest, buf)
		sums = append(sums, digest)
	}
	if extra != nil {
		digest := sha256.Sum256(extra)
		b.Add(digest, extra)
		sums = append(sums, digest)
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPack(dest, path, entries)
	mustOK(t, e)
	return sums
}
