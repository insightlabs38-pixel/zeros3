package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

func mp457Profile(t *testing.T, path string) {
	t.Helper()
	// Keep the sampling rate fixed throughout, collect completed allocation
	// records before reading profile, and compare alloc_space rather than live heap.
	runtime.GC()
	runtime.GC()
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = pprof.Lookup("allocs").WriteTo(f, 0); e != nil {
		f.Close()
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogMarkProfile457(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	out := os.Getenv("ZEROS3_MARK457_RECEIPTS")
	if out == "" {
		t.Fatal("receipt path")
	}
	src, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(src) < 8<<20 {
		t.Fatal(e)
	}
	src = src[:8<<20]
	for _, size := range []int{1024, 4096, 16384} {
		for _, archive := range []bool{false, true} {
			name := fmt.Sprintf("n%d-archive%t", size, archive)
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				var expected [][]byte
				for k := 0; k < 512; k++ {
					off := k * 97123 % (len(src) - size)
					b := src[off : off+size]
					expected = append(expected, b)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("root/%05d", k), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				if archive {
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
						t.Fatal(e)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				var files, packs int
				if e = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.Type().IsRegular() {
						files++
						if strings.HasSuffix(p, packFileSuffix) {
							packs++
						}
					}
					return nil
				}); e != nil {
					t.Fatal(e)
				}
				mp457Profile(t, filepath.Join(out, name+"-before.pb.gz"))
				var a, b, c runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				rr, e := s.reachabilityScan(false, nil)
				scanTime := time.Since(at)
				runtime.ReadMemStats(&b)
				if e != nil || !rr.JournalOK || !rr.issueTracker.ok() {
					t.Fatal(e, rr.Issues)
				}
				at = time.Now()
				rr.materializeChunkMaps()
				mapTime := time.Since(at)
				runtime.ReadMemStats(&c)
				mp457Profile(t, filepath.Join(out, name+"-after.pb.gz"))
				other, e := s.computeReachability(false)
				if e != nil || !other.JournalOK || !other.issueTracker.ok() || !maps.Equal(rr.ReferencedChunks, other.ReferencedChunks) || !maps.Equal(rr.ChunkLength, other.ChunkLength) || !maps.Equal(rr.ManifestSHA, other.ManifestSHA) {
					t.Fatal("equivalent complete scan", e)
				}
				t.Logf("size=%d archive=%t files=%d packs=%d roots=%d chunks=%d scan_alloc=%d map_alloc=%d scan_time=%s map_time=%s heap_before=%d heap_after_scan=%d heap_after_maps=%d", size, archive, files, packs, rr.CurrentRootCount, rr.ChunksChecked, b.TotalAlloc-a.TotalAlloc, c.TotalAlloc-b.TotalAlloc, scanTime, mapTime, a.HeapAlloc, b.HeapAlloc, c.HeapAlloc)
				for i, b := range expected {
					o441Check(t, s, fmt.Sprintf("root/%05d", i), b)
				}
				o441Deep(t, s)
				runtime.KeepAlive(rr)
			})
		}
	}
}
