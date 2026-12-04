package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"testing"
)

const (
	lrV1     = 0
	lrFlat   = 1
	lrFOR    = 2
	lrEF     = 3
	lrBlock  = 128
	lrCommon = 35 // full digest and 18 logical length bits + 3 codec bits
	lrDir    = 16 // base U64, geometry off U32, width U8, three reserved bytes
	lrHdr    = 24 // magic, variant and reserved, count, reserved, terminal
	lrAAD    = 45 // record header plus one minimum payload byte
	lrAffine = 255
)

var lrLE = binary.LittleEndian

func lrBytes(n, w int) int { return (n*w + 7) / 8 }
func lrPut(b []byte, i, w int, v uint64) {
	bit := i * w
	pos, rem := bit/8, bit%8
	if w == 0 {
		return
	}
	v <<= rem
	for range (w + rem + 7) / 8 {
		b[pos] |= byte(v)
		pos++
		v >>= 8
	}
}
func lrGet(b []byte, i, w int) uint64 {
	if w == 0 {
		return 0
	}
	bit := i * w
	pos, rem := bit/8, bit%8
	// Each lower array is padded to allow a four-byte read; maximum field is 25 bits.
	return (uint64(lrLE.Uint32(b[pos:])) >> rem) & (1<<w - 1)
}

func lrEncode(kind int, es []packEntry, end uint64) ([]byte, error) {
	if len(es) > math.MaxUint32 || end > math.MaxInt64 {
		return nil, errors.New("prototype size limit")
	}
	n := len(es)
	if kind == lrV1 {
		b := make([]byte, n*packIndexEntrySize)
		for i, e := range es {
			putPackIndexEntry(b[i*packIndexEntrySize:], e)
		}
		return b, nil
	}
	if kind == lrFlat && end > math.MaxUint32 {
		return nil, errors.New("flat32 exceeds address limit")
	}
	h := make([]byte, lrHdr)
	copy(h, "ZSLR")
	h[4] = byte(kind)
	lrLE.PutUint32(h[8:], uint32(n))
	lrLE.PutUint64(h[16:], end)
	stride := lrCommon
	if kind == lrFlat {
		stride += 4
	}
	rows := make([]byte, n*stride)
	var tags, geom []byte
	for i, e := range es {
		row := rows[stride*i:]
		copy(row, e.sha[:])
		packed := (e.logical - 1) | uint32(e.codec)<<18
		row[32], row[33], row[34] = byte(packed), byte(packed>>8), byte(packed>>16)
		if kind == lrFlat {
			lrLE.PutUint32(row[35:], uint32(e.off))
		}
	}
	if kind != lrFlat {
		tags = make([]byte, lrDir*((n+lrBlock-1)/lrBlock))
		for b := 0; b < n; b += lrBlock {
			m := min(lrBlock, n-b)
			p := tags[b/lrBlock*lrDir:]
			base := es[b].off
			lrLE.PutUint64(p, base)
			if uint64(len(geom)) > math.MaxUint32 {
				return nil, errors.New("geometry too long")
			}
			lrLE.PutUint32(p[8:], uint32(len(geom)))
			x := func(i int) uint64 { return es[b+i].off - base - uint64(i*lrAAD) }
			last := x(m - 1)
			step := uint64(0)
			if m > 1 {
				step = x(1)
			}
			affine := true
			for i := 1; i < m; i++ {
				if x(i) != uint64(i)*step {
					affine = false
					break
				}
			}
			if affine {
				p[12] = lrAffine
				geom = lrLE.AppendUint32(geom, uint32(step))
				continue
			}
			w := bits.Len64(last)
			if kind == lrEF {
				w = max(0, bits.Len64(last/uint64(m))-1)
			}
			if w > 25 {
				return nil, errors.New("prototype bit width")
			}
			p[12] = byte(w)
			lo := make([]byte, lrBytes(m, w)+3)
			mask := uint64(1)<<w - 1
			if kind == lrFOR {
				for i := range m {
					lrPut(lo, i, w, x(i))
				}
				geom = append(geom, lo...)
			} else {
				units := int((last>>w)+uint64(m)+63) / 64
				hi := make([]byte, units*8)
				for i := range m {
					v := x(i)
					lrPut(lo, i, w, v&mask)
					bit := int(v>>w) + i
					hi[bit/8] |= 1 << (bit % 8)
				}
				geom = append(geom, lo...)
				geom = append(geom, hi...)
			}
		}
	}
	out := make([]byte, 0, len(h)+len(rows)+len(tags)+len(geom)+4)
	out = append(out, h...)
	out = append(out, rows...)
	out = append(out, tags...)
	out = append(out, geom...)
	out = lrLE.AppendUint32(out, crc32.Checksum(out, packCRC))
	return out, nil
}

