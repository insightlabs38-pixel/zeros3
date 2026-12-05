package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func ma38Fixture(t testing.TB) (tiny, archive []byte) {
	t.Helper()
	p := os.Getenv("MA38_FIXTURE")
	if p == "" {
		t.Skip("set MA38_FIXTURE to the checked Zstd release archive")
	}
	var err error
	archive, err = os.ReadFile(p)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(archive)) != "eb33e51f49a15e023950cd7825ca74a4a2b43db8354825ac24fc1b7ee09e6fa3" {
		t.Fatalf("archive read/digest: %v", err)
	}
	gr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		h, e := tr.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag == tar.TypeReg && h.Size >= 64 && h.Size < 1024 {
			tiny, e = io.ReadAll(tr)
			if e != nil || int64(len(tiny)) != h.Size {
				t.Fatalf("tiny archive record: %v", e)
			}
			return
		}
	}
}

func ma38Meta() []metadataKV {
	m := make([]metadataKV, 24)
	for i := range m {
		m[i] = metadataKV{Key: fmt.Sprintf("meta-%02d", i), Value: strings.Repeat("tiny object metadata – entry; ", 9)}
	}
	return m
}

// Native file, exact SHA binding and projection, bypassing only the already
// verified in-memory manifest cache. Host page cache is deliberately warm.
func BenchmarkMA38Native(b *testing.B) {
	tiny, archive := ma38Fixture(b)
	for _, binary := range []bool{false, true} {
		b.Run(fmt.Sprintf("binary-%t", binary), func(b *testing.B) {
			l := newRepLab(b, repModeOff)
			l.s.writeBinaryManifests = binary
			l.put("tiny", tiny)
			l.put("archive", archive)
			l.s.sealSegments()
			l.offline(func() {})
			for _, key := range []string{"tiny", "archive"} {
				entry, man, e := l.s.HeadObject("b", key)
				if e != nil {
					b.Fatal(e)
				}
				if key == "tiny" && len(man.Chunks) != 1 || key == "archive" && len(man.Chunks) < 8 {
					b.Fatalf("wrong shape %s %d", key, len(man.Chunks))
				}
				exact, e := l.s.loadManifestBytes(entry.manifestUUID, entry.manifestSHA256)
				if e != nil || sha256.Sum256(exact) != entry.manifestSHA256 || bytes.HasPrefix(exact, []byte(manifestBinMagic)) != binary {
					b.Fatalf("manifest %s: %v", key, e)
				}
				for _, warm := range []bool{false, true} {
					b.Run(fmt.Sprintf("%s/warm-%t", key, warm), func(b *testing.B) {
						load := l.s.loadServedManifest
						if warm {
							load = l.s.servedManifest
						}
						b.ReportAllocs()
						b.ReportMetric(float64(len(man.Chunks)), "chunks")
						b.ReportMetric(float64(len(exact)), "wireB")
						for b.Loop() {
							got, e := load(entry.manifestUUID, entry.manifestSHA256)
							if e != nil || got.man.TotalLength != man.TotalLength || got.sha != entry.manifestSHA256 || got.chunkCount() != len(man.Chunks) {
								b.Fatalf("native materialization %s: %v", key, e)
							}
						}
					})
				}
			}
		})
	}
}

func BenchmarkMA38SmallParse(b *testing.B) {
	for _, n := range []int{0, 1, 2, 16, 1024, 16384} {
		m := ma8Manifest(n, true)
		for _, binary := range []bool{false, true} {
			raw, e := json.Marshal(m)
			if binary {
				raw, e = encodeBinaryManifest(m)
			}
			if e != nil {
				b.Fatal(e)
			}
			sha := sha256.Sum256(raw)
			b.Run(fmt.Sprintf("rows-%d/binary-%t", n, binary), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					sm, e := parseServedManifest(raw, m.ManifestUUID, sha)
					if e != nil || sm.chunkCount() != n || sm.man.TotalLength != m.TotalLength {
						b.Fatalf("parse: %v", e)
					}
				}
			})
		}
	}
}

