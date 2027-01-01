package main

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"sort"
	"strings"
)

const ivbgRawBlock4975 = 60 << 10

var ivbgEOF4975 = []byte{31, 139, 8, 4, 0, 0, 0, 0, 0, 255, 6, 0, 66, 67, 2, 0, 27, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0}

type ivbgAnn4975 struct {
	name     string
	beg, end int64
	lo, hi   int
}
type ivbgPair4975 struct{ a, z uint64 }
type ivbgFragment4975 struct {
	name   string
	data   []byte
	bins   map[uint32][]ivbgPair4975
	linear map[uint32]uint64
	raw    int
}
type ivbgCatalog4975 struct {
	bins   map[uint32][]ivbgPair4975
	linear map[uint32]uint64
}

func ivbgBlock4975(b []byte) ([]byte, error) {
	if len(b) > ivbgRawBlock4975 {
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
func ivbgStream4975(b []byte) (data []byte, offsets []uint64, e error) {
	offsets = append(offsets, 0)
	for len(b) > 0 {
		n := min(ivbgRawBlock4975, len(b))
		x, err := ivbgBlock4975(b[:n])
		if err != nil {
			return nil, nil, err
		}
		data = append(data, x...)
		offsets = append(offsets, uint64(len(data)))
		b = b[n:]
	}
	return data, offsets, nil
}
func ivbgBin4975(b, e int64) uint32 {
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
func ivbgFragmentBuild4975(b []byte, rs []ivbgAnn4975) (*ivbgFragment4975, error) {
	data, offs, e := ivbgStream4975(b)
	if e != nil {
		return nil, e
	}
	x := &ivbgFragment4975{name: rs[0].name, data: data, bins: map[uint32][]ivbgPair4975{}, linear: map[uint32]uint64{}, raw: len(b)}
	vo := func(n int) uint64 {
		if n == len(b) {
			return offs[len(offs)-1] << 16
		}
		return offs[n/ivbgRawBlock4975]<<16 | uint64(n%ivbgRawBlock4975)
	}
	base := 0
	for _, r := range rs {
		if r.name != x.name {
			return nil, errors.New("mixed page")
		}
		a, z := vo(r.lo-base), vo(r.hi-base)
		k := ivbgBin4975(r.beg, r.end)
		x.bins[k] = append(x.bins[k], ivbgPair4975{a, z})
		for i := uint32(r.beg >> 14); i <= uint32((max(r.beg+1, r.end)-1)>>14); i++ {
			if _, ok := x.linear[i]; !ok {
				x.linear[i] = a
			}
		}
	}
	return x, nil
}
func ivbgEmit4975(fs []*ivbgFragment4975, w io.Writer, format, seq, beg, end, meta uint32) ([]byte, int, error) {
	by := map[string]*ivbgCatalog4975{}
	var names []string
	var compressed uint64
	for _, f := range fs {
		if compressed >= 1<<48 || uint64(len(f.data)) >= 1<<48-compressed {
			return nil, 0, errors.New("BGZF offset overflow")
		}
		if f.name == "" {
			n, e := w.Write(f.data)
			if e != nil {
				return nil, 0, e
			}
			if n != len(f.data) {
				return nil, 0, io.ErrShortWrite
			}
			compressed += uint64(n)
			continue
		}
		c := by[f.name]
		if c == nil {
			c = &ivbgCatalog4975{bins: map[uint32][]ivbgPair4975{}, linear: map[uint32]uint64{}}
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
					dst = append(dst, ivbgPair4975{a, z})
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
	n, e := w.Write(ivbgEOF4975)
	if e != nil {
		return nil, 0, e
	}
	if n != len(ivbgEOF4975) {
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
	for _, n := range []uint32{uint32(len(names)), format, seq, beg, end, meta, 0, uint32(len(namebytes))} {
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
	enc, _, e := ivbgStream4975(ix)
	if e != nil {
		return nil, 0, e
	}
	enc = append(enc, ivbgEOF4975...)
	return enc, int(compressed), nil
}

// Test-only wrapper around the actual DF239 interval store. Source media is
// checked for every page (including cache hits), before reusing its compressed
// fragment. The actual output is verified independently by htslib.
type ivbgCacheKey4975 struct {
	digest              string
	preset, meta, name  string
	first, last, maxEnd int64
	records             int
}

func ivbgExportReference4975(ctx context.Context, s *Store, tree string, gen uint64, w io.Writer, old map[ivbgCacheKey4975]*ivbgFragment4975) ([]byte, map[ivbgCacheKey4975]*ivbgFragment4975, int, int64, error) {
	g, e := s.ivOpen(tree, gen)
	if e != nil {
		return nil, nil, 0, 0, e
	}
	defer g.close()
	h := &g.head
	if h.Layout.Preset != "bed" && h.Layout.Preset != "gff" && h.Layout.Preset != "vcf" {
		return nil, nil, 0, 0, ivErr("reference TBI layout unsupported")
	}
	if h.Layout.Meta != "#" {
		return nil, nil, 0, 0, ivErr("reference requires # comments")
	}
	seq, beg, end, zero := h.Layout.cols()
	var format uint32
	if zero {
		format = 0x10000
	}
	if h.Layout.Preset == "vcf" {
		format = 2
	}
	// An independent consumer filters by coordinates; preserve complete export bytes.
	// Prototype retains fragments for measurement; production needs a bounded cache.
	var fs []*ivbgFragment4975
	cur := map[ivbgCacheKey4975]*ivbgFragment4975{}
	var reused int
	var read int64
	extra := func(b *IntervalsBlock) error {
		x, e := g.read(b)
		if e != nil {
			return e
		}
		for l := range bytes.SplitAfterSeq(x, []byte{'\n'}) {
			if len(l) == 0 {
				continue
			}
			if !bytes.HasPrefix(ivLine(l), []byte{'#'}) {
				return ivErr("non-# header/trailer unsupported by reference")
			}
		}
		if len(x) == 0 {
			return nil
		}
		data, _, e := ivbgStream4975(x)
		if e != nil {
			return e
		}
		fs = append(fs, &ivbgFragment4975{data: data})
		read += int64(len(x))
		return nil
	}
	if e = extra(&h.Header); e != nil {
		return nil, nil, 0, 0, e
	}
	var prev int64
	var lastContig int = -1
	for i := range h.Pages {
		if e = ctx.Err(); e != nil {
			return nil, nil, 0, 0, e
		}
		p := &h.Pages[i]
		name := h.Contigs[p.Contig].Name
		if strings.IndexByte(name, 0) >= 0 {
			return nil, nil, 0, 0, ivErr("NUL contig")
		}
		x, e := g.read(&p.IntervalsBlock)
		if e != nil {
			return nil, nil, 0, 0, e
		}
		read += int64(len(x))
		key := ivbgCacheKey4975{p.SHA256, h.Layout.Preset, h.Layout.Meta, name, p.First, p.Last, p.MaxEnd, p.Records}
		f := old[key]
		if f != nil {
			// This receipt only reuses prior generated fragment, never skips source proof.
			if p.Contig == lastContig && p.First < prev {
				return nil, nil, 0, 0, ivErr("unsorted page")
			}
			reused++
		} else {
			rs, e := ivRecords(&h.Layout, p, x, name)
			if e != nil {
				return nil, nil, 0, 0, e
			}
			records := make([]ivbgAnn4975, 0, len(rs))
			at := 0
			maxEnd := int64(0)
			for _, r := range rs {
				if r.beg < 0 || r.end < r.beg || r.beg >= 1<<29 || r.end > 1<<29 {
					return nil, nil, 0, 0, ivErr("outside TBI coordinate domain")
				}
				if lastContig == p.Contig && r.beg < prev {
					return nil, nil, 0, 0, ivErr("unsorted record")
				}
				for l := range bytes.SplitAfterSeq(r.data[:r.line], []byte{'\n'}) {
					if len(l) > 0 && !bytes.HasPrefix(ivLine(l), []byte{'#'}) {
						return nil, nil, 0, 0, ivErr("non-# comments unsupported by reference")
					}
				}
				records = append(records, ivbgAnn4975{name, r.beg, r.end, at + r.line, at + len(r.data)})
				maxEnd = max(maxEnd, r.end)
				at += len(r.data)
				prev = r.beg
				lastContig = p.Contig
			}
			if at != len(x) || maxEnd != p.MaxEnd {
				return nil, nil, 0, 0, ivErr("page geometry mismatch")
			}
			f, e = ivbgFragmentBuild4975(x, records)
			if e != nil {
				return nil, nil, 0, 0, e
			}
		}
		prev = p.Last
		lastContig = p.Contig
		cur[key] = f
		fs = append(fs, f)
	}
	if e = extra(&h.Trailer); e != nil {
		return nil, nil, 0, 0, e
	}
	ix, _, e := ivbgEmit4975(fs, w, format, uint32(seq), uint32(beg), uint32(end), '#')
	return ix, cur, reused, read, e
}
