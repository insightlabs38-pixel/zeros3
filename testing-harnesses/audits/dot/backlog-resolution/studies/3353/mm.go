package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type mmRecord struct{ col, row, val uint64 }
type mmShape struct {
	rows, cols, declared uint64
	pattern, symmetric   bool
}
type mmLimits struct {
	maxRows, maxCols, maxEntries, maxExpanded uint64
	maxLine, maxMemory, maxOpen               int
	maxSpool                                  int64
}
type mmStats struct {
	shape             mmShape
	runs, passes      uint64
	expanded, nonzero uint64
	peakSpool         int64
}

func mmLess(a, b mmRecord) bool { return a.col < b.col || a.col == b.col && a.row < b.row }
func mmSame(a, b mmRecord) bool { return a.col == b.col && a.row == b.row }
func mmParseUint(x string) (uint64, error) {
	if strings.HasPrefix(x, "+") {
		x = x[1:]
	}
	if x == "-0" {
		return 0, nil
	}
	return strconv.ParseUint(x, 10, 64)
}
func mmForEach(ctx context.Context, r io.Reader, l mmLimits, fn func(mmRecord) error) (mmShape, uint64, error) {
	var shape mmShape
	if l.maxLine < 16 || l.maxMemory <= 0 || l.maxOpen < 2 || l.maxSpool <= 0 {
		return shape, 0, fmt.Errorf("matrix market budgets")
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, min(64<<10, l.maxLine)), l.maxLine)
	if !sc.Scan() {
		if e := sc.Err(); e != nil {
			return shape, 0, e
		}
		return shape, 0, io.ErrUnexpectedEOF
	}
	h := strings.Fields(strings.ToLower(sc.Text()))
	if len(h) != 5 || h[0] != "%%matrixmarket" || h[1] != "matrix" || h[2] != "coordinate" || h[3] != "integer" && h[3] != "pattern" || h[4] != "general" && h[4] != "symmetric" {
		return shape, 0, fmt.Errorf("unsupported nonnegative count Matrix Market type")
	}
	shape.pattern = h[3] == "pattern"
	shape.symmetric = h[4] == "symmetric"
	next := func() ([]string, error) {
		for sc.Scan() {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
			s := strings.TrimSpace(sc.Text())
			if s == "" || strings.HasPrefix(s, "%") {
				continue
			}
			return strings.Fields(s), nil
		}
		if e := sc.Err(); e != nil {
			return nil, e
		}
		return nil, io.EOF
	}
	dims, e := next()
	if e != nil || len(dims) != 3 {
		return shape, 0, fmt.Errorf("matrix market dimensions")
	}
	shape.rows, e = mmParseUint(dims[0])
	if e != nil {
		return shape, 0, e
	}
	shape.cols, e = mmParseUint(dims[1])
	if e != nil {
		return shape, 0, e
	}
	shape.declared, e = mmParseUint(dims[2])
	if e != nil {
		return shape, 0, e
	}
	if shape.cols == 0 || shape.rows > l.maxRows || shape.cols > l.maxCols || shape.declared > l.maxEntries || shape.symmetric && shape.rows != shape.cols {
		return shape, 0, fmt.Errorf("matrix market shape/entry budget")
	}
	var expanded uint64
	emit := func(x mmRecord) error {
		if expanded >= l.maxExpanded {
			return fmt.Errorf("matrix market expanded entry budget")
		}
		expanded++
		return fn(x)
	}
	for i := uint64(0); i < shape.declared; i++ {
		z, e := next()
		if e != nil || shape.pattern && len(z) != 2 || !shape.pattern && len(z) != 3 {
			return shape, expanded, fmt.Errorf("matrix market declared record count")
		}
		row, e := mmParseUint(z[0])
		if e != nil {
			return shape, expanded, e
		}
		col, e := mmParseUint(z[1])
		if e != nil {
			return shape, expanded, e
		}
		val := uint64(1)
		if !shape.pattern {
			val, e = mmParseUint(z[2])
			if e != nil {
				return shape, expanded, e
			}
		}
		if row == 0 || col == 0 || row > shape.rows || col > shape.cols || shape.symmetric && row < col {
			return shape, expanded, fmt.Errorf("matrix market coordinate geometry")
		}
		if val == 0 {
			continue
		}
		if e = emit(mmRecord{col - 1, row - 1, val}); e != nil {
			return shape, expanded, e
		}
		if shape.symmetric && row != col {
			if e = emit(mmRecord{row - 1, col - 1, val}); e != nil {
				return shape, expanded, e
			}
		}
	}
	if z, e := next(); e != io.EOF || len(z) != 0 {
		return shape, expanded, fmt.Errorf("matrix market trailing records")
	}
	return shape, expanded, nil
}

