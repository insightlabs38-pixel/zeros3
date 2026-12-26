package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type traceRef1892 struct {
	pos, off      int64
	stream, class uint8
	b             []byte
}

var traceRefs1892 []traceRef1892

type traceSorted1892 struct{ *repIXSortedRefSpool }

func traceSortedNew1892(dir string, max int, lim int64) (*traceSorted1892, error) {
	s, e := repIXNewSortedRefSpool(dir, max, lim)
	if e != nil {
		return nil, e
	}
	return &traceSorted1892{s}, nil
}
func (s *traceSorted1892) Append(pos, off int64, stream, class uint8, b []byte) error {
	e := s.repIXSortedRefSpool.Append(pos, off, stream, class, b)
	if e == nil {
		traceRefs1892 = append(traceRefs1892, traceRef1892{pos, off, stream, class, bytes.Clone(b)})
	}
	return e
}

type keyRef1892 struct {
	pos, off, at, seq, n uint32
	stream, class        uint8
}

func less1892(a, b keyRef1892) bool {
	return a.pos < b.pos || a.pos == b.pos && (a.off < b.off || a.off == b.off && a.seq < b.seq)
}

type keyCursor1892 struct {
	f *os.File
	r *bufio.Reader
	x keyRef1892
}

func (c *keyCursor1892) next() error {
	var b [22]byte
	if _, e := io.ReadFull(c.r, b[:]); e != nil {
		return e
	}
	c.x = keyRef1892{binary.LittleEndian.Uint32(b[0:]), binary.LittleEndian.Uint32(b[4:]), binary.LittleEndian.Uint32(b[8:]), binary.LittleEndian.Uint32(b[12:]), binary.LittleEndian.Uint32(b[16:]), b[20], b[21]}
	return nil
}

type keysHeap1892 []*keyCursor1892

