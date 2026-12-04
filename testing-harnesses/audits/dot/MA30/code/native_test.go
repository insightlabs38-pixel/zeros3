package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

type ma30Case struct {
	name, key string
	kind      repKind
}

var ma30Cases = []ma30Case{{"SQLiteShape", "shape.db", repKindSQLite}, {"SQLiteField", "field.db", repKindSQLite}, {"CARv1", "fixture.car", repKindCAR}, {"CARv2", "fixture2.car", repKindCAR}, {"TAR", "raw-wide.tar", repKindConcat}}

func ma30Payload(c ma30Case) ([]byte, error) {
	switch c.name {
	case "SQLiteShape":
		return repTestSQLite(1200, 4096, 330), nil
	case "SQLiteField":
		return os.ReadFile(os.Getenv("MA30_SQLITE"))
	case "CARv1", "CARv2":
		blocks := repTestBlocks(8192, 320, 331)
		if c.name == "CARv1" {
			for i := 29; i < len(blocks); i += 29 {
				blocks[i] = blocks[i-1]
			}
		}
		a := repTestCAR(blocks)
		if c.name == "CARv2" {
			a = repTestCARv2(a, blocks)
		}
		return a, nil
	case "TAR":
		p, _, e := ma30TarPayload()
		return p, e
	}
	return nil, fmt.Errorf("unknown fixture")
}

func ma30Store(tb testing.TB, c ma30Case) (*Store, manifestV1, []byte) {
	tb.Helper()
	where := os.Getenv("MA30_FIXTURES")
	if c.name == "TAR" {
		where = os.Getenv("MA30_TAR")
	}
	if where == "" {
		tb.Skip("require native fixtures")
	}
	s, e := OpenStore(where)
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	s.setRepMode(repModePrefer)
	_, m, e := s.HeadObject("b", c.key)
	if e != nil {
		tb.Fatal(e)
	}
	p, e := ma30Payload(c)
	if e != nil || int64(len(p)) != m.TotalLength {
		tb.Fatal(c.name, len(p), e)
	}
	return s, m, p
}

func TestMA30MakeFixtures(t *testing.T) {
	dir := os.Getenv("MA30_FIXTURES")
	if dir == "" || os.Getenv("MA30_MAKE") != "yes" {
		t.Skip("explicit fixture generation")
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, c := range ma30Cases[:4] {
		p, e := ma30Payload(c)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", c.key, p, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", c.key)
		if e != nil {
			t.Fatal(e)
		}
		root, e := s.loadRepRoot(m.ManifestUUID)
		if e != nil {
			t.Fatal(c.name, e)
		}
		src := s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		r, e := env.load(root.Rep, 1, nil)
		if e != nil || r.Kind != c.kind {
			t.Fatal(c.name, r, e)
		}
		if c.name == "CARv2" {
			cr, e := carOf(env.call(root.Rep, r, 1, nil, nil))
			if e != nil || cr.indexMode != carIndexDerived {
				t.Fatal("expected derived CARv2 index", e)
			}
			t.Logf("CARv2 derived header=%t refs=%d", cr.hdrExact == nil, len(cr.refs))
		}
		src.close()
		t.Logf("MA30FIXTURE %s %d %x", c.name, len(p), sha256.Sum256(p))
	}
	s.Close()
	o := defaultCompactOptions()
	o.TargetBytes, o.MinBytes = 8<<20, 1
	if _, e = compactStore(dir, o); e != nil {
		t.Fatal(e)
	}
}

func ma30Read(s *Store, m manifestV1, r byteRange, p []byte) error {
	rd, e := s.repOpenReader(m, r)
	if e != nil {
		return e
	}
	if rd == nil {
		return fmt.Errorf("direct native reader missing")
	}
	defer rd.close()
	at := r.start
	for {
		data, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		end := at + int64(len(data))
		if end > r.end+1 || !bytes.Equal(data, p[at:end]) {
			return fmt.Errorf("output does not match at %d", at)
		}
		at = end
	}
	if at != r.end+1 {
		return fmt.Errorf("short read at %d", at)
	}
	return nil
}

