package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA367NativeReuseProofs(t *testing.T) {
	defer func() { ma367Mode = 0 }()
	bodies := make(map[string][]byte, 12)
	for i := 0; i < 12; i++ {
		bodies[fmt.Sprintf("body-%03d", i)] = b5Text(uint64(367+i), 1<<20)
	}
	src, snap := bundleFixture(t, bodies)
	path, ex := bundleExportT(t, src, snap, true)
	for _, kind := range []string{"packed", "loose"} {
		dst := t.TempDir()
		if kind == "loose" {
			s, e := OpenStore(dst)
			if e != nil {
				t.Fatal(e)
			}
			in, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			_, e = readBundle(in, bundleSink{chunk: func(sum [32]byte, data []byte) error {
				if err := s.casRepairPublish(sum, data); err != nil {
					return err
				}
				_, err := os.Stat(s.chunkPath(sum))
				return err
			}})
			in.Close()
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		}
		ma367Mode = 0
		bundleImportT(t, dst, path)
		if kind == "packed" {
			opt := defaultCompactOptions()
			opt.MinBytes, opt.TargetBytes, opt.PackSmall, opt.BlockLog = 1, 4<<20, true, 14
			if _, err := compactStore(dst, opt); err != nil {
				t.Fatal(err)
			}
		}
		tree := bundleTreeHash(t, dst)
		s, e := OpenStore(dst)
		if e != nil {
			t.Fatal(e)
		}
		nPack := len(s.packSnap().packs)
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if kind == "packed" && nPack == 0 {
			t.Fatal("no packed destination records")
		}
		for i, mode := range []int{0, 4, 3, 2, 1, 3, 1, 0, 4, 2, 2, 0, 1, 3, 4} {
			ma367Mode = mode
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			cpu := ma367CPU(t)
			at := time.Now()
			res, e := importBundleFile(dst, path)
			wall := time.Since(at)
			cpu = ma367CPU(t) - cpu
			runtime.ReadMemStats(&after)
			if e != nil || !res.SnapshotReused || res.ChunksReused != ex.UniqueChunks || res.ChunksImported != 0 || res.ChunksRepaired != 0 {
				t.Fatal(kind, mode, e, res)
			}
			if bundleTreeHash(t, dst) != tree {
				t.Fatal("reimport modified durable content")
			}
			t.Logf("kind %s round %d mode %d elapsed_us %d cpu_us %d allocated_B %d packs %d verified_chunks %d", kind, i, mode, wall.Microseconds(), cpu/1000, after.TotalAlloc-before.TotalAlloc, nPack, res.ChunksReused)
		}
	}
}
func TestMA367ProofRepair(t *testing.T) {
	defer func() { ma367Mode = 0 }()
	for _, mode := range []int{1, 2, 3, 4} {
		ma367Mode = mode
		t.Run(fmt.Sprint(mode), TestBundle_CorruptExistingChunkIsRepairedFromVerifiedPayload)
	}
}

func ma367CPU(t *testing.T) int64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	return usage.Utime.Nano() + usage.Stime.Nano()
}
