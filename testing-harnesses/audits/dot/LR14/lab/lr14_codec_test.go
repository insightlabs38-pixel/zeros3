package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
)

func lr14Frame(lens byte, src []byte, pack func([]byte) []byte, unpack func([]byte) []byte) int {
	good := pack(src)
	if !bytes.Equal(src, unpack(good)) {
		panic(fmt.Sprintf("LR14 codec %d didn't reconstruct original bytes", lens))
	}
	return min(len(good), len(src)) + 1
}

func lr14Bitmap(src []byte, width int, groups int) []byte {
	if width != 4 && width != 32 || len(src) != groups*16*width {
		panic("LR14 mismatch branch shape")
	}
	out := make([]byte, 0, len(src))
	var z [32]byte
	for len(src) != 0 {
		var mask uint16
		for i := 0; i < 16; i++ {
			if !bytes.Equal(src[i*width:(i+1)*width], z[:width]) {
				mask |= 1 << i
			}
		}
		out = binary.LittleEndian.AppendUint16(out, mask)
		for m := mask; m != 0; m &= m - 1 {
			j := bits.TrailingZeros16(m)
			out = append(out, src[j*width:(j+1)*width]...)
		}
		src = src[16*width:]
	}
	return out
}
func lr14BitmapOpen(src []byte, w, g int) []byte {
	out := make([]byte, g*16*w)
	for i := 0; i < g; i++ {
		mask := binary.LittleEndian.Uint16(src)
		src = src[2:]
		for m := mask; m != 0; m &= m - 1 {
			at := (i*16 + bits.TrailingZeros16(m)) * w
			copy(out[at:at+w], src[:w])
			src = src[w:]
		}
	}
	if len(src) != 0 {
		panic("LR14 leftover on valid bitmap")
	}
	return out
}

// The following experiment does not define a network parser. It receives
// only healthy, already interpreted native request fixtures in the test.
func lr14Coords(src []byte, header int, positions, packed bool) []byte {
	r := binaryManifestReader{rest: src[header:]}
	n := r.count(namespaceProjectionRows)
	out := binary.AppendUvarint(bytes.Clone(src[:header]), uint64(n))
	pLeaf, pRow := 0, 0
	for i := 0; i < n; i++ {
		leaf := r.count(namespaceProjectionRows)
		row := 0
		if positions {
			row = r.count(namespaceProjectionRows)
		}
		if packed {
			leaf += pLeaf
			if positions && leaf == pLeaf {
				row += pRow
			}
			out = binary.AppendUvarint(out, uint64(leaf))
			if positions {
				out = binary.AppendUvarint(out, uint64(row))
			}
		} else {
			out = binary.AppendUvarint(out, uint64(leaf-pLeaf))
			if positions {
				delta := row
				if leaf == pLeaf {
					delta -= pRow
				}
				out = binary.AppendUvarint(out, uint64(delta))
			}
		}
		pLeaf, pRow = leaf, row
	}
	if r.err != nil || len(r.rest) != 0 {
		panic("LR14 unexpected healthy coordinate shape")
	}
	return out
}

func lr14Prefix(p, k string) int {
	i := 0
	for i < min(len(p), len(k)) && p[i] == k[i] {
		i++
	}
	return i
}

func lr14TakeKey(r *binaryManifestReader, prev string, packed bool) string {
	if !packed {
		return r.text()
	}
	p := r.count(len(prev))
	tail := r.count(metaPageKeyMax)
	b := r.take(tail)
	if r.err != nil {
		panic("LR14 invalid saved key fixture")
	}
	return prev[:p] + string(b)
}

func lr14AppendKey(out []byte, key, prev string, packed bool) []byte {
	if !packed {
		return appendManifestString(out, key)
	}
	common := lr14Prefix(prev, key)
	out = binary.AppendUvarint(out, uint64(common))
	return appendManifestString(out, key[common:])
}

