package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr110Inputs(t *testing.T, path, shape string) map[string][]byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if shape == "gzip" {
		return map[string][]byte{"release": b}
	}
	z, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if shape == "tar" {
		d, e := io.ReadAll(io.LimitReader(z, 32<<20))
		if e != nil || len(d) >= 32<<20 {
			t.Fatal(e, len(d))
		}
		return map[string][]byte{"release": d}
	}
	result := make(map[string][]byte)
	r := tar.NewReader(z)
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || name == "" || h.Size > 16<<20 {
			t.Fatal("unexpected source release entry", h.Name, h.Size)
		}
		b, e := io.ReadAll(r)
		if e != nil {
			t.Fatal(e)
		}
		if _, exists := result[name]; exists {
			t.Fatal("duplicate source release member", name)
		}
		result[name] = b
	}
	return result
}
func TestMA173ReleaseRoundTrip(t *testing.T) {
	root := os.Getenv("LR110_CORPUS")
	if root == "" {
		t.Fatal("LR110_CORPUS is required")
	}
	for _, v := range []struct{ name, base, target string }{
		{"cmark", "cmark-0.31.0.tgz", "cmark-0.31.1.tgz"},
		{"lz4", "lz4-v1.9.4.tgz", "lz4-v1.10.0.tgz"},
		{"jq", "jq-jq-1.7.1.tgz", "jq-jq-1.8.1.tgz"},
		{"litestream", "litestream-v0.3.12.tgz", "litestream-v0.3.13.tgz"},
	} {
		for _, shape := range []string{"tree", "tar", "gzip"} {
			t.Run(v.name+"-"+shape, func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				const b = "release"
				if e = s.CreateBucket(b); e != nil {
					t.Fatal(e)
				}
				lastBodies := make(map[string][32]byte)
				write := func(name string) string {
					files := lr110Inputs(t, filepath.Join(root, name), shape)
					prev, e := s.captureSnapshotEntries(b, "")
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range prev {
						if _, ok := files[m.Key]; !ok {
							if e = s.DeleteObject(b, m.Key); e != nil {
								t.Fatal(e)
							}
						}
					}
					nextBodies := make(map[string][32]byte, len(files))
					for _, k := range slices.Sorted(maps.Keys(files)) {
						sum := sha256.Sum256(files[k])
						nextBodies[k] = sum
						if old, ok := lastBodies[k]; ok && sum == old {
							continue
						}
						if _, e = s.PutObject(b, k, files[k], "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
					}
					lastBodies = nextBodies
					entries, e := s.captureSnapshotEntries(b, "")
					if e != nil {
						t.Fatal(e)
					}
					id := newUUIDv7()
					if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(11000, 0).UTC(), SourceBucket: b, Entries: entries}); e != nil {
						t.Fatal(e)
					}
					return id
				}
				bid, tid := write(v.base), write(v.target)
				s.sealSegments()
				bp, e := s.planBundleSnapshot(bid)
				if e != nil {
					t.Fatal(e)
				}
				tp, e := s.planBundleSnapshot(tid)
				if e != nil {
					t.Fatal(e)
				}

				var old, preview, baseWire, again bytes.Buffer
				t0 := time.Now()
				a, e := s.exportDeltaMode(bid, tid, &old, true, true)
				oldNS := time.Since(t0).Nanoseconds()
				if e != nil || a.FormatVersion != deltaChangesVersion {
					t.Fatal(e, a.FormatVersion)
				}
				t0 = time.Now()
				bstat, e := s.exportDeltaPreview173(bid, tid, &preview, true, true, true)
				newNS := time.Since(t0).Nanoseconds()
				if e != nil || bstat.FormatVersion != deltaResidualVersion173 {
					t.Fatal(e, bstat.FormatVersion)
				}
				if _, e = s.exportDeltaMode(bid, tid, &again, true, true); e != nil || !bytes.Equal(old.Bytes(), again.Bytes()) {
					t.Fatal("default changed", e)
				}
				again.Reset()
				if _, e = s.exportDeltaPreview173(bid, tid, &again, true, true, true); e != nil || !bytes.Equal(preview.Bytes(), again.Bytes()) {
					t.Fatal("preview nondeterministic", e)
				}
				if _, e = s.exportBundle(bid, &baseWire, true); e != nil {
					t.Fatal(e)
				}
				dir := t.TempDir()
				dst, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				im, e := dst.importBundle(bytes.NewReader(baseWire.Bytes()))
				if e != nil || im.SnapshotID != bid {
					t.Fatal(e, im)
				}
				if e = dst.Close(); e != nil {
					t.Fatal(e)
				}
				path := filepath.Join(t.TempDir(), "preview.zs3d")
				if e = os.WriteFile(path, preview.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
				t0 = time.Now()
				vst, e := verifyDeltaFile(path, dir)
				vetNS := time.Since(t0).Nanoseconds()
				if e != nil || vst.StoredPayloadBytes != bstat.StoredPayloadBytes || vst.TargetUniqueChunks != bstat.TargetUniqueChunks {
					t.Fatal("verify preview", e, vst, bstat)
				}
				// Independently count the materialized base bytes requested by
				// the actual preview parser, distinct from physical/device bytes.
				bs, e := OpenStoreShared(dir)
				if e != nil {
					t.Fatal(e)
				}
				anyScratch := packDataScratch165{limit: cdcMaxChunkSize}
				anyHandle := packHandles{data165: &anyScratch}
				bases := map[[32]byte]uint32{}
				var calls, reads int64
				_, e = readDeltaBundleWithBase(bytes.NewReader(preview.Bytes()), bs.resolveDeltaBase, deltaSink{
					baseManifest: bs.readBundleManifest,
					baseRef:      bs.checkBaseRef,
					baseData173: func(sum [32]byte, n uint32) ([]byte, error) {
						calls++
						reads += int64(n)
						bases[sum] = n
						return bs.verifyDeltaBaseData173(sum, n, &anyHandle)
					},
				})
				anyHandle.close()
				bs.Close()
				if e != nil {
					t.Fatal(e)
				}
				var distinctBytes int64
				for _, n := range bases {
					distinctBytes += int64(n)
				}
				fmt.Printf("MA173BASE %s %s %d %d %d %d\n", v.name, shape, calls, reads, len(bases), distinctBytes)
				oldDir := t.TempDir()
				oldDst, e := OpenStore(oldDir)
				if e != nil {
					t.Fatal(e)
				}
				oldBase, e := oldDst.importBundle(bytes.NewReader(baseWire.Bytes()))
				if e != nil || oldBase.SnapshotID != bid {
					t.Fatal(e, oldBase)
				}
				if e = oldDst.Close(); e != nil {
					t.Fatal(e)
				}
				oldPath := filepath.Join(t.TempDir(), "ordinary.zs3d")
				if e = os.WriteFile(oldPath, old.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
				t0 = time.Now()
				ov, e := verifyDeltaFile(oldPath, oldDir)
				legacyVetNS := time.Since(t0).Nanoseconds()
				if e != nil || ov.TargetUniqueChunks != vst.TargetUniqueChunks {
					t.Fatal(e, ov, vst)
				}
				t0 = time.Now()
				oir, e := importBundleFile(oldDir, oldPath)
				legacyImpNS := time.Since(t0).Nanoseconds()
				if e != nil || oir.SnapshotID != tid || oir.SnapshotReused {
					t.Fatal(e, oir)
				}
				if v.name == "cmark" && shape == "tar" {
					exe := os.Getenv("MA173_OLD")
					if exe == "" {
						t.Fatal("MA173_OLD is required for the old-reader proof")
					}
					out, e := exec.Command(exe, "bundle", "inspect", "-in", path).CombinedOutput()
					if e == nil || !bytes.Contains(out, []byte("unsupported delta bundle format version 3")) {
						t.Fatal("old reader", e, string(out))
					}
					fmt.Printf("MA173OLD refused_version=3\n")
				}
				t0 = time.Now()
				res, e := importBundleFile(dir, path)
				impNS := time.Since(t0).Nanoseconds()
				if e != nil || res.SnapshotID != tid || res.SnapshotReused {
					t.Fatal("fresh import", e, res)
				}
				dst, e = OpenStoreShared(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer dst.Close()
				actual, e := dst.planBundleSnapshot(tid)
				if e != nil {
					t.Fatal(e)
				}
				if !bytes.Equal(actual.frame, tp.frame) || !slices.Equal(actual.plan, tp.plan) {
					t.Fatal("target snapshot identity changed")
				}
				var verified int64
				for _, c := range tp.plan {
					data, _, e := dst.casReadOrVirtual(c.sha)
					if e != nil || len(data) != int(c.length) || sha256.Sum256(data) != c.sha {
						t.Fatal("target chunk", e)
					}
					verified += int64(len(data))
				}
				if v.name == "cmark" && shape == "tar" {
					out := filepath.Join(t.TempDir(), "unmodified.zs3d")
					msg, e := exec.Command(os.Getenv("MA173_OLD"), "bundle", "export", "-store", dir, "-snapshot", tid, "-base-snapshot", bid, "-changes-only", "-out", out).CombinedOutput()
					if e != nil {
						t.Fatal("old ordinary output", e, string(msg))
					}
					raw, e := os.ReadFile(out)
					if e != nil || !bytes.Equal(raw, old.Bytes()) {
						t.Fatal("ordinary archive differs from old writer", e, len(raw), old.Len())
					}
					fmt.Printf("MA173OLD ordinary_writer_bytes_equal=%d\n", len(raw))
				}
				if bp.d.SnapshotID != bid || verified != tp.uniqueBytes {
					t.Fatal("fixture bounds")
				}
				fmt.Printf("MA173WIRE %s %s %d %d %d %d %d %d %d %d %d\n", v.name, shape, a.BundleBytes, bstat.BundleBytes, a.StoredPayloadBytes, bstat.StoredPayloadBytes, oldNS, newNS, vetNS, impNS, verified)
				fmt.Printf("MA173TIME %s %s %d %d %d %d\n", v.name, shape, legacyVetNS, vetNS, legacyImpNS, impNS)
			})
		}
	}
}
