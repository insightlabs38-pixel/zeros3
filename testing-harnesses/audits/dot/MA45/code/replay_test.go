package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
)

type ma45Call struct {
	base   int
	off, n int64
	pref   bool
}
type ma45Body struct {
	data []byte
	id   int
	h    hash.Hash
	err  error
}

func (b *ma45Body) Size() int64 { return int64(len(b.data)) }
func (b *ma45Body) note(c ma45Call) {
	if b.h == nil {
		return
	}
	var row [25]byte
	binary.LittleEndian.PutUint64(row[0:8], uint64(c.base))
	binary.LittleEndian.PutUint64(row[8:16], uint64(c.off))
	binary.LittleEndian.PutUint64(row[16:24], uint64(c.n))
	if c.pref {
		row[24] = 1
	}
	b.h.Write(row[:])
}
func (b *ma45Body) ReadAt(p []byte, off int64) (int, error) {
	b.note(ma45Call{b.id, off, int64(len(p)), false})
	if b.err != nil {
		return 0, b.err
	}
	if off < 0 || off >= int64(len(b.data)) {
		return 0, io.EOF
	}
	n := copy(p, b.data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func (b *ma45Body) prefetch(off, n int64) { b.note(ma45Call{b.id, off, n, true}) }

func ma45Fixture(kind string, h hash.Hash) ([]xdOp, []authBody, []byte) {
	const n = 1280
	r := rand.New(rand.NewSource(450299))
	raw := [][]byte{make([]byte, 2<<20), make([]byte, 2<<20)}
	for _, p := range raw {
		r.Read(p)
	}
	bs := []authBody{&ma45Body{raw[0], 0, h, nil}, &ma45Body{raw[1], 1, h, nil}}
	var ops []xdOp
	var plain []byte
	for i := 0; i < n; i++ {
		w := 17 + r.Intn(365)
		o := xdOp{tpos: int64(len(plain)), n: int64(w), base: 0, off: int64(i * 384)}
		switch kind {
		case "descending":
			o.off = int64((n - i - 1) * 384)
		case "shuffled", "mixed", "residual":
			o.off = r.Int63n(1 << 20)
			o.base = i % 2
		case "clustered":
			o.base = (i / (n / 2))
			o.off = int64((i/5)*512 + (i%5)*13)
		case "literals":
			o.base = -1
		}
		if (kind == "mixed" || kind == "residual") && i%6 == 1 {
			o.base = -1
		}
		if o.base < 0 {
			o.lit = make([]byte, w)
			r.Read(o.lit)
			plain = append(plain, o.lit...)
		} else {
			expect := append([]byte(nil), raw[o.base][o.off:o.off+o.n]...)
			if kind == "residual" && i%4 == 0 {
				o.res = make([]byte, w)
				r.Read(o.res)
				for j := range expect {
					expect[j] += o.res[j]
				}
			}
			plain = append(plain, expect...)
		}
		ops = append(ops, o)
	}
	return ops, bs, plain
}

func TestMA45ExecExact(t *testing.T) {
	for _, kind := range []string{"ascending", "descending", "shuffled", "clustered", "mixed", "residual", "literals"} {
		trace, wire := sha256.New(), sha256.New()
		ops, bases, plain := ma45Fixture(kind, trace)
		var x authExecState
		r := rand.New(rand.NewSource(450173))
		for i := 0; i < 188; i++ {
			off := r.Intn(len(plain) + 1)
			if i%4 == 0 {
				off = int(ops[i%len(ops)].tpos)
			}
			size := []int{1, 32, 4096, 65536, len(plain)}[i%5]
			dst := make([]byte, size)
			n, e := x.exec(ops, bases, dst, int64(off))
			want := plain[off:min(off+size, len(plain))]
			if e != nil || n != len(want) || !bytes.Equal(dst[:n], want) {
				t.Fatalf("%s: off=%d size=%d n=%d len=%d error=%v", kind, off, size, n, len(want), e)
			}
			wire.Write(dst[:n])
		}
		t.Logf("MA45REPLAY %s n=188 wire=%x trace=%x", kind, wire.Sum(nil), trace.Sum(nil))
	}
	bad := errors.New("injected ordinary base I/O failure")
	ops, bb, _ := ma45Fixture("ascending", nil)
	bb[0].(*ma45Body).err = bad
	var x authExecState
	if n, e := x.exec(ops, bb, make([]byte, 4096), 0); n != 0 || e != bad {
		t.Fatalf("base error: %d %v", n, e)
	}
}

func TestMA45CacheOrder(t *testing.T) {
	for _, budget := range []int64{8, 16, 24} {
		c := newAuthWinCache(budget)
		keys := make([]authWinKey, 8)
		for i := range keys {
			keys[i].gen = uint64(i)
		}
		var order []int
		for _, i := range []int{0, 1, 1, 2, 1, 3, 2, 0, 2, 4, 5, 5, 5, 0, 7, 1} {
			data, e := c.load(keys[i], func() ([]byte, error) { return bytes.Repeat([]byte{byte(i + 1)}, 4), nil })
			if e != nil || len(data) != 4 || data[3] != byte(i+1) {
				t.Fatalf("cache data index %d", i)
			}
			newer := []int{i}
			for _, j := range order {
				if j != i {
					newer = append(newer, j)
				}
			}
			order = newer[:min(len(newer), int(budget/4))]
			k := 0
			for e := c.head; e != nil; e = e.next {
				if k >= len(order) || e.k != keys[order[k]] {
					t.Fatalf("budget %d order at %d trace %v", budget, k, order)
				}
				k++
			}
			if k != len(order) || c.used != int64(k*4) || c.tail.k != keys[order[k-1]] {
				t.Fatalf("bad endpoints at %v", order)
			}
		}
		// Repeated non-loading lookups must retain a valid MRU pointer and
		// return the identical immutable entry.
		for i := 0; i < 13; i++ {
			if got, ok := c.get(c.head.k); !ok || len(got) != 4 {
				t.Fatal("missing MRU")
			}
		}
		before := c.used
		x := authWinKey{off: -1}
		d, e := c.load(x, func() ([]byte, error) { return make([]byte, budget), nil })
		if e != nil || int64(len(d)) != budget || c.used != before {
			t.Fatal("oversized load changed retained budget")
		}
	}
	cache := newAuthWinCache(1024)
	var calls atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	k := authWinKey{off: 7}
	for i := 0; i < 16; i++ {
		wg.Go(func() {
			<-start
			p, e := cache.load(k, func() ([]byte, error) { calls.Add(1); return []byte{2, 3, 5}, nil })
			if e != nil || !bytes.Equal(p, []byte{2, 3, 5}) {
				t.Errorf("flight error %v or data %v", e, p)
			}
		})
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("physical builds %d", calls.Load())
	}
	var w authWinBody
	for _, i := range []int32{1, 2, 2, 3, 1, 3, 3, 5, 4, 6, 1} {
		size := int64(authWinProgBytes / 3)
		p, e := w.cached(authProgKey{i, 1}, true, func() (authWinProg, error) { return authWinProg{size: size, ops: []xdOp{{n: int64(i)}}}, nil })
		if e != nil || p.ops[0].n != int64(i) || w.pbytes > authWinProgBytes {
			t.Fatalf("program trace %d", i)
		}
		t.Logf("MA45LRU access=%d order=%v bytes=%d", i, w.porder, w.pbytes)
	}
}

var ma45Sink byte

func BenchmarkMA45Exec(b *testing.B) {
	for _, kind := range []string{"ascending", "clustered", "shuffled", "mixed", "residual", "literals"} {
		ops, bs, plain := ma45Fixture(kind, nil)
		for _, w := range []int{4096, 65536, len(plain)} {
			b.Run(fmt.Sprintf("%s/%d", kind, w), func(b *testing.B) {
				var x authExecState
				dst := make([]byte, w)
				var i int
				b.ReportAllocs()
				for b.Loop() {
					off := int64((i * 4001) % (len(plain) - w + 1))
					if n, e := x.exec(ops, bs, dst, off); e != nil || n != w {
						b.Fatal(e, n)
					}
					ma45Sink ^= dst[w-1]
					i++
				}
			})
		}
	}
}

func BenchmarkMA45Cache(b *testing.B) {
	for _, pattern := range []string{"mru", "fanout", "cold"} {
		for _, count := range []int{16, 768} {
			keyFor := func(i int) int {
				switch pattern {
				case "fanout":
					return (i * 481) % count
				case "cold":
					return count + i
				default:
					return count - 1
				}
			}
			b.Run(fmt.Sprintf("shared/%s/%d", pattern, count), func(b *testing.B) {
				wc := newAuthWinCache(int64(count * 64))
				q := make([]byte, 64)
				for i := 0; i < count; i++ {
					wc.load(authWinKey{gen: uint64(i)}, func() ([]byte, error) { return q, nil })
				}
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					k := authWinKey{gen: uint64(keyFor(i))}
					if _, ok := wc.get(k); !ok {
						wc.load(k, func() ([]byte, error) { return q, nil })
					}
					i++
				}
			})
			b.Run(fmt.Sprintf("program/%s/%d", pattern, count), func(b *testing.B) {
				var wb authWinBody
				cost := authWinProgBytes / int64(count)
				for i := 0; i < count; i++ {
					wb.cached(authProgKey{int32(i), 1}, true, func() (authWinProg, error) { return authWinProg{size: cost}, nil })
				}
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					wb.cached(authProgKey{int32(keyFor(i)), 1}, true, func() (authWinProg, error) { return authWinProg{size: cost}, nil })
					i++
				}
			})
		}
	}
}
