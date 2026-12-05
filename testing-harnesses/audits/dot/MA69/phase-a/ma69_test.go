package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

type ma69Fixture struct {
	Name, Path, Sha256 string
	Bytes              int
	Supported          bool
}

func ma69Fixtures(tb testing.TB) (string, []ma69Fixture) {
	tb.Helper()
	dir := os.Getenv("MA69_FIXTURES")
	if dir == "" {
		tb.Fatal("MA69_FIXTURES is required")
	}
	index, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		tb.Fatal(e)
	}
	var f []ma69Fixture
	if e = json.Unmarshal(index, &f); e != nil {
		tb.Fatal(e)
	}
	return dir, f
}
func ma69Bytes(tb testing.TB, dir string, caseX ma69Fixture) []byte {
	tb.Helper()
	buf, e := os.ReadFile(filepath.Join(dir, caseX.Path))
	if e != nil {
		tb.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(buf)) != caseX.Sha256 || len(buf) != caseX.Bytes {
		tb.Fatal("fixture identity differs")
	}
	return buf
}

type ma69Meter struct {
	io.ReaderAt
	bytes, calls atomic.Int64
}

func (m *ma69Meter) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.ReaderAt.ReadAt(p, off)
	m.bytes.Add(int64(n))
	m.calls.Add(1)
	return n, e
}
func (m *ma69Meter) reset() { m.bytes.Store(0); m.calls.Store(0) }
func ma69Build(tb testing.TB, data []byte) (*Store, *repRoot, *repCanon, *ma69Meter, error) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	src := &ma69Meter{ReaderAt: bytes.NewReader(data)}
	man := manifestV1{ManifestUUID: "ma69-fixture", TotalLength: int64(len(data)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	r, c, e := s.repConstructCanon(man, src, 0, nil, true)
	if c != nil {
		tb.Cleanup(func() { c.close() })
	}
	return s, r, c, src, e
}
func ma69Env(tb testing.TB, s *Store, rr *repRoot, c *repCanon) (*repEnv, *repCall, *ma69Meter) {
	tb.Helper()
	body := &ma69Meter{ReaderAt: c.File}
	env := &repEnv{Src: s.newRepSource(rr.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(64 << 20), Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
		if h != c.SHA || n != c.Size {
			return nil, errRepMissing
		}
		return body, nil
	}}
	call, e := env.open(rr.Rep)
	if e != nil {
		tb.Fatal(e)
	}
	return env, call, body
}

type ma69Span struct {
	kind string
	a, n int64
}

func ma69Ranges(t *exeTables, total int64) []ma69Span {
	var out []ma69Span
	add := func(label string, a, n int64) {
		a = min(max(0, a), total-1)
		out = append(out, ma69Span{label, a, min(n, total-a)})
	}
	add("raw-4k", 0, 4096)
	for _, r := range t.regions {
		if r.code && r.size > 8*exeBlock {
			add("code-early-4k", r.off+2*exeBlock+512, 4096)
			add("code-mid-4k", r.off+2*exeBlock+31<<10, 4096)
			add("code-late-4k", r.off+2*exeBlock+58<<10, 4096)
			add("code-cross-4k", r.off+3*exeBlock-512, 4096)
			add("code-tail-4k", r.off+r.size-2048, 4096)
			add("code-64k", r.off+4*exeBlock+300, 65536)
			break
		}
	}
	for _, r := range t.regions {
		if !r.code && r.size > 8192 {
			add("pointer-4k", r.off+29, 4096)
			break
		}
	}
	add("whole", 0, total)
	return out
}
func TestMA69Native(t *testing.T) {
	dir, fs := ma69Fixtures(t)
	for _, ca := range fs {
		t.Run(ca.Name, func(t *testing.T) {
			raw := ma69Bytes(t, dir, ca)
			s, r, c, src, e := ma69Build(t, raw)
			if !ca.Supported {
				if e == nil || !errors.Is(e, errRepUnsupported) {
					t.Fatalf("expected ordinary unsupported image: %v", e)
				}
				t.Logf("unsupported bytes=%d source_read_B=%d source_calls=%d err=%v", len(raw), src.bytes.Load(), src.calls.Load(), e)
				if os.Getenv("MA69_TIGHT_PREFIX") == "1" && src.bytes.Load() > 2048 {
					t.Fatal("unsupported ELF was staged")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			env, call, body := ma69Env(t, s, r, c)
			tab, _, e := exeLoad(call)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("identities object=%x canonical=%x recipe=%x units=%d exceptions=%d", sha256.Sum256(raw), c.SHA, r.Rep, len(tab.units), len(tab.except))
			for _, p := range ma69Ranges(tab, int64(len(raw))) {
				body.reset()
				var got bytes.Buffer
				e := exeReadRange(call, p.a, p.n, &got)
				if e != nil || !bytes.Equal(got.Bytes(), raw[p.a:p.a+p.n]) {
					t.Fatalf("range %s %d+%d differs: %v", p.kind, p.a, p.n, e)
				}
				t.Logf("range=%s output=%d read_B=%d calls=%d", p.kind, p.n, body.bytes.Load(), body.calls.Load())
				if p.kind == "code-early-4k" && os.Getenv("MA69_TIGHT_CLIP") == "1" && body.bytes.Load() > 8192 {
					t.Fatal("clipped code request consumed an entire restart region")
				}
			}
			n := 0
			g := rand.New(rand.NewPCG(4102, 69))
			for i, rr := range tab.regions {
				points := []int64{0, 1, rr.size - 1}
				for k, delta := range tab.restart[i] {
					points = append(points, int64(k)*exeBlock+int64(delta))
				}
				for _, p := range points {
					for _, shift := range []int64{-9, -4, -1, 0, 1, 4, 9} {
						a := min(max(0, rr.off+p+shift), int64(len(raw))-1)
						m := min(int64(1+g.IntN(96)), int64(len(raw))-a)
						var got bytes.Buffer
						if e := exeReadRange(call, a, m, &got); e != nil || !bytes.Equal(got.Bytes(), raw[a:a+m]) {
							t.Fatalf("boundary %d+%d differs: %v", a, m, e)
						}
						n++
					}
				}
			}
			t.Logf("boundary checks=%d", n)
			if got, sha, e := env.reconstruct(r.Rep, io.Discard); e != nil || got != int64(len(raw)) || sha != sha256.Sum256(raw) {
				t.Fatalf("full proof %d %x %v", got, sha, e)
			}
		})
	}
}
func BenchmarkMA69Normalize(b *testing.B) {
	dir, fs := ma69Fixtures(b)
	for _, ca := range fs {
		if ca.Name != "linux-amd64-v2-linked" && ca.Name != "windows-amd64-v2-stripped" && ca.Name != "gofmt-holdout" {
			continue
		}
		raw := ma69Bytes(b, dir, ca)
		im, e := exeParse(raw)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(ca.Name, func(b *testing.B) {
			src := make([]byte, len(raw))
			b.ReportAllocs()
			for b.Loop() {
				copy(src, raw)
				if _, e := exeNormalize(src, im); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkMA69Construction(b *testing.B) {
	dir, fs := ma69Fixtures(b)
	for _, ca := range fs {
		if ca.Name != "linux-amd64-v2-linked" && ca.Name != "gofmt-holdout" {
			continue
		}
		raw := ma69Bytes(b, dir, ca)
		b.Run(ca.Name, func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			man := manifestV1{ManifestUUID: "ma69-bench", TotalLength: int64(len(raw)), ObjectSHA256: ca.Sha256}
			b.ReportAllocs()
			for b.Loop() {
				_, c, e := s.repConstructCanon(man, bytes.NewReader(raw), 0, nil, true)
				if e != nil {
					b.Fatal(e)
				}
				c.close()
			}
		})
	}
}
func BenchmarkMA69Reads(b *testing.B) {
	dir, fs := ma69Fixtures(b)
	for _, ca := range fs {
		if ca.Name != "linux-amd64-v2-linked" && ca.Name != "gofmt-holdout" {
			continue
		}
		raw := ma69Bytes(b, dir, ca)
		s, r, c, _, e := ma69Build(b, raw)
		if e != nil {
			b.Fatal(e)
		}
		_, call, body := ma69Env(b, s, r, c)
		tab, _, e := exeLoad(call)
		if e != nil {
			b.Fatal(e)
		}
		for _, p := range ma69Ranges(tab, int64(len(raw))) {
			b.Run(ca.Name+"/"+p.kind, func(b *testing.B) {
				body.reset()
				b.ReportAllocs()
				for b.Loop() {
					call.work = nil
					if e := exeReadRange(call, p.a, p.n, io.Discard); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(body.bytes.Load())/float64(b.N), "body_B/op")
				b.ReportMetric(float64(body.calls.Load())/float64(b.N), "body_calls/op")
			})
		}
	}
}
