package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Ordinary native valid archive data and matched stock/candidate runs.
func TestBacklogRelRefs480(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, path := range []string{"elf116-corpus/rg-15.1.0.elf", "dex111-corpus/calendar-23.dex"} {
		raw, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			const size = 16384
			const n = 512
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
			for i := 0; i < n; i++ {
				off := (i * 7919) % (len(raw) - size)
				b := bytes.Clone(raw[off : off+size])
				expected = append(expected, b)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("r/%05d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			var relRecords, packs int
			if e = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !d.Type().IsRegular() || !strings.HasSuffix(p, packFileSuffix) {
					return nil
				}
				_, entries, e := loadPackFile(p)
				if e != nil {
					return e
				}
				packs++
				for _, r := range entries {
					if r.codec == packCodecRel2 {
						relRecords++
					}
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			t.Logf("packs=%d relative_records=%d", packs, relRecords)
			if relRecords == 0 {
				t.Fatal("valid corpus has no relative-coded bodies")
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			initial, e := s.computeReachability(false)
			if e != nil || !initial.JournalOK || !initial.issueTracker.ok() {
				t.Fatal(e)
			}
			for rep := 0; rep < 5; rep++ {
				runtime.GC()
				runtime.GC()
				var a, b, z runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for j := 0; j < 4; j++ {
					rr, e := s.computeReachability(false)
					if e != nil || !rr.JournalOK || !rr.issueTracker.ok() || !maps.Equal(initial.ReferencedChunks, rr.ReferencedChunks) || !maps.Equal(initial.ChunkLength, rr.ChunkLength) || !maps.Equal(initial.ManifestSHA, rr.ManifestSHA) {
						t.Fatal("exact native reachability", e)
					}
					runtime.KeepAlive(rr)
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				runtime.GC()
				runtime.GC()
				runtime.ReadMemStats(&z)
				t.Logf("rep=%d scans=4 alloc=%d mallocs=%d gc_cycles=%d wall=%s heap_initial=%d heap_after=%d heap_idle=%d", rep, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, b.NumGC-a.NumGC, wall, a.HeapAlloc, b.HeapAlloc, z.HeapAlloc)
			}
			const clients = 8
			var wg sync.WaitGroup
			errs := make(chan error, clients)
			for lane := 0; lane < clients; lane++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; i < 64; i++ {
						j := (lane*71 + i*19) % n
						key := fmt.Sprintf("r/%05d", j)
						obj, e := s.lookupObject("b", key)
						if e != nil {
							errs <- e
							return
						}
						m, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
						if e != nil {
							errs <- e
							return
						}
						off := i % (size - 4096)
						length := 4096
						if i%3 == 0 {
							off = 0
							length = size
						}
						r := s.openBodyReaderFor(m, byteRange{int64(off), int64(off + length - 1)}, false)
						var out bytes.Buffer
						for {
							b, e := r.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								r.close()
								errs <- e
								return
							}
							out.Write(b)
						}
						r.close()
						if !bytes.Equal(out.Bytes(), expected[j][off:off+length]) {
							errs <- fmt.Errorf("exact concurrent native object range %d", j)
							return
						}
					}
				}()
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Fatal(e)
			}
			for i, b := range expected {
				o441Check(t, s, fmt.Sprintf("r/%05d", i), b)
			}
			o441Deep(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for i, b := range expected {
				o441Check(t, s, fmt.Sprintf("r/%05d", i), b)
			}
			o441Deep(t, s)
		})
	}
}
