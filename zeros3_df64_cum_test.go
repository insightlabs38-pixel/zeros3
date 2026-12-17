package main

// TestDF64Cumulative: one matched pass over ingest, stored bytes, reopen (index build),
// locator lookup and local reads, built only on interfaces the DF59 engine also has, so
// the same file runs in a DF59 worktree. ZEROS3_DF64_CUM=1 go test -run TestDF64Cumulative -v .

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func df64CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func df64Alloc(dir string) (n int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, err := os.Stat(p); err == nil {
				n += fi.Sys().(*syscall.Stat_t).Blocks * 512
			}
		}
		return nil
	})
	return n
}

func TestDF64Cumulative(t *testing.T) {
	if os.Getenv("ZEROS3_DF64_CUM") == "" {
		t.Skip("set ZEROS3_DF64_CUM")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	type obj struct {
		key  string
		body []byte
	}
	var objs []obj
	var logical int64
	add := func(prefix string, n, size int, text bool) {
		for i := range n {
			b := p1cBody(i, size)
			if text {
				b = df64Text(uint64(i), size)
			}
			objs = append(objs, obj{fmt.Sprintf("%s/%05d", prefix, i), b})
			logical += int64(size)
		}
	}
	add("small", 6000, 1<<10, false)
	add("mid", 1500, 16<<10, true)
	add("large", 12, 4<<20, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	c0, w0 := df64CPU(), time.Now()
	for _, o := range objs {
		_, err := s.PutObject("b", o.key, o.body, "application/octet-stream", nil)
		mustOK(t, err)
	}
	putCPU, putWall := df64CPU()-c0, time.Since(w0)
	mustOK(t, s.Close())
	afterPut := df64Alloc(dir)
	c0 = df64CPU()
	_, err = repackStore(dir, repackOptions{TargetBytes: 64 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, err)
	repackCPU := df64CPU() - c0
	afterRepack := df64Alloc(dir)
	var opens []time.Duration
	for range 5 {
		c0 = df64CPU()
		s, err = OpenStore(dir)
		mustOK(t, err)
		opens = append(opens, df64CPU()-c0)
		mustOK(t, s.Close())
	}
	slices.Sort(opens)
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	var sums [][32]byte
	for _, o := range objs {
		_, man, err := s.HeadObject("b", o.key)
		mustOK(t, err)
		for _, c := range man.Chunks {
			var sum [32]byte
			hex.Decode(sum[:], []byte(c.SHA256))
			sums = append(sums, sum)
		}
	}
	const rounds = 20
	c0 = df64CPU()
	for range rounds {
		for _, sum := range sums {
			if _, ok := s.packLookup(sum); !ok {
				t.Fatal("chunk not found")
			}
		}
	}
	posNS := float64(df64CPU()-c0) / float64(rounds*len(sums))
	neg := make([][32]byte, 200000)
	for i := range neg {
		neg[i] = sha256.Sum256([]byte(fmt.Sprint("neg", i)))
	}
	c0 = df64CPU()
	for _, sum := range neg {
		if _, ok := s.packLookup(sum); ok {
			t.Fatal("negative found")
		}
	}
	negNS := float64(df64CPU()-c0) / float64(len(neg))
	var getCPU [3]time.Duration
	for i, prefix := range []string{"small", "mid", "large"} {
		c0 = df64CPU()
		for _, o := range objs {
			if filepath.Dir(o.key) != prefix {
				continue
			}
			_, got, err := s.GetObject("b", o.key)
			if err != nil || len(got) != len(o.body) {
				t.Fatalf("%s: %v", o.key, err)
			}
		}
		getCPU[i] = df64CPU() - c0
	}
	t.Logf("objects=%d chunks=%d logical=%d putCPU=%v putWall=%v allocAfterPut=%d repackCPU=%v allocAfterRepack=%d openCPU(median of 5)=%v lookupPos=%.0fns lookupNeg=%.0fns getCPU small/mid/large=%v/%v/%v",
		len(objs), len(sums), logical, putCPU.Round(time.Millisecond), putWall.Round(time.Millisecond), afterPut, repackCPU.Round(time.Millisecond), afterRepack,
		opens[2].Round(time.Microsecond), posNS, negNS, getCPU[0].Round(time.Millisecond), getCPU[1].Round(time.Millisecond), getCPU[2].Round(time.Millisecond))
}
