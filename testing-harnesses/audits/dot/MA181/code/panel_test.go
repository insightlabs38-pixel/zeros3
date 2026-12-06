package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma181RealTrace(t *testing.T, s *Store, family, a, b string) ma180Trace {
	t.Helper()
	root := os.Getenv("LR118_CORPUS")
	if root == "" {
		t.Fatal("set LR118_CORPUS")
	}
	if e := s.CreateBucket("release"); e != nil {
		t.Fatal(e)
	}
	if e := s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	ids := [2]string{"06600000-0000-7000-8000-000000000001", "06600000-0000-7000-8000-000000000002"}
	older, p1 := lr118Capture(t, s, nil, lr118Release(t, root, a), ids[0])
	_, p2 := lr118Capture(t, s, older, lr118Release(t, root, b), ids[1])
	tr := ma180Trace{bytes: map[[32]byte]int{}}
	for i, pages := range [][]lr118Page{p1, p2} {
		raw, e := os.ReadFile(s.snapshotPath(ids[i]))
		if e != nil {
			t.Fatal(e)
		}
		tr.raws = append(tr.raws, raw)
		var v [][32]byte
		for _, p := range pages {
			tr.bytes[p.sum] = len(p.data)
			v = append(v, p.sum)
		}
		tr.visits = append(tr.visits, v)
	}
	// Expand only the later planning horizon so the same anchor split works without look-ahead.
	base := tr.visits[0]
	for len(tr.visits) < 8 {
		tr.visits = append([][][32]byte{base}, tr.visits...)
	}
	tr.visits = append([][][32]byte{base}, tr.visits...)
	return tr
}
func ma181Panel(t *testing.T, s *Store, shape string, tr ma180Trace) {
	t.Helper()
	var want []snapshotSummary
	for _, b := range tr.raws {
		d, _, e := s.decodeStoredSnapshot(b, nil)
		if e != nil {
			t.Fatal(e)
		}
		want = append(want, summarizeSnapshot(d))
	}
	home, e := os.MkdirTemp(s.root, "plain-artifact-")
	if e != nil {
		t.Fatal(e)
	}
	var segs []ma180Segment
	for i, pages := range ma180Groups(tr, 256<<10, true) {
		seg, e := ma180WriteSegment(s, home, i, 256<<10, pages)
		if e != nil {
			t.Fatal(e)
		}
		segs = append(segs, seg)
	}
	if e = ma180SaveManifest(s, home, segs); e != nil {
		t.Fatal(e)
	}
	rawDir := ma180GlobalCopy(t, s, home)
	base, e := ma180GlobalOpen(rawDir)
	if e != nil {
		t.Fatal(e)
	}
	zipped, e := os.MkdirTemp(s.root, "codec-artifact-")
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	encoded := ma181Write(t, s, base, zipped)
	encodeNanos := time.Since(start).Nanoseconds()
	compressed := 0
	for _, q := range encoded.pages {
		if q.wire < q.raw {
			compressed++
		}
	}
	fmt.Printf("MA181SIZE %s %d %d %d %d %d\n", shape, len(encoded.pages), compressed, ma180Blocks(t, rawDir), ma180Blocks(t, zipped), encodeNanos)
	for rep := range 7 {
		for step := range 5 {
			mode := (rep + step) % 5
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var read func([32]byte, bool) ([]byte, error)
			var r *ma181Reader
			var g *ma180Reader
			if mode == 0 {
				p, e := ma180GlobalOpen(rawDir)
				if e != nil {
					t.Fatal(e)
				}
				g = &ma180Reader{p: p}
				read = g.fetch
			} else {
				p, e := ma181Open(zipped)
				if e != nil {
					t.Fatal(e)
				}
				r = ma181ReaderNew(p, mode-1)
				read = r.read
				g = &r.storage
			}
			var c snapshotPageCache177
			for j, raw := range tr.raws {
				got, e := lr117Summary(s, raw, &c, read)
				if e != nil || got != want[j] {
					t.Fatal("page proof changed", shape, mode, e)
				}
			}
			dec, hits := 0, 0
			if r != nil {
				dec, hits = r.decodes, r.hits
				r.close()
			} else {
				g.close()
			}
			nanos := time.Since(at).Nanoseconds()
			runtime.ReadMemStats(&b)
			if g.peak > 8 {
				t.Fatal("data handle cap exceeded")
			}
			fmt.Printf("MA181READ %s %d %d %d %d %d %d %d %d %d\n", shape, rep, mode, g.opens, g.reads, g.readBytes, dec, hits, nanos, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
func TestMA181CompressedCapsules(t *testing.T) {
	for _, shape := range []string{"stable", "spread", "rotate", "curl", "libarchive"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var tr ma180Trace
			switch shape {
			case "curl":
				tr = ma181RealTrace(t, s, shape, "curl-8.12.1.tar.gz", "curl-8.13.0.tar.gz")
			case "libarchive":
				tr = ma181RealTrace(t, s, shape, "libarchive-v3.7.8.tgz", "libarchive-v3.8.1.tgz")
			default:
				tr = ma180Collect(t, s, shape)
			}
			ma181Panel(t, s, shape, tr)
		})
	}
}
func TestMA181RawAndCompressedByteChecks(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	tr := ma180Collect(t, s, "small")
	dst, e := os.MkdirTemp(s.root, "bytes-")
	if e != nil {
		t.Fatal(e)
	}
	var segs []ma180Segment
	for i, g := range ma180Groups(tr, 64<<10, true) {
		seg, e := ma180WriteSegment(s, dst, i, 64<<10, g)
		if e != nil {
			t.Fatal(e)
		}
		segs = append(segs, seg)
	}
	if e = ma180SaveManifest(s, dst, segs); e != nil {
		t.Fatal(e)
	}
	p, e := ma180Open(dst)
	if e != nil {
		t.Fatal(e)
	}
	coded, e := os.MkdirTemp(s.root, "coded-")
	if e != nil {
		t.Fatal(e)
	}
	ma181Write(t, s, p, coded)
	c, e := ma181Open(coded)
	if e != nil {
		t.Fatal(e)
	}
	r := ma181ReaderNew(c, 2)
	defer r.close()
	compressed := 0
	for k, q := range c.pages {
		want := p.pages[k]
		pth := ma180Paths(dst, want.segment).path
		old, e := os.ReadFile(pth)
		if e != nil {
			t.Fatal(e)
		}
		data, e := r.read(k, false)
		if e != nil || sha256.Sum256(data) != k || !bytes.Equal(data, old[want.offset:want.offset+uint64(want.n)]) {
			t.Fatal("page did not round trip", e)
		}
		if q.wire < q.raw {
			compressed++
		}
	}
	if compressed == 0 {
		t.Fatal("fixture contains no compressed pages")
	}
}
