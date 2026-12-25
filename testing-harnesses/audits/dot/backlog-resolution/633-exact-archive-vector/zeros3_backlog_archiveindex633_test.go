package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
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

func cpu633() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source633(t *testing.T, version string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_633_TS"), version+".tgz"))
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
func TestBacklogArchiveIndexNative633(t *testing.T) {
	for _, n := range []int{2048, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			originals := source633(t, "4.3.3", n)
			changed := source633(t, "4.0.8", n/8)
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
				large, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_633_TS"), v+".tgz"))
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
			stockVerify, e := verifyArchives([]string{path})
			if e != nil || len(stockVerify) != 1 || stockVerify[0].ID != st.ID {
				t.Fatal("original native archive verification", e)
			}
			// Construct a second valid native archive with the exact same record list, roots and
			// catalog, using the existing writer and one verified original record per content block.
			original, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer original.Close()
			fi, e := original.Stat()
			if e != nil {
				t.Fatal(e)
			}
			a, e := openArchive(original, fi.Size(), path)
			if e != nil {
				t.Fatal(e)
			}
			target := filepath.Join(t.TempDir(), "reblocked.tar")
			out, e := os.Create(target)
			if e != nil {
				t.Fatal(e)
			}
			aw := newArchiveWriter(out)
			for _, r := range a.rows {
				if r.typ == archMemberBlock && int(r.first) < a.content {
					b := a.blockOf(int(r.first))
					data, offs, e := a.decode(b)
					if e != nil {
						t.Fatal(e)
					}
					for j := 0; j < int(r.count); j++ {
						x := encodeArchiveBlock(data[offs[j]:offs[j+1]], archRaw)
						x.typ = archMemberBlock
						x.first = r.first + uint64(j)
						x.count = 1
						if e = aw.member(x.archiveRow, x.data); e != nil {
							t.Fatal(e)
						}
					}
				} else {
					data, e := a.member(&r)
					if e != nil {
						t.Fatal(e)
					}
					if e = aw.member(r, data); e != nil {
						t.Fatal(e)
					}
				}
			}
			targetID, e := aw.finish()
			if e != nil {
				t.Fatal(e)
			}
			if e = out.Close(); e != nil {
				t.Fatal(e)
			}
			vrd, e := verifyArchives([]string{target})
			if e != nil || len(vrd) != 1 || vrd[0].ID != fmt.Sprintf("%x", targetID) {
				t.Fatal("new native same-format complete archive", e)
			}
			for _, armPath := range []string{path, target} {
				f, e := os.Open(armPath)
				if e != nil {
					t.Fatal(e)
				}
				fi, e := f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				stock, e := archiveIndexStock633(f, fi.Size(), armPath)
				if e != nil {
					t.Fatal(e)
				}
				originalNative, e := openArchive(f, fi.Size(), armPath)
				if e != nil || !bytes.Equal(a.recs, originalNative.recs) {
					t.Fatal("exact original record list", e)
				}
				refHeader, e := json.Marshal(a.hdr)
				if e != nil {
					t.Fatal(e)
				}
				gotHeader, e := json.Marshal(originalNative.hdr)
				if e != nil || !bytes.Equal(refHeader, gotHeader) {
					t.Fatal("exact original header", e)
				}
				for round := 0; round < 3; round++ {
					for j := 0; j < 2; j++ {
						mode := (round + j) % 2
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						cpu, start := cpu633(), time.Now()
						var r *archiveFile
						var err error
						if mode == 0 {
							r, err = archiveIndexStock633(f, fi.Size(), armPath)
						} else {
							r, err = archiveIndex(f, fi.Size(), armPath)
						}
						runtime.ReadMemStats(&y)
						if err != nil || r.id != stock.id || !slices.Equal(r.rows, stock.rows) {
							t.Fatal("exact index rows", err)
						}
						t.Logf("native_index n=%d path=%s rows=%d index_bytes=%d archive_bytes=%d arm=%d round=%d allocation=%d allocs=%d cpu=%s wall=%s", n, filepath.Base(armPath), len(r.rows), len(r.rows)*archiveRowSize, fi.Size(), mode, round, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, cpu633()-cpu, time.Since(start))
					}
				}
				f.Close()
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native store deep", e, vr.Issues)
			}
		})
	}
}

func archiveIndexStock633(f io.ReaderAt, size int64, name string) (a *archiveFile, err error) {
	bad := func(format string, args ...any) (*archiveFile, error) {
		return nil, archErr("%s: %s", name, fmt.Sprintf(format, args...))
	}
	if size < archiveTailSize || size&511 != 0 {
		return bad("the file is cut off or not an archive")
	}
	tail := make([]byte, archiveTailSize)
	if _, err := f.ReadAt(tail, size-archiveTailSize); err != nil && err != io.EOF {
		return nil, err
	}
	var end archiveEnd
	if err := json.Unmarshal(tail[512:512+archiveEndSize], &end); err != nil || end.Format != archiveFormat {
		return bad("the file is cut off: its last member is missing")
	}
	id, err := decodeHexSHA256(end.SHA)
	if err != nil || end.Offset < 512 || end.Size <= 0 || end.Size%archiveRowSize != 0 || end.Offset > size-archiveTailSize || end.Size > size-archiveTailSize-end.Offset {
		return bad("its last member is damaged")
	}
	a = &archiveFile{f: f, name: name, size: size, id: id}
	index, err := a.member(&archiveRow{off: end.Offset, stored: end.Size, sha: id})
	if err != nil {
		return nil, err
	}
	at := int64(0) // members lie one after the other
	for ; len(index) > 0; index = index[archiveRowSize:] {
		r := parseArchiveRow(index)
		if r.off < at+512 || r.stored < 0 || r.stored > end.Offset-r.off || r.off&511 != 0 || r.codec > archLZMA || r.raw < 0 || r.raw > int64(maxBundleDescriptor) && r.typ != archMemberRecords {
			return bad("bad index")
		}
		if r.typ == 0 || r.typ > archMemberBlock || (r.typ == archMemberHeader || r.typ == archMemberRecords) && (r.codec != archRaw || r.raw != r.stored) {
			return bad("bad index")
		}
		at = r.off + r.stored
		a.rows = append(a.rows, r)
	}
	return a, nil
}
