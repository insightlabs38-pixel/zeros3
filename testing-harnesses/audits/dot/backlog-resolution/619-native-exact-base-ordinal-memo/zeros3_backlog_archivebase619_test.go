package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func cpu619() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source619(t *testing.T, version string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_619_TS"), version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	r := tar.NewReader(gz)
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
		t.Fatal("insufficient real pieces", len(out), n)
	}
	return out
}
func TestBacklogArchiveBase619(t *testing.T) {
	for _, n := range []int{1, 4, 8} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			var paths []string
			var ids []string
			versions := []string{"2.0.9", "2.0.10", "2.1.4", "3.9.10", "4.0.8", "4.3.3"}
			originals := map[string][32]byte{}
			snapshot := func(prefix string) archiveRoot {
				prefix = strings.TrimSuffix(prefix, "/")
				entries, e := s.captureSnapshotEntries("b", prefix)
				if e != nil || len(entries) == 0 {
					t.Fatal("capture", e, len(entries))
				}
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: prefix, Entries: entries}
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				return archiveRoot{Kind: "snapshot", ID: d.SnapshotID}
			}
			write := func(name string, bases *Store, root archiveRoot) ArchiveStats {
				path := filepath.Join(dir, name)
				f, e := os.Create(path)
				if e != nil {
					t.Fatal(e)
				}
				st, e := writeArchive(s, bases, []archiveRoot{root}, f, archiveOptions{codec: archGzip, workers: 1})
				if e != nil {
					t.Fatal(e)
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				paths = append(paths, path)
				ids = append(ids, st.ID)
				return st
			}
			for j := 0; j < n; j++ {
				prefix := fmt.Sprintf("src/release-%02d/", j)
				for i, b := range source619(t, versions[j%len(versions)], 512) {
					key := fmt.Sprintf("%spiece-%06d", prefix, i)
					originals[key] = sha256.Sum256(b)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				write(fmt.Sprintf("base-%02d.tar", j), nil, snapshot(prefix))
			}
			bases, e := openBundles(paths, false)
			if e != nil {
				t.Fatal(e)
			}
			diff := write("differential.tar", bases, snapshot("src/"))
			closeBundles(bases)
			if diff.External == 0 {
				t.Fatal("native differential had no external records")
			}
			t.Logf("native cohort bases=%d input_bodies=%d external=%d local_records=%d bytes=%d id=%s", n, len(originals), diff.External, diff.Records, diff.ArchiveBytes, diff.ID)
			for k := 0; k < 2; k++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, start := cpu619(), time.Now()
				vr, e := verifyArchives(paths)
				runtime.ReadMemStats(&b)
				if e != nil || len(vr) != len(ids) {
					t.Fatal("complete native independent verification", e)
				}
				for j, st := range vr {
					if st.ID != ids[j] {
						t.Fatal("archive ID changed", j)
					}
				}
				t.Logf("native_verify bases=%d run=%d allocations=%d alloc_count=%d cpu=%s wall=%s", n, k, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cpu619()-cpu, time.Since(start))
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("source store deep", e, vr.Issues)
			}
		})
	}
}
func TestBacklogArchiveBaseVector619(t *testing.T) {
	for _, n := range []int{1, 4, 16, 64, 255} {
		all := make([]*archiveFile, n)
		a := &archiveFile{}
		for i := range all {
			id := sha256.Sum256([]byte(fmt.Sprint("healthy-base-", i)))
			all[i] = &archiveFile{id: id}
			a.hdr.Bases = append(a.hdr.Bases, hex.EncodeToString(id[:]))
		}
		slices.Sort(a.hdr.Bases)
		expected := make([]*archiveFile, n)
		for i, id := range a.hdr.Bases {
			expected[i] = all[slices.IndexFunc(all, func(x *archiveFile) bool { return hex.EncodeToString(x.id[:]) == id })]
		}
		// Every base identity is unique and the ordinals are the sorted canonical header IDs.
		for round := 0; round < 3; round++ {
			for j := 0; j < 2; j++ {
				arm := (round + j) % 2
				var cache [256]*archiveFile
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				cpu, start := cpu619(), time.Now()
				var check uint64
				for i := 0; i < 32768; i++ {
					ord := uint8((i*127)%n + 1)
					var b *archiveFile
					if arm == 0 {
						b = all[slices.IndexFunc(all, func(x *archiveFile) bool { return hex.EncodeToString(x.id[:]) == a.hdr.Bases[ord-1] })]
					} else {
						b = archiveVerificationBase(all, a, &cache, ord)
					}
					if b != expected[int(ord)-1] {
						t.Fatal("incorrect base identity")
					}
					check += uint64(b.id[0])
				}
				runtime.ReadMemStats(&y)
				t.Logf("direct bases=%d arm=%d round=%d refs=32768 allocation=%d allocs=%d cpu=%s wall=%s check=%d", n, arm, round, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, cpu619()-cpu, time.Since(start), check)
				for _, ord := range []int{1, n} {
					b := archiveVerificationBase(all, a, &cache, uint8(ord))
					if hex.EncodeToString(b.id[:]) != a.hdr.Bases[ord-1] {
						t.Fatal("wrong base")
					}
				}
			}
		}
	}
}
