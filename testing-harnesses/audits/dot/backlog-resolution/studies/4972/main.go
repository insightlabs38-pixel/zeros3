// Standalone standard-library reference, not a ZeroS3 production change.
// It generates ordinary BGZF + TBI for real sorted BED data. Fragments retain
// page-local offsets and can be reused across exact matching page digests.
package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sort"
	"strconv"
	"time"
)

const rawBlock = 60 << 10

var eof = []byte{31, 139, 8, 4, 0, 0, 0, 0, 0, 255, 6, 0, 66, 67, 2, 0, 27, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0}

type ann struct {
	name     string
	beg, end int64
	lo, hi   int
}
type pair struct{ a, z uint64 }
type fragment struct {
	name   string
	data   []byte
	bins   map[uint32][]pair
	linear map[uint32]uint64
	raw    int
}
type catalog struct {
	bins   map[uint32][]pair
	linear map[uint32]uint64
}
type metrics struct {
	Input                                              string
	InputSHA                                           string
	Bytes, Pages, FreshPages, FreshRaw, Encoded, Index int
	BuildNS, MergeNS                                   int64
}

func bgblock(b []byte) ([]byte, error) {
	if len(b) > rawBlock {
		return nil, errors.New("oversize raw block")
	}
	var d bytes.Buffer
	w, e := flate.NewWriter(&d, flate.DefaultCompression)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(b); e != nil {
		w.Close()
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	n := 18 + d.Len() + 8
	if n > 65536 {
		return nil, errors.New("oversize compressed block")
	}
	x := []byte{31, 139, 8, 4, 0, 0, 0, 0, 0, 255, 6, 0, 66, 67, 2, 0}
	x = binary.LittleEndian.AppendUint16(x, uint16(n-1))
	x = append(x, d.Bytes()...)
	x = binary.LittleEndian.AppendUint32(x, crc32.ChecksumIEEE(b))
	x = binary.LittleEndian.AppendUint32(x, uint32(len(b)))
	return x, nil
}
func bgstream(b []byte) (data []byte, offsets []uint64, e error) {
	offsets = append(offsets, 0)
	for len(b) > 0 {
		n := min(rawBlock, len(b))
		x, err := bgblock(b[:n])
		if err != nil {
			return nil, nil, err
		}
		data = append(data, x...)
		offsets = append(offsets, uint64(len(data)))
		b = b[n:]
	}
	return data, offsets, nil
}
func lines(b []byte) ([]ann, error) {
	var out []ann
	seen := map[string]bool{}
	last := ""
	var lastBeg int64
	for at := 0; at < len(b); {
		j := bytes.IndexByte(b[at:], '\n')
		end := len(b)
		if j >= 0 {
			end = at + j + 1
		}
		line := bytes.TrimRight(b[at:end], "\r\n")
		f := bytes.SplitN(line, []byte{'\t'}, 4)
		if len(f) < 3 || len(f[0]) == 0 {
			return nil, fmt.Errorf("invalid BED at %d", at)
		}
		c := string(f[0])
		if bytes.IndexByte(f[0], 0) >= 0 {
			return nil, errors.New("invalid contig")
		}
		a, e := strconv.ParseInt(string(f[1]), 10, 64)
		if e != nil {
			return nil, e
		}
		z, e := strconv.ParseInt(string(f[2]), 10, 64)
		if e != nil {
			return nil, e
		}
		if a < 0 || z < a || a >= 1<<29 || z > 1<<29 {
			return nil, errors.New("outside TBI BED domain")
		}
		if c != last {
			if seen[c] {
				return nil, errors.New("noncontiguous contig")
			}
			seen[c] = true
			last = c
			lastBeg = a
		}
		if a < lastBeg {
			return nil, errors.New("unsorted BED")
		}
		lastBeg = a
		out = append(out, ann{c, a, z, at, end})
		at = end
	}
	return out, nil
}
func endPage(line []byte) bool {
	h := uint64(14695981039346656037)
	for _, c := range line {
		h = (h ^ uint64(c)) * 1099511628211
	}
	return h%65536 < uint64(len(line))
}
func regbin(b, e int64) uint32 {
	e = max(e, b+1) - 1
	for _, x := range []struct {
		s uint
		o uint32
	}{{14, 4681}, {17, 585}, {20, 73}, {23, 9}, {26, 1}} {
		if b>>x.s == e>>x.s {
			return x.o + uint32(b>>x.s)
		}
	}
	return 0
}
func makeFragment(b []byte, rs []ann) (*fragment, error) {
	data, offs, e := bgstream(b)
	if e != nil {
		return nil, e
	}
	x := &fragment{name: rs[0].name, data: data, bins: map[uint32][]pair{}, linear: map[uint32]uint64{}, raw: len(b)}
	vo := func(n int) uint64 {
		if n == len(b) {
			return offs[len(offs)-1] << 16
		}
		return offs[n/rawBlock]<<16 | uint64(n%rawBlock)
	}
	base := rs[0].lo
	for _, r := range rs {
		if r.name != x.name {
			return nil, errors.New("mixed page")
		}
		a, z := vo(r.lo-base), vo(r.hi-base)
		k := regbin(r.beg, r.end)
		x.bins[k] = append(x.bins[k], pair{a, z})
		for i := uint32(r.beg >> 14); i <= uint32((max(r.beg+1, r.end)-1)>>14); i++ {
			if _, ok := x.linear[i]; !ok {
				x.linear[i] = a
			}
		}
	}
	return x, nil
}
func build(b []byte, old map[[32]byte]*fragment) (fs []*fragment, cur map[[32]byte]*fragment, fresh, raw int, e error) {
	rs, e := lines(b)
	if e != nil {
		return nil, nil, 0, 0, e
	}
	cur = map[[32]byte]*fragment{}
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && rs[j].name == rs[i].name {
			j++
			r := rs[j-1]
			if endPage(b[r.lo:r.hi]) || j-i >= 8192 || r.hi-rs[i].lo >= 1<<20 {
				break
			}
		}
		p := b[rs[i].lo:rs[j-1].hi]
		key := sha256.Sum256(p)
		f := old[key]
		if f == nil {
			f, e = makeFragment(p, rs[i:j])
			if e != nil {
				return nil, nil, 0, 0, e
			}
			fresh++
			raw += len(p)
		}
		cur[key] = f
		fs = append(fs, f)
		i = j
	}
	return
}
func emit(fs []*fragment, w io.Writer) ([]byte, int, error) {
	by := map[string]*catalog{}
	var names []string
	var compressed uint64
	for _, f := range fs {
		if compressed >= 1<<48 || uint64(len(f.data)) >= 1<<48-compressed {
			return nil, 0, errors.New("BGZF offset overflow")
		}
		c := by[f.name]
		if c == nil {
			c = &catalog{bins: map[uint32][]pair{}, linear: map[uint32]uint64{}}
			by[f.name] = c
			names = append(names, f.name)
		}
		delta := compressed << 16
		for k, ps := range f.bins {
			for _, p := range ps {
				a, z := p.a+delta, p.z+delta
				dst := c.bins[k]
				if len(dst) > 0 && (a <= dst[len(dst)-1].z || a>>16 == dst[len(dst)-1].z>>16) {
					dst[len(dst)-1].z = max(dst[len(dst)-1].z, z)
				} else {
					dst = append(dst, pair{a, z})
				}
				c.bins[k] = dst
			}
		}
		for k, v := range f.linear {
			v += delta
			if old, ok := c.linear[k]; !ok || v < old {
				c.linear[k] = v
			}
		}
		n, e := w.Write(f.data)
		if e != nil {
			return nil, 0, e
		}
		if n != len(f.data) {
			return nil, 0, io.ErrShortWrite
		}
		compressed += uint64(n)
	}
	n, e := w.Write(eof)
	if e != nil {
		return nil, 0, e
	}
	if n != len(eof) {
		return nil, 0, io.ErrShortWrite
	}
	compressed += uint64(n)
	var namebytes []byte
	for _, c := range names {
		namebytes = append(namebytes, c...)
		namebytes = append(namebytes, 0)
	}
	ix := []byte{'T', 'B', 'I', 1}
	add32 := func(n uint32) { ix = binary.LittleEndian.AppendUint32(ix, n) }
	add64 := func(n uint64) { ix = binary.LittleEndian.AppendUint64(ix, n) }
	for _, n := range []uint32{uint32(len(names)), 0x10000, 1, 2, 3, 35, 0, uint32(len(namebytes))} {
		add32(n)
	}
	ix = append(ix, namebytes...)
	for _, name := range names {
		c := by[name]
		ks := make([]int, 0, len(c.bins))
		for k := range c.bins {
			ks = append(ks, int(k))
		}
		sort.Ints(ks)
		add32(uint32(len(ks)))
		for _, key := range ks {
			ps := c.bins[uint32(key)]
			add32(uint32(key))
			add32(uint32(len(ps)))
			for _, p := range ps {
				add64(p.a)
				add64(p.z)
			}
		}
		var count uint32
		for k := range c.linear {
			count = max(count, k+1)
		}
		add32(count)
		var prev uint64
		for k := uint32(0); k < count; k++ {
			if v, ok := c.linear[k]; ok {
				prev = v
			}
			add64(prev)
		}
	}
	add64(0)
	enc, _, e := bgstream(ix)
	if e != nil {
		return nil, 0, e
	}
	enc = append(enc, eof...)
	return enc, int(compressed), nil
}
func run() error {
	if len(os.Args) < 3 || len(os.Args)%2 != 1 {
		return errors.New("usage: reference INPUT OUTPUT.bed.gz [INPUT OUTPUT...]")
	}
	var cache map[[32]byte]*fragment
	for i := 1; i < len(os.Args); i += 2 {
		input, output := os.Args[i], os.Args[i+1]
		b, e := os.ReadFile(input)
		if e != nil {
			return e
		}
		t := time.Now()
		fs, cur, fresh, raw, e := build(b, cache)
		if e != nil {
			return e
		}
		buildTime := time.Since(t)
		t = time.Now()
		var data bytes.Buffer
		ix, n, e := emit(fs, &data)
		if e != nil {
			return e
		}
		mergeTime := time.Since(t)
		if e = os.WriteFile(output, data.Bytes(), 0600); e != nil {
			return e
		}
		if e = os.WriteFile(output+".tbi", ix, 0600); e != nil {
			return e
		}
		if e = json.NewEncoder(os.Stdout).Encode(metrics{input, fmt.Sprintf("%x", sha256.Sum256(b)), len(b), len(fs), fresh, raw, n, len(ix), buildTime.Nanoseconds(), mergeTime.Nanoseconds()}); e != nil {
			return e
		}
		cache = cur
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