type mmRun struct {
	path string
	n    int64
	sha  [32]byte
}
type mmRunWriter struct {
	f          *os.File
	w          *bufio.Writer
	run        mmRun
	live, peak *int64
	limit      int64
	h          hash.Hash
}

func mmNewRun(dir string, live, peak *int64, limit int64) (*mmRunWriter, error) {
	f, e := os.CreateTemp(dir, "run-")
	if e != nil {
		return nil, e
	}
	return &mmRunWriter{f: f, w: bufio.NewWriterSize(f, 64<<10), run: mmRun{path: f.Name()}, live: live, peak: peak, limit: limit, h: sha256.New()}, nil
}
func (w *mmRunWriter) put(x mmRecord) error {
	if 24 > w.limit-*w.live {
		return fmt.Errorf("matrix market spool budget")
	}
	var b [24]byte
	binary.LittleEndian.PutUint64(b[:8], x.col)
	binary.LittleEndian.PutUint64(b[8:16], x.row)
	binary.LittleEndian.PutUint64(b[16:], x.val)
	if _, e := w.w.Write(b[:]); e != nil {
		return e
	}
	w.h.Write(b[:])
	w.run.n += 24
	*w.live += 24
	*w.peak = max(*w.peak, *w.live)
	return nil
}
func (w *mmRunWriter) close() (mmRun, error) {
	e := w.w.Flush()
	c := w.f.Close()
	if e != nil {
		return mmRun{}, e
	}
	copy(w.run.sha[:], w.h.Sum(nil))
	return w.run, c
}

type mmRunInput struct {
	f              *os.File
	r              *bufio.Reader
	remaining      int64
	sha            [32]byte
	h              hash.Hash
	prev           mmRecord
	seen, verified bool
}

func mmOpenRun(run mmRun) (*mmRunInput, error) {
	f, e := os.Open(run.path)
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil || run.n < 0 || run.n%24 != 0 || st.Size() != run.n {
		f.Close()
		return nil, fmt.Errorf("matrix market run length")
	}
	return &mmRunInput{f: f, r: bufio.NewReaderSize(f, 64<<10), remaining: run.n, sha: run.sha, h: sha256.New()}, nil
}
func (r *mmRunInput) finish() error {
	if r.verified {
		return nil
	}
	if _, e := r.r.ReadByte(); e != io.EOF {
		return fmt.Errorf("matrix market run trailing bytes")
	}
	if !bytes.Equal(r.h.Sum(nil), r.sha[:]) {
		return fmt.Errorf("matrix market run digest")
	}
	r.verified = true
	return nil
}
func (r *mmRunInput) next() (mmRecord, error) {
	if r.remaining == 0 {
		if e := r.finish(); e != nil {
			return mmRecord{}, e
		}
		return mmRecord{}, io.EOF
	}
	var b [24]byte
	if _, e := io.ReadFull(r.r, b[:]); e != nil {
		return mmRecord{}, e
	}
	r.remaining -= 24
	r.h.Write(b[:])
	x := mmRecord{binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:16]), binary.LittleEndian.Uint64(b[16:])}
	if x.val == 0 || r.seen && !mmLess(r.prev, x) {
		return mmRecord{}, fmt.Errorf("matrix market run order")
	}
	r.prev = x
	r.seen = true
	if r.remaining == 0 {
		if e := r.finish(); e != nil {
			return mmRecord{}, e
		}
	}
	return x, nil
}

type mmHead struct {
	x   mmRecord
	run int
}
type mmHeads []mmHead

