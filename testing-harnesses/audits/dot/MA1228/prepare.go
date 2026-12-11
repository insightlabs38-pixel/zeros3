package main

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"
	"runtime"
	"slices"
	"sort"
	"syscall"
	"time"
)

type extent struct {
	r   io.ReaderAt
	end int64
}
type view struct {
	parts   []extent
	size, n int64
}

func (v *view) add(r io.ReaderAt, n int64) { v.size += n; v.parts = append(v.parts, extent{r, v.size}) }
func (v *view) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative extent offset")
	}
	n := 0
	for len(p) > 0 {
		i := sort.Search(len(v.parts), func(i int) bool { return v.parts[i].end > off })
		if i >= len(v.parts) {
			return n, io.EOF
		}
		start := int64(0)
		if i != 0 {
			start = v.parts[i-1].end
		}
		k := min(int64(len(p)), v.parts[i].end-off)
		r, e := v.parts[i].r.ReadAt(p[:k], off-start)
		n += r
		v.n += int64(r)
		if int64(r) != k {
			return n, cmpOr(e, io.ErrUnexpectedEOF)
		}
		if e != nil && e != io.EOF {
			return n, e
		}
		p, off = p[r:], off+int64(r)
	}
	return n, nil
}
func cmpOr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

type row struct {
	size   int64
	digest [32]byte
}
type fingerprint struct {
	wire [32]byte
	rows []row
}

func sum(h hash.Hash) (x [32]byte) { h.Sum(x[:0]); return }

type sink struct{ n int64 }

func (s *sink) Write(p []byte) (int, error) { s.n += int64(len(p)); return len(p), nil }
func check(e error) {
	if e != nil {
		panic(e)
	}
}
func same(a, b fingerprint) bool { return a.wire == b.wire && slices.Equal(a.rows, b.rows) }
func normal(v *view, part int64) fingerprint {
	h := sha256.New()
	_, e := io.Copy(h, io.NewSectionReader(v, 0, v.size))
	check(e)
	out := fingerprint{wire: sum(h)}
	for i := int64(0); i < v.size; i += part {
		n := min(part, v.size-i)
		p := make([]byte, n)
		_, e = io.ReadFull(io.NewSectionReader(v, i, n), p)
		check(e)
		out.rows = append(out.rows, row{n, sha256.Sum256(p)})
	}
	return out
}
func fused(v *view, part int64) fingerprint {
	h, q := sha256.New(), sha256.New()
	p := make([]byte, 64<<10)
	var out fingerprint
	for i := int64(0); i < v.size; i += part {
		n := min(part, v.size-i)
		q.Reset()
		_, e := io.CopyBuffer(io.MultiWriter(h, q), io.NewSectionReader(v, i, n), p)
		check(e)
		out.rows = append(out.rows, row{n, sum(q)})
	}
	out.wire = sum(h)
	var q2 sink
	for i := int64(0); i < v.size; i += part {
		n := min(part, v.size-i)
		_, e := io.CopyBuffer(&q2, io.NewSectionReader(v, i, n), p)
		check(e)
	}
	if q2.n != v.size {
		panic("short exact replay")
	}
	return out
}
func cpu() int64 {
	var x syscall.Rusage
	check(syscall.Getrusage(syscall.RUSAGE_SELF, &x))
	return (x.Utime.Sec+x.Stime.Sec)*1e9 + (x.Utime.Usec+x.Stime.Usec)*1e3
}

type bytesAt []byte

func (b bytesAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}
func main() {
	if len(os.Args) < 3 {
		panic("supply immutable fixture inputs")
	}
	var v view
	var fs []*os.File
	var lengths []int64
	for _, path := range os.Args[1:] {
		f, e := os.Open(path)
		check(e)
		defer f.Close()
		s, e := f.Stat()
		check(e)
		fs, lengths = append(fs, f), append(lengths, s.Size())
	}
	for j := 0; j < 3; j++ {
		for i, f := range fs {
			v.add(f, lengths[i])
		}
	}
	trail := bytesAt("LR451 loopback composite trailer")
	v.add(trail, int64(len(trail)))
	for _, part := range []int64{4 << 20, 16 << 20} {
		var want fingerprint
		for pair := 0; pair < 6; pair++ {
			for arm := 0; arm < 2; arm++ {
				candidate := (pair+arm)%2 != 0
				v.n = 0
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				c0, t0 := cpu(), time.Now()
				op := normal
				if candidate {
					op = fused
				}
				got := op(&v, part)
				ns, wall := cpu()-c0, time.Since(t0)
				runtime.ReadMemStats(&b)
				if pair == 0 && arm == 0 {
					want = got
				} else if !same(want, got) {
					panic("digest/part changed")
				}
				if v.n != 2*v.size || got.rows[len(got.rows)-1].size != v.size-(int64(len(got.rows))-1)*part {
					panic("source work changed")
				}
				fmt.Printf("part=%d pair=%d fused=%t size=%d reads=%d parts=%d tail=%d cpu=%d wall=%d alloc=%d sha=%x\n", part, pair, candidate, v.size, v.n, len(got.rows), got.rows[len(got.rows)-1].size, ns, wall, b.TotalAlloc-a.TotalAlloc, got.wire)
			}
		}
	}
}
