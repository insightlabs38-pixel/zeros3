package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu947() time.Duration {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTrimPrice947(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_947_ROOT")
	for _, f := range []struct {
		family, first, second string
		offset                int
	}{
		{"ELF", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.1.0.elf", 0},
		{"DEX", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex", 0},
		{"Go", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", 0},
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat", "ingest84/corpus/real-cldr-crd-concat", 16 << 20},
		{"opaque", "dex111-corpus/loop-20300.apk", "dex111-corpus/loop-20301.apk", 0},
		{"LAZ", "rows122/data/pdal-autzen-real.laz", "rows122/data/pdal-autzen-real.laz", 8 << 20},
	} {
		t.Run(f.family, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			expected := map[[32]byte][]byte{}
			var source [2][]compactCandidate
			paths := map[int32]string{}
			entries := map[int32][]packEntry{}
			var sizes [2]int64
			srcCodec := map[byte]int{}
			for i, p := range []string{f.first, f.second} {
				file, e := os.Open(filepath.Join(w, p))
				if e != nil {
					t.Fatal(e)
				}
				off := 0
				if i == 1 {
					off = f.offset
				}
				_, e = file.Seek(int64(off), io.SeekStart)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := io.ReadAll(io.LimitReader(file, 2<<20))
				file.Close()
				if e != nil || len(raw) < 1<<20 {
					t.Fatal("fixture", len(raw), e)
				}
				ch := newCDCChunker(bytes.NewReader(raw))
				for {
					b, e := ch.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					id := sha256.Sum256(b)
					if expected[id] != nil {
						continue
					}
					expected[id] = bytes.Clone(b)
					source[i] = append(source[i], compactCandidate{sum: id, size: int64(len(b))})
				}
				ch.release()
				if len(source[i]) < 4 {
					t.Fatal("insufficient independent native records", i, len(source[i]))
				}
				slices.SortFunc(source[i], func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
				path, es, e := s.stagePack(tierHot, source[i], func(id [32]byte) ([]byte, error) { return expected[id], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
				if e != nil {
					t.Fatal(e)
				}
				pi, e := s.publishPack(tierHot, path, es)
				if e != nil {
					t.Fatal(e)
				}
				if !joinable(pi.path, map[[32]byte]bool{}) {
					t.Skipf("source is not eligible for DF168 native trim: %s source %d", f.family, i)
				}
				paths[int32(i)] = pi.path
				entries[int32(i)] = es
				sizes[i] = pi.size
				for _, x := range es {
					srcCodec[x.codec]++
				}
			}
			t.Logf("sources947 family=%s first=%d second=%d records=%d/%d codecs=%v", f.family, sizes[0], sizes[1], len(source[0]), len(source[1]), srcCodec)
			read := func(id [32]byte) ([]byte, error) {
				b, e := s.casRead(id)
				if e != nil {
					return nil, e
				}
				if !bytes.Equal(b, expected[id]) {
					return nil, fmt.Errorf("source mismatch")
				}
				return b, nil
			}
			for _, live := range []int{25, 50, 75} {
				var retained [2][]compactCandidate
				var logical int64
				want := map[[32]byte]bool{}
				for i, batch := range source {
					for j, c := range batch {
						if (j*37+i*13)%100 < live {
							retained[i] = append(retained[i], c)
							logical += c.size
							want[c.sum] = true
						}
					}
					if len(retained[i]) == 0 {
						t.Fatal("empty retained source")
					}
				}
				both := append(slices.Clone(retained[0]), retained[1]...)
				slices.SortFunc(both, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
				for _, mode := range []int{0, 1, 1, 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					ac, aw := cpu947(), time.Now()
					var staged []string
					if mode == 0 {
						for i := range retained {
							var hash [32]byte
							path, _, e := s.stageJoined(tierHot, []packUsage{{idx: int32(i), tier: tierHot}}, entries, paths, retained[i], func(_ compactCandidate, e error) error { return e }, 0, packEncoding{}, &hash)
							if e != nil {
								t.Fatal(e)
							}
							staged = append(staged, path)
						}
					} else {
						path, _, e := s.stagePack(tierHot, both, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
						if e != nil {
							t.Fatal(e)
						}
						staged = append(staged, path)
					}
					stageCPU, stageWall := cpu947()-ac, time.Since(aw)
					runtime.ReadMemStats(&b)
					allocation := b.TotalAlloc - a.TotalAlloc
					ac, aw = cpu947(), time.Now()
					seen := map[[32]byte]bool{}
					codecs := map[byte]int{}
					var size int64
					for _, path := range staged {
						pi, _, e := verifyPackFileWhile(path, func(r packEntry, logical, stored []byte) bool {
							if isRefRecord(r.codec) {
								return true
							}
							if !want[r.sha] || seen[r.sha] || !bytes.Equal(logical, expected[r.sha]) {
								return false
							}
							seen[r.sha] = true
							codecs[r.codec]++
							return true
						})
						if e != nil {
							t.Fatal("native proof", e)
						}
						size += pi.size
						if e = os.Remove(path); e != nil {
							t.Fatal(e)
						}
					}
					if len(seen) != len(want) {
						t.Fatal("exact retained union", len(seen), len(want))
					}
					t.Logf("price947 family=%s live=%d mode=%d records=%d logical=%d source=%d staged=%d stageCPU=%s stageWall=%s proofCPU=%s proofWall=%s alloc=%d codecs=%v", f.family, live, mode, len(seen), logical, sizes[0]+sizes[1], size, stageCPU, stageWall, cpu947()-ac, time.Since(aw), allocation, codecs)
				}
			}
		})
	}
}
