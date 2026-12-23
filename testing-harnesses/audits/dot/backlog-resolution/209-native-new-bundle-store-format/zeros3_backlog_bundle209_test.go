package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogBundle209NewStore(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	text, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, family := range []string{"large", "small-mixed"} {
		t.Run(family, func(t *testing.T) {
			dir := t.TempDir()
			src, e := OpenStore(filepath.Join(dir, "src"))
			if e != nil {
				t.Fatal(e)
			}
			if e = src.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			bodies := map[string][]byte{}
			if family == "large" {
				bodies["large"] = text[:24<<20]
			} else {
				for i := 0; i < 256; i++ {
					r := text
					if i%2 == 0 {
						r = gz
					}
					off := i * (64 << 10)
					bodies[fmt.Sprintf("part/%04d", i)] = r[off : off+(64<<10)]
				}
			}
			for k, b := range bodies {
				if _, e = seal199Put(src, "b", k, b, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			entries, e := src.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = src.publishSnapshot(desc); e != nil {
				t.Fatal(e)
			}
			_, frame, e := src.readSnapshotFrame(desc.SnapshotID)
			if e != nil {
				t.Fatal(e)
			}
			path := filepath.Join(dir, "export.zs3b")
			f, e := os.Create(path)
			if e != nil {
				t.Fatal(e)
			}
			stats, e := src.exportBundle(desc.SnapshotID, f, true)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			if e = src.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("family=%s bundle_bytes=%d unique_chunks=%d", family, stats.BundleBytes, stats.UniqueChunks)
			for rep := 0; rep < 3; rep++ {
				for _, created := range []bool{rep%2 == 0, rep%2 != 0} {
					target := filepath.Join(dir, fmt.Sprintf("target-%d-%t", rep, created))
					before := 0
					if !created {
						s, e := OpenStore(target)
						if e != nil {
							t.Fatal(e)
						}
						before = s.formatSnapshot().StoreFormatVersion
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}
					start := time.Now()
					res, e := importBundleFile(target, path)
					wall := time.Since(start)
					if e != nil {
						t.Fatal(e)
					}
					s, e := OpenStore(target)
					if e != nil {
						t.Fatal(e)
					}
					level := s.formatSnapshot().StoreFormatVersion
					if created && !levelHasSegments(level) || !created && level != before {
						t.Fatal("import format contract", created, before, level)
					}
					d, f, e := s.readSnapshotFrame(desc.SnapshotID)
					if e != nil || len(d.Entries) != len(bodies) || !bytes.Equal(frame, f) {
						t.Fatal("descriptor mismatch", e)
					}
					for k, want := range bodies {
						rd, e := s.SnapshotOpenFile(desc.SnapshotID, k)
						if e != nil {
							t.Fatal(e)
						}
						if rd.Size != int64(len(want)) {
							t.Fatal(rd.Size)
						}
						buf := make([]byte, len(want))
						n, e := rd.ReadAt(buf, 0)
						if e != nil || n != len(buf) || !bytes.Equal(want, buf) {
							t.Fatal(k, n, e)
						}
					}
					proof, e := s.Verify(true)
					if e != nil || !proof.OK() {
						t.Fatal(e, proof.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					files, _, _, e := handoffList(target, false)
					if e != nil {
						t.Fatal(e)
					}
					var packs, packBytes, all int64
					for _, f := range files {
						if f.pack != "" {
							packs++
							packBytes += f.size
						}
						all += allocatedBytes(filepath.Join(target, f.rel))
					}
					if created && packs == 0 || !created && packs != 0 {
						t.Fatal("expected new-store packed/old-store loose", created, packs)
					}
					t.Logf("family=%s rep=%d created=%t before=%d level=%d wall=%s pack_count=%d pack_bytes=%d file_allocated=%d files=%d chunks=%d", family, rep, created, before, level, wall, packs, packBytes, all, len(files), res.ChunksImported)
					if e = os.RemoveAll(target); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
