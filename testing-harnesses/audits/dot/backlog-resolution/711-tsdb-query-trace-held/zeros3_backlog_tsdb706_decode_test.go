package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"testing"
)

type tsdb706Cursor struct {
	b   []byte
	bad bool
}

func (c *tsdb706Cursor) uv() uint64 {
	if c.bad {
		return 0
	}
	n, k := binary.Uvarint(c.b)
	if k <= 0 {
		c.bad = true
		return 0
	}
	c.b = c.b[k:]
	return n
}
func (c *tsdb706Cursor) part() []byte {
	n := c.uv()
	if c.bad || n > uint64(len(c.b)) {
		c.bad = true
		return nil
	}
	b := c.b[:n]
	c.b = c.b[n:]
	return b
}

type tsdb706Decoder struct {
	z       *gzip.Reader
	columns [11][]byte
	row     []byte
}

func (d *tsdb706Decoder) inflate(slot int, p []byte) ([]byte, error) {
	var e error
	if d.z == nil {
		d.z, e = gzip.NewReader(bytes.NewReader(p))
	} else {
		e = d.z.Reset(bytes.NewReader(p))
	}
	if e != nil {
		return nil, e
	}
	b := bytes.NewBuffer(d.columns[slot][:0])
	if _, e = b.ReadFrom(io.LimitReader(d.z, (64<<20)+1)); e != nil {
		return nil, e
	}
	if e = d.z.Close(); e != nil {
		return nil, e
	}
	if b.Len() > 64<<20 {
		return nil, fmt.Errorf("reference column too large")
	}
	d.columns[slot] = b.Bytes()
	return d.columns[slot], nil
}
func (d *tsdb706Decoder) retained() int64 {
	n := int64(cap(d.row))
	for _, p := range d.columns {
		n += int64(cap(p))
	}
	return n
}
func (d *tsdb706Decoder) decode(enc []byte, typ byte, off, raw int64) ([]byte, error) {
	if raw < 0 || raw > 64<<20 {
		return nil, fmt.Errorf("reference page bounds")
	}
	if typ == 0 {
		p, e := d.inflate(0, enc)
		if e != nil {
			return nil, e
		}
		if int64(len(p)) != raw {
			return nil, fmt.Errorf("reference raw page")
		}
		return bytes.Clone(p), nil
	}
	out := make([]byte, 0, int(raw))
	zero := func(n int64) bool {
		if n < 0 || n > raw-int64(len(out)) {
			return false
		}
		old := len(out)
		out = out[:old+int(n)]
		clear(out[old:])
		return true
	}
	if typ == 2 {
		p, e := d.inflate(0, enc)
		if e != nil {
			return nil, e
		}
		c := tsdb706Cursor{b: p}
		n := c.uv()
		if n > uint64(raw)/8 {
			return nil, fmt.Errorf("reference postings count")
		}
		for i := uint64(0); i < n; i++ {
			gap, count := c.uv(), c.uv()
			if c.bad || gap > uint64(raw) || count > uint64(raw)/4 || !zero(int64(gap)) || int64(len(out))+12+int64(count)*4 > raw {
				return nil, fmt.Errorf("reference postings bounds")
			}
			out = binary.BigEndian.AppendUint32(out, uint32(4+4*count))
			start := len(out)
			out = binary.BigEndian.AppendUint32(out, uint32(count))
			var prev uint64
			for j := uint64(0); j < count; j++ {
				step := c.uv()
				if c.bad || step > uint64(1<<32-1)-prev {
					return nil, fmt.Errorf("reference postings delta")
				}
				prev += step
				out = binary.BigEndian.AppendUint32(out, uint32(prev))
			}
			out = binary.BigEndian.AppendUint32(out, crc32.Checksum(out[start:], castagnoliTable))
		}
		pad := c.uv()
		if c.bad || len(c.b) != 0 || pad > uint64(raw) || !zero(int64(pad)) || int64(len(out)) != raw {
			return nil, fmt.Errorf("reference postings endpoint")
		}
		return out, nil
	}
	if typ != 1 {
		return nil, fmt.Errorf("reference type")
	}
	c := tsdb706Cursor{b: enc}
	if c.uv() != 11 {
		return nil, fmt.Errorf("reference columns")
	}
	header, e := d.inflate(0, c.part())
	if e != nil || c.bad || len(header) != 24 {
		return nil, fmt.Errorf("reference header: %w", e)
	}
	n, start, size := binary.BigEndian.Uint64(header), binary.BigEndian.Uint64(header[8:]), binary.BigEndian.Uint64(header[16:])
	if start != uint64(off) || size != uint64(raw) || n > 2048 {
		return nil, fmt.Errorf("reference scope")
	}
	var cols [10]tsdb706Cursor
	for i := range cols {
		p, e := d.inflate(i+1, c.part())
		if e != nil || c.bad {
			return nil, fmt.Errorf("reference column: %w", e)
		}
		cols[i].b = p
	}
	if c.bad || len(c.b) != 0 {
		return nil, fmt.Errorf("reference trailing columns")
	}
	for i := uint64(0); i < n; i++ {
		lc := cols[0].uv()
		if cols[0].bad || lc > uint64(raw)/2 {
			return nil, fmt.Errorf("reference labels")
		}
		row := binary.AppendUvarint(d.row[:0], lc)
		for j := uint64(0); j < lc; j++ {
			row = binary.AppendUvarint(row, cols[1].uv())
			row = binary.AppendUvarint(row, cols[2].uv())
			if cols[1].bad || cols[2].bad {
				return nil, fmt.Errorf("reference label values")
			}
		}
		chunks := cols[3].uv()
		if cols[3].bad || chunks > uint64(raw)/3 {
			return nil, fmt.Errorf("reference chunks")
		}
		row = binary.AppendUvarint(row, chunks)
		for j := uint64(0); j < chunks; j++ {
			at := 4
			if j != 0 {
				at = 7
			}
			for k := 0; k < 3; k++ {
				row = binary.AppendUvarint(row, cols[at+k].uv())
				if cols[at+k].bad {
					return nil, fmt.Errorf("reference chunk values")
				}
			}
		}
		d.row = row
		if !zero((-(off + int64(len(out))))&15) || int64(len(out)+binary.MaxVarintLen64+len(row)+4) > raw+binary.MaxVarintLen64 {
			return nil, fmt.Errorf("reference row bounds")
		}
		out = binary.AppendUvarint(out, uint64(len(row)))
		out = append(out, row...)
		out = binary.BigEndian.AppendUint32(out, crc32.Checksum(row, castagnoliTable))
		if int64(len(out)) > raw {
			return nil, fmt.Errorf("reference page bounds")
		}
	}
	for _, c := range cols {
		if c.bad || len(c.b) != 0 {
			return nil, fmt.Errorf("reference unused columns")
		}
	}
	if !zero(raw - int64(len(out))) {
		return nil, fmt.Errorf("reference page end")
	}
	return out, nil
}
func (d *tsdb706Decoder) page(t *testing.T, r io.ReaderAt, p tsdb675Page) []byte {
	raw, e := d.decode(tsdb675Read(t, r, p.enc, p.stored), p.typ, p.off, p.raw)
	if e != nil || int64(len(raw)) != p.raw || sha256.Sum256(raw) != p.sha {
		t.Fatal("exact optimized reference page", e)
	}
	return raw
}
