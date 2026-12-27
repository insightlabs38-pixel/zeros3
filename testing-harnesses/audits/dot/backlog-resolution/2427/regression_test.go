package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"math/rand"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeVolumeChecksum2427(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("owner source")
	}
	tab := crc32.MakeTable(crc32.Castagnoli)
	sh := newShift2410(crc32.Castagnoli)
	var zeros [63]uint32
	zeros[0] = crc32.Checksum([]byte{0}, tab)
	for i := 1; i < len(zeros); i++ {
		zeros[i] = sh.join(zeros[i-1], zeros[i-1], 1<<uint(i-1))
	}
	zero := func(n int64) uint32 {
		if n < 0 {
			t.Fatal("negative gap")
		}
		var v uint32
		for i := 0; n != 0; i++ {
			if n&1 != 0 {
				v = sh.join(v, zeros[i], 1<<uint(i))
			}
			n >>= 1
		}
		return v
	}
	for _, n := range []int{0, 1, 63, 4095, 4096, 65537, 1 << 20} {
		if zero(int64(n)) != crc32.Checksum(make([]byte, n), tab) {
			t.Fatal("exact zero direct", n)
		}
	}
	type identity struct {
		sum          [32]byte
		clen, off, n int64
	}
	for _, size := range []int64{64 << 20, 3 << 40} {
		s, e := OpenStore(t.TempDir())
		must(e)
		r, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
		must(e)
		addresses := []int64{8192, size / 8, size / 4, size / 2, size - 131072}
		var roots []*VolumeRoot
		for gen := range 8 {
			w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
			must(e)
			if gen == 0 {
				for i, at := range addresses {
					src := raw
					if i%2 != 0 {
						src = elf
					}
					n, e := w.WriteAt(src[i*65536:(i+1)*65536], at)
					must(e)
					if n != 65536 {
						t.Fatal("write")
					}
				}
			} else {
				i := gen % len(addresses)
				at := addresses[i] + 4096*int64(gen%7)
				if gen%3 == 0 {
					must(w.WriteZeroes(at, 4096))
				} else if gen%5 == 0 {
					must(w.Discard(at, 4096))
				} else {
					src := raw
					if gen%2 == 0 {
						src = elf
					}
					n, e := w.WriteAt(src[(gen+6)*4096:(gen+7)*4096], at)
					must(e)
					if n != 4096 {
						t.Fatal("edit")
					}
				}
			}
			r, e = w.Commit()
			must(e)
			must(w.Close())
			roots = append(roots, r)
		}
		cache := map[identity]uint32{}
		var allCold, allMiss, proofBytes, extentsCount int64
		for gen, r := range roots {
			rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			if rd.Root().commit != r.commit {
				t.Fatal("native root pinned")
			}
			calc := func(lo, n int64, shared map[identity]uint32) (crc uint32, readBytes, proof, extCount, allData int64) {
				ext, e := rd.extents(lo, n, func(x ftExt) ftExt { return x })
				must(e)
				at := lo
				for _, x := range ext {
					if x.flags != ftChunk || x.start() < at || x.end > lo+n || x.n <= 0 {
						t.Fatal("exact extent boundaries")
					}
					gap := x.start() - at
					crc = sh.join(crc, zero(gap), gap)
					key := identity{x.sum, x.clen, x.off, x.n}
					allData += x.n
					extCount++
					v, ok := shared[key]
					if !ok {
						p := make([]byte, x.n)
						k, e := rd.ReadAt(p, x.start())
						must(e)
						if int64(k) != x.n {
							t.Fatal("native read")
						}
						body, e := s.casRead(x.sum)
						must(e)
						if int64(len(body)) != x.clen || sha256.Sum256(body) != x.sum || !bytes.Equal(p, body[x.off:x.off+x.n]) {
							t.Fatal("extent original proof")
						}
						proof += int64(len(body))
						v = crc32.Checksum(p, tab)
						shared[key] = v
						readBytes += x.n
					}
					crc = sh.join(crc, v, x.n)
					at = x.end
				}
				gap := lo + n - at
				crc = sh.join(crc, zero(gap), gap)
				return
			}
			start := time.Now()
			got, miss, proof, exts, all := calc(0, size, cache)
			native, e := rd.VolumeCRC32C(context.Background(), 0, size)
			must(e)
			var allocatedRead int64
			must(rd.Extents(func(e VolumeExtent) error {
				if !e.Zero {
					allocatedRead += min(size, e.Off+e.Len) - e.Off
				}
				return nil
			}))
			if native.CRC32C != fmt.Sprintf("%08x", got) || native.DataBytes != allocatedRead || allocatedRead < all || native.Commitment != fmt.Sprintf("%x", r.commit) {
				t.Fatal("native sparse checksum", native, got, all)
			}
			for _, q := range [][2]int64{{0, 1}, {0, 0}, {size, 0}, {8191, 16385}, {size/2 - 17, 8199}, {size - 8193, 8193}} {
				got, e := rd.VolumeCRC32C(context.Background(), q[0], q[1])
				must(e)
				p := make([]byte, q[1])
				if len(p) > 0 {
					n, e := rd.ReadAt(p, q[0])
					must(e)
					if n != len(p) {
						t.Fatal("range")
					}
				}
				if got.CRC32C != fmt.Sprintf("%08x", crc32.Checksum(p, tab)) {
					t.Fatal("actual range CRC", q, got)
				}
			}
			for _, q := range [][2]int64{{-1, 0}, {size + 1, 0}, {size, 1}, {0, -1}} {
				if _, e := rd.VolumeCRC32C(context.Background(), q[0], q[1]); e == nil {
					t.Fatal("invalid range", q)
				}
			}
			cx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, e := rd.VolumeCRC32C(cx, 0, size); e == nil {
				t.Fatal("cancellation")
			}
			if gen == 7 {
				must(s.volumeCommand("checksum", r.Volume, volArgs{gen: r.Gen, length: -1}))
				must(s.volumeCommand("checksum", r.Volume, volArgs{gen: r.Gen, off: size, length: 0}))
			}

			allCold += all
			allMiss += miss
			proofBytes += proof
			extentsCount += exts
			if size <= 64<<20 {
				direct := crc32.New(tab)
				buf := make([]byte, 1<<20)
				for at := int64(0); at < size; at += int64(len(buf)) {
					p := buf[:min(int64(len(buf)), size-at)]
					n, e := rd.ReadAt(p, at)
					must(e)
					if n != len(p) {
						t.Fatal("whole read")
					}
					direct.Write(p)
				}
				if direct.Sum32() != got {
					t.Fatal("actual complete native volume CRC", gen)
				}
			}
			// Independent source-only selected direct proof, including logical holes and partial exact extents.
			q := rand.New(rand.NewSource(2410 + int64(gen)))
			var checkBytes int64
			for _, width := range []int64{4096, 65536, 1 << 20} {
				for j := range 8 {
					at := q.Int63n(size - width + 1)
					if j < 5 {
						at = max(int64(0), addresses[j]-int64(j*173))
						at = min(at, size-width)
					}
					p := make([]byte, width)
					n, e := rd.ReadAt(p, at)
					must(e)
					if int64(n) != width {
						t.Fatal("range direct")
					}
					v, _, _, _, _ := calc(at, width, map[identity]uint32{})
					if v != crc32.Checksum(p, tab) {
						t.Fatal("exact selected native volume checksum", gen, at, width)
					}
					checkBytes += width
				}
			}
			t.Logf("logical_size=%d generation=%d root=%x extents=%d actual_data_bytes=%d newly_read=%d source_chunk_proof_bytes=%d retained_keys=%d full_crc=%08x direct_complete=%v independent_selected_bytes=%d wall=%s", size, gen, r.commit, exts, all, miss, proof, len(cache), got, size <= 64<<20, checkBytes, time.Since(start))
			must(rd.Close())
		}
		t.Logf("summary logical_size=%d versions=%d actual_native_extent_incidences=%d data_no_reuse=%d actual_new_extent_read=%d separate_native_chunk_proof=%d identities=%d minimum_identity_and_crc_bytes=%d", size, len(roots), extentsCount, allCold, allMiss, proofBytes, len(cache), len(cache)*(32+8*3+4))
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.Close())
	}
}
