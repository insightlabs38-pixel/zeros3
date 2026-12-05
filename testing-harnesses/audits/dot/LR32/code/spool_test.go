//go:build linux

package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"unsafe"
)

const lr32SpoolPartWidth = 44
const lr32SpoolOutWidth = 40
const lr32SpoolBuffer = 4096

var lr32BucketFull = errors.New("scratch partition exceeds configured row limit")

type lr32Ordinal struct {
	lr32Event
	ordinal uint32
}
type lr32Spool struct {
	file                                   *os.File
	starts                                 [257]uint32
	order                                  []uint32
	maxTemporary                           int64
	bytesRead, bytesWritten, allocatedPeak int64
}

func lr32SpoolInput(x []lr32Event, dir string, limit int) (r *lr32Spool, err error) {
	if uint64(len(x)) > math.MaxUint32 {
		return nil, fmt.Errorf("input exceeds scratch ordinal width")
	}
	var counts [256]int
	var files [256]*os.File
	var buffers [256]*bufio.Writer
	var bufCount int
	pathFor := func(b int) string { return filepath.Join(dir, fmt.Sprintf("part-%03d", b)) }
	// The bounded variant rejects skew before emitting any result, rather than
	// truncating, accepting partial membership, or silently exceeding the cap.
	for _, v := range x {
		b := v.key[0]
		counts[b]++
		if counts[b] > limit {
			return nil, fmt.Errorf("%w: %d", lr32BucketFull, b)
		}
	}
	defer func() {
		for i, f := range files {
			if f != nil {
				f.Close()
				os.Remove(pathFor(i))
			} else if err != nil && counts[i] != 0 {
				os.Remove(pathFor(i))
			}
		}
		if err != nil && r != nil && r.file != nil {
			r.file.Close()
			os.Remove(r.file.Name())
		}
	}()
	var wire [lr32SpoolPartWidth]byte
	for i, v := range x {
		b := v.key[0]
		if files[b] == nil {
			f, e := os.Create(pathFor(int(b)))
			if e != nil {
				return nil, e
			}
			files[b] = f
			buffers[b] = bufio.NewWriterSize(f, lr32SpoolBuffer)
			bufCount++
		}
		copy(wire[:32], v.key[:])
		binary.LittleEndian.PutUint64(wire[32:40], uint64(v.n))
		binary.LittleEndian.PutUint32(wire[40:], uint32(i))
		if _, e := buffers[b].Write(wire[:]); e != nil {
			return nil, e
		}
	}
	r = &lr32Spool{bytesWritten: int64(len(x) * lr32SpoolPartWidth)}
	allocated := func(f *os.File) (int64, error) {
		m, e := f.Stat()
		if e != nil {
			return 0, e
		}
		return m.Sys().(*syscall.Stat_t).Blocks * 512, nil
	}
	var parts int64
	for b, f := range files {
		if f == nil {
			continue
		}
		if e := buffers[b].Flush(); e != nil {
			return nil, e
		}
		buffers[b] = nil
		n, e := allocated(f)
		if e != nil {
			return nil, e
		}
		parts += n
		if e = f.Close(); e != nil {
			return nil, e
		}
		files[b] = nil // defer closes only files still open
	}
	r.allocatedPeak = parts
	save, e := os.Create(filepath.Join(dir, "ordered-keys"))
	if e != nil {
		return nil, e
	}
	r.file = save
	defer func() {
		if err != nil {
			save.Close()
			os.Remove(save.Name())
		}
	}()
	out := bufio.NewWriterSize(save, 32<<10)
	byFirst := make([]uint32, len(x))
	var outIndex uint32
	var perPartition int
	for b, num := range counts {
		r.starts[b] = outIndex
		if num == 0 {
			continue
		}
		data, e := os.ReadFile(pathFor(b))
		if e != nil {
			return nil, e
		}
		if len(data) != num*lr32SpoolPartWidth {
			return nil, io.ErrUnexpectedEOF
		}
		r.bytesRead += int64(len(data))
		rows := make([]lr32Ordinal, num)
		for i := range rows {
			v := data[i*lr32SpoolPartWidth : (i+1)*lr32SpoolPartWidth]
			copy(rows[i].key[:], v[:32])
			rows[i].n = int64(binary.LittleEndian.Uint64(v[32:40]))
			rows[i].ordinal = binary.LittleEndian.Uint32(v[40:])
		}
		perPartition = max(perPartition, cap(data)+int(unsafe.Sizeof(lr32Ordinal{}))*cap(rows))
		slices.SortFunc(rows, func(a, b lr32Ordinal) int { return bytes.Compare(a.key[:], b.key[:]) })
		for i := 0; i < len(rows); {
			j := i + 1
			first, last := rows[i].ordinal, rows[i].ordinal
			n := rows[i].n
			for j < len(rows) && rows[j].key == rows[i].key {
				first = min(first, rows[j].ordinal)
				if rows[j].ordinal > last {
					last = rows[j].ordinal
					n = rows[j].n
				}
				j++
			}
			copy(wire[:32], rows[i].key[:])
			binary.LittleEndian.PutUint64(wire[32:40], uint64(n))
			if _, e := out.Write(wire[:lr32SpoolOutWidth]); e != nil {
				return nil, e
			}
			byFirst[first] = outIndex + 1
			outIndex++
			i = j
		}
		if e := out.Flush(); e != nil {
			return nil, e
		}
		used, e := allocated(save)
		if e != nil {
			return nil, e
		}
		r.allocatedPeak = max(r.allocatedPeak, parts+used)
		st, e := os.Stat(pathFor(b))
		if e != nil {
			return nil, e
		}
		parts -= st.Sys().(*syscall.Stat_t).Blocks * 512
		if e = os.Remove(pathFor(b)); e != nil {
			return nil, e
		}
	}
	if e := out.Flush(); e != nil {
		return nil, e
	}
	r.bytesWritten += int64(outIndex) * lr32SpoolOutWidth
	r.starts[256] = outIndex
	r.order = make([]uint32, 0, outIndex)
	for _, loc := range byFirst {
		if loc != 0 {
			r.order = append(r.order, loc-1)
		}
	}
	// Explicit array/IO buffer sizes, not RSS: Go collector freedom and
	// buffers pending collection can raise peak resident bytes.
	r.maxTemporary = int64(max(bufCount*lr32SpoolBuffer, perPartition+4*len(byFirst)+(32<<10), 4*len(byFirst)+4*cap(r.order)))
	return r, nil
}
func (s *lr32Spool) at(i uint32) (v lr32Event, e error) {
	var b [lr32SpoolOutWidth]byte
	if _, e = s.file.ReadAt(b[:], int64(i)*lr32SpoolOutWidth); e != nil {
		return v, e
	}
	copy(v.key[:], b[:32])
	v.n = int64(binary.LittleEndian.Uint64(b[32:]))
	return v, nil
}
func (s *lr32Spool) get(k [32]byte) (int64, bool, error) {
	b := int(k[0])
	lo, hi := s.starts[b], s.starts[b+1]
	for lo < hi {
		mid := lo + (hi-lo)/2
		got, e := s.at(mid)
		if e != nil {
			return 0, false, e
		}
		cmp := bytes.Compare(got.key[:], k[:])
		if cmp == 0 {
			return got.n, true, nil
		}
		if cmp < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return 0, false, nil
}
func TestLR32SpoolExact(t *testing.T) {
	for _, shape := range []string{"unique", "repeat", "skew16", "quarter"} {
		evt := lr32Fixture(29013, shape, 322550)
		stock := lr32Build(evt, "hash-hint")
		f, e := lr32SpoolInput(evt, t.TempDir(), 32768)
		if e != nil {
			t.Fatal(e)
		}
		defer f.file.Close()
		if len(f.order) != stock.count() {
			t.Fatal("live count", shape)
		}
		for i, idx := range f.order {
			got, e := f.at(idx)
			if e != nil || got != stock.inspect(i) {
				t.Fatalf("ordered exact %s %d %v", shape, i, e)
			}
		}
		misses := lr32Fixture(512, "unique", 322550+9)
		for i, x := range misses {
			k := x.key
			if i%2 == 0 {
				k = evt[i*7].key
			}
			v, b, e := f.get(k)
			vv, bb := stock.lookup(k)
			if e != nil || b != bb || v != vv {
				t.Fatalf("membership %s %d %v", shape, i, e)
			}
		}
		t.Logf("LR32SPOOL %s events=%d unique=%d read=%d wrote=%d allocPeak=%d scratchArrays=%d orderBytes=%d",
			shape, len(evt), stock.count(), f.bytesRead, f.bytesWritten, f.allocatedPeak, f.maxTemporary, 4*cap(f.order))
	}
	e := lr32Fixture(33000, "skew16", 322701)
	dir := t.TempDir()
	got, err := lr32SpoolInput(e, dir, 32768)
	fs, er := os.ReadDir(dir)
	if got != nil || !errors.Is(err, lr32BucketFull) || er != nil || len(fs) != 0 {
		t.Fatalf("cap result %v %v extra files=%d", got, err, len(fs))
	}
}
func BenchmarkLR32Spool(b *testing.B) {
	for _, shape := range []string{"unique", "repeat"} {
		e := lr32Fixture(1<<17, shape, 322991)
		b.Run(shape, func(b *testing.B) {
			root := b.TempDir()
			b.ReportAllocs()
			var written, read, maxArrays, maxDisk int64
			for b.Loop() {
				path, err := os.MkdirTemp(root, "phase-*")
				if err != nil {
					b.Fatal(err)
				}
				x, err := lr32SpoolInput(e, path, 32768)
				if err != nil {
					b.Fatal(err)
				}
				written = x.bytesWritten
				read = x.bytesRead
				maxArrays = x.maxTemporary
				maxDisk = x.allocatedPeak
				x.file.Close()
				os.RemoveAll(path)
			}
			b.ReportMetric(float64(written), "spool-WB/op")
			b.ReportMetric(float64(read), "spool-RB/op")
			b.ReportMetric(float64(maxArrays), "arrayBound-B")
			b.ReportMetric(float64(maxDisk), "ext4Peak-B")
		})
	}
}

// Same event stream and sizes as the scratch-spool benchmark, without files.
func BenchmarkLR32SpoolNativeControl(b *testing.B) {
	for _, shape := range []string{"unique", "repeat"} {
		e := lr32Fixture(1<<17, shape, 322991)
		for _, m := range []string{"hash-hint", "hash-events"} {
			b.Run(shape+"/"+m, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					lr32Sink = lr32Build(e, m)
				}
				b.ReportMetric(float64(lr32Sink.payload()), "retained-B")
			})
		}
	}
}