type lrIndex struct {
	kind, n         int
	end             uint64
	rows, dir, geom []byte
}

func lrOpen(kind, n int, end uint64, b []byte) (lrIndex, error) {
	if kind == lrV1 {
		if n < 0 || len(b)/packIndexEntrySize != n || len(b)%packIndexEntrySize != 0 {
			return lrIndex{}, errors.New("v1 length")
		}
		return lrIndex{kind: kind, n: n, end: end, rows: b}, nil
	}
	bad := errors.New("invalid prototype geometry")
	if len(b) < lrHdr+4 || string(b[:4]) != "ZSLR" || int(b[4]) != kind || !allZero(b[5:8]) || !allZero(b[12:16]) ||
		uint64(lrLE.Uint32(b[8:])) != uint64(n) || lrLE.Uint64(b[16:]) != end || kind < lrFlat || kind > lrEF || end > math.MaxInt64 ||
		lrLE.Uint32(b[len(b)-4:]) != crc32.Checksum(b[:len(b)-4], packCRC) {
		return lrIndex{}, bad
	}
	b = b[lrHdr : len(b)-4]
	stride := lrCommon
	if kind == lrFlat {
		stride += 4
	}
	if n < 0 || n > len(b)/stride {
		return lrIndex{}, bad
	}
	z := lrIndex{kind: kind, n: n, end: end, rows: b[:n*stride]}
	b = b[n*stride:]
	if kind == lrFlat {
		if len(b) != 0 || end > math.MaxUint32 {
			return lrIndex{}, bad
		}
	} else {
		groups := (n + lrBlock - 1) / lrBlock
		if groups > len(b)/lrDir {
			return lrIndex{}, bad
		}
		z.dir = b[:groups*lrDir]
		z.geom = b[groups*lrDir:]
		var next uint32
		for i := range groups {
			p := z.dir[i*lrDir:]
			if !allZero(p[13:16]) || lrLE.Uint64(p) > end || lrLE.Uint32(p[8:]) != next {
				return lrIndex{}, bad
			}
			next = uint32(len(z.geom))
			if i+1 < groups {
				next = lrLE.Uint32(p[lrDir+8:])
			}
			if int(next) > len(z.geom) || next < lrLE.Uint32(p[8:]) {
				return lrIndex{}, bad
			}
			g := z.geom[lrLE.Uint32(p[8:]):next]
			m := min(lrBlock, n-i*lrBlock)
			w := int(p[12])
			if w == lrAffine {
				if len(g) != 4 || lrLE.Uint32(g) >= maxPackedChunkBytes {
					return lrIndex{}, bad
				}
				continue
			}
			if w > 25 {
				return lrIndex{}, bad
			}
			low := lrBytes(m, w) + 3
			if len(g) < low {
				return lrIndex{}, bad
			}
			if kind == lrFOR {
				if len(g) != low {
					return lrIndex{}, bad
				}
				continue
			}
			upper := g[low:]
			if len(upper) == 0 || len(upper)%8 != 0 || len(upper) > 8*((3*m+63)/64) {
				return lrIndex{}, bad
			}
			count := 0
			for len(upper) > 0 {
				count += bits.OnesCount64(lrLE.Uint64(upper))
				upper = upper[8:]
			}
			if count != m {
				return lrIndex{}, bad
			}
		}
	}
	next := uint64(packHeaderSize + packRecordHeaderSize)
	for i := range n {
		e, ok := z.row(i)
		if !ok || e.off != next || checkPackLengths(e.codec, e.stored, e.logical) != nil {
			return lrIndex{}, bad
		}
		next = e.off + uint64(e.stored) + packRecordHeaderSize
	}
	if next != end+packRecordHeaderSize {
		return lrIndex{}, bad
	}
	return z, nil
}

func lrSelect(b []byte, k int) uint64 {
	pos := 0
	for j := 0; j < len(b); j += 8 {
		w := lrLE.Uint64(b[j:])
		n := bits.OnesCount64(w)
		if n <= k {
			k -= n
			pos += 64
			continue
		}
		for shift := 32; shift > 0; shift >>= 1 {
			l := w & ((uint64(1) << shift) - 1)
			cnt := bits.OnesCount64(l)
			if cnt <= k {
				k -= cnt
				pos += shift
				w >>= shift
			} else {
				w = l
			}
		}
		return uint64(pos)
	}
	panic("bitselect outside validated block")
}

