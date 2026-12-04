package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

type lr19Case struct {
	path, key string
	files     int
	seed      int64
}

var lr19Cases = []lr19Case{{"small", "raw-small.tar", 4, 9123}, {"wide", "raw-wide.tar", 140, 9157}}

func lr19Payload(c lr19Case) ([]byte, []int64, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	rng := rand.New(rand.NewSource(c.seed))
	var offsets []int64
	p := make([]byte, 350<<10)
	for i := 0; i < c.files; i++ {
		n := (282 + i%13) << 10
		if _, e := rng.Read(p[:n]); e != nil {
			return nil, nil, e
		}
		if e := tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("part-%03d.dat", i), Size: int64(n), Mode: 0600, Format: tar.FormatUSTAR}); e != nil {
			return nil, nil, e
		}
		offsets = append(offsets, int64(buf.Len()+60000+(i%17)*129))
		if _, e := tw.Write(p[:n]); e != nil {
			return nil, nil, e
		}
	}
	if e := tw.Close(); e != nil {
		return nil, nil, e
	}
	return buf.Bytes(), offsets, nil
}

func TestLR19MakeFixtures(t *testing.T) {
	dir := os.Getenv("LR19_FIXTURES")
	if dir == "" || os.Getenv("LR19_MAKE") != "yes" {
		t.Skip("explicit fixture generation only")
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for _, c := range lr19Cases {
		p, _, e := lr19Payload(c)
		if e != nil {
			t.Fatal(e)
		}
		store := filepath.Join(dir, c.path)
		s, e := OpenStore(store)
		if e != nil {
			t.Fatal(e)
		}
		s.setRepMode(repModePrefer)
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", c.key, p, "application/x-tar", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", c.key)
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.loadRepRoot(m.ManifestUUID)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("LR19FIXTURE %s bytes=%d descriptors=%d payload=%x", c.path, len(p), len(r.Descs), sha256.Sum256(p))
		if c.path == "wide" && len(r.Descs) < 128 {
			t.Fatal("native selector would not use compact layout")
		}
		s.Close()
		o := defaultCompactOptions()
		o.TargetBytes, o.MinBytes = 8<<20, 1
		if _, e = compactStore(store, o); e != nil {
			t.Fatal(e)
		}
	}
}

func lr19SetupCase(tb testing.TB, c lr19Case) (*Store, manifestV1, []byte, []int64) {
	tb.Helper()
	root := os.Getenv("LR19_FIXTURES")
	if root == "" {
		tb.Skip("require fixed native fixture")
	}
	s, e := OpenStore(filepath.Join(root, c.path))
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	s.setRepMode(repModePrefer)
	_, m, e := s.HeadObject("b", c.key)
	if e != nil {
		tb.Fatal(e)
	}
	p, offsets, e := lr19Payload(c)
	if e != nil || int64(len(p)) != m.TotalLength {
		tb.Fatal("fixture bytes", len(p), m.TotalLength, e)
	}
	return s, m, p, offsets
}

func lr19Consume(s *Store, m manifestV1, r byteRange, p []byte) error {
	rd, e := s.repOpenReader(m, r)
	if e != nil {
		return e
	}
	if rd == nil {
		return fmt.Errorf("expected native reader not CDC")
	}
	defer rd.close()
	at := r.start
	for {
		b, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		end := at + int64(len(b))
		if end > r.end+1 || !bytes.Equal(p[at:end], b) {
			return fmt.Errorf("payload differs at %d", at)
		}
		at = end
	}
	if at != r.end+1 {
		return fmt.Errorf("short response at %d", at)
	}
	return nil
}

