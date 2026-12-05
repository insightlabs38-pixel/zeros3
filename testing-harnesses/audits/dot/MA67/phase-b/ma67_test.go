package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type ma67Meter struct {
	io.ReaderAt
	calls, bytes atomic.Int64
}

func (m *ma67Meter) ReadAt(p []byte, off int64) (int, error) {
	m.calls.Add(1)
	n, e := m.ReaderAt.ReadAt(p, off)
	m.bytes.Add(int64(n))
	return n, e
}

func ma67ZIP(tb testing.TB, nf, big int) []byte {
	tb.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	var block [64 << 10]byte
	rng := rand.New(rand.NewPCG(30451, 85))
	for k := range block {
		block[k] = byte(rng.Uint64())
	}
	for i := range nf {
		method := uint16(zip.Store)
		if i%3 == 2 {
			method = zip.Deflate
		}
		f, e := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("sample/%04d-record.dat", i), Method: method})
		if e != nil {
			tb.Fatal(e)
		}
		n := 8724 + i%3*3712
		if i == 1 || (big > 0 && i == nf-2) {
			n = big
		}
		for n > 0 {
			k := min(n, len(block))
			if _, e = f.Write(block[:k]); e != nil {
				tb.Fatal(e)
			}
			n -= k
		}
	}
	if e := w.Close(); e != nil {
		tb.Fatal(e)
	}
	return b.Bytes()
}

func ma67ZIPRep(tb testing.TB) ([]byte, *repCall, []zipSeg, *ma67Meter, func()) {
	tb.Helper()
	d := ma67ZIP(tb, 18, 18<<20)
	// Use the same Store, chunks and proof path as the normal ZIP representation.
	dir := tb.TempDir()
	st, e := OpenStore(dir)
	if e != nil {
		tb.Fatal(e)
	}
	m := manifestV1{TotalLength: int64(len(d)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(d))}
	// The builder accepts a caller-supplied source without needing a duplicate on-disk input.
	root, c, e := st.repConstructCanon(m, bytes.NewReader(d), 0, nil, false)
	if e != nil {
		st.Close()
		tb.Fatal(e)
	}
	meter := &ma67Meter{ReaderAt: c.File}
	env := &repEnv{Src: st.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(64 << 20), Body: func(sha [32]byte, n int64) (io.ReaderAt, error) {
		if sha != c.SHA || n != c.Size {
			return nil, errRepMissing
		}
		return meter, nil
	}}
	call, e := env.open(root.Rep)
	if e != nil {
		tb.Fatal(e)
	}
	segs, e := zipParse(call)
	if e != nil {
		tb.Fatal(e)
	}
	return d, call, segs, meter, func() { c.close(); st.Close() }
}

type ma67Span struct {
	name   string
	off, n int64
}

func ma67Spans(segs []zipSeg, size int64) []ma67Span {
	var big []int
	var def zipSeg
	for i, s := range segs {
		if s.kind == zipSegStored && s.outLen > 16<<20 {
			big = append(big, i)
		}
		if s.kind == zipSegDeflate {
			def = s
		}
	}
	a, z := segs[big[0]], segs[big[1]]
	return []ma67Span{
		{"raw", 0, 12},
		{"stored4k", a.out + 65536, 4096},
		{"rawStored", a.out - 64, 4160},
		{"storedDeflate", a.out + a.outLen - 4096, segs[big[0]+3].out - a.out - a.outLen + 4096},
		{"deflate4k", def.out + 128, 4096},
		{"parallel", a.out + a.outLen - 4096, z.out + 4096 - (a.out + a.outLen - 4096)},
		{"whole", 0, size},
	}
}
func TestMA67ZIP(t *testing.T) {
	d, call, segs, m, close := ma67ZIPRep(t)
	defer close()
	for _, p := range ma67Spans(segs, int64(len(d))) {
		t.Run(p.name, func(t *testing.T) {
			m.calls.Store(0)
			m.bytes.Store(0)
			var b bytes.Buffer
			if e := zipReadRange(call, p.off, p.n, &b); e != nil || !bytes.Equal(b.Bytes(), d[p.off:p.off+p.n]) {
				t.Fatalf("range %d+%d: %v", p.off, p.n, e)
			}
			t.Logf("lane=%s output=%d body_calls=%d body_bytes=%d", p.name, p.n, m.calls.Load(), m.bytes.Load())
			if os.Getenv("MA67_TIGHT_RANGE") == "1" && (p.name == "stored4k" || p.name == "rawStored") && m.bytes.Load() != 4096 {
				t.Fatal("stored slice incurred excess source reads")
			}
		})
	}
	sum := sha256.Sum256(d)
	for range 2 {
		if n, h, e := call.env.reconstruct(call.ID, io.Discard); e != nil || n != int64(len(d)) || h != sum {
			t.Fatalf("whole proof: %d %x %v", n, h, e)
		}
	}
	t.Logf("segments=%d derived_cache_charge=%d", len(segs), call.env.Cache.derived[call.ID].cost)
}
func BenchmarkMA67ZIPRead(b *testing.B) {
	d, call, segs, m, close := ma67ZIPRep(b)
	defer close()
	for _, p := range ma67Spans(segs, int64(len(d))) {
		b.Run(p.name, func(b *testing.B) {
			m.calls.Store(0)
			m.bytes.Store(0)
			b.ReportAllocs()
			for b.Loop() {
				call.work = nil
				if e := zipReadRange(call, p.off, p.n, io.Discard); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(m.calls.Load())/float64(b.N), "body_calls/op")
			b.ReportMetric(float64(m.bytes.Load())/float64(b.N), "body_B/op")
		})
	}
}
func BenchmarkMA67ZIPDirectory(b *testing.B) {
	for _, nf := range []int{3, 384, 1280, 2400} {
		data := ma67ZIP(b, nf, 0)
		b.Run(fmt.Sprint(nf), func(b *testing.B) {
			m := &ma67Meter{ReaderAt: bytes.NewReader(data)}
			b.ReportAllocs()
			for b.Loop() {
				e, cd, err := zipEntries(m, int64(len(data)))
				if err != nil || cd <= 0 || len(e) != nf || !slices.IsSortedFunc(e, func(a, z zipEntry) int {
					if a.lh < z.lh {
						return -1
					}
					if a.lh > z.lh {
						return 1
					}
					return 0
				}) {
					b.Fatalf("directory %d %d %v", len(e), cd, err)
				}
			}
			b.ReportMetric(float64(m.calls.Load())/float64(b.N), "source_calls/op")
			b.ReportMetric(float64(m.bytes.Load())/float64(b.N), "source_B/op")
		})
	}
}