func lr14Keys(src []byte, rows, mode int, edits, packed bool) []byte {
	r := binaryManifestReader{rest: src}
	var out []byte
	if edits {
		out = append(out, r.take(32)...)
		rows = r.count(namespaceProjectionRows)
		out = binary.AppendUvarint(out, uint64(rows))
	}
	prev := ""
	for i := 0; i < rows; i++ {
		width := 32
		if edits {
			tag := r.count(1)
			out = append(out, byte(tag))
			if tag == 1 {
				width = 0
			}
		} else if mode == 0 {
			width = 0
		}
		key := lr14TakeKey(&r, prev, packed)
		out = lr14AppendKey(out, key, prev, !packed)
		out = append(out, r.take(width)...)
		prev = key
	}
	if r.err != nil || len(r.rest) != 0 {
		panic("LR14 unexpected healthy key shape")
	}
	return out
}

func lr14Gzip(src []byte) int {
	if len(src) < 128 {
		return len(src)
	}
	var out bytes.Buffer
	w, _ := gzip.NewWriterLevel(&out, gzip.BestSpeed)
	w.Write(src)
	w.Close()
	rd, err := gzip.NewReader(bytes.NewReader(out.Bytes()))
	if err != nil {
		panic(err)
	}
	got, err := io.ReadAll(rd)
	rd.Close()
	if err != nil || !bytes.Equal(src, got) {
		panic("LR14 gzip did not reconstruct original")
	}
	return min(len(src), out.Len()+1)
}

type lr14Charge struct {
	plain, zip, bitmap, coords, front, combination int
}

func lr14ChargeProof(op byte, d, reply []byte, fixed int, gzipOn bool) lr14Charge {
	c := lr14Charge{plain: fixed + len(d) + len(reply), zip: fixed + len(d) + len(reply)}
	if gzipOn {
		c.zip = fixed + lr14Gzip(d) + lr14Gzip(reply)
	}
	c.bitmap, c.coords, c.front = len(reply), len(d), len(d)+len(reply)
	switch op {
	case projectionBranchesRequest:
		r := binaryManifestReader{rest: d[2:]}
		n := r.count(namespaceProjectionRows)
		w := int(d[1])
		c.bitmap = lr14Frame(1, reply, func(b []byte) []byte { return lr14Bitmap(b, w, n) }, func(b []byte) []byte { return lr14BitmapOpen(b, w, n) })
		c.coords = lr14Frame(2, d, func(b []byte) []byte { return lr14Coords(b, 2, false, false) }, func(b []byte) []byte { return lr14Coords(b, 2, false, true) })
	case projectionHintsRequest:
		c.coords = lr14Frame(2, d, func(b []byte) []byte { return lr14Coords(b, 1, false, false) }, func(b []byte) []byte { return lr14Coords(b, 1, false, true) })
	case projectionRowsRequest:
		r := binaryManifestReader{rest: d[1:]}
		n := r.count(namespaceProjectionRows)
		mode := int(d[0])
		c.coords = lr14Frame(2, d, func(b []byte) []byte { return lr14Coords(b, 1, true, false) }, func(b []byte) []byte { return lr14Coords(b, 1, true, true) })
		c.front = len(d) + lr14Frame(3, reply, func(b []byte) []byte { return lr14Keys(b, n, mode, false, false) }, func(b []byte) []byte { return lr14Keys(b, n, mode, false, true) })
	case projectionVerifyRequest:
		c.front = len(reply) + lr14Frame(4, d, func(b []byte) []byte { return lr14Keys(b, 0, 0, true, false) }, func(b []byte) []byte { return lr14Keys(b, 0, 0, true, true) })
	}
	c.combination = c.plain + (c.bitmap - len(reply)) + (c.coords - len(d)) + (c.front - len(d) - len(reply))
	c.bitmap += fixed + len(d)
	c.coords += fixed + len(reply)
	c.front += fixed
	return c
}
