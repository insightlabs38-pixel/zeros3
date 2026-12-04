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
	"slices"
	"testing"
)

type lr17Run struct {
	off, size int64
	reader    *bufio.Reader
	head      bundleChunkDesc
	scratch   [36]byte
}

func (r *lr17Run) next() error {
	b := &r.scratch
	if _, e := io.ReadFull(r.reader, b[:]); e != nil {
		return e
	}
	copy(r.head.sha[:], b[:32])
	r.head.length = binary.BigEndian.Uint32(b[32:])
	return nil
}

type lr17Merge struct {
	order []int
	runs  []lr17Run
}

func (h lr17Merge) Len() int { return len(h.order) }
func (h lr17Merge) Less(i, j int) bool {
	return lr17UintLess(h.runs[h.order[i]].head, h.runs[h.order[j]].head) < 0
}
func (h lr17Merge) Swap(i, j int) { h.order[i], h.order[j] = h.order[j], h.order[i] }
func (h *lr17Merge) Push(v any)   { h.order = append(h.order, v.(int)) }
func (h *lr17Merge) Pop() any {
	n := len(h.order) - 1
	v := h.order[n]
	h.order = h.order[:n]
	return v
}

type lr17Receipt struct {
	sum     [32]byte
	n       int
	scratch int64
}

