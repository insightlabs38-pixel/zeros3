package main

import (
	"archive/tar"
	"bytes"
	"compress/flate"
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
func TestMA175Transport(t *testing.T) {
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

				var baseArchive bytes.Buffer
				if _, e = s.exportBundle(bid, &baseArchive, true); e != nil {
					t.Fatal(e)
				}
				target, e := s.planBundleSnapshot(tid)
				if e != nil {
					t.Fatal(e)
				}
				for _, residual := range []bool{false, true} {
					var native bytes.Buffer
					shapeStats, e := s.exportDeltaPreview173(bid, tid, &native, true, true, residual)
					if e != nil {
						t.Fatal(e)
					}
					original := native.Bytes()
					mustEqual := sha256.Sum256(original)
					for rep := range 6 {
						for n := range 4 {
							mode := (rep + n) % 4
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							var wrapped bytes.Buffer
							at := time.Now()
							if mode != 2 {
								level := flate.BestSpeed
								if mode == 1 {
									level = flate.DefaultCompression
								}
								if e = wrapMeta175(&wrapped, bytes.NewReader(original), level); e != nil {
									t.Fatal(e)
								}
							} else {
								w, e := gzip.NewWriterLevel(&wrapped, gzip.DefaultCompression)
								if e != nil {
									t.Fatal(e)
								}
								if _, e = w.Write(original); e != nil {
									t.Fatal(e)
								}
								if e = w.Close(); e != nil {
									t.Fatal(e)
								}
							}
							enc := time.Since(at).Nanoseconds()
							openReader := func() (io.Reader, func() error) {
								if mode != 2 {
									r, e := unwrapMetaMode175(bytes.NewReader(wrapped.Bytes()), mode == 3)
									if e != nil {
										t.Fatal(e)
									}
									return r, func() error { return nil }
								}
								g, e := gzip.NewReader(bytes.NewReader(wrapped.Bytes()))
								if e != nil {
									t.Fatal(e)
								}
								return g, g.Close
							}
							at = time.Now()
							r, closeFn := openReader()
							if _, e = io.Copy(io.Discard, r); e != nil {
								t.Fatal(e)
							}
							if e = closeFn(); e != nil {
								t.Fatal(e)
							}
							dec := time.Since(at).Nanoseconds()
							runtime.ReadMemStats(&b)
							r, closeFn = openReader()
							restored, e := io.ReadAll(io.LimitReader(r, int64(len(original))+1))
							if e != nil || !bytes.Equal(restored, original) || sha256.Sum256(restored) != mustEqual {
								t.Fatal("transport changed the archive", mode, e)
							}
							if e = closeFn(); e != nil {
								t.Fatal(e)
							}
							fmt.Printf("MA175TRANSPORT %s %s %t %d %d %d %d %d %d %d\n", v.name, shape, residual, rep, mode, len(original), wrapped.Len(), enc, dec, b.TotalAlloc-a.TotalAlloc)
							if rep == 0 && mode == 3 && v.name == "jq" && shape == "tree" {
								pr, pw := io.Pipe()
								defer pr.Close()
								done := make(chan error, 1)
								go func() {
									e := wrapMeta175(pw, bytes.NewReader(original), flate.BestSpeed)
									pw.CloseWithError(e)
									done <- e
								}()
								pipe, e := unwrapMeta175(pr)
								if e != nil {
									t.Fatal(e)
								}
								h := sha256.New()
								if _, e = io.Copy(h, pipe); e != nil {
									t.Fatal(e)
								}
								if e = <-done; e != nil || [32]byte(h.Sum(nil)) != mustEqual {
									t.Fatal("pipe round trip", e)
								}
								fmt.Printf("MA175PIPE %s exact=%d\n", shape, len(original))
								bad := bytes.Clone(original)
								bad[len(bad)-1] ^= 1
								var transport bytes.Buffer
								if e = wrapMeta175(&transport, bytes.NewReader(bad), flate.BestSpeed); e != nil {
									t.Fatal(e)
								}
								badReader, e := unwrapMeta175(bytes.NewReader(transport.Bytes()))
								if e != nil {
									t.Fatal(e)
								}
								_, e = readDeltaBundleWithBase(badReader, s.resolveDeltaBase, deltaSink{
									baseManifest: s.readBundleManifest, baseRef: s.checkBaseRef,
									baseData173: func(sum [32]byte, n uint32) ([]byte, error) { b, _, e := s.casReadOrVirtual(sum); return b, e },
								})
								if e == nil || !strings.Contains(e.Error(), "whole") {
									t.Fatalf("native bad footer was not rejected by its own check: %v", e)
								}
								fmt.Printf("MA175NATIVE original_footer_rejected=%t\n", e != nil)

							}
							if rep == 0 && mode == 3 {
								check, closeFn := openReader()
								verified, e := readDeltaBundleWithBase(check, s.resolveDeltaBase, deltaSink{
									baseManifest: s.readBundleManifest, baseRef: s.checkBaseRef,
									baseData173: func(sha [32]byte, n uint32) ([]byte, error) {
										raw, _, e := s.casReadOrVirtual(sha)
										return raw, e
									},
								})
								if e != nil || verified.BundleBytes != shapeStats.BundleBytes || verified.TargetUniqueChunks != shapeStats.TargetUniqueChunks {
									t.Fatal(e, verified)
								}
								if e = closeFn(); e != nil {
									t.Fatal(e)
								}
								dest, e := OpenStore(t.TempDir())
								if e != nil {
									t.Fatal(e)
								}
								if _, e = dest.importBundle(bytes.NewReader(baseArchive.Bytes())); e != nil {
									t.Fatal(e)
								}
								check, closeFn = openReader()
								result, e := dest.importDeltaBundle(check)
								if e != nil || result.SnapshotID != tid || result.SnapshotReused {
									t.Fatal(e, result)
								}
								if e = closeFn(); e != nil {
									t.Fatal(e)
								}
								got, e := dest.planBundleSnapshot(tid)
								if e != nil {
									t.Fatal(e)
								}
								if !bytes.Equal(got.frame, target.frame) || !slices.Equal(got.plan, target.plan) {
									t.Fatal("round trip not exact")
								}
								if e = dest.Close(); e != nil {
									t.Fatal(e)
								}
							}
						}
					}
				}
			})
		}
	}
}
