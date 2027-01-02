package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"unsafe"
)

// Locally verified complete column page headers: lossless delta offsets and
// varint fields, no external index trusted and no persistent wire format.
func packHeaders5468(base int64, pages []repPQPage) ([]byte, error) {
	b := binary.AppendUvarint(nil, uint64(len(pages)))
	at := base
	for _, p := range pages {
		if p.Off < at || p.HdrLen < 1 || p.Comp < 0 || p.Off > math.MaxInt64-int64(p.HdrLen)-int64(p.Comp) {
			return nil, fmt.Errorf("bad geometry")
		}
		b = binary.AppendUvarint(b, uint64(p.Off-at))
		b = binary.AppendUvarint(b, uint64(p.HdrLen))
		var flags byte
		if p.HasCRC {
			flags |= 1
		}
		if p.IsComp {
			flags |= 2
		}
		if p.HasStats {
			flags |= 4
		}
		b = append(b, flags)
		b = binary.LittleEndian.AppendUint32(b, uint32(p.CRC))
		for _, v := range []int32{p.Type, p.Uncomp, p.Comp, p.NumValues, p.Enc, p.DefEnc, p.RepEnc, p.NumNulls, p.NumRows, p.DefLen, p.RepLen} {
			b = binary.AppendVarint(b, int64(v))
		}
		at = p.End()
	}
	return b, nil
}
func unpackHeaders5468(base, end int64, b []byte, dst []repPQPage) ([]repPQPage, error) {
	bad := fmt.Errorf("compact header directory")
	count, n := binary.Uvarint(b)
	if n <= 0 || count > 512 || count > uint64(len(b))/8 || base < 0 || end < base {
		return nil, bad
	}
	b = b[n:]
	dst = dst[:0]
	at := base
	for i := uint64(0); i < count; i++ {
		gap, n := binary.Uvarint(b)
		if n <= 0 || gap > uint64(end-at) {
			return nil, bad
		}
		b = b[n:]
		off := at + int64(gap)
		h, n := binary.Uvarint(b)
		if n <= 0 || h == 0 || h > uint64(end-off) || h > uint64(math.MaxInt) {
			return nil, bad
		}
		b = b[n:]
		if len(b) < 5 || b[0]&^7 != 0 {
			return nil, bad
		}
		flags := b[0]
		p := repPQPage{Off: off, HdrLen: int(h), HasCRC: flags&1 != 0, IsComp: flags&2 != 0, HasStats: flags&4 != 0, CRC: int32(binary.LittleEndian.Uint32(b[1:]))}
		b = b[5:]
		fields := []*int32{&p.Type, &p.Uncomp, &p.Comp, &p.NumValues, &p.Enc, &p.DefEnc, &p.RepEnc, &p.NumNulls, &p.NumRows, &p.DefLen, &p.RepLen}
		for _, f := range fields {
			v, n := binary.Varint(b)
			if n <= 0 || v < math.MinInt32 || v > math.MaxInt32 {
				return nil, bad
			}
			*f = int32(v)
			b = b[n:]
		}
		if p.Comp < 0 || p.NumValues <= 0 || int64(p.Comp) > end-p.PayloadOff() {
			return nil, bad
		}
		at = p.End()
		dst = append(dst, p)
	}
	if len(b) != 0 {
		return nil, bad
	}
	return dst, nil
}
func TestNativeCompactHeaderDirectory5468(t *testing.T) {
	manifest, e := os.ReadFile(os.Getenv("ZS_PAGE5445_MANIFEST"))
	if e != nil {
		t.Fatal(e)
	}
	var files []file5445
	if e = json.Unmarshal(manifest, &files); e != nil || len(files) != 4 {
		t.Fatal(e)
	}
	var rawBytes, packedBytes, actualPages, cases, decodeNs, copyNs int64
	for _, f := range files {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS_PAGE5445_DIR"), f.File))
		if e != nil || int64(len(raw)) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA256 {
			t.Fatal("producer", e)
		}
		fl := bytes.NewReader(raw)
		m, e := pqReadMeta(f.Size, func(off, n int64) ([]byte, error) { b := make([]byte, n); _, e := fl.ReadAt(b, off); return b, e }, 1<<24)
		if e != nil || m.check() != nil {
			t.Fatal(e)
		}
		leaves := m.selLeaves()
		var elements []*tcFields
		for _, x := range m.schema[1:] {
			if kids, _ := tcGet[int64](x, 5); kids <= 0 {
				elements = append(elements, x)
			}
		}
		type dir struct {
			raw    []repPQPage
			packed []byte
		}
		cache := map[[2]int]dir{}
		for _, q := range f.Tests {
			j := slices.IndexFunc(leaves, func(x selLeaf) bool { return x.name == q.Field })
			if j < 0 {
				t.Fatal("field")
			}
			l := relLeafOf(elements[j], &leaves[j])
			if l.why != "" {
				t.Fatal(l.why)
			}
			g := m.groups[q.Group]
			col := g.cols[j]
			open := func(r io.ReaderAt) *relColumn {
				return &relColumn{r: r, name: f.File + ":" + q.Field, leaf: l, typ: l.typ, form: relForm(l.typ), codec: col.codec, from: col.off, end: col.off + col.size, rows: g.rows, last: -1, dictN: -1}
			}
			k := [2]int{q.Group, j}
			d, ok := cache[k]
			if !ok {
				c := open(fl)
				for c.from < c.end {
					if e = c.header(); e != nil {
						t.Fatal(e)
					}
				}
				if c.known != c.rows || len(c.pages) == 0 || len(c.pages) > 512 {
					t.Fatal("geometry")
				}
				d.raw = make([]repPQPage, len(c.pages))
				for i, p := range c.pages {
					d.raw[i] = *p.h
				}
				d.packed, e = packHeaders5468(col.off, d.raw)
				if e != nil {
					t.Fatal(e)
				}
				parsed, e := unpackHeaders5468(col.off, col.off+col.size, d.packed, nil)
				if e != nil || !slices.Equal(parsed, d.raw) {
					t.Fatal("round trip", e)
				}
				for n := 0; n < len(d.packed); n++ {
					if _, e := unpackHeaders5468(col.off, col.off+col.size, d.packed[:n], nil); e == nil {
						t.Fatal("truncated", n)
					}
				}
				if _, e = unpackHeaders5468(col.off, col.off+col.size, append(bytes.Clone(d.packed), 0), nil); e == nil {
					t.Fatal("trailing")
				}
				scratch := make([]repPQPage, 0, len(d.raw))
				start := time.Now()
				for i := 0; i < 100; i++ {
					scratch, e = unpackHeaders5468(col.off, col.off+col.size, d.packed, scratch)
					if e != nil {
						t.Fatal(e)
					}
				}
				decodeNs += time.Since(start).Nanoseconds()
				start = time.Now()
				for i := 0; i < 100; i++ {
					scratch = append(scratch[:0], d.raw...)
				}
				copyNs += time.Since(start).Nanoseconds()
				if !slices.Equal(scratch, d.raw) {
					t.Fatal("scratch")
				}
				rawBytes += int64(len(d.raw)) * int64(unsafe.Sizeof(repPQPage{}))
				packedBytes += int64(len(d.packed))
				actualPages += int64(len(d.raw))
				cache[k] = d
			}
			// Compare exact jointly reconstructed native header geometry, keeping
			// stock dictionary validation and all original selected payload checks.
			read := &met5445{f: fl}
			c := open(read)
			parsed, e := unpackHeaders5468(col.off, col.off+col.size, d.packed, nil)
			if e != nil {
				t.Fatal(e)
			}
			for c.from < parsed[0].Off {
				if e = c.header(); e != nil {
					t.Fatal(e)
				}
			}
			if len(c.pages) != 0 || c.known != 0 || c.from != parsed[0].Off {
				t.Fatal("dictionary prefix")
			}
			var n int64
			for i := range parsed {
				p := &parsed[i]
				c.pages = append(c.pages, relPage{h: p, row: n, n: int64(p.NumValues)})
				n += int64(p.NumValues)
			}
			if n != g.rows {
				t.Fatal("row geometry", n, g.rows)
			}
			c.known, c.from = n, c.end
			got, e := run5445(c, pick5445(q.Rows, q.Mode))
			if e != nil || got != q.SHA256 {
				t.Fatal("producer selection", f.File, q.Field, got, q.SHA256, e)
			}
			cases++
		}
	}
	t.Logf("directories48 headers%d cases%d rawHeaderBytes%d compactBytes%d decode100xNs%d copy100xNs%d", actualPages, cases, rawBytes, packedBytes, decodeNs, copyNs)
}
