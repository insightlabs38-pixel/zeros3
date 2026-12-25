package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu594() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func source594(t *testing.T, version string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_594_TS"), version+".tgz"))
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
func TestBacklogBundleManifest594(t *testing.T) {
	for _, n := range []int{2048, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			if n == 2048 {
				t.Setenv("ZEROS3_MANIFEST_BINARY", "off")
			} else {
				t.Setenv("ZEROS3_MANIFEST_BINARY", "compact")
			}
			originals := source594(t, "4.3.3", n)
			changed := source594(t, "4.0.8", n/8)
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
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("src/piece-%06d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				entries, e := s.captureSnapshotEntries("b", "src")
				if e != nil || len(entries) != n {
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
			var gold [32]byte
			first := true
			for round := 0; round < 1; round++ {
				for j := 0; j < 2; j++ {
					arm := (round + j) % 2
					h, bh := newArchivePinned(), newArchivePinned()
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					cpu, start := cpu594(), time.Now()
					p, e := planArchive(s, nil, roots, false, archGzip, 1, h, bh, nil)
					wall, cpu := time.Since(start), cpu594()-cpu
					runtime.ReadMemStats(&m1)
					if e != nil {
						h.close()
						bh.close()
						t.Fatal(e)
					}
					head, e := json.Marshal(p.hdr)
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.New()
					sum.Write(head)
					sum.Write(p.recordList())
					for _, b := range p.catalog.finish() {
						sum.Write(b.data)
					}
					for _, b := range p.records.finish() {
						sum.Write(b.data)
					}
					var sha [32]byte
					copy(sha[:], sum.Sum(nil))
					if first {
						gold = sha
						first = false
					} else if sha != gold {
						t.Fatal("exact plan/coded metadata differs")
					}
					t.Logf("plan n=%d round=%d arm=%d records=%d allocation=%d allocs=%d cpu=%s wall=%s exact_sha=%x", n, round, arm, len(p.data), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, cpu, wall, sha)
					h.close()
					bh.close()
				}
			}
			var archiveHash [32]byte
			for arm := 0; arm < 2; arm++ {
				path := filepath.Join(t.TempDir(), fmt.Sprintf("arm%d.tar", arm))
				f, e := os.Create(path)
				if e != nil {
					t.Fatal(e)
				}
				info, e := writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip, workers: 1})
				if e != nil {
					t.Fatal(e)
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				f, e = os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				if _, e = io.Copy(h, f); e != nil {
					t.Fatal(e)
				}
				f.Close()
				var sh [32]byte
				copy(sh[:], h.Sum(nil))
				if arm == 0 {
					archiveHash = sh
				} else if archiveHash != sh {
					t.Fatal("native exact archive file changed")
				}
				vr, e := verifyArchives([]string{path})
				if e != nil || len(vr) != 1 || vr[0].ID != info.ID {
					t.Fatal("native independent archive verify", e)
				}
				t.Logf("archive n=%d arm=%d native_id=%s sha=%x bytes=%d", n, arm, info.ID, sh, info.ArchiveBytes)
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native store deep", e, vr.Issues)
			}
		})
	}
}

// Legitimate actual long manifest, native paging selected on the default compact store.
// Compare native ordinary reader and standalone parser of same complete valid list image.
func TestBacklogBundleManifest594Paged(t *testing.T) {
	t.Setenv("ZEROS3_MANIFEST_BINARY", "compact")
	t.Setenv("ZEROS3_MANIFEST_PAGES", "on")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_594_TS"), "4.3.3.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	var readers []io.Reader
	h := sha256.New()
	const times = 12
	for i := 0; i < times; i++ {
		readers = append(readers, bytes.NewReader(raw))
		h.Write(raw)
	}
	size := int64(len(raw)) * times
	done := s.beginOp()
	ing, e := s.ingestStream(io.MultiReader(readers...), true, ingestOptions{size: size, overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", "wide", ing, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
	ent, e := s.lookupObject("b", "wide")
	if e != nil {
		t.Fatal(e)
	}
	var handles packHandles
	plain, e := s.loadManifestBytesH(ent.manifestUUID, ent.manifestSHA256, &handles)
	handles.close()
	if e != nil || !isPagedManifest(plain) {
		t.Fatal("genuine native paged manifest required", e, len(plain))
	}
	data, m, e := s.readBundleManifest(bundleManifestRef{ent.manifestUUID, ent.manifestSHA256})
	if e != nil {
		t.Fatal(e)
	}
	again, e := parseBundleManifest(ent.manifestUUID, data, ent.manifestSHA256)
	if e != nil || !reflect.DeepEqual(m, again) {
		t.Fatal("same ordinary valid list image", e)
	}
	r := s.newAuthObjAt(m)
	defer r.close()
	got := sha256.New()
	n, e := io.Copy(got, io.NewSectionReader(r, 0, size))
	if e != nil || n != size || !bytes.Equal(got.Sum(nil), h.Sum(nil)) {
		t.Fatal("original actual paged whole", n, e)
	}
	t.Logf("native_actual_paged logical=%d chunk_rows=%d source_manifest=%d list_image=%d whole_sha=%x", size, len(m.Chunks), len(plain), len(data), got.Sum(nil))
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("actual native deep", e, vr.Issues)
	}
}
