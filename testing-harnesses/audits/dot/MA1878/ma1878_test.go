//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func ma1878Sum(t *testing.T, path string) [32]byte {
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	mustOK(t, e)
	return [32]byte(h.Sum(nil))
}
func ma1878CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA1878ParityResources(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("absent source fixture")
	}
	defer func() { ma1878Mode = 0 }()
	for _, shape := range []struct {
		label string
		size  int64
		count int
	}{
		{"tiny", 32 << 10, 1}, {"footer-cross", packParityBlock + 17, 4},
		{"middle", (2 << 20) + (512 << 10), 11}, {"two-stripe", 9 << 20, 37},
	} {
		t.Run(shape.label, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			b, e := s.newPackBuilder(tierHot, nil, shape.count)
			mustOK(t, e)
			remain := shape.size - int64(packHeaderSize+packFooterSize) - int64(shape.count)*s.newPackRecordBytes()
			for i := range shape.count {
				needed := min(int64(maxPackedChunkBytes), remain-int64(shape.count-1-i)*8)
				if needed < 8 {
					t.Fatal("invalid fixture size", shape, needed)
				}
				p := make([]byte, needed)
				off := (i * 79013) % (len(source) - len(p))
				copy(p, source[off:off+len(p)])
				binary.LittleEndian.PutUint64(p[:8], uint64(i))
				b.Add(sha256.Sum256(p), p)
				remain -= needed
			}
			if remain != 0 {
				t.Fatal("unexpected remainder")
			}
			stage, _, e := b.Finish()
			mustOK(t, e)
			defer os.Remove(stage)
			info, e := os.Stat(stage)
			mustOK(t, e)
			if info.Size() != shape.size {
				t.Fatal("wrong exact pack bytes", shape, info.Size())
			}
			want := ma1878Sum(t, stage)
			var parityDigest [32]byte
			seen := false
			for rep := range 3 {
				for step := range 4 {
					mode := (step + rep) % 4
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						dir := t.TempDir()
						parity := filepath.Join(dir, "sidecar")
						restored := filepath.Join(dir, "restored")
						ma1878Mode = mode
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c0 := ma1878CPU(t)
						made, e := makePackParity(stage, parity)
						mustOK(t, e)
						eCPU := ma1878CPU(t) - c0
						runtime.ReadMemStats(&z)
						eAlloc := z.TotalAlloc - a.TotalAlloc
						x := ma1878Sum(t, parity)
						if !seen {
							parityDigest = x
							seen = true
						} else if x != parityDigest {
							t.Fatal("sidecar bytes differed")
						}
						if made.PackID != fmt.Sprintf("%x", b.sum) || made.PackSHA256 != fmt.Sprintf("%x", want) || made.SidecarBytes != packParitySize(shape.size) {
							t.Fatal("sidecar receipt differed")
						}
						runtime.GC()
						runtime.ReadMemStats(&a)
						c0 = ma1878CPU(t)
						got, e := restorePackParity(stage, parity, restored)
						mustOK(t, e)
						rCPU := ma1878CPU(t) - c0
						runtime.ReadMemStats(&z)
						if got.PackID != made.PackID || got.PackSHA256 != made.PackSHA256 || got.RestoredBlocks != 0 || ma1878Sum(t, restored) != want {
							t.Fatal("restored native pack did not match")
						}
						t.Logf("MA1878 row shape=%s rep=%d mode=%d bytes=%d sidecar_bytes=%d encode_alloc=%d restore_alloc=%d encode_cpu_ns=%d restore_cpu_ns=%d sha=%x", shape.label, rep, mode, shape.size, made.SidecarBytes, eAlloc, z.TotalAlloc-a.TotalAlloc, eCPU, rCPU, x)
					})
				}
			}
		})
	}
}