func (z lrIndex) off(i int) uint64 {
	if i == z.n {
		return z.end + packRecordHeaderSize
	}
	if z.kind == lrFlat {
		return uint64(lrLE.Uint32(z.rows[i*39+35:]))
	}
	b, k := i/lrBlock, i%lrBlock
	p := z.dir[b*lrDir:]
	base := lrLE.Uint64(p)
	g := z.geom[lrLE.Uint32(p[8:]):]
	w := int(p[12])
	if w == lrAffine {
		return base + uint64(k)*(uint64(lrLE.Uint32(g))+lrAAD)
	}
	low := lrGet(g, k, w)
	if z.kind == lrEF {
		lowBytes := lrBytes(min(lrBlock, z.n-b*lrBlock), w) + 3
		lim := len(g)
		if b+1 < len(z.dir)/lrDir {
			lim = int(lrLE.Uint32(p[lrDir+8:]) - lrLE.Uint32(p[8:]))
		}
		low |= (lrSelect(g[lowBytes:lim], k) - uint64(k)) << w
	}
	return base + uint64(k*lrAAD) + low
}

func (z lrIndex) row(i int) (packEntry, bool) {
	if i < 0 || i >= z.n {
		return packEntry{}, false
	}
	var e packEntry
	if z.kind == lrV1 {
		r := z.rows[i*packIndexEntrySize:]
		copy(e.sha[:], r[:32])
		e.off, e.stored, e.logical, e.codec = lrLE.Uint64(r[32:]), lrLE.Uint32(r[40:]), lrLE.Uint32(r[44:]), r[48]
		return e, true
	}
	stride := lrCommon
	if z.kind == lrFlat {
		stride += 4
	}
	r := z.rows[i*stride:]
	v := uint32(r[32]) | uint32(r[33])<<8 | uint32(r[34])<<16
	if v>>21 != 0 {
		return e, false
	}
	e.logical, e.codec = (v&((1<<18)-1))+1, byte(v>>18)
	copy(e.sha[:], r[:32])
	e.off = z.off(i)
	next := z.off(i + 1)
	if next <= e.off+packRecordHeaderSize || next-e.off > packRecordHeaderSize+maxPackedChunkBytes {
		return e, false
	}
	e.stored = uint32(next - e.off - packRecordHeaderSize)
	return e, true
}

func lrSizes(family string, n int) ([]packEntry, uint64) {
	rng := rand.New(rand.NewPCG(92, 133703))
	es := make([]packEntry, n)
	off := uint64(packHeaderSize + packRecordHeaderSize)
	for i := range es {
		e := &es[i]
		e.off = off
		e.sha = sha256.Sum256(lrLE.AppendUint64(nil, uint64(i)))
		switch family {
		case "fixed":
			e.stored = 256
		case "cluster":
			if i/257%4 == 0 {
				e.stored = 4000 + rng.Uint32N(64000)
			} else {
				e.stored = 20 + rng.Uint32N(181)
			}
		case "outlier":
			if i%211 == 0 {
				e.stored = 262144
			} else {
				e.stored = 1 + rng.Uint32N(40)
			}
		case "huge":
			e.stored = 262144
		default:
			panic("unknown family")
		}
		e.logical = e.stored
		if family == "cluster" && i%3 == 0 && e.stored <= maxPackedChunkBytes/3 {
			e.logical *= 3
			e.codec = packCodecDeflate
		}
		off += uint64(packRecordHeaderSize) + uint64(e.stored)
	}
	return es, off - packRecordHeaderSize
}

func lrNative(t *testing.T, mode string) ([]packEntry, uint64) {
	s := newTestStore(t)
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		t.Fatal(err)
	}
	var comp *packCompressor
	if mode == "CDC-deflate" {
		comp = newPackCompressor()
	}
	b, err := s.newPackBuilder(tierHot, comp, 128)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Abort()
	seen := make(map[[32]byte]bool)
	add := func(c []byte) {
		h := sha256.Sum256(c)
		if !seen[h] {
			seen[h] = true
			b.Add(h, c)
		}
	}
	if mode == "CDC-deflate" {
		c := newCDCChunker(bytes.NewReader(src))
		defer c.release()
		for {
			row, err := c.nextView()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			add(row)
		}
	} else {
		for i := 0; i < len(src); i += 256 {
			add(src[i:min(i+256, len(src))])
		}
	}
	path, entries, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	info, got, err := verifyPackFile(path)
	if err != nil || len(got) != len(entries) {
		t.Fatalf("pack verify count: %v", err)
	}
	for i := range got {
		if got[i] != entries[i] {
			t.Fatalf("native differs %d", i)
		}
	}
	t.Logf("NATIVE %s sha=%s pack_bytes=%d", mode, info.id, info.size)
	return entries, uint64(info.size) - packFooterSize - uint64(len(got)*packIndexEntrySize)
}