func (h keysHeap1892) Len() int           { return len(h) }
func (h keysHeap1892) Less(i, j int) bool { return less1892(h[i].x, h[j].x) }
func (h keysHeap1892) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *keysHeap1892) Push(v any)        { *h = append(*h, v.(*keyCursor1892)) }
func (h *keysHeap1892) Pop() any          { o := *h; x := o[len(o)-1]; *h = o[:len(o)-1]; return x }
func keyOnly1892(dir string, rows []traceRef1892, dst *repIXRefSpool) (int64, int, error) {
	f, e := os.CreateTemp(dir, "keys-payload-")
	if e != nil {
		return 0, 0, e
	}
	defer func() { f.Close(); os.Remove(f.Name()) }()
	w := bufio.NewWriterSize(f, 64<<10)
	var idx []keyRef1892
	var paths []string
	defer func() {
		for _, p := range paths {
			os.Remove(p)
		}
	}()
	var at, total int64
	flush := func() error {
		if len(idx) == 0 {
			return nil
		}
		sort.Slice(idx, func(i, j int) bool { return less1892(idx[i], idx[j]) })
		r, e := os.CreateTemp(dir, "key-run-")
		if e != nil {
			return e
		}
		paths = append(paths, r.Name())
		defer r.Close()
		rw := bufio.NewWriterSize(r, 64<<10)
		for _, x := range idx {
			var b [22]byte
			for i, v := range []uint32{x.pos, x.off, x.at, x.seq, x.n} {
				binary.LittleEndian.PutUint32(b[4*i:], v)
			}
			b[20], b[21] = x.stream, x.class
			if _, e = rw.Write(b[:]); e != nil {
				return e
			}
			total += 22
		}
		if e = rw.Flush(); e != nil {
			return e
		}
		idx = idx[:0]
		return nil
	}
	for i, x := range rows {
		if x.pos < 0 || x.off < 0 || x.pos > 1<<32-1 || x.off > 1<<32-1 || at+int64(len(x.b)) > 1<<32-1 {
			return 0, 0, fmt.Errorf("narrow reference fallback")
		}
		if _, e = w.Write(x.b); e != nil {
			return 0, 0, e
		}
		idx = append(idx, keyRef1892{uint32(x.pos), uint32(x.off), uint32(at), uint32(i), uint32(len(x.b)), x.stream, x.class})
		at += int64(len(x.b))
		if len(idx) == 4096 {
			if e = flush(); e != nil {
				return 0, 0, e
			}
		}
	}
	if e = w.Flush(); e != nil {
		return 0, 0, e
	}
	if e = flush(); e != nil {
		return 0, 0, e
	}
	total += at
	var hs keysHeap1892
	var cursors []*keyCursor1892
	defer func() {
		for _, c := range cursors {
			c.f.Close()
		}
	}()
	for _, p := range paths {
		r, e := os.Open(p)
		if e != nil {
			return 0, 0, e
		}
		c := &keyCursor1892{f: r, r: bufio.NewReaderSize(r, 4096)}
		cursors = append(cursors, c)
		if e = c.next(); e != nil {
			return 0, 0, e
		}
		hs = append(hs, c)
	}
	heap.Init(&hs)
	var scratch []byte
	count := 0
	for hs.Len() > 0 {
		c := hs[0]
		x := c.x
		if cap(scratch) < int(x.n) {
			scratch = make([]byte, x.n)
		} else {
			scratch = scratch[:x.n]
		}
		if n, e := f.ReadAt(scratch, int64(x.at)); n != len(scratch) || e != nil {
			return 0, 0, fmt.Errorf("payload read: %d %v", n, e)
		}
		if e = dst.Append(int64(x.pos), x.stream, x.class, scratch); e != nil {
			return 0, 0, e
		}
		count++
		if e = c.next(); e == io.EOF {
			heap.Pop(&hs)
		} else if e != nil {
			return 0, 0, e
		} else {
			heap.Fix(&hs, 0)
		}
	}
	if count != len(rows) {
		return 0, 0, fmt.Errorf("record count")
	}
	return total, len(paths), nil
}
func digestRefs1892(s *repIXRefSpool) ([32]byte, int, error) {
	var out [32]byte
	if e := s.Rewind(); e != nil {
		return out, 0, e
	}
	h := sha256.New()
	n := 0
	for {
		x, e := s.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return out, 0, e
		}
		var b [18]byte
		binary.LittleEndian.PutUint64(b[:], uint64(x.Pos))
		b[8], b[9] = x.Stream, x.Class
		binary.LittleEndian.PutUint64(b[10:], uint64(len(x.Bytes)))
		h.Write(b[:])
		h.Write(x.Bytes)
		n++
	}
	h.Sum(out[:0])
	return out, n, nil
}
func TestBacklogReferenceManagedSpool1892(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216"
	mb, e := os.ReadFile(filepath.Join(root, "ma4138", "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fixtures []struct {
		ID, File, Sha256 string
		Bytes            int
	}
	if e = json.Unmarshal(mb, &fixtures); e != nil {
		t.Fatal(e)
	}
	for i := range fixtures {
		fixtures[i].File = filepath.Join(root, "ma4138", "data", fixtures[i].ID+".dll")
	}
	fixtures = append(fixtures, struct {
		ID, File, Sha256 string
		Bytes            int
	}{"roslyn", filepath.Join(root, "ma4012", "data", "roslyn-4.13.0.dll"), "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d", 7074088})
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	for _, x := range fixtures {
		t.Run(x.ID, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			if e != nil || len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Sha256 {
				t.Fatal("source identity")
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			traceRefs1892 = nil
			dir := t.TempDir()
			var comps [][]byte
			repIXspoolMem = 1 << 20
			rep, e := traceCLEncode1892(f, bytes.NewReader(raw), repCLStreamConfig{Auto: 12, TempDir: dir, Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
			if e != nil {
				t.Fatal(e)
			}
			out, e := repCLDecode(rep.Meta, comps)
			if e != nil || !bytes.Equal(raw, out) {
				t.Fatalf("full native proof %v", e)
			}
			rows := traceRefs1892
			var payload int64
			for _, r := range rows {
				payload += int64(len(r.b))
			}
			t.Logf("actual source=%s records=%d payload=%d mean=%.3f metaSHA=%x", x.ID, len(rows), payload, float64(payload)/float64(len(rows)), sha256.Sum256(rep.Meta))
			var expected [32]byte
			for rep := 0; rep < 2; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					dst, e := repIXNewRefSpool(dir, 256<<20)
					if e != nil {
						t.Fatal(e)
					}
					repIXspoolMem = 64 << 10
					var m, n runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&m)
					now := time.Now()
					var written int64
					var runs int
					if mode == 0 {
						s, e := repIXNewSortedRefSpool(dir, len(rows), 256<<20)
						if e != nil {
							t.Fatal(e)
						}
						for _, r := range rows {
							if e = s.Append(r.pos, r.off, r.stream, r.class, r.b); e != nil {
								t.Fatal(e)
							}
						}
						if e = s.CopySorted(dst); e != nil {
							t.Fatal(e)
						}
						for _, p := range s.runs {
							fi, e := os.Stat(p)
							if e != nil {
								t.Fatal(e)
							}
							written += fi.Size()
						}
						runs = len(s.runs)
						if s.f != nil {
							written += payload
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					} else {
						written, runs, e = keyOnly1892(dir, rows, dst)
						if e != nil {
							t.Fatal(e)
						}
					}
					dt := time.Since(now)
					runtime.ReadMemStats(&n)
					digest, count, e := digestRefs1892(dst)
					if e != nil || count != len(rows) {
						t.Fatalf("destination %d %v", count, e)
					}
					if rep == 0 && j == 0 {
						expected = digest
					} else if digest != expected {
						t.Fatal("sorted canonical stream changed")
					}
					if e = dst.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("mode=%d rep=%d refs=%d temp_written=%d runs=%d wall=%s alloc=%d output=%x", mode, rep, count, written, runs, dt, n.TotalAlloc-m.TotalAlloc, digest)
				}
			}
			traceRefs1892 = nil
		})
	}
}