func BenchmarkMA38BinaryEncode(b *testing.B) {
	for _, n := range []int{0, 1, 16, 1024} {
		for _, rich := range []bool{false, true} {
			m := ma8Manifest(n, true)
			if rich {
				m.Metadata = ma38Meta()
			}
			want, e := encodeBinaryManifest(m)
			if e != nil {
				b.Fatal(e)
			}
			b.Run(fmt.Sprintf("rows-%d/meta-%t", n, rich), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					got, e := encodeBinaryManifest(m)
					if e != nil || len(got) != len(want) {
						b.Fatalf("encode: %v", e)
					}
				}
			})
		}
	}
}

func TestMA38ExactWire(t *testing.T) {
	for _, n := range []int{0, 1, 2, 16, 1024, 16384} {
		for _, zone := range []int{0, 19800, -34200} {
			m := ma8Manifest(n, true)
			m.CreatedAt = time.Date(2026, 10, 1, 2, 3, 4, 123456789, time.FixedZone("probe", zone))
			m.Metadata = ma38Meta()
			b, e := encodeBinaryManifest(m)
			if e != nil {
				t.Fatal(e)
			}
			sha := sha256.Sum256(b)
			out, e := decodeBinaryManifest(b)
			if e != nil || !out.CreatedAt.Equal(m.CreatedAt) || len(out.Chunks) != n {
				t.Fatalf("wire decode rows=%d: %v", n, e)
			}
			outb, e := encodeBinaryManifest(out)
			if e != nil || !bytes.Equal(b, outb) {
				t.Fatalf("nonidentical wire replay rows=%d: %v", n, e)
			}
			t.Logf("MA38WIRE rows=%d zone=%d bytes=%d sha=%x", n, zone, len(b), sha)
			for _, raw := range [][]byte{b, func() []byte {
				data, e := json.Marshal(m)
				if e != nil {
					t.Fatal(e)
				}
				return data
			}()} {
				d := sha256.Sum256(raw)
				sm, e := parseServedManifest(raw, m.ManifestUUID, d)
				if e != nil || sm.chunkCount() != n || sm.sha != d || sm.man.ETag != m.ETag || sm.man.TotalLength != m.TotalLength {
					t.Fatalf("projection rows=%d: %v", n, e)
				}
				var total int64
				for i, c := range m.Chunks {
					got, e := decodeHexSHA256(c.SHA256)
					if e != nil || got != sm.sum(i) || c.Length != sm.length(i) || sm.start(i) != total || sm.locate(total) != i {
						t.Fatalf("projection row=%d of %d", i, n)
					}
					total += c.Length
				}
			}
		}
	}
}

func TestMA38NativeSigned(t *testing.T) {
	tiny, archive := ma38Fixture(t)
	for _, binary := range []bool{false, true} {
		t.Run(fmt.Sprintf("binary-%t", binary), func(t *testing.T) {
			l := newRepLab(t, repModeOff)
			l.s.writeBinaryManifests = binary
			l.put("tiny", tiny)
			l.put("archive", archive)
			l.s.sealSegments()
			l.offline(func() {})
			server, sign := newTestServerAndSignerFor(t, l.s)
			ts := httptest.NewServer(server)
			defer ts.Close()
			for _, key := range []string{"tiny", "archive"} {
				want := l.want[key]
				for _, part := range []bool{false, true, true} {
					h := map[string]string{}
					code := 200
					body := want
					if part {
						n := min(len(want), 4099)
						h["Range"] = fmt.Sprintf("bytes=3-%d", n-1)
						body = want[3:n]
						code = 206
					}
					r := doSignedRequest(t, ts.Client(), ts.URL, sign, "GET", "/b/"+key, nil, h)
					b, e := io.ReadAll(r.Body)
					r.Body.Close()
					if e != nil || r.StatusCode != code || !bytes.Equal(body, b) {
						t.Fatalf("signed %s status=%d: %v", key, r.StatusCode, e)
					}
				}
			}
			v, e := l.s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("verify %+v: %v", v, e)
			}
			t.Logf("MA38SIGNED binary=%t authenticated=6 deep=ok", binary)
		})
	}
}
