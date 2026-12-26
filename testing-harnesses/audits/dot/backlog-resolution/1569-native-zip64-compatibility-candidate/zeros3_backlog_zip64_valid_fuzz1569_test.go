package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func FuzzBacklogZip64Valid1569(f *testing.F) {
	f.Add(uint8(2), uint8(5), []byte("exact ordinary ZIP member"))
	f.Add(uint8(8), uint8(0), []byte("repetitive payload"))
	f.Fuzz(func(t *testing.T, count, kind uint8, data []byte) {
		if len(data) > 32768 {
			return
		}
		count = 1 + count%8
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for i := 0; i < int(count); i++ {
			method := uint16(zip.Store)
			if (kind+uint8(i))%2 == 1 {
				method = zip.Deflate
			}
			z, e := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("member-%d", i), Method: method})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = z.Write(data); e != nil {
				t.Fatal(e)
			}
		}
		if e := w.Close(); e != nil {
			t.Fatal(e)
		}
		raw := b.Bytes()
		z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		// Valid single disk central ZIP64 extension with ordinary local headers.
		le := binary.LittleEndian
		eo := len(raw) - 22
		off := int(le.Uint32(raw[eo+16:]))
		p := off
		var central []byte
		for _, file := range z.File {
			h := bytes.Clone(raw[p : p+46])
			nl, xl, cl := int(le.Uint16(h[28:])), int(le.Uint16(h[30:])), int(le.Uint16(h[32:]))
			next := p + 46 + nl + xl + cl
			if xl != 0 {
				t.Fatal("unexpected standard fixture extra")
			}
			local := le.Uint32(h[42:])
			extra := le.AppendUint16(nil, 1)
			extra = le.AppendUint16(extra, 28)
			extra = le.AppendUint64(extra, file.UncompressedSize64)
			extra = le.AppendUint64(extra, file.CompressedSize64)
			extra = le.AppendUint64(extra, uint64(local))
			extra = le.AppendUint32(extra, 0)
			le.PutUint16(h[6:], 45)
			le.PutUint32(h[20:], 0xffffffff)
			le.PutUint32(h[24:], 0xffffffff)
			le.PutUint16(h[30:], uint16(len(extra)))
			le.PutUint16(h[34:], 0xffff)
			le.PutUint32(h[42:], 0xffffffff)
			central = append(central, h...)
			central = append(central, raw[p+46:p+46+nl]...)
			central = append(central, extra...)
			central = append(central, raw[next-cl:next]...)
			p = next
		}
		if p != eo {
			t.Fatal("valid central size")
		}
		rec := le.AppendUint32(nil, 0x06064b50)
		rec = le.AppendUint64(rec, 44)
		rec = le.AppendUint16(rec, 45)
		rec = le.AppendUint16(rec, 45)
		rec = le.AppendUint32(rec, 0)
		rec = le.AppendUint32(rec, 0)
		rec = le.AppendUint64(rec, uint64(count))
		rec = le.AppendUint64(rec, uint64(count))
		rec = le.AppendUint64(rec, uint64(len(central)))
		rec = le.AppendUint64(rec, uint64(off))
		loc := le.AppendUint32(nil, 0x07064b50)
		loc = le.AppendUint32(loc, 0)
		loc = le.AppendUint64(loc, uint64(off+len(central)))
		loc = le.AppendUint32(loc, 1)
		tail := le.AppendUint32(nil, 0x06054b50)
		tail = le.AppendUint16(tail, 0)
		tail = le.AppendUint16(tail, 0)
		tail = le.AppendUint16(tail, 0xffff)
		tail = le.AppendUint16(tail, 0xffff)
		tail = le.AppendUint32(tail, 0xffffffff)
		tail = le.AppendUint32(tail, 0xffffffff)
		tail = le.AppendUint16(tail, 0)
		wide := append(bytes.Clone(raw[:off]), central...)
		wide = append(wide, rec...)
		wide = append(wide, loc...)
		wide = append(wide, tail...)
		rd := bytes.NewReader(wide)
		oracle, e := zip.NewReader(rd, int64(len(wide)))
		if e != nil {
			t.Fatal("valid stdlib oracle", e)
		}
		a, at, e := zipEntries(rd, int64(len(wide)))
		if e != nil || at != int64(off) || len(a) != len(oracle.File) {
			t.Fatal("valid native ZIP64", e)
		}
		for i, file := range oracle.File {
			v := a[i]
			o, e := file.DataOffset()
			if e != nil || o < v.lh+30 || v.csize != int64(file.CompressedSize64) || v.usize != int64(file.UncompressedSize64) || v.method != int64(file.Method) || v.flags != int64(file.Flags) {
				t.Fatal("exact valid member metadata", i, e)
			}
		}
	})
}
