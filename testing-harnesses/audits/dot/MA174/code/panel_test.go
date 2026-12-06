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
	"path/filepath"
	"runtime"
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
func TestMA174NativeEncoderAblation(t *testing.T) {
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
				var canonical bytes.Buffer
				testDeltaMode174 = 0
				base, e := s.exportDeltaPreview173(bid, tid, &canonical, true, true, true)
				if e != nil || base.FormatVersion != deltaResidualVersion173 {
					t.Fatal(e, base.FormatVersion)
				}
				baseBytes := sha256.Sum256(canonical.Bytes())
				var ref [4][32]byte
				var refSet [4]bool
				for rep := range 4 {
					for p := range 4 {
						mode := (rep + p) % 4
						testDeltaMode174 = uint8(mode)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						h := sha256.New()
						st, e := s.exportDeltaPreview173(bid, tid, h, true, true, true)
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&after)
						if e != nil || st.TargetUniqueChunks != base.TargetUniqueChunks || st.BaseReusedChunks != base.BaseReusedChunks {
							t.Fatal(e, st)
						}
						check := [32]byte(h.Sum(nil))
						if mode < 2 && check != baseBytes {
							t.Fatal("dense reuse changed the archive")
						}
						if refSet[mode] && check != ref[mode] {
							t.Fatal("output was unstable across repetitions", mode)
						}
						ref[mode], refSet[mode] = check, true
						if mode == 3 && st.BundleBytes*100 > base.BundleBytes*102 {
							t.Fatalf("protected %s/%s wire grew from %d to %d", v.name, shape, base.BundleBytes, st.BundleBytes)
						}
						if rep == 0 {
							var real bytes.Buffer
							if _, e = s.exportDeltaPreview173(bid, tid, &real, true, true, true); e != nil {
								t.Fatal(e)
							}
							if sha256.Sum256(real.Bytes()) != check {
								t.Fatal("capture differs")
							}
							store := s
							verified, e := readDeltaBundleWithBase(bytes.NewReader(real.Bytes()), store.resolveDeltaBase, deltaSink{
								baseManifest: store.readBundleManifest, baseRef: store.checkBaseRef,
								baseData173: func(sum [32]byte, n uint32) ([]byte, error) {
									b, _, e := store.casReadOrVirtual(sum)
									return b, e
								},
							})
							if e != nil || verified.TargetUniqueChunks != int64(len(tp.plan)) || verified.BundleBytes != st.BundleBytes {
								t.Fatal(e, verified)
							}
						}
						fmt.Printf("MA174ENC %s %s %d %d %d %d %d %d\n", v.name, shape, rep, mode, base.BundleBytes, st.BundleBytes, ns, after.TotalAlloc-before.TotalAlloc)
					}
				}
				wantGuarded := 0
				if bp.uniqueBytes >= 512<<10 {
					wantGuarded = 2
				}
				if ref[3] != ref[wantGuarded] {
					t.Fatal("guarded mode did not use intended density")
				}
				testDeltaMode174 = 0
				if st, e := s.exportDeltaMode(bid, tid, io.Discard, true, true); e != nil || st.FormatVersion != deltaChangesVersion {
					t.Fatal(e, st)
				}
			})
		}
	}
}