func ma30Ranges(c ma30Case, p []byte) []byteRange {
	size := int64(len(p))
	mid := size / 2
	late := size - size/12
	if c.name == "TAR" {
		mid = 60512
		late = 41106403
	}
	return []byteRange{{0, 61}, {mid, mid + 4095}, {late, late + 4095}, {size - 4096, size - 1}, {0, size - 1}}
}

func TestMA30ExactNative(t *testing.T) {
	for _, c := range ma30Cases {
		t.Run(c.name, func(t *testing.T) {
			s, m, p := ma30Store(t, c)
			var obs []repReadStats
			repSourceObserver = func(v repReadStats, _ repCodecTrace) { obs = append(obs, v) }
			t.Cleanup(func() { repSourceObserver = nil })
			for i, r := range ma30Ranges(c, p) {
				if i == 0 {
					s.repCache().purge()
				}
				obs = nil
				if e := ma30Read(s, m, r, p); e != nil {
					t.Fatal(i, e)
				}
				if len(obs) == 0 {
					t.Fatal("no physical observer receipt", i)
				}
				var a repReadStats
				for _, v := range obs {
					a.Chunks += v.Chunks
					a.StoredBytes += v.StoredBytes
					a.LogicalBytes += v.LogicalBytes
				}
				t.Logf("MA30BYTES %s %d %x", c.name, i, sha256.Sum256(p[r.start:r.end+1]))
				t.Logf("MA30IO %s %d %d %d %d", c.name, i, a.Chunks, a.StoredBytes, a.LogicalBytes)
			}
		})
	}
}

func TestMA30VerifiedCacheLength(t *testing.T) {
	p := []byte("ordinary checked component")
	id := sha256.Sum256(p)
	for _, s := range []*storeRepSource{{last: id, lastD: p}, {pre: map[[32]byte][]byte{id: p}}, {mem: map[[32]byte][]byte{id: p}}} {
		for _, n := range []int64{-1, int64(len(p))} {
			b, e := s.chunk(id, n)
			if e != nil || !bytes.Equal(b, p) {
				t.Fatal(n, e)
			}
		}
		if _, e := s.chunk(id, int64(len(p)+1)); !errors.Is(e, errRepMismatch) {
			t.Fatal("cache hit accepted a length that differs from content", e)
		}
	}
}

func BenchmarkMA30Native(b *testing.B) {
	for _, c := range ma30Cases {
		b.Run(c.name, func(b *testing.B) {
			s, m, p := ma30Store(b, c)
			r := ma30Ranges(c, p)
			for _, x := range []struct {
				name           string
				rangeIndex     int
				cold, parallel bool
			}{
				{"Cold4K", 1, true, false}, {"Warm4K", 1, false, true}, {"Tail4K", 2, false, true}, {"WarmWhole", 4, false, false},
			} {
				b.Run(x.name, func(b *testing.B) {
					base := r[x.rangeIndex]
					verify := func(i int) error {
						if x.cold {
							s.repCache().purge()
						}
						rr := base
						if !strings.Contains(x.name, "Whole") {
							d := int64(i % 53)
							rr.start += d
							rr.end += d
						}
						return ma30Read(s, m, rr, p)
					}
					if e := verify(0); e != nil {
						b.Fatal(e)
					}
					b.ReportAllocs()
					b.SetBytes(base.end - base.start + 1)
					b.ResetTimer()
					if x.parallel {
						var turn atomic.Uint64
						b.RunParallel(func(pb *testing.PB) {
							for pb.Next() {
								if e := verify(int(turn.Add(1))); e != nil {
									b.Error(e)
									return
								}
							}
						})
					} else {
						for i := 0; i < b.N; i++ {
							if e := verify(i); e != nil {
								b.Fatal(e)
							}
						}
					}
				})
			}
		})
	}
}