var ma67Temps, ma67Bytes, ma67Blocks int64

func ma67CanonProbe(c *repCanon) {
	if c.File == nil {
		return
	}
	info, e := c.File.Stat()
	if e != nil {
		panic(e)
	}
	ma67Temps++
	ma67Bytes += info.Size()
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		ma67Blocks += st.Blocks * 512
	}
}
func ma67Wrapped(t *testing.T, d []byte, i int) []byte {
	var b bytes.Buffer
	w, _ := gzip.NewWriterLevel(&b, 6)
	w.Name = fmt.Sprintf("sample-%d.dat", i)
	w.ModTime = time.Unix(1700000000, 0)
	_, e := w.Write(d)
	mustOK(t, e)
	mustOK(t, w.Close())
	return b.Bytes()
}
func TestMA67WarmNative(t *testing.T) {
	for _, shape := range []string{"raw", "sibling", "distinct"} {
		t.Run(shape, func(t *testing.T) {
			l := newAuthLab(t)
			const wraps = 5
			for i := 0; i < wraps; i++ {
				seed := uint64(11)
				if shape == "distinct" {
					seed += uint64(i)
				}
				plain := b5Text(seed, 640<<10)
				if i == 0 && shape == "raw" {
					l.put("plain", plain)
				}
				l.put(fmt.Sprintf("object/%d.gz", i), ma67Wrapped(t, plain, i))
			}
			pol := OptimizePolicy{Profile: "archive", AllowRep: true, Canonical: true, MaxDepth: 2}
			first := l.optimize(pol)
			if first.Canon.CacheHits != 0 || first.Canon.Containers != wraps || first.Canon.Rejected != 0 {
				t.Fatalf("cold %+v", first.Canon)
			}
			for k := 0; k < 4; k++ {
				ma67Temps, ma67Bytes, ma67Blocks = 0, 0, 0
				warm := l.optimize(pol)
				if warm.Canon.CacheHits != wraps || warm.Canon.Streams != first.Canon.Streams || warm.Planned.Bytes != first.Planned.Bytes {
					t.Fatalf("plan mismatch %+v vs %+v", first.Canon, warm.Canon)
				}
				t.Logf("sample=%d warm=%d temporary_files=%d temporary_logical_B=%d temporary_allocated_B=%d canon_seconds=%.9f planned=%d", k, warm.Canon.CacheHits, ma67Temps, ma67Bytes, ma67Blocks, warm.Canon.Seconds, warm.Planned.Bytes)
				if os.Getenv("MA67_TIGHT_GZIP") == "1" {
					expected := map[string]int64{"raw": 0, "sibling": 1, "distinct": wraps}[shape]
					if ma67Temps != expected {
						t.Fatalf("got %d temporary streams, expected %d", ma67Temps, expected)
					}
				}
			}
			pol.Apply = true
			apply := l.optimize(pol)
			if apply.Canon.CacheHits != wraps || apply.Failed != 0 || shape != "distinct" && apply.Applied == 0 {
				t.Fatalf("apply hits=%d failed=%d applied=%d", apply.Canon.CacheHits, apply.Failed, apply.Applied)
			}
			records := map[string]string{}
			for k, r := range b8Forms(t, l) {
				if r != nil {
					copy := *r
					copy.Gen = 0
					if r.Root != nil {
						root := *r.Root
						root.ManifestUUID = "reproducible-fixture"
						copy.Root = &root
					}
					rb, err := copy.marshal()
					mustOK(t, err)
					records[k] = fmt.Sprintf("%x", sha256.Sum256(rb))
				}
			}
			desc, e := json.Marshal(records)
			mustOK(t, e)
			t.Logf("authority_fingerprints=%x applied=%d", sha256.Sum256(desc), apply.Applied)
			l.exact("apply")
			l.verifyOK("apply")
			l.reclaim()
			l.close()
			l.open()
			l.exact("reopen")
			l.verifyOK("reopen")
		})
	}
}

func BenchmarkMA67ZIPBuild(b *testing.B) {
	for _, ca := range []struct {
		label  string
		n, big int
	}{
		{"mixed-18", 18, 0}, {"two-large-stored", 18, 18 << 20},
	} {
		data := ma67ZIP(b, ca.n, ca.big)
		m := manifestV1{TotalLength: int64(len(data)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
		b.Run(ca.label, func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			var same [32]byte
			b.ReportAllocs()
			for b.Loop() {
				root, c, e := s.repConstructCanon(m, bytes.NewReader(data), 0, nil, false)
				if e != nil {
					b.Fatal(e)
				}
				c.close()
				if same == ([32]byte{}) {
					same = root.Rep
				}
				if same != root.Rep {
					b.Fatal("non-reproducible root")
				}
			}
			b.Logf("recipe_root=%x", same)
		})
	}
}
