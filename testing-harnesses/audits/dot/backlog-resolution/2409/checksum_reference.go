package main

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"time"
)

type matrix [32]uint32

func apply(m *matrix, x uint32) (r uint32) {
	for j := 0; x != 0; j++ {
		if x&1 != 0 {
			r ^= m[j]
		}
		x >>= 1
	}
	return
}
func square(m *matrix) (s matrix) {
	for i := range s {
		s[i] = apply(m, m[i])
	}
	return
}

type shifter [64]matrix

func newShift(poly uint32) (s shifter) {
	var bit matrix
	bit[0] = poly
	for i := 1; i < 32; i++ {
		bit[i] = 1 << uint(i-1)
	}
	two := square(&bit)
	four := square(&two)
	s[0] = square(&four)
	for i := 1; i < len(s); i++ {
		s[i] = square(&s[i-1])
	}
	return
}
func (s *shifter) shift(x uint32, n int64) uint32 {
	if n < 0 {
		panic("negative length")
	}
	for j := 0; n != 0; j++ {
		if n&1 != 0 {
			x = apply(&s[j], x)
		}
		n >>= 1
	}
	return x
}
func (s *shifter) join(a, b uint32, n int64) uint32 { return s.shift(a, n) ^ b }

type countReader struct {
	f          *os.File
	req, bytes int64
}

func (r *countReader) read(p []byte, at int64) {
	if len(p) == 0 {
		return
	}
	n, e := r.f.ReadAt(p, at)
	r.req++
	r.bytes += int64(n)
	if n != len(p) || e != nil {
		panic(fmt.Sprintf("read %d/%d %v", n, len(p), e))
	}
}

type index struct {
	size, block int64
	prefix      []uint32
	sha         [32]byte
	sh          shifter
	tab         *crc32.Table
}

func build(r *countReader, size, block int64, poly uint32) index {
	x := index{size: size, block: block, tab: crc32.MakeTable(poly), sh: newShift(poly)}
	p := make([]byte, block)
	h := sha256.New()
	direct := crc32.New(x.tab)
	x.prefix = append(x.prefix, 0)
	for at := int64(0); at < size; at += block {
		q := p[:min(block, size-at)]
		r.read(q, at)
		h.Write(q)
		direct.Write(q)
		v := x.sh.join(x.prefix[len(x.prefix)-1], crc32.Checksum(q, x.tab), int64(len(q)))
		if v != direct.(hash.Hash32).Sum32() {
			panic("prefix mismatch")
		}
		x.prefix = append(x.prefix, v)
	}
	copy(x.sha[:], h.Sum(nil))
	return x
}
func (x *index) rangeCRC(r *countReader, lo, hi int64, scratch []byte) uint32 {
	if lo < 0 || hi < lo || hi > x.size {
		panic("bad range")
	}
	if hi == lo {
		return 0
	}
	block := x.block
	first := (lo + block - 1) / block
	last := hi / block
	if first >= last {
		b := scratch[:hi-lo]
		r.read(b, lo)
		return crc32.Checksum(b, x.tab)
	}
	a := scratch[:first*block-lo]
	r.read(a, lo)
	left := crc32.Checksum(a, x.tab)
	middleLen := (last - first) * block
	middle := x.prefix[last] ^ x.sh.shift(x.prefix[first], middleLen)
	v := x.sh.join(left, middle, middleLen)
	tail := scratch[:hi-last*block]
	r.read(tail, last*block)
	return x.sh.join(v, crc32.Checksum(tail, x.tab), int64(len(tail)))
}
func main() {
	if len(os.Args) != 3 {
		panic("source and ELF paths required")
	}
	expected := []string{"f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69", "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"}
	for fnum, path := range os.Args[1:] {
		f, e := os.Open(path)
		if e != nil {
			panic(e)
		}
		st, e := f.Stat()
		if e != nil {
			panic(e)
		}
		size := st.Size()
		h := sha256.New()
		if n, e := io.Copy(h, f); e != nil || n != size {
			panic("initial proof")
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != expected[fnum] {
			panic("source identity")
		}
		for _, poly := range []uint32{crc32.Castagnoli, crc32.IEEE} {
			for _, block := range []int64{4096, 65536} {
				owner := countReader{f: f}
				start := time.Now()
				x := build(&owner, size, block, poly)
				elapsed := time.Since(start)
				if fmt.Sprintf("%x", x.sha) != expected[fnum] || owner.bytes != size {
					panic("exact build")
				}
				fmt.Printf("file=%d poly=%08x block=%d size=%d bound_sha=%x build_bytes=%d requests=%d residue_metadata=%d build_ns=%d\n", fnum, poly, block, size, x.sha, owner.bytes, owner.req, len(x.prefix)*4, elapsed.Nanoseconds())
				rnd := rand.New(rand.NewSource(2409))
				scratch := make([]byte, 8<<20)
				for _, width := range []int64{4096, 65536, 1 << 20, 8 << 20} {
					span := min(width, size)
					type q struct{ lo, hi int64 }
					var qs []q
					for k := 0; k < 48; k++ {
						at := rnd.Int63n(size - span + 1)
						if k%4 == 0 {
							at = at / block * block
						}
						qs = append(qs, q{at, at + span})
					}
					qs = append(qs, q{0, 0}, q{size, size}, q{size - span, size})
					want := make([]uint32, len(qs))
					a, b := countReader{f: f}, countReader{f: f}
					start := time.Now()
					for i, q := range qs {
						p := scratch[:q.hi-q.lo]
						a.read(p, q.lo)
						want[i] = crc32.Checksum(p, x.tab)
					}
					direct := time.Since(start)
					start = time.Now()
					for i, q := range qs {
						if v := x.rangeCRC(&b, q.lo, q.hi, scratch); v != want[i] {
							panic(fmt.Sprintf("range CRC %d %d %d %d", i, q.lo, q.hi, v))
						}
					}
					composed := time.Since(start)
					fmt.Printf("file=%d poly=%08x block=%d width=%d queries=%d direct_req=%d direct_bytes=%d index_req=%d index_bytes=%d direct_ns=%d index_ns=%d exact=true\n", fnum, poly, block, span, len(qs), a.req, a.bytes, b.req, b.bytes, direct.Nanoseconds(), composed.Nanoseconds())
				}
			}
		}
		f.Close()
	}
}