func (h mmHeads) Len() int           { return len(h) }
func (h mmHeads) Less(i, j int) bool { return mmLess(h[i].x, h[j].x) }
func (h mmHeads) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *mmHeads) Push(x any)        { *h = append(*h, x.(mmHead)) }
func (h *mmHeads) Pop() any          { b := *h; n := len(b) - 1; x := b[n]; *h = b[:n]; return x }
func mmSum(a, b mmRecord) (mmRecord, error) {
	v, c := bits.Add64(a.val, b.val, 0)
	if c != 0 {
		return mmRecord{}, fmt.Errorf("matrix market duplicate count overflow")
	}
	a.val = v
	return a, nil
}
func mmMerge(ctx context.Context, runs []mmRun, fn func(mmRecord) error) error {
	rs := make([]*mmRunInput, len(runs))
	defer func() {
		for _, f := range rs {
			if f != nil {
				f.f.Close()
			}
		}
	}()
	q := mmHeads{}
	for i, r := range runs {
		f, e := mmOpenRun(r)
		if e != nil {
			return e
		}
		rs[i] = f
		x, e := f.next()
		if e == io.EOF {
			continue
		}
		if e != nil {
			return e
		}
		heap.Push(&q, mmHead{x, i})
	}
	var cur mmRecord
	have := false
	for len(q) > 0 {
		if e := ctx.Err(); e != nil {
			return e
		}
		h := heap.Pop(&q).(mmHead)
		if have && mmSame(cur, h.x) {
			var e error
			cur, e = mmSum(cur, h.x)
			if e != nil {
				return e
			}
		} else {
			if have {
				if e := fn(cur); e != nil {
					return e
				}
			}
			cur = h.x
			have = true
		}
		x, e := rs[h.run].next()
		if e == nil {
			heap.Push(&q, mmHead{x, h.run})
		} else if e != io.EOF {
			return e
		}
	}
	if have {
		return fn(cur)
	}
	return nil
}

// External canonicalization consumes arbitrary producer order, combines
// duplicate counts losslessly, expands declared nonnegative symmetry,
// and spills bounded sorted binary runs. It owns only a fresh child directory.
func mmCanonical(ctx context.Context, r io.Reader, parent string, l mmLimits, fn func(mmRecord) error) (mmStats, error) {
	var stats mmStats
	dir, e := os.MkdirTemp(parent, "mm-canonical-")
	if e != nil {
		return stats, e
	}
	defer os.RemoveAll(dir)
	var live, peak int64
	var runs []mmRun
	buf := make([]mmRecord, 0, l.maxMemory)
	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		sort.Slice(buf, func(i, j int) bool { return mmLess(buf[i], buf[j]) })
		w, e := mmNewRun(dir, &live, &peak, l.maxSpool)
		if e != nil {
			return e
		}
		var cur mmRecord
		have := false
		for _, x := range buf {
			if have && mmSame(cur, x) {
				cur, e = mmSum(cur, x)
				if e != nil {
					w.f.Close()
					return e
				}
			} else {
				if have {
					if e = w.put(cur); e != nil {
						w.f.Close()
						return e
					}
				}
				cur = x
				have = true
			}
		}
		if have {
			if e = w.put(cur); e != nil {
				w.f.Close()
				return e
			}
		}
		x, e := w.close()
		if e != nil {
			return e
		}
		runs = append(runs, x)
		stats.runs++
		buf = buf[:0]
		return nil
	}
	shape, expanded, e := mmForEach(ctx, r, l, func(x mmRecord) error {
		buf = append(buf, x)
		if len(buf) == l.maxMemory {
			return flush()
		}
		return nil
	})
	if e != nil {
		return stats, e
	}
	stats.shape, stats.expanded = shape, expanded
	if e = flush(); e != nil {
		return stats, e
	}
	remove := func(rr []mmRun) error {
		for _, r := range rr {
			if filepath.Dir(r.path) != dir {
				return fmt.Errorf("matrix market run path")
			}
			if e := os.Remove(r.path); e != nil {
				return e
			}
			live -= r.n
		}
		return nil
	}
	for len(runs) > l.maxOpen {
		var next []mmRun
		for i := 0; i < len(runs); i += l.maxOpen {
			g := runs[i:min(i+l.maxOpen, len(runs))]
			if len(g) == 1 {
				next = append(next, g[0])
				continue
			}
			w, e := mmNewRun(dir, &live, &peak, l.maxSpool)
			if e != nil {
				return stats, e
			}
			if e = mmMerge(ctx, g, w.put); e != nil {
				w.f.Close()
				return stats, e
			}
			x, e := w.close()
			if e != nil {
				return stats, e
			}
			if e = remove(g); e != nil {
				return stats, e
			}
			next = append(next, x)
		}
		runs = next
		stats.passes++
	}
	if e = mmMerge(ctx, runs, func(x mmRecord) error { stats.nonzero++; return fn(x) }); e != nil {
		return stats, e
	}
	stats.peakSpool = peak
	return stats, nil
}
