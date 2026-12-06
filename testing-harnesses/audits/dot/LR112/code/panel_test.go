package main

import (
	"archive/tar"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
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
func TestLR112MetadataPricing(t *testing.T) {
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
				var baseFrames bytes.Buffer
				baseFrames.Write(bp.frame)
				if e = s.writeBundleManifestRecords(&baseFrames, bp.refs); e != nil {
					t.Fatal(e)
				}
				dict := baseFrames.Bytes()[max(0, baseFrames.Len()-(32<<10)):]
				for _, residual := range []bool{false, true} {
					var file bytes.Buffer
					st, e := s.exportDeltaPreview173(bid, tid, &file, true, true, residual)
					if e != nil {
						t.Fatal(e)
					}
					in := file.Bytes()
					h, e := parseDeltaHeader(in[:deltaHeaderSize])
					if e != nil {
						t.Fatal(e)
					}
					pos := deltaHeaderSize + int(h.descLen)
					ends := []int{pos}
					for range int(h.manifests) {
						if pos+bundleManifestHdr > len(in) {
							t.Fatal("native metadata geometry")
						}
						n := int(binary.BigEndian.Uint32(in[pos+68:]))
						pos += bundleManifestHdr + n
						if pos > len(in) {
							t.Fatal("native manifest bounds")
						}
						ends = append(ends, pos)
					}
					metadata := in[deltaHeaderSize:pos]
					for rep := range 4 {
						var packed bytes.Buffer
						now := time.Now()
						enc, e := gzip.NewWriterLevel(&packed, gzip.DefaultCompression)
						if e != nil {
							t.Fatal(e)
						}
						if _, e = enc.Write(in); e != nil {
							t.Fatal(e)
						}
						if e = enc.Close(); e != nil {
							t.Fatal(e)
						}
						encodeNS := time.Since(now).Nanoseconds()
						now = time.Now()
						r, e := gzip.NewReader(bytes.NewReader(packed.Bytes()))
						if e != nil {
							t.Fatal(e)
						}
						b, e := io.ReadAll(io.LimitReader(r, int64(len(in))+1))
						cerr := r.Close()
						if e != nil || cerr != nil || !bytes.Equal(in, b) {
							t.Fatal("gzip transport replay differs", e, cerr)
						}
						fmt.Printf("LR112WHOLE %s %s %t %d %d %d %d %d\n", v.name, shape, residual, rep, len(in), packed.Len(), encodeNS, time.Since(now).Nanoseconds())
					}

					verified, e := readDeltaBundleWithBase(bytes.NewReader(in), s.resolveDeltaBase, deltaSink{
						baseManifest: s.readBundleManifest, baseRef: s.checkBaseRef,
						baseData173: func(k [32]byte, n uint32) ([]byte, error) { b, _, e := s.casReadOrVirtual(k); return b, e },
					})
					if e != nil || verified.BundleBytes != st.BundleBytes {
						t.Fatal(e, verified)
					}
					fmt.Printf("LR112SHAPE %s %s %t %d %d %d %d %d\n", v.name, shape, residual, st.BundleBytes, len(metadata), h.descLen, h.manifests, st.StoredPayloadBytes)
					for _, panel := range []struct {
						name         string
						limit, level int
						dict         []byte
					}{
						{"per-record", 0, flate.DefaultCompression, nil},
						{"32k-fast", 32 << 10, flate.BestSpeed, nil},
						{"32k", 32 << 10, flate.DefaultCompression, nil},
						{"128k", 128 << 10, flate.DefaultCompression, nil},
						{"512k", 512 << 10, flate.DefaultCompression, nil},
						{"32k-base", 32 << 10, flate.DefaultCompression, dict},
						{"128k-base", 128 << 10, flate.DefaultCompression, dict},
					} {
						var groups [][]byte
						if panel.limit == 0 {
							begin := deltaHeaderSize
							for _, end := range ends {
								groups = append(groups, in[begin:end])
								begin = end
							}
						} else {
							for p := 0; p < len(metadata); p += panel.limit {
								groups = append(groups, metadata[p:min(p+panel.limit, len(metadata))])
							}
						}
						type page struct {
							payload []byte
							decoded int
							zip     bool
						}
						for rep := range 4 {
							runtime.GC()
							var m0, m1 runtime.MemStats
							runtime.ReadMemStats(&m0)
							start := time.Now()
							out := make([]page, 0, len(groups))
							var enc *flate.Writer
							var buf bytes.Buffer
							price := 0
							if panel.dict != nil {
								price += 32
							} // charge one exact derived dictionary digest
							for _, g := range groups {
								buf.Reset()
								if enc == nil {
									if panel.dict != nil {
										enc, e = flate.NewWriterDict(&buf, panel.level, panel.dict)
									} else {
										enc, e = flate.NewWriter(&buf, panel.level)
									}
									if e != nil {
										t.Fatal(e)
									}
								} else {
									enc.Reset(&buf)
								}
								if _, e = enc.Write(g); e != nil {
									t.Fatal(e)
								}
								if e = enc.Close(); e != nil {
									t.Fatal(e)
								}
								p := page{payload: g, decoded: len(g)}
								if buf.Len() < len(g) {
									p.payload = bytes.Clone(buf.Bytes())
									p.zip = true
								}
								out = append(out, p)
								price += 9 + len(p.payload) // logical length, stored length, method
							}
							encodeNS := time.Since(start).Nanoseconds()
							var restored bytes.Buffer
							start = time.Now()
							for _, p := range out {
								if !p.zip {
									restored.Write(p.payload)
									continue
								}
								var r io.ReadCloser
								b := bytes.NewReader(p.payload)
								if panel.dict != nil {
									r = flate.NewReaderDict(b, panel.dict)
								} else {
									r = flate.NewReader(b)
								}
								n, e := io.Copy(&restored, io.LimitReader(r, int64(p.decoded)+1))
								closeErr := r.Close()
								if e != nil || closeErr != nil || n != int64(p.decoded) || b.Len() != 0 {
									t.Fatal("metadata group replay", e, closeErr, n, b.Len())
								}
							}
							decodeNS := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&m1)
							if !bytes.Equal(restored.Bytes(), metadata) {
								t.Fatal("metadata bytes changed")
							}
							wire := st.BundleBytes - int64(len(metadata)) + int64(price)
							fmt.Printf("LR112PRICE %s %s %t %s %d %d %d %d %d %d %d %d\n", v.name, shape, residual, panel.name, rep, len(groups), len(metadata), price, wire, encodeNS, decodeNS, m1.TotalAlloc-m0.TotalAlloc)
						}
					}
				}
			})
		}
	}
}