func lrCheck(t *testing.T, family string, es []packEntry, end uint64) {
	t.Helper()
	for kind := lrV1; kind <= lrEF; kind++ {
		data, err := lrEncode(kind, es, end)
		if kind == lrFlat && end > math.MaxUint32 {
			if err == nil {
				t.Fatal("flat32 falsely accepted >4 GiB")
			}
			continue
		}
		if err != nil {
			t.Fatalf("encoding %s k=%d: %v", family, kind, err)
		}
		z, err := lrOpen(kind, len(es), end, data)
		if err != nil {
			t.Fatalf("open %s k=%d: %v", family, kind, err)
		}
		for i, e := range es {
			row, ok := z.row(i)
			if !ok || row != e {
				t.Fatalf("roundtrip %s k=%d i=%d: got %+v, want %+v", family, kind, i, row, e)
			}
		}
		if _, ok := z.row(-1); ok {
			t.Fatal("negative ordinal")
		}
		if _, ok := z.row(len(es)); ok {
			t.Fatal("out-of-range ordinal")
		}
		if kind != lrV1 {
			for _, idx := range []int{0, len(data) / 2, len(data) - 1} {
				data[idx] ^= 1
				_, err := lrOpen(kind, len(es), end, data)
				data[idx] ^= 1
				if err == nil {
					t.Fatal("prototype seal mismatch was accepted")
				}
			}
			if _, err := lrOpen(kind, len(es), end, data[:len(data)-1]); err == nil {
				t.Fatal("truncation accepted")
			}
		}
		// For on-disk access charge the full geometry block(s) needed by adjacent offsets
		// plus 35 bytes for the row. Keep the directory separately resident in this model.
		readBytes := uint64(0)
		maxBytes := 0
		for i := range es {
			cost := packIndexEntrySize
			if kind == lrFlat {
				cost = 43
				if i+1 == len(es) {
					cost = 39
				}
			}
			if kind >= lrFOR {
				fetch := func(b int) int {
					lo := lrLE.Uint32(z.dir[b*lrDir+8:])
					if b+1 == len(z.dir)/lrDir {
						return len(z.geom) - int(lo)
					}
					return int(lrLE.Uint32(z.dir[(b+1)*lrDir+8:]) - lo)
				}
				b := i / lrBlock
				cost = lrCommon + fetch(b)
				if i+1 < len(es) && (i+1)%lrBlock == 0 {
					cost += fetch(b + 1)
				}
			}
			readBytes += uint64(cost)
			maxBytes = max(maxBytes, cost)
		}
		t.Logf("BYTES %s %d %d %d %d %d %d", family, kind, len(es), len(data), end+packFooterSize+uint64(len(data)), readBytes, maxBytes)
	}
}

func TestLR2Geometry(t *testing.T) {
	for _, family := range []string{"fixed", "cluster", "outlier"} {
		for _, n := range []int{0, 1, 127, 128, 129, 32768} {
			es, end := lrSizes(family, n)
			lrCheck(t, family, es, end)
		}
	}
	es, end := lrSizes("huge", 17000)
	lrCheck(t, "wide-offset", es, end)
	for _, mode := range []string{"CDC-deflate", "slice256-raw"} {
		es, end = lrNative(t, mode)
		lrCheck(t, mode, es, end)
	}
}

var lrSink uint64

func BenchmarkLR2Row(b *testing.B) {
	for _, family := range []string{"fixed", "cluster", "outlier"} {
		es, end := lrSizes(family, 32768)
		rnd := rand.New(rand.NewPCG(4, 36))
		order := make([]int, len(es))
		for i := range order {
			order[i] = rnd.IntN(len(es))
		}
		for _, kind := range []int{lrV1, lrFlat, lrFOR, lrEF} {
			wire, err := lrEncode(kind, es, end)
			if err != nil {
				b.Fatal(err)
			}
			z, err := lrOpen(kind, len(es), end, wire)
			if err != nil {
				b.Fatal(err)
			}
			for _, pattern := range []string{"random", "sequential"} {
				b.Run(fmt.Sprintf("%s/%d/%s", family, kind, pattern), func(b *testing.B) {
					b.ReportAllocs()
					var acc uint64
					i := 0
					for b.Loop() {
						j := order[i]
						if pattern == "sequential" {
							j = i
						}
						row, ok := z.row(j)
						if !ok {
							b.Fatal("invalid row")
						}
						acc += uint64(row.sha[0]) + row.off + uint64(row.stored) + uint64(row.logical) + uint64(row.codec)
						i = (i + 1) & (len(order) - 1)
					}
					lrSink = acc
				})
			}
		}
	}
}
