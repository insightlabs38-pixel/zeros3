package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"io"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type tsdb675Count struct {
	r            io.ReaderAt
	bytes, calls atomic.Int64
}

func (c *tsdb675Count) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(b, off)
	c.bytes.Add(int64(n))
	c.calls.Add(1)
	return n, e
}
func tsdb675CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func tsdb675Read(t *testing.T, r io.ReaderAt, off, n int64) []byte {
	t.Helper()
	if off < 0 || n < 0 || n > 64<<20 {
		t.Fatal("reference range", off, n)
	}
	b := make([]byte, int(n))
	k, e := r.ReadAt(b, off)
	if e != nil || int64(k) != n {
		t.Fatal("native read", k, n, e)
	}
	return b
}
func tsdb675Inflate(t *testing.T, b []byte) []byte {
	t.Helper()
	r, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	p, e := io.ReadAll(io.LimitReader(r, 64<<20))
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	return p
}

type tsdb675Cursor struct{ b []byte }

func (c *tsdb675Cursor) uv(t *testing.T) uint64 {
	t.Helper()
	n, k := binary.Uvarint(c.b)
	if k <= 0 {
		t.Fatal("reference varint")
	}
	c.b = c.b[k:]
	return n
}
func (c *tsdb675Cursor) part(t *testing.T) []byte {
	t.Helper()
	n := c.uv(t)
	if n > uint64(len(c.b)) {
		t.Fatal("reference part")
	}
	b := c.b[:n]
	c.b = c.b[n:]
	return b
}
func tsdb675Decode(t *testing.T, enc []byte, typ byte, off, raw int64) []byte {
	t.Helper()
	if typ == 0 {
		return tsdb675Inflate(t, enc)
	}
	if typ == 2 {
		c := tsdb675Cursor{tsdb675Inflate(t, enc)}
		n := c.uv(t)
		tab := crc32.MakeTable(crc32.Castagnoli)
		out := make([]byte, 0, raw)
		for i := uint64(0); i < n; i++ {
			gap, count := c.uv(t), c.uv(t)
			if gap > uint64(raw) || count > uint64(raw)/4 {
				t.Fatal("postings page dimensions")
			}
			out = append(out, make([]byte, int(gap))...)
			body := binary.BigEndian.AppendUint32(nil, uint32(count))
			var previous uint64
			for j := uint64(0); j < count; j++ {
				previous += c.uv(t)
				if previous > 1<<32-1 {
					t.Fatal("postings reference")
				}
				body = binary.BigEndian.AppendUint32(body, uint32(previous))
			}
			out = binary.BigEndian.AppendUint32(out, uint32(len(body)))
			out = append(out, body...)
			out = binary.BigEndian.AppendUint32(out, crc32.Checksum(body, tab))
		}
		pad := c.uv(t)
		if pad > uint64(raw) || len(c.b) != 0 {
			t.Fatal("postings padding")
		}
		out = append(out, make([]byte, int(pad))...)
		return out
	}
	if typ != 1 {
		t.Fatal("reference page type")
	}
	c := tsdb675Cursor{enc}
	if c.uv(t) != 11 {
		t.Fatal("reference columns")
	}
	header := tsdb675Inflate(t, c.part(t))
	if len(header) != 24 {
		t.Fatal("page header")
	}
	n, start, size := binary.BigEndian.Uint64(header), binary.BigEndian.Uint64(header[8:]), binary.BigEndian.Uint64(header[16:])
	if start != uint64(off) || size != uint64(raw) || n > 2048 {
		t.Fatal("page scope")
	}
	var cols [10]tsdb675Cursor
	for i := range cols {
		cols[i].b = tsdb675Inflate(t, c.part(t))
	}
	if len(c.b) != 0 {
		t.Fatal("trailing page")
	}
	out := make([]byte, 0, raw)
	tab := crc32.MakeTable(crc32.Castagnoli)
	for i := uint64(0); i < n; i++ {
		lc := cols[0].uv(t)
		b := binary.AppendUvarint(nil, lc)
		for j := uint64(0); j < lc; j++ {
			b = binary.AppendUvarint(b, cols[1].uv(t))
			b = binary.AppendUvarint(b, cols[2].uv(t))
		}
		chunks := cols[3].uv(t)
		b = binary.AppendUvarint(b, chunks)
		for j := uint64(0); j < chunks; j++ {
			at := 4
			if j != 0 {
				at = 7
			}
			for k := 0; k < 3; k++ {
				b = binary.AppendUvarint(b, cols[at+k].uv(t))
			}
		}
		out = append(out, make([]byte, (-(off+int64(len(out))))&15)...)
		out = binary.AppendUvarint(out, uint64(len(b)))
		out = append(out, b...)
		out = binary.BigEndian.AppendUint32(out, crc32.Checksum(b, tab))
	}
	for _, c := range cols {
		if len(c.b) != 0 {
			t.Fatal("unused column bytes")
		}
	}
	if int64(len(out)) > raw {
		t.Fatal("page original extent")
	}
	out = append(out, make([]byte, raw-int64(len(out)))...)
	return out
}

type tsdb675Page struct {
	off, raw, enc, stored int64
	typ                   byte
	sha                   [32]byte
}

func tsdb675Directory(t *testing.T, r io.ReaderAt, size int64) ([32]byte, int64, []tsdb675Page) {
	t.Helper()
	h := tsdb675Read(t, r, 0, 52)
	if string(h[:8]) != "DOTTSDB1" {
		t.Fatal("reference magic")
	}
	total := int64(binary.BigEndian.Uint64(h[8:]))
	n := int64(binary.BigEndian.Uint32(h[16:]))
	if n < 1 || n > 1000 {
		t.Fatal("directory count")
	}
	sha := [32]byte(h[20:52])
	b := tsdb675Read(t, r, 52, n*65)
	pages := make([]tsdb675Page, 0, n)
	var rawAt int64
	encAt := 52 + n*65
	for i := int64(0); i < n; i++ {
		x := b[i*65:]
		p := tsdb675Page{int64(binary.BigEndian.Uint64(x)), int64(binary.BigEndian.Uint64(x[8:])), int64(binary.BigEndian.Uint64(x[16:])), int64(binary.BigEndian.Uint64(x[24:])), x[32], [32]byte(x[33:65])}
		if p.off != rawAt || p.enc != encAt || p.raw <= 0 || p.stored <= 0 || p.stored > size-encAt {
			t.Fatal("page directory extent")
		}
		rawAt += p.raw
		encAt += p.stored
		pages = append(pages, p)
	}
	if rawAt != total || encAt != size {
		t.Fatal("directory endpoint")
	}
	return sha, total, pages
}
func tsdb675PageBytes(t *testing.T, r io.ReaderAt, p tsdb675Page) []byte {
	b := tsdb675Decode(t, tsdb675Read(t, r, p.enc, p.stored), p.typ, p.off, p.raw)
	if int64(len(b)) != p.raw || sha256.Sum256(b) != p.sha {
		t.Fatal("exact original page proof")
	}
	return b
}
