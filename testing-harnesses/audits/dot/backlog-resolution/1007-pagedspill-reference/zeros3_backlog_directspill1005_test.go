package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type rec1005 struct {
	sum [32]byte
	n   int64
}
type run1005 struct {
	path string
	n    int
	sum  [32]byte
}
type sink1005 struct {
	dir          string
	seq, written int
	buf          []rec1005
	runs         []run1005
}

func (s *sink1005) write(f func(func(rec1005) error) error) (run1005, error) {
	s.seq++
	path := filepath.Join(s.dir, fmt.Sprintf("run-%06d", s.seq))
	out, e := os.Create(path)
	if e != nil {
		return run1005{}, e
	}
	defer out.Close()
	h := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(out, h), 4096)
	var outn int
	var last rec1005
	have := false
	emit := func(r rec1005) error {
		if have {
			c := bytes.Compare(last.sum[:], r.sum[:])
			if c > 0 {
				return fmt.Errorf("run order")
			}
			if c == 0 {
				if last.n != r.n {
					return fmt.Errorf("length conflict")
				}
				return nil
			}
		}
		var b [40]byte
		copy(b[:32], r.sum[:])
		binary.LittleEndian.PutUint64(b[32:], uint64(r.n))
		if _, e := w.Write(b[:]); e != nil {
			return e
		}
		last, have = r, true
		outn++
		return nil
	}
	if e = f(emit); e != nil {
		return run1005{}, e
	}
	if e = w.Flush(); e != nil {
		return run1005{}, e
	}
	if e = out.Close(); e != nil {
		return run1005{}, e
	}
	r := run1005{path: path, n: outn}
	copy(r.sum[:], h.Sum(nil))
	s.written += outn * 40
	return r, nil
}
func (s *sink1005) flush() error {
	if len(s.buf) == 0 {
		return nil
	}
	slices.SortFunc(s.buf, func(a, b rec1005) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	r, e := s.write(func(emit func(rec1005) error) error {
		for _, x := range s.buf {
			if e := emit(x); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	s.runs = append(s.runs, r)
	s.buf = s.buf[:0]
	return nil
}
func (s *sink1005) add(r rec1005) error {
	if r.n <= 0 {
		return fmt.Errorf("record length")
	}
	if len(s.buf) == cap(s.buf) {
		if e := s.flush(); e != nil {
			return e
		}
	}
	s.buf = append(s.buf, r)
	return nil
}

type reader1005 struct {
	f    *os.File
	r    *bufio.Reader
	left int
	have bool
	last [32]byte
}

func open1005(r run1005) (*reader1005, error) {
	f, e := os.Open(r.path)
	if e != nil {
		return nil, e
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	if e != nil || n != int64(r.n)*40 || !bytes.Equal(h.Sum(nil), r.sum[:]) {
		f.Close()
		return nil, fmt.Errorf("run proof length %d: %v", n, e)
	}
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		f.Close()
		return nil, e
	}
	return &reader1005{f: f, r: bufio.NewReaderSize(f, 4096), left: r.n}, nil
}
func (r *reader1005) next() (rec1005, bool, error) {
	if r.left == 0 {
		return rec1005{}, false, nil
	}
	var b [40]byte
	if _, e := io.ReadFull(r.r, b[:]); e != nil {
		return rec1005{}, false, e
	}
	var x rec1005
	copy(x.sum[:], b[:32])
	x.n = int64(binary.LittleEndian.Uint64(b[32:]))
	if r.have && bytes.Compare(r.last[:], x.sum[:]) >= 0 {
		return x, false, fmt.Errorf("run row order")
	}
	r.last, r.have = x.sum, true
	r.left--
	return x, true, nil
}

type item1005 struct {
	r rec1005
	i int
}
type heap1005 []item1005

func (h heap1005) Len() int { return len(h) }
func (h heap1005) Less(i, j int) bool {
	c := bytes.Compare(h[i].r.sum[:], h[j].r.sum[:])
	if c != 0 {
		return c < 0
	}
	return h[i].i < h[j].i
}
func (h heap1005) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *heap1005) Push(x any)   { *h = append(*h, x.(item1005)) }
func (h *heap1005) Pop() any     { x := (*h)[len(*h)-1]; *h = (*h)[:len(*h)-1]; return x }
func (s *sink1005) merge(batch []run1005) (run1005, error) {
	var readers []*reader1005
	defer func() {
		for _, r := range readers {
			r.f.Close()
		}
	}()
	h := &heap1005{}
	for i, x := range batch {
		r, e := open1005(x)
		if e != nil {
			return run1005{}, e
		}
		readers = append(readers, r)
		v, ok, e := r.next()
		if e != nil {
			return run1005{}, e
		}
		if ok {
			heap.Push(h, item1005{v, i})
		}
	}
	return s.write(func(emit func(rec1005) error) error {
		for h.Len() > 0 {
			x := heap.Pop(h).(item1005)
			if e := emit(x.r); e != nil {
				return e
			}
			v, ok, e := readers[x.i].next()
			if e != nil {
				return e
			}
			if ok {
				heap.Push(h, item1005{v, x.i})
			}
		}
		return nil
	})
}
func (s *sink1005) finish() (run1005, int, error) {
	if e := s.flush(); e != nil {
		return run1005{}, 0, e
	}
	runs := s.runs
	passes := 0
	for len(runs) > 1 {
		var next []run1005
		for at := 0; at < len(runs); at += 8 {
			m := min(at+8, len(runs))
			if m == at+1 {
				next = append(next, runs[at])
				continue
			}
			r, e := s.merge(runs[at:m])
			if e != nil {
				return r, passes, e
			}
			next = append(next, r)
		}
		runs = next
		passes++
	}
	if len(runs) == 0 {
		return run1005{}, passes, fmt.Errorf("empty input")
	}
	return runs[0], passes, nil
}
func TestBacklogDirectSpill1005(t *testing.T) {
	mode := os.Getenv("ZEROS3_1005_MODE")
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1005_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 4096
	size := 16 << 10
	if mode == "shared" {
		size = 128
	}
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
	body := func(i, ep int) []byte {
		if mode == "shared" {
			i %= 128
		}
		off := (i*1237 + ep*8179) % (len(raw) - size)
		return raw[off : off+size]
	}
	for ep := 0; ep < 2; ep++ {
		for i := range keys {
			if ep > 0 && i%8 != 0 {
				continue
			}
			b := body(i, ep)
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(size), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if ep == 0 {
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("original native deep", e, vr.Issues)
	}
	for _, capn := range []int{128, 512, 2048} {
		for trial := 0; trial < 2; trial++ {
			scratch := t.TempDir()
			sink := &sink1005{dir: scratch, buf: make([]rec1005, 0, capn)}
			var refs, manifests int
			runtime.GC()
			var ma, mb runtime.MemStats
			runtime.ReadMemStats(&ma)
			at := time.Now()
			e = s.eachLiveManifest(nil, func(lm liveMan) error {
				manifests++
				for _, c := range lm.man.Chunks {
					sum, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						return e
					}
					refs++
					if e = sink.add(rec1005{sum, c.Length}); e != nil {
						return e
					}
				}
				return nil
			})
			if e != nil {
				t.Fatal("complete native manifest census", e)
			}
			run, passes, e := sink.finish()
			if e != nil {
				t.Fatal(e)
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&mb)
			rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
			if e != nil || !rr.ok() || rr.tbl.len() != run.n || rr.listNodes != nil && rr.listNodes.len() > 0 {
				t.Fatal("full native reference geometry", run.n, e, rr.Issues)
			}
			rd, e := open1005(run)
			if e != nil {
				t.Fatal(e)
			}
			var count int
			for {
				x, ok, e := rd.next()
				if e != nil {
					t.Fatal(e)
				}
				if !ok {
					break
				}
				pos := rr.tbl.find(x.sum)
				if pos < 0 || rr.tbl.lens[pos] != x.n {
					t.Fatal("native exact digest length", count)
				}
				count++
			}
			rd.f.Close()
			if count != rr.tbl.len() {
				t.Fatal("complete sorted membership")
			}
			t.Logf("spill1005 mode=%s cap=%d trial=%d manifests=%d refs=%d distinct=%d runs=%d merge_passes=%d written=%d final_bytes=%d producer_alloc=%d wall_ns=%d output_sha=%x", mode, capn, trial, manifests, refs, run.n, sink.seq, passes, sink.written, run.n*40, mb.TotalAlloc-ma.TotalAlloc, wall.Nanoseconds(), run.sum)
			// The temporary runs are generated and owned by this test. Once exact
			// independent comparison is complete, remove just that scratch directory.
			if e = os.RemoveAll(scratch); e != nil {
				t.Fatal(e)
			}
		}
	}
}