func lr17Spill(ds []bundleChunkDesc, root string, win int) (lr17Receipt, error) {
	return lr17SpillFill(len(ds), root, win, func(dst []bundleChunkDesc, at int) { copy(dst, ds[at:]) })
}
func lr17SpillFill(total int, root string, win int, fill func([]bundleChunkDesc, int)) (lr17Receipt, error) {

	var receipt lr17Receipt
	f, e := os.CreateTemp(root, "l17-runs-")
	if e != nil {
		return receipt, e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	tmp := make([]bundleChunkDesc, win)
	w := bufio.NewWriterSize(f, 64<<10)
	var ranges []lr17Run
	var b [36]byte
	for i := 0; i < total; i += win {
		n := min(win, total-i)
		fill(tmp[:n], i)
		out, e := lr17Plan(tmp[:n], "adaptive")
		if e != nil {
			return receipt, e
		}
		run := lr17Run{off: receipt.scratch, size: int64(len(out)) * 36}
		for _, x := range out {
			copy(b[:], x.sha[:])
			binary.BigEndian.PutUint32(b[32:], x.length)
			if _, e = w.Write(b[:]); e != nil {
				return receipt, e
			}
		}
		ranges = append(ranges, run)
		receipt.scratch += run.size
	}
	if e = w.Flush(); e != nil {
		return receipt, e
	}
	h := lr17Merge{runs: ranges}
	for i := range h.runs {
		r := &h.runs[i]
		r.reader = bufio.NewReaderSize(io.NewSectionReader(f, r.off, r.size), 8<<10)
		if e = r.next(); e != nil {
			return receipt, e
		}
		h.order = append(h.order, i)
	}
	heap.Init(&h)
	sha := sha256.New()
	var previous bundleChunkDesc
	for h.Len() > 0 {
		r := &h.runs[h.order[0]]
		c := r.head
		if receipt.n > 0 && previous.sha == c.sha {
			if previous.length != c.length {
				return receipt, bundleErr("chunk %x recorded with contradictory lengths %d and %d", c.sha, previous.length, c.length)
			}
		} else {
			copy(b[:], c.sha[:])
			binary.BigEndian.PutUint32(b[32:], c.length)
			sha.Write(b[:])
			receipt.n++
			previous = c
		}
		if e = r.next(); e == io.EOF {
			heap.Pop(&h)
		} else if e != nil {
			return receipt, e
		} else {
			heap.Fix(&h, 0)
		}
	}
	sha.Sum(receipt.sum[:0])
	return receipt, nil
}
func TestLR17SpillExact(t *testing.T) {
	for _, shape := range lr17Shapes {
		ds := lr17Fixture(65539, shape, 22447)
		want, e := planBundleChunks(slices.Clone(ds))
		if e != nil {
			t.Fatal(e)
		}
		digest := lr17Digest(want)
		for _, window := range []int{1024, 8192, 32768} {
			r, e := lr17Spill(ds, t.TempDir(), window)
			if e != nil || r.n != len(want) || r.sum != digest {
				t.Fatal(shape, window, r, e)
			}
		}
	}
}
func BenchmarkLR17Spill(b *testing.B) {
	for _, n := range []int{131072, 1048576} {
		for _, shape := range []string{"repeat", "unique", "phase"} {
			b.Run(fmt.Sprintf("%d/%s", n, shape), func(b *testing.B) {
				d := lr17Fixture(n, shape, 7)
				for _, a := range []string{"stock", "spill8k", "spill64k"} {
					b.Run(a, func(b *testing.B) {
						dir := b.TempDir()
						b.ReportAllocs()
						var r lr17Receipt
						var e error
						for b.Loop() {
							if a == "stock" {
								x, e := planBundleChunks(slices.Clone(d))
								if e != nil {
									b.Fatal(e)
								}
								r = lr17Receipt{sum: lr17Digest(x), n: len(x)}
							} else {
								n := 8192
								if a == "spill64k" {
									n = 65536
								}
								r, e = lr17Spill(d, dir, n)
								if e != nil {
									b.Fatal(e)
								}
							}
						}
						b.ReportMetric(float64(r.scratch), "scratch-B")
						b.ReportMetric(float64(r.n), "unique")
						entries, e := os.ReadDir(dir)
						if e != nil || len(entries) != 0 {
							b.Fatalf("scratch not cleaned at %s (%s): %v", filepath.Base(dir), a, e)
						}
					})
				}
			})
		}
	}
}
func TestLR17AllEqual(t *testing.T) {
	d := lr17Fixture(1, "unique", 4)
	row := d[0]
	d = make([]bundleChunkDesc, 1<<17)
	for i := range d {
		d[i] = row
	}
	r, e := lr17Plan(d, "adaptive")
	if e != nil || len(r) != 1 || !bytes.Equal(r[0].sha[:], row.sha[:]) {
		t.Fatal("all-equal path")
	}
}

func lr17Fill(rows []bundleChunkDesc, from, total int, shape string) {
	var input [16]byte
	binary.BigEndian.PutUint64(input[:8], 67129)
	for i := range rows {
		ord := from + i
		switch shape {
		case "repeat":
			ord = ord % 128
		case "phase":
			if ord < total/2 {
				ord %= 128
			}
		}
		binary.BigEndian.PutUint64(input[8:], uint64(ord))
		rows[i] = bundleChunkDesc{sha256.Sum256(input[:]), uint32(ord%65536 + 73)}
	}
}
func TestLR17StreamingInput(t *testing.T) {
	for _, shape := range []string{"unique", "repeat", "phase"} {
		n := 50003
		fill := func(dst []bundleChunkDesc, off int) { lr17Fill(dst, off, n, shape) }
		stock := make([]bundleChunkDesc, n)
		fill(stock, 0)
		want, e := planBundleChunks(stock)
		if e != nil {
			t.Fatal(e)
		}
		got, e := lr17SpillFill(n, t.TempDir(), 8192, fill)
		if e != nil || got.n != len(want) || got.sum != lr17Digest(want) {
			t.Fatal(shape, e, got)
		}
	}
}
func BenchmarkLR17StreamInput(b *testing.B) {
	for _, shape := range []string{"repeat", "unique", "phase"} {
		b.Run(shape, func(b *testing.B) {
			n := 1 << 20
			fill := func(dst []bundleChunkDesc, off int) { lr17Fill(dst, off, n, shape) }
			for _, a := range []string{"stock", "adaptive", "spill8k", "spill64k"} {
				b.Run(a, func(b *testing.B) {
					dir := b.TempDir()
					b.ReportAllocs()
					var r lr17Receipt
					var e error
					for b.Loop() {
						if a == "stock" || a == "adaptive" {
							d := make([]bundleChunkDesc, n)
							fill(d, 0)
							x, e := lr17Plan(d, a)
							if e != nil {
								b.Fatal(e)
							}
							r = lr17Receipt{sum: lr17Digest(x), n: len(x)}
						} else {
							w := 8192
							if a == "spill64k" {
								w = 65536
							}
							r, e = lr17SpillFill(n, dir, w, fill)
							if e != nil {
								b.Fatal(e)
							}
						}
					}
					b.ReportMetric(float64(r.scratch), "scratch-B")
					b.ReportMetric(float64(r.n), "unique")
				})
			}
		})
	}
}
