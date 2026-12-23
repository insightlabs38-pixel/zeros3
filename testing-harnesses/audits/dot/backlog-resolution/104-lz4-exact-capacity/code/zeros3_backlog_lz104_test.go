package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lz104cpu() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func TestBacklogLZ104(t *testing.T) {
	root := os.Getenv("ZEROS3_LZ104_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.lz4"))
	if e != nil || len(files) != 14 {
		t.Fatalf("fixture files %d %v", len(files), e)
	}
	sort.Strings(files)
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			name := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(f, ".lz4"), "-fast"), "-hc")
			wire, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			plain, e := os.ReadFile(name + ".plain")
			if e != nil {
				t.Fatal(e)
			}
			dec, seqs, e := hcLz4z3Decode(wire, len(plain), hcLz4z3Limits{})
			if e != nil || !bytes.Equal(dec, plain) {
				t.Fatal("producer content", e)
			}
			got, e := hcLz4z3Build(plain, seqs)
			if e != nil || !bytes.Equal(got, wire) {
				t.Fatal("exact rebuild", e)
			}
			trials := max(10, min(300, 32*1024*1024/len(plain)))
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), lz104cpu()
			for range trials {
				got, e = hcLz4z3Build(plain, seqs)
				if e != nil || !bytes.Equal(got, wire) {
					t.Fatal("benchmark exactness", e)
				}
			}
			wall, c := time.Since(at), lz104cpu()-cpu
			runtime.ReadMemStats(&b)
			t.Logf("wire=%x plain=%x seqs=%d decoded=%d serialized=%d capacity=%d trials=%d alloc/call=%.1f allocs/call=%.2f cpu=%s wall=%s", sha256.Sum256(wire), sha256.Sum256(plain), len(seqs), len(plain), len(wire), cap(got), trials, float64(b.TotalAlloc-a.TotalAlloc)/float64(trials), float64(b.Mallocs-a.Mallocs)/float64(trials), c, wall)
		})
	}
	// A valid linked exact reconstruction from separate prior history.
	hist := bytes.Repeat([]byte("abcdefgh"), 8192)
	plain := append(bytes.Repeat([]byte("abcdefgh"), 8192), []byte("last!")...)
	seq := []hcLz4z3Seq{{Lit: 0, Match: 65536, Off: 8}, {Lit: 5}}
	got, e := hcLz4z3BuildH(hist, plain, seq)
	if e != nil || len(got) == 0 {
		t.Fatal("linked rebuild", e)
	}
	decoded, _, err := hcLz4z3DecodeH(got, hist, len(plain), hcLz4z3Limits{})
	if err != nil || !bytes.Equal(decoded, plain) {
		t.Fatal("linked native round trip", err)
	}
	t.Logf("linked wire=%x bytes=%d cap=%d", sha256.Sum256(got), len(got), cap(got))
}

func TestBacklogLZ104Geometry(t *testing.T) {
	for _, count := range []int{1, 2, 63, 64, 65, 66} {
		for _, literal := range []int{14, 15, 16, 269, 270, 271} {
			for _, match := range []int{18, 19, 20, 273, 274, 275} {
				seqs := make([]hcLz4z3Seq, 0, count)
				size := 0
				for j := 0; j < count-1; j++ {
					seqs = append(seqs, hcLz4z3Seq{Lit: literal, Match: match, Off: 1})
					size += literal + match
				}
				seqs = append(seqs, hcLz4z3Seq{Lit: literal})
				size += literal
				plain := bytes.Repeat([]byte{'z'}, size)
				wire, e := hcLz4z3Build(plain, seqs)
				if e != nil {
					t.Fatal(e)
				}
				got, again, e := hcLz4z3Decode(wire, size, hcLz4z3Limits{})
				if e != nil || !bytes.Equal(got, plain) || len(again) != len(seqs) {
					t.Fatal(count, literal, match, e)
				}
				for i, v := range seqs {
					if v != again[i] {
						t.Fatal("sequence identity", i, v, again[i])
					}
				}
				if count <= 64 && os.Getenv("ZEROS3_LZ104_EXPECT_EXACT_CAP") == "1" && cap(wire) != len(wire) {
					t.Fatal("exact capacity", count, literal, match, cap(wire), len(wire))
				}
			}
		}
	}
}
