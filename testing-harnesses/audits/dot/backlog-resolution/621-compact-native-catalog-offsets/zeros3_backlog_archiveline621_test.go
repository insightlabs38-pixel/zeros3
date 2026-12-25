package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func cpu621() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source621(t *testing.T, version string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_621_TS"), version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	out := make([][]byte, 0, n)
	for len(out) < n {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		for h.Size > 0 && len(out) < n {
			size := min(int64(1024), h.Size)
			b := make([]byte, size)
			if _, e = io.ReadFull(r, b); e != nil {
				t.Fatal(e)
			}
			h.Size -= size
			if size >= 256 {
				out = append(out, b)
			}
		}
	}
	if len(out) != n {
		t.Fatal("not enough real source pieces", len(out), n)
	}
	return out
}
func TestBacklogArchiveLineNative621(t *testing.T) {
	for _, n := range []int{2048, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			originals := source621(t, "4.3.3", n)
			changed := source621(t, "4.0.8", n/8)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var roots []archiveRoot
			for round, bodies := range [][][]byte{originals, changed} {
				for i, b := range bodies {
					var meta map[string]string
					if i%2 == 0 {
						meta = map[string]string{"source": "TypeScript", "source-release": []string{"4.3.3", "4.0.8"}[round], "piece-index": fmt.Sprint(i), "class": "controlled-metadata"}
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("src/piece-%06d", i), ing, "application/octet-stream", meta, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				v := "3.9.10"
				if round == 1 {
					v = "4.0.8"
				}
				large, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_621_TS"), v+".tgz"))
				if e != nil {
					t.Fatal(e)
				}
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(large), true, ingestOptions{size: int64(len(large)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", "src/large-complete-package.tgz", ing, "application/gzip", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				entries, e := s.captureSnapshotEntries("b", "src")
				if e != nil || len(entries) != n+1 {
					t.Fatal("capture", e, len(entries))
				}
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "src", Entries: entries}
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				roots = append(roots, archiveRoot{Kind: "snapshot", ID: d.SnapshotID})
				t.Logf("actual_snapshot round=%d entries=%d", round, len(entries))
			}
			var volume []byte
			for _, b := range originals[:min(1024, n)] {
				volume = append(volume, b...)
			}
			volume = volume[:len(volume)/4096*4096]
			v, e := s.VolumeImport(bytes.NewReader(volume), int64(len(volume)), VolumeGeometry{})
			if e != nil {
				t.Fatal("volume", e)
			}
			roots = append(roots, archiveRoot{Kind: "volume", ID: v.Volume, Generation: v.Gen})
			tr, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			fh, e := tr.OpenFile("real.bin", os.O_CREATE|os.O_RDWR, 0o644)
			if e != nil {
				t.Fatal(e)
			}
			if k, e := fh.WriteAt(volume[:min(len(volume), 64<<10)], 0); e != nil || k != min(len(volume), 64<<10) {
				t.Fatal("tree write", e)
			}
			if e = fh.Close(); e != nil {
				t.Fatal(e)
			}
			tree, e := tr.Commit()
			if e != nil {
				t.Fatal(e)
			}
			if e = tr.Close(); e != nil {
				t.Fatal(e)
			}
			roots = append(roots, archiveRoot{Kind: "tree", ID: tree.Tree, Generation: tree.Gen})
			path := filepath.Join(t.TempDir(), "stock.tar")
			f, e := os.Create(path)
			if e != nil {
				t.Fatal(e)
			}
			st, e := writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip, workers: 1})
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			af, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer af.Close()
			fi, e := af.Stat()
			if e != nil {
				t.Fatal(e)
			}
			a, e := openArchive(af, fi.Size(), path)
			if e != nil {
				t.Fatal(e)
			}
			var totalLines int
			var totalBytes int64
			for i := range a.rows {
				r := &a.rows[i]
				if r.typ != archMemberCatalog {
					continue
				}
				p, e := a.member(r)
				if e == nil {
					p, e = decodeArchiveBlock(r, p)
				}
				if e != nil {
					t.Fatal(e)
				}
				gold := bytes.Split(p, []byte{'\n'})
				gold = gold[:len(gold)-1]
				if len(gold) != int(r.count) {
					t.Fatal("native count")
				}
				totalLines += len(gold)
				totalBytes += int64(len(p))
				var wg sync.WaitGroup
				for th := 0; th < 4; th++ {
					wg.Add(1)
					go func(th int) {
						defer wg.Done()
						for k := th; k < len(gold); k += 4 {
							v, e := a.line(r.first + uint64(k))
							if e != nil || !bytes.Equal(v, gold[k]) || cap(v) != len(v) {
								t.Errorf("native exact line %d %v", k, e)
								return
							}
						}
					}(th)
				}
				wg.Wait()
				lineVector621(t, p, r.first, int(r.count))
			}
			if totalLines == 0 {
				t.Fatal("no native catalog lines")
			}
			t.Logf("actual_native_catalog n=%d lines=%d raw_bytes=%d", n, totalLines, totalBytes)
			for round := 0; round < 3; round++ {
				for j := 0; j < 2; j++ {
					arm := (round + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := cpu621(), time.Now()
					vr, e := verifyArchives([]string{path})
					runtime.ReadMemStats(&b)
					if e != nil || len(vr) != 1 || vr[0].ID != st.ID {
						t.Fatal("native independent complete exact archive", e)
					}
					t.Logf("native_verify_candidate_repeat n=%d round=%d arm=%d bytes=%d allocation=%d allocs=%d cpu=%s wall=%s archive_id=%s", n, round, arm, st.ArchiveBytes, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cpu621()-cpu, time.Since(start), st.ID)
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native store deep", e, vr.Issues)
			}
		})
	}
}

func lineVector621(t *testing.T, data []byte, first uint64, n int) {
	var check int64
	for round := 0; round < 3; round++ {
		for j := 0; j < 2; j++ {
			arm := (round + j) % 2
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := cpu621(), time.Now()
			var sum int64
			if arm == 0 {
				v := bytes.Split(data, []byte{'\n'})
				v = v[:len(v)-1]
				if len(v) != n {
					t.Fatal("reference count")
				}
				for k, row := range v {
					sum += int64(len(row)) * (int64(k) + 1)
					if len(row) > 0 {
						sum += int64(row[0])
					}
				}
			} else {
				x := archiveTextIndex(first, data, uint32(n))
				if x == nil || x.count() != n {
					t.Fatal("candidate count")
				}
				for k := 0; k < n; k++ {
					row := x.line(first + uint64(k))
					sum += int64(len(row)) * (int64(k) + 1)
					if len(row) > 0 {
						sum += int64(row[0])
					}
				}
			}
			runtime.ReadMemStats(&b)
			if round == 0 && j == 0 {
				check = sum
			} else if check != sum {
				t.Fatal("line checksum differs")
			}
			t.Logf("line_index lines=%d bytes=%d arm=%d round=%d allocation=%d allocs=%d cpu=%s wall=%s check=%d", n, len(data), arm, round, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cpu621()-cpu, time.Since(start), check)
		}
	}
}
func TestBacklogArchiveLineVector621(t *testing.T) {
	for _, n := range []int{1024, 8192, 65536} {
		var data []byte
		for i := 0; i < n; i++ {
			data = fmt.Appendf(data, "{\"key\":\"path/%09d\",\"record\":%d,\"length\":%d}\n", i, i%4096, (i*17)%1048576)
		}
		lineVector621(t, data, 123, n)
		old := bytes.Split(data, []byte{'\n'})
		x := archiveTextIndex(123, data, uint32(n))
		for i := 0; i < n; i++ {
			v := x.line(123 + uint64(i))
			if !bytes.Equal(v, old[i]) || cap(v) != len(v) {
				t.Fatal("exact row", i)
			}
		}
	}
}
