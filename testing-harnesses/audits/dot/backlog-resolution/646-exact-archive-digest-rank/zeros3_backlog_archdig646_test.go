package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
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

func cpu646() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source646(t *testing.T, version string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_646_TS"), version+".tgz"))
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
func TestBacklogArchiveDigestRank646(t *testing.T) {
	for _, n := range []int{2048, 8192, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			originals := source646(t, "4.3.3", n)
			changed := source646(t, "4.0.8", n/8)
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
				large, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_646_TS"), v+".tgz"))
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
			of, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer of.Close()
			fi, e := of.Stat()
			if e != nil {
				t.Fatal(e)
			}
			archive, e := openArchive(of, fi.Size(), path)
			if e != nil {
				t.Fatal(e)
			}
			gold := archiveStockRank646(archive)
			if !slices.Equal(gold, archive.byDig) {
				t.Fatal("exact native opened digest ordinals")
			}
			for _, i := range gold {
				var sum [32]byte
				copy(sum[:], archive.rec(int(i)))
				at, ok := archive.find(&sum)
				if !ok || !bytes.Equal(archive.rec(at)[:32], sum[:]) {
					t.Fatal("exact actual record lookup")
				}
			}
			measureRank646(t, archive, gold, fmt.Sprintf("native-%d", n))
			vrs, e := verifyArchives([]string{path})
			if e != nil || len(vrs) != 1 || vrs[0].ID != st.ID {
				t.Fatal("native independent whole archive verify", e)
			}
			t.Logf("actual_native_archive n=%d bytes=%d content_records=%d id=%s", n, st.ArchiveBytes, len(gold), st.ID)
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native store deep", e, vr.Issues)
			}
		})
	}
}

func archiveStockRank646(a *archiveFile) []uint32 {
	out := make([]uint32, len(a.byDig))
	for i := range out {
		out[i] = uint32(i)
	}
	slices.SortFunc(out, func(x, y uint32) int { return bytes.Compare(a.rec(int(x))[:32], a.rec(int(y))[:32]) })
	return out
}
func measureRank646(t *testing.T, a *archiveFile, gold []uint32, label string) {
	for round := 0; round < 3; round++ {
		for j := 0; j < 2; j++ {
			arm := (round + j) % 2
			for i := range a.byDig {
				a.byDig[i] = uint32(i)
			}
			runtime.GC()
			var x, y runtime.MemStats
			runtime.ReadMemStats(&x)
			cpu, start := cpu646(), time.Now()
			if arm == 0 {
				slices.SortFunc(a.byDig, func(x, y uint32) int { return bytes.Compare(a.rec(int(x))[:32], a.rec(int(y))[:32]) })
			} else {
				a.sortArchiveDigests()
			}
			used, wall := cpu646()-cpu, time.Since(start)
			runtime.ReadMemStats(&y)
			if !slices.Equal(a.byDig, gold) {
				t.Fatal("exact complete rank", label, arm)
			}
			t.Logf("digest_rank case=%s n=%d arm=%d round=%d cpu=%s wall=%s allocation=%d mallocs=%d", label, len(gold), arm, round, used, wall, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs)
		}
	}
}
func TestBacklogArchiveDigestVector646(t *testing.T) {
	for _, n := range []int{64, 4095, 4096, 32768, 262144} {
		a := &archiveFile{recs: make([]byte, n*archiveRecSize), byDig: make([]uint32, n)}
		// Controlled rank geometry only; not a physical archive or external input.
		for i := 0; i < n; i++ {
			var id [8]byte
			binary.LittleEndian.PutUint64(id[:], uint64(i))
			h := sha256.Sum256(id[:])
			copy(a.rec(i), h[:])
		}
		gold := archiveStockRank646(a)
		measureRank646(t, a, gold, fmt.Sprintf("uniform-%d", n))
		// Equal keys are a benign comparator tie vector; original ordinal input
		// and the exact prior unstable comparator sort must be preserved.
		if n >= 4096 && n <= 32768 {
			copy(a.rec(n/2), a.rec(n/3))
			gold = archiveStockRank646(a)
			measureRank646(t, a, gold, fmt.Sprintf("tie-%d", n))
		}
	}
}
