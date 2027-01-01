package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func oldCDFWindow5316(ctx context.Context, r io.ReaderAt, size int64, version byte, v CDFVariable, lo, hi []int64, maxBytes int64, emit func([]byte) error) error {
	if ctx == nil || r == nil || emit == nil || size < 0 || maxBytes < 0 || len(lo) != len(v.Shape) || len(hi) != len(v.Shape) {
		return cdfErr("window arguments")
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	n := int64(1)
	empty := false
	for i, d := range v.Shape {
		if lo[i] < 0 || hi[i] < lo[i] || hi[i] > d {
			return cdfErr("window bounds")
		}
		if lo[i] == hi[i] {
			empty = true
		}
	}
	if empty {
		return nil
	}
	for i := range lo {
		var e error
		n, e = cdfMul(n, hi[i]-lo[i])
		if e != nil {
			return e
		}
	}
	width, e := cdfTypeSize(v.Type, version)
	if e != nil {
		return e
	}
	total, e := cdfMul(n, width)
	if e != nil {
		return e
	}
	if maxBytes > 0 && total > maxBytes {
		return cdfErr("window output budget")
	}
	if len(lo) == 0 {
		b, e := ReadCDFPoint(r, size, version, v, nil)
		if e != nil {
			return e
		}
		return emit(b)
	}
	point := append([]int64(nil), lo...)
	last := len(point) - 1
	// For a rank-one record variable the last dimension is the record dimension,
	// so adjacent values are separated by the complete record stride.
	span := width
	if !(v.Record && last == 0) {
		span, e = cdfMul(hi[last]-lo[last], width)
		if e != nil {
			return e
		}
	}
	buf := make([]byte, int(min(int64(1<<20), span)))
	for {
		if e = ctx.Err(); e != nil {
			return e
		}
		off, _, e := v.PointExtent(version, point)
		if e != nil {
			return e
		}
		if off > size || span > size-off {
			return cdfErr("window source extent")
		}
		for pos := int64(0); pos < span; {
			if e = ctx.Err(); e != nil {
				return e
			}
			k := int(min(int64(len(buf)), span-pos))
			got, x := r.ReadAt(buf[:k], off+pos)
			if x != nil || got != k {
				return errors.Join(x, io.ErrUnexpectedEOF)
			}
			if e = emit(buf[:k]); e != nil {
				return e
			}
			pos += int64(k)
		}
		if v.Record && last == 0 {
			point[0]++
			if point[0] >= hi[0] {
				break
			}
			continue
		}
		i := last - 1
		for ; i >= 0; i-- {
			point[i]++
			if point[i] < hi[i] {
				break
			}
			point[i] = lo[i]
		}
		if i < 0 {
			break
		}
	}
	return nil
}

type counted5316 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (r *counted5316) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}

type cdfLargeQuery5316 struct {
	File, Variable, Case string
	Lo, Hi               []int64
	Bytes                int64
	SHA256               string
}

func TestClassicCDFFusedNative5316(t *testing.T) {
	base := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(base, "studies/5301/out/large-windows.json"))
	must5293(t, e)
	var q []cdfLargeQuery5316
	must5293(t, json.Unmarshal(b, &q))
	s, e := OpenStore(t.TempDir())
	must5293(t, e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must5293(t, e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must5293(t, e)
	_, e = w.SyncDir(os.Getenv("ZS_CDF_NATIVE5296"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must5293(t, e)
	root, e = w.Commit()
	must5293(t, e)
	w.Close()
	rr, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must5293(t, e)
	defer rr.Close()
	metas := map[string]CDFMetadata{}
	files := map[string]*FileTreeFileReader{}
	var baselineCalls, fusedCalls, allBytes int64
	var baselineTime, fusedTime time.Duration
	ctx := context.Background()
	for index, x := range q {
		f := files[x.File]
		if f == nil {
			f, e = rr.Open(x.File)
			must5293(t, e)
			files[x.File] = f
			m, e := ParseClassicCDF(f, f.Info.Size, 16<<20)
			must5293(t, e)
			metas[x.File] = m
		}
		m := metas[x.File]
		var v *CDFVariable
		for i := range m.Variables {
			if m.Variables[i].Name == x.Variable {
				v = &m.Variables[i]
				break
			}
		}
		if v == nil {
			t.Fatal("variable")
		}
		type rec struct {
			calls, bytes int64
			elapsed      time.Duration
		}
		run := func(merged bool) rec {
			c := &counted5316{r: f}
			h := sha256.New()
			start := time.Now()
			fn := oldCDFWindow5316
			if merged {
				fn = CDFReadWindow
			}
			e := fn(ctx, c, f.Info.Size, m.Version, *v, x.Lo, x.Hi, x.Bytes, func(b []byte) error { _, e := h.Write(b); return e })
			must5293(t, e)
			if c.bytes != x.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA256 {
				t.Fatal("actual exact native range", x, merged, c.bytes)
			}
			return rec{c.calls, c.bytes, time.Since(start)}
		}
		var a, z rec
		if index%2 == 0 {
			a = run(false)
			z = run(true)
		} else {
			z = run(true)
			a = run(false)
		}
		if z.calls > a.calls {
			t.Fatal("fused read count regressed", x)
		}
		baselineCalls += a.calls
		fusedCalls += z.calls
		allBytes += z.bytes
		baselineTime += a.elapsed
		fusedTime += z.elapsed
		t.Logf("%s %s %s raw=%d calls=%d/%d elapsed=%s/%s", x.File, x.Variable, x.Case, x.Bytes, a.calls, z.calls, a.elapsed, z.elapsed)
	}
	if len(q) != 144 || allBytes != 19218750 || baselineCalls != 186829 || fusedCalls != 79177 {
		t.Fatal("actual total", len(q), allBytes, baselineCalls, fusedCalls)
	}
	t.Logf("actual native windows=%d bytes=%d calls=%d/%d elapsed=%s/%s", len(q), allBytes, baselineCalls, fusedCalls, baselineTime, fusedTime)
}
