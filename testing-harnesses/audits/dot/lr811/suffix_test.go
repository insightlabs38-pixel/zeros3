package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func TestLR811Ext4SuffixLayout(t *testing.T) {
	if os.Getenv("MA2777_ARCHIVES") == "" {
		t.Skip("release corpus absent")
	}
	useLooseLayout(t, "native full-reopen comparison on immutable packs")
	roots, e := os.MkdirTemp(filepath.Join("..", "tmp"), "locator-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(roots)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(roots, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("ext4 fixture required, magic=%x", fs.Type)
	}
	t.Logf("LR811 filesystem magic=%x", fs.Type)
	s, e := OpenStore(roots)
	mustOK(t, e)
	storeID := s.formatSnapshot().StoreID
	mustOK(t, s.ensureFeature(packHeaderV2Feature))
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := tierPackDir(roots, tierHot)
	mustOK(t, os.MkdirAll(dir, 0755))
	const width = 64
	const packs = 4352
	const reuse = 256
	if locResidentRecords != 1<<20 {
		t.Fatal("requires the production resident-record threshold", locResidentRecords)
	}
	for i := range packs {
		b, e := s.newPackBuilder(tierHot, nil, reuse)
		mustOK(t, e)
		for j := 0; j < reuse; j++ {
			k := i*reuse + j
			var p [width]byte
			at := (k % ma2777ArchiveN) * width
			copy(p[:], raw[at:at+width])
			binary.LittleEndian.PutUint64(p[:8], uint64(k))
			h := sha256.Sum256(p[:])
			b.Add(h, p[:])

		}
		f, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != reuse || !rows[0].v2 {
			t.Fatal("wrong native pack mode")
		}
		mustOK(t, os.Rename(f, filepath.Join(dir, fmt.Sprintf("%x", b.sum)+packFileSuffix)))
	}
	mustOK(t, s.reloadPacks())
	stat := s.LocatorStats()
	if stat.RunRows != packs*reuse || stat.Runs < 2 {
		t.Fatal("store did not create native million-row coverage", stat)
	}
	t.Logf("LR811 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
	mustOK(t, s.Close())
	files, e := listPackInventory(roots, storeFormatVersionTiers-1)
	mustOK(t, e)
	if len(files) != packs {
		t.Fatal("wrong physical inventory", len(files))
	}

	seed := newLocRunSet(roots, storeID, false)
	defer seed.close()
	if len(seed.man.Runs) != stat.Runs {
		t.Fatal("wrong naturally persisted runs")
	}

	var measured, flat, rootsBytes int64
	for _, f := range files {
		v, e := os.Stat(f.path)
		mustOK(t, e)
		rootsBytes += v.Sys().(*syscall.Stat_t).Blocks * 512
	}
	for _, name := range seed.man.Runs {
		r, e := openLocRun(seed.dir, name, &locRunStats{})
		mustOK(t, e)
		if len(r.rows) != r.count*locRunRow {
			t.Fatal("requires native mapped rows")
		}
		w, e := os.CreateTemp(roots, "suffix-model-")
		mustOK(t, e)
		var lab [locRunHeader]byte
		copy(lab[:], "LR811LAB")
		b := bufio.NewWriterSize(w, 256<<10)
		_, e = b.Write(lab[:])
		mustOK(t, e)
		drop := int((r.nb + 16) / 8)
		width := locRunRow - drop
		reconstruction := func(dst *[locRunRow]byte, src []byte, bucket, i uint32) {
			x := (uint64(bucket)<<16 | uint64(r.fps[i])) << (64 - r.nb - 16)
			var p [8]byte
			binary.BigEndian.PutUint64(p[:], x)
			copy(dst[:drop], p[:drop])
			copy(dst[drop:], src[:width])
		}
		for bucket := uint32(0); bucket+1 < uint32(len(r.tbl)); bucket++ {
			for i := r.tbl[bucket]; i < r.tbl[bucket+1]; i++ {
				native := r.rows[int(i)*locRunRow:][:locRunRow]
				_, e = b.Write(native[drop:])
				mustOK(t, e)
			}
		}
		off := int64(locRunHeader) + int64(len(r.rows))
		n, e := io.Copy(b, io.NewSectionReader(r.f, off, r.bytes-off))
		mustOK(t, e)
		if n != r.bytes-off {
			t.Fatal("original metadata incomplete")
		}
		mustOK(t, b.Flush())
		mustOK(t, w.Sync())
		orig, e := r.f.Stat()
		mustOK(t, e)
		layout, e := w.Stat()
		mustOK(t, e)
		z0, z1 := orig.Sys().(*syscall.Stat_t).Blocks*512, layout.Sys().(*syscall.Stat_t).Blocks*512
		if layout.Size() != r.bytes-int64(drop)*int64(r.count) {
			t.Fatal("wrong model byte count")
		}
		flat += z0
		measured += z1
		mm, e := syscall.Mmap(int(w.Fd()), 0, int(layout.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
		mustOK(t, e)
		model := mm[locRunHeader:][:r.count*width]
		for bucket := uint32(0); bucket+1 < uint32(len(r.tbl)); bucket++ {
			for i := r.tbl[bucket]; i < r.tbl[bucket+1]; i++ {
				var got [locRunRow]byte
				reconstruction(&got, model[int(i)*width:], bucket, i)
				actual := r.rows[int(i)*locRunRow:][:locRunRow]
				if !bytes.Equal(actual, got[:]) {
					t.Fatal("native row bytes changed", name, i)
				}
			}
		}
		qs := make([]struct{ i, b uint32 }, 65536)
		for i := range qs {
			k := (i*8863 + 31) % r.count
			q := sort.Search(len(r.tbl)-1, func(b int) bool { return r.tbl[b+1] > uint32(k) })
			qs[i].i, qs[i].b = uint32(k), uint32(q)
		}
		t.Logf("LR811 storage nb=%d rows=%d skipped=%d canon=%d model=%d canon_alloc=%d model_alloc=%d", r.nb, r.count, drop, r.bytes, layout.Size(), z0, z1)
		for pair := range 7 {
			var exact [2]uint64
			for order := range 2 {
				arm := (pair + order) % 2
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, t0 := df72CPU(), time.Now()
				for range 4 {
					for _, q := range qs {
						var dst [locRunRow]byte
						if arm == 0 {
							copy(dst[:], r.rows[int(q.i)*locRunRow:][:locRunRow])
						} else {
							reconstruction(&dst, model[int(q.i)*width:], q.b, q.i)
						}
						var result locRec
						mustOK(t, getLocRunRow(dst[:], &result))
						exact[arm] += uint64(result.stored) + uint64(result.offLo)*17
					}
				}
				cpu, wall := df72CPU()-c, time.Since(t0)
				runtime.ReadMemStats(&z)
				t.Logf("LR811 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d exact=%d", r.count, pair, []string{"stock", "suffix"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, exact[arm])
			}
			if exact[0] != exact[1] {
				t.Fatal("decoded locRec point query differs")
			}
		}
		mustOK(t, syscall.Munmap(mm))
		mustOK(t, w.Close())
		mustOK(t, r.f.Close())
	}
	t.Logf("LR811 exact native rows=%d flat_alloc=%d model_alloc=%d packs_alloc=%d", stat.RunRows, flat, measured, rootsBytes)
}