func TestLR19NativeExact(t *testing.T) {
	for _, c := range lr19Cases {
		t.Run(c.path, func(t *testing.T) {
			s, m, p, offsets := lr19SetupCase(t, c)
			fn := s.repRootPath(m.ManifestUUID)
			b, e := os.ReadFile(fn)
			if e != nil {
				t.Fatal(e)
			}
			old, e := s.loadRepRoot(m.ManifestUUID)
			if e != nil {
				t.Fatal(e)
			}
			canonical, e := old.marshal()
			if e != nil || !bytes.Equal(b, canonical) {
				t.Fatal("native root not canonical", e)
			}
			var obs []repReadStats
			repSourceObserver = func(v repReadStats, _ repCodecTrace) { obs = append(obs, v) }
			t.Cleanup(func() { repSourceObserver = nil })
			for step, rr := range []byteRange{{offsets[0], offsets[0] + 4095}, {offsets[len(offsets)/2], offsets[len(offsets)/2] + 65535}, {offsets[len(offsets)-1], offsets[len(offsets)-1] + 4095}, {0, int64(len(p) - 1)}} {
				s.repCache().dropRoot(m.ManifestUUID)
				obs = nil
				if e := lr19Consume(s, m, rr, p); e != nil {
					t.Fatal(step, e)
				}
				if len(obs) == 0 {
					t.Fatal("no physical stats")
				}
				var total repReadStats
				for _, o := range obs {
					total.Chunks += o.Chunks
					total.StoredBytes += o.StoredBytes
					total.LogicalBytes += o.LogicalBytes
				}
				if total.Chunks < 1 || (step != 3 && total.Chunks > 4) {
					t.Fatal("unexpected physical span", step, total)
				}
				t.Logf("LR19NATIVE %s %d %x %d %d %d", c.path, step, sha256.Sum256(p[rr.start:rr.end+1]), total.Chunks, total.StoredBytes, total.LogicalBytes)
			}
			info, e := os.Stat(fn)
			if e != nil {
				t.Fatal(e)
			}
			cached := s.repCache().getRoot(m.ManifestUUID, repFileSig(info))
			if cached == nil {
				t.Fatal("parsed root was not retained")
			}
			field := reflect.ValueOf(cached).Elem().FieldByName("readOnlyDesc")
			compact := field.IsValid() && !field.IsNil()
			if c.path == "wide" && (os.Getenv("LR19_EXPECT_COMPACT") == "yes") != compact {
				t.Fatal("wrong native layout", compact)
			}
			if c.path == "small" && compact {
				t.Fatal("small root changed path")
			}
			b2, e := os.ReadFile(fn)
			if e != nil || !bytes.Equal(b, b2) {
				t.Fatal("root bytes changed", e)
			}
			t.Logf("LR19STATE %s %t %d %x", c.path, compact, len(old.Descs), sha256.Sum256(b))
		})
	}
}

func BenchmarkLR19Native(b *testing.B) {
	for _, c := range lr19Cases {
		b.Run(c.path, func(b *testing.B) {
			s, m, p, offsets := lr19SetupCase(b, c)
			for _, w := range []string{"Cold4K", "Warm4K", "Warm64K", "WarmWhole"} {
				b.Run(w, func(b *testing.B) {
					n := int64(4 << 10)
					if strings.HasSuffix(w, "64K") {
						n = 64 << 10
					}
					if w == "WarmWhole" {
						n = int64(len(p))
					}
					take := func(i int, drop bool) error {
						if drop {
							s.repCache().dropRoot(m.ManifestUUID)
						}
						at := offsets[i%len(offsets)]
						if n == int64(len(p)) {
							at = 0
						}
						return lr19Consume(s, m, byteRange{at, at + n - 1}, p)
					}
					if e := take(0, false); e != nil {
						b.Fatal(e)
					}
					b.SetBytes(n)
					b.ReportAllocs()
					b.ResetTimer()
					if w == "Cold4K" || w == "WarmWhole" {
						for i := 0; i < b.N; i++ {
							if e := take(i, w == "Cold4K"); e != nil {
								b.Fatal(e)
							}
						}
					} else {
						var step atomic.Uint64
						b.RunParallel(func(pb *testing.PB) {
							for pb.Next() {
								if e := take(int(step.Add(1)), false); e != nil {
									b.Error(e)
									return
								}
							}
						})
					}
				})
			}
		})
	}
}
