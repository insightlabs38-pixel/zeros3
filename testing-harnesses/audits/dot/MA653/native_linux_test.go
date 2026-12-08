package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA653NativeVerificationBuffers(t *testing.T) {
	useProductionLayout(t)
	opt, err := strconv.Atoi(os.Getenv("MA653_VARIANT"))
	if err != nil || opt < 0 || opt > 3 {
		t.Fatal("explicit allocation mode needed")
	}
	ma653Variant = uint8(opt)
	defer func() { ma653Variant = 0 }()
	for _, spec := range []struct {
		name        string
		count, size int
		text        bool
	}{
		{"tiny-raw", 8, 4096, false}, {"small-raw", 8, 16384, false}, {"small-coded", 16, 65536, true}, {"dense-raw", 40, 262144, false}, {"dense-coded", 90, 131072, true},
	} {
		t.Run(spec.name, func(t *testing.T) {
			root := t.TempDir()
			s, err := OpenStore(root)
			mustOK(t, err)
			defer s.Close()
			comp := newCompressor(spec.text)
			b, err := s.newPackBuilder(tierHot, comp, spec.count)
			mustOK(t, err)
			defer b.Abort()
			for i := range spec.count {
				body := genRandomBytes(int64(i+653), spec.size)
				if spec.text {
					body = b5Text(uint64(i+653), spec.size)
				}
				b.Add(sha256.Sum256(body), body)
			}
			path, entries, err := b.Finish()
			mustOK(t, err)
			finfo, err := os.Stat(path)
			mustOK(t, err)
			var compressed int
			for _, e := range entries {
				if e.codec != packCodecRaw {
					compressed++
				}
			}
			if spec.text && compressed == 0 || !spec.text && compressed > 0 {
				t.Fatalf("bad corpus receipts; compressed=%d", compressed)
			}
			var hash string
			for range 7 {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				info, got, err := verifyPackFile(path)
				took := time.Since(start)
				runtime.ReadMemStats(&m1)
				mustOK(t, err)
				if len(got) != len(entries) || info.size != finfo.Size() {
					t.Fatal("verified pack receipt differs")
				}
				for i, e := range got {
					if e != entries[i] {
						t.Fatalf("entry %d differs", i)
					}
				}
				if hash != "" && info.id != hash {
					t.Fatal("body digest changed across reads")
				}
				hash = info.id
				t.Logf("MA653 case=%s option=%d packBytes=%d records=%d coded=%d digest=%s ns=%d bytes=%d allocs=%d exact=true", spec.name, opt, finfo.Size(), len(got), compressed, hash, took.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
			}
		})
	}
}
