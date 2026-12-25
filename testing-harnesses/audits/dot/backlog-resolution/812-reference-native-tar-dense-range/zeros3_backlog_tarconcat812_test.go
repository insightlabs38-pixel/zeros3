package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type clip812 struct {
	out         bytes.Buffer
	pos, lo, hi int64
}

func (c *clip812) Write(p []byte) (int, error) {
	end := c.pos + int64(len(p))
	if end > c.lo && c.pos < c.hi {
		c.out.Write(p[max(c.lo, c.pos)-c.pos : min(c.hi, end)-c.pos])
	}
	c.pos = end
	return len(p), nil
}
func makeTar812(t *testing.T, root string, second bool) []byte {
	t.Helper()
	paths := []string{filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"), filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")}
	if second {
		paths[1] = filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")
	}
	var input [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		input = append(input, b)
	}
	dbpaths := []string{"/tmp/zs-sqliteprefix800-overflow/overflow-4096-0.sqlite", "/tmp/zs-sqliteprefix800-overflow/overflow-16384-1.sqlite"}
	if second {
		dbpaths = []string{"/tmp/zs-sqlite445-corpus/p4096-3.sqlite", "/tmp/zs-sqliteprefix800-overflow/overflow-16384-0.sqlite"}
	}
	var out bytes.Buffer
	w := tar.NewWriter(&out)
	add := func(name string, b []byte) {
		if e := w.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(b)), Typeflag: tar.TypeReg}); e != nil {
			t.Fatal(e)
		}
		if _, e := w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 48; i++ {
		b := input[i%2]
		n := []int{512, 4096, 32768, 65536}[i%4]
		at := i * 19739 % (len(b) - n)
		add(fmt.Sprintf("ordinary/%03d", i), b[at:at+n])
		if i == 15 || i == 31 {
			q, e := os.ReadFile(dbpaths[i/16])
			if e != nil {
				t.Fatal(e)
			}
			add(fmt.Sprintf("nested/db-%d.sqlite", i), q)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return out.Bytes()
}
func TestBacklogTarConcat812(t *testing.T) {
	rootDir := os.Getenv("ZEROS3_BACKLOG_812_ROOT")
	for _, second := range []bool{false, true} {
		t.Run(fmt.Sprint(second), func(t *testing.T) {
			raw := makeTar812(t, rootDir, second)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "archive.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			ent, man, e := s.HeadObject("b", "archive.tar")
			if e != nil {
				t.Fatal(e)
			}
			rr, e := s.loadRepRoot(ent.manifestUUID)
			if e != nil {
				t.Fatal("native concat root", e)
			}
			if rr.ObjSHA != sha256.Sum256(raw) || rr.ObjSize != int64(len(raw)) {
				t.Fatal("source root identity")
			}
			open := func(cache *repReadCache) (*storeRepSource, *repCall, error) {
				src := s.newRepSource(rr.Descs, nil)
				env := &repEnv{Src: src, Cache: cache, Limits: repProdLimits}
				c, e := env.open(rr.Rep)
				return src, c, e
			}
			src, c, e := open(nil)
			if e != nil {
				t.Fatal(e)
			}
			if c.Rep.Kind != repKindConcat {
				t.Fatal("native top kind", c.Rep.Kind)
			}
			var pos int64
			derived := 0
			firstStored := -1
			var firstDerived int64 = -1
			var firstDerivedLen int64
			var ordinaryOff, ordinaryLen int64
			var storedRunStart, storedRunBytes int64
			for i, m := range c.Rep.Members {
				if m.Role == repDerived {
					derived++
					if firstDerived < 0 {
						firstDerived, firstDerivedLen = pos, m.Size
					}
					if storedRunBytes > ordinaryLen {
						ordinaryOff, ordinaryLen = storedRunStart, storedRunBytes
					}
					storedRunBytes = 0
					storedRunStart = pos + m.Size
				} else if m.Role == repStored {
					if m.Size >= 4096 && firstStored < 0 {
						firstStored = i
					}
					storedRunBytes += m.Size
				}
				pos += m.Size
			}
			if storedRunBytes > ordinaryLen {
				ordinaryOff, ordinaryLen = storedRunStart, storedRunBytes
			}
			if derived < 2 || firstStored < 0 || ordinaryLen < 64<<10 {
				t.Fatal("expected mixed native concat geometry", derived, ordinaryLen)
			}
			src.close()
			spans := []struct {
				name   string
				off, n int64
			}{{"stored-small", ordinaryOff + 512, 4096}, {"stored-dense", ordinaryOff, min(ordinaryLen, 512<<10)}, {"derived-small", firstDerived + 1024, 4096}, {"cross-derived", max(0, firstDerived-64<<10), min(firstDerivedLen+128<<10, int64(len(raw))-max(0, firstDerived-64<<10))}, {"dense-mixed", 0, min(int64(len(raw)), 4<<20)}, {"whole", 0, int64(len(raw))}}
			t.Logf("tarconcat812 archive_bytes=%d parts=%d derived=%d ordinary_runs=%d", len(raw), len(c.Rep.Members), derived, ordinaryLen)
			for _, warm := range []bool{false, true} {
				var cache *repReadCache
				if warm {
					cache = newRepReadCache(8 << 20)
				}
				for _, span := range spans {
					if span.off < 0 || span.n <= 0 || span.off+span.n > int64(len(raw)) {
						t.Fatal("scope", span)
					}
					for rep := 0; rep < 2; rep++ {
						for q := 0; q < 2; q++ {
							mode := (rep + q) % 2
							src, c, e := open(cache)
							if e != nil {
								t.Fatal(e)
							}
							at := time.Now()
							var got []byte
							if mode == 0 {
								w := &clip812{lo: span.off, hi: span.off + span.n}
								n, sum, e := c.env.reconstruct(rr.Rep, w)
								if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
									t.Fatal("whole native proof", e)
								}
								got = w.out.Bytes()
							} else {
								produce, e := repRangeCached(c, span.off, span.n)
								if e != nil {
									t.Fatal(e)
								}
								if produce == nil {
									src.close()
									t.Log("native range unsupported", span.name)
									continue
								}
								var w bytes.Buffer
								if e = produce(&w); e != nil {
									t.Fatal(e)
								}
								got = w.Bytes()
							}
							elapsed := time.Since(at)
							st := src.stats
							src.close()
							if !bytes.Equal(got, raw[span.off:span.off+span.n]) {
								t.Fatal("exact selected bytes", span, mode)
							}
							t.Logf("tarconcat812 fixture=%t warm=%t scope=%s mode=%d rep=%d n=%d chunks=%d stored=%d logical=%d packs=%d wall=%s", second, warm, span.name, mode, rep, span.n, st.Chunks, st.StoredBytes, st.LogicalBytes, len(st.Packs), elapsed)
						}
					}
				}
			}
			// Actual declared original remains exact and verified under native store.
			rd, e := s.repOpenReader(man, byteRange{0, int64(len(raw)) - 1})
			if e != nil || rd == nil {
				t.Fatal("native full stream", e)
			}
			var got []byte
			for {
				p, e := rd.next()
				if e == io.EOF {
					break
				}
				if e != nil {
					rd.close()
					t.Fatal(e)
				}
				got = append(got, p...)
			}
			rd.close()
			if !bytes.Equal(got, raw) {
				t.Fatal("native stream exact")
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep", e, q.Issues)
			}
		})
	}
}
