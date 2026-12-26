package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func zip64Entries1567(src io.ReaderAt, size int64) ([]zipEntry, int64, error) {
	bad := fmt.Errorf("%w: checked ZIP64 directory", errRepUnsupported)
	if size < 22 {
		return nil, 0, bad
	}
	tail := min(size, 65535+22)
	buf := make([]byte, tail)
	if e := repReadFullAt(src, buf, size-tail); e != nil {
		return nil, 0, e
	}
	i := -1
	for at := len(buf) - 22; at >= 0; at-- {
		if string(buf[at:at+4]) == "PK\x05\x06" && int(binary.LittleEndian.Uint16(buf[at+20:])) == len(buf)-at-22 {
			i = at
			break
		}
	}
	if i < 0 {
		return nil, 0, bad
	}
	e := buf[i:]
	le16 := func(p []byte) uint64 { return uint64(binary.LittleEndian.Uint16(p)) }
	le32 := func(p []byte) uint64 { return uint64(binary.LittleEndian.Uint32(p)) }
	le64 := binary.LittleEndian.Uint64
	eoff := size - tail + int64(i)
	n, cdSize, cdOff := le16(e[10:]), le32(e[12:]), le32(e[16:])
	if le16(e[4:]) != 0 || le16(e[6:]) != 0 || le16(e[8:]) != n {
		return nil, 0, bad
	}
	limit := uint64(eoff)
	has64 := false
	if eoff >= 20 {
		var loc [20]byte
		if err := repReadFullAt(src, loc[:], eoff-20); err != nil {
			return nil, 0, err
		}
		if string(loc[:4]) == "PK\x06\x07" {
			if le32(loc[4:]) != 0 || le32(loc[16:]) != 1 {
				return nil, 0, bad
			}
			p := le64(loc[8:])
			if p > uint64(eoff-20) || uint64(eoff-20)-p < 56 {
				return nil, 0, bad
			}
			var rec [56]byte
			if err := repReadFullAt(src, rec[:], int64(p)); err != nil {
				return nil, 0, err
			}
			if string(rec[:4]) != "PK\x06\x06" || le64(rec[4:]) != uint64(eoff-20)-p-12 || le32(rec[16:]) != 0 || le32(rec[20:]) != 0 || le64(rec[24:]) != le64(rec[32:]) {
				return nil, 0, bad
			}
			nv, sv, ov := le64(rec[32:]), le64(rec[40:]), le64(rec[48:])
			if (n != 0xffff && n != nv) || (cdSize != 0xffffffff && cdSize != sv) || (cdOff != 0xffffffff && cdOff != ov) {
				return nil, 0, bad
			}
			n, cdSize, cdOff, limit, has64 = nv, sv, ov, p, true
		}
	}
	// Classic 65535-entry count remains representable; size/offset sentinel requires real ZIP64.
	if !has64 && (cdSize == 0xffffffff || cdOff == 0xffffffff) {
		return nil, 0, bad
	}
	if n > zipMaxEntries || cdSize > zipMaxTable || cdOff > limit || cdSize > limit-cdOff || n > cdSize/46 {
		return nil, 0, bad
	}
	cd := make([]byte, int(cdSize))
	if err := repReadFullAt(src, cd, int64(cdOff)); err != nil {
		return nil, 0, err
	}
	out := make([]zipEntry, 0, int(n))
	for p := 0; len(out) < int(n); {
		if len(cd)-p < 46 || string(cd[p:p+4]) != "PK\x01\x02" {
			return nil, 0, bad
		}
		h := cd[p:]
		nl, xl, cl := int(le16(h[28:])), int(le16(h[30:])), int(le16(h[32:]))
		next := 46 + nl + xl + cl
		if next > len(h) {
			return nil, 0, bad
		}
		u, c, l, disk := le32(h[24:]), le32(h[20:]), le32(h[42:]), le16(h[34:])
		if u == 0xffffffff || c == 0xffffffff || l == 0xffffffff || disk == 0xffff {
			extra := h[46+nl : 46+nl+xl]
			found := false
			for len(extra) > 0 {
				if len(extra) < 4 {
					return nil, 0, bad
				}
				key, k := le16(extra), int(le16(extra[2:]))
				extra = extra[4:]
				if k > len(extra) {
					return nil, 0, bad
				}
				v := extra[:k]
				extra = extra[k:]
				if key != 1 {
					continue
				}
				if found {
					return nil, 0, bad
				}
				found = true
				take := func(n int) (uint64, bool) {
					if len(v) < n {
						return 0, false
					}
					var x uint64
					if n == 8 {
						x = le64(v)
					} else {
						x = le32(v)
					}
					v = v[n:]
					return x, true
				}
				var ok bool
				if u == 0xffffffff {
					u, ok = take(8)
					if !ok {
						return nil, 0, bad
					}
				}
				if c == 0xffffffff {
					c, ok = take(8)
					if !ok {
						return nil, 0, bad
					}
				}
				if l == 0xffffffff {
					l, ok = take(8)
					if !ok {
						return nil, 0, bad
					}
				}
				if disk == 0xffff {
					disk, ok = take(4)
					if !ok {
						return nil, 0, bad
					}
				}
			}
			if !found {
				return nil, 0, bad
			}
		}
		if disk != 0 || u > math.MaxInt64 || c > math.MaxInt64 || l > cdOff || c > cdOff-l {
			return nil, 0, bad
		}
		out = append(out, zipEntry{lh: int64(l), csize: int64(c), usize: int64(u), method: int64(le16(h[10:])), flags: int64(le16(h[8:]))})
		p += next
	}
	slices.SortFunc(out, func(a, b zipEntry) int {
		if a.lh < b.lh {
			return -1
		}
		if a.lh > b.lh {
			return 1
		}
		return 0
	})
	return out, int64(cdOff), nil
}
func compareZip641567(t *testing.T, r io.ReaderAt, size int64, label string) {
	st := time.Now()
	a, cd, e := zip64Entries1567(r, size)
	if e != nil {
		t.Fatal("valid reference", label, e)
	}
	dt := time.Since(st)
	z, e := zip.NewReader(r, size)
	if e != nil || len(z.File) != len(a) {
		t.Fatal("stdlib oracle", label, len(a), e)
	}
	// Generated central and local orders equal; compare exact file metadata and actual data offset.
	for i, f := range z.File {
		q := a[i]
		var h [30]byte
		if e = repReadFullAt(r, h[:], q.lh); e != nil {
			t.Fatal(e)
		}
		off := q.lh + 30 + int64(binary.LittleEndian.Uint16(h[26:])) + int64(binary.LittleEndian.Uint16(h[28:]))
		want, e := f.DataOffset()
		if e != nil || off != want || q.csize != int64(f.CompressedSize64) || q.usize != int64(f.UncompressedSize64) || q.method != int64(f.Method) || q.flags != int64(f.Flags) {
			t.Fatal("entry exact", label, i, e)
		}
	}
	stock, stockOff, err := zipEntries(r, size)
	if err != nil || stockOff != cd || !slices.Equal(stock, a) {
		t.Fatal("native vs checked oracle", label, err)
	}
	t.Logf("zip641567 label=%s size=%d entries=%d central=%d stock_entries=%d stock_err=%v reference_ns=%d", label, size, len(a), cd, len(stock), err, dt.Nanoseconds())
}
func TestBacklogZip64Parser1567(t *testing.T) {
	dir := os.Getenv("ZEROS3_1567_FIXTURES")
	for _, n := range []int{65534, 65535, 65536} {
		p := filepath.Join(dir, fmt.Sprintf("count-%d.zip", n))
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		compareZip641567(t, f, st.Size(), fmt.Sprint(n))
		f.Close()
	}
	// A valid classic ZIP with an ordinary comment containing the signature-like bytes.
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, e := w.Create("a.txt")
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte("valid archive comment"))
	if e = w.SetComment("valid comment contains PK\x05\x06 marker"); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	compareZip641567(t, bytes.NewReader(b.Bytes()), int64(b.Len()), "classic-comment")
	// Valid sparse archive >4GiB payload and second local header offset; no large payload read by metadata test.
	f64, e := os.CreateTemp(dir, "wide-offset-*.zip")
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(f64.Name())
	defer f64.Close()
	lsize := uint64(1<<32) + 4096
	zeros := make([]byte, 1<<20)
	crc := uint32(0)
	for n := uint64(0); n < lsize; {
		k := min(lsize-n, uint64(len(zeros)))
		crc = crc32.Update(crc, crc32.IEEETable, zeros[:k])
		n += k
	}
	// Local and central headers encode standard single-disk storage with ZIP64 extended fields.
	u16 := binary.LittleEndian.AppendUint16
	u32 := binary.LittleEndian.AppendUint32
	u64 := binary.LittleEndian.AppendUint64
	local := func(name string, n uint64, crc uint32, wide bool) []byte {
		p := u32(nil, 0x04034b50)
		ver := uint16(20)
		if wide {
			ver = 45
		}
		p = u16(p, ver)
		p = append(p, make([]byte, 8)...)
		p = u32(p, crc)
		if wide {
			p = u32(p, 0xffffffff)
			p = u32(p, 0xffffffff)
		} else {
			p = u32(p, uint32(n))
			p = u32(p, uint32(n))
		}
		p = u16(p, uint16(len(name)))
		if wide {
			p = u16(p, 20)
		} else {
			p = u16(p, 0)
		}
		p = append(p, name...)
		if wide {
			p = u16(p, 1)
			p = u16(p, 16)
			p = u64(p, n)
			p = u64(p, n)
		}
		return p
	}
	h1 := local("large-zero.bin", lsize, crc, true)
	if _, e = f64.WriteAt(h1, 0); e != nil {
		t.Fatal(e)
	}
	p2 := uint64(len(h1)) + lsize
	p := []byte("real second member")
	crc2 := crc32.ChecksumIEEE(p)
	h2 := local("second.txt", uint64(len(p)), crc2, false)
	if _, e = f64.WriteAt(append(h2, p...), int64(p2)); e != nil {
		t.Fatal(e)
	}
	cdOff := p2 + uint64(len(h2)+len(p))
	central := func(name string, n, at uint64, crc uint32) []byte {
		var x []byte
		if n > math.MaxUint32 {
			x = u64(x, n)
			x = u64(x, n)
		}
		if at > math.MaxUint32 {
			x = u64(x, at)
		}
		p := u32(nil, 0x02014b50)
		p = u16(p, 45)
		p = u16(p, 45)
		p = append(p, make([]byte, 8)...)
		p = u32(p, crc)
		p = u32(p, uint32(min(n, uint64(math.MaxUint32))))
		p = u32(p, uint32(min(n, uint64(math.MaxUint32))))
		p = u16(p, uint16(len(name)))
		p = u16(p, uint16(len(x)+4))
		p = append(p, make([]byte, 10)...)
		p = u32(p, uint32(min(at, uint64(math.MaxUint32))))
		p = append(p, name...)
		p = u16(p, 1)
		p = u16(p, uint16(len(x)))
		return append(p, x...)
	}
	cd := append(central("large-zero.bin", lsize, 0, crc), central("second.txt", uint64(len(p)), p2, crc2)...)
	recOff := cdOff + uint64(len(cd))
	rec := u32(nil, 0x06064b50)
	rec = u64(rec, 44)
	rec = u16(rec, 45)
	rec = u16(rec, 45)
	rec = u32(rec, 0)
	rec = u32(rec, 0)
	rec = u64(rec, 2)
	rec = u64(rec, 2)
	rec = u64(rec, uint64(len(cd)))
	rec = u64(rec, cdOff)
	loc := u32(nil, 0x07064b50)
	loc = u32(loc, 0)
	loc = u64(loc, recOff)
	loc = u32(loc, 1)
	eof := u32(nil, 0x06054b50)
	eof = u16(eof, 0)
	eof = u16(eof, 0)
	eof = u16(eof, 2)
	eof = u16(eof, 2)
	eof = u32(eof, uint32(len(cd)))
	eof = u32(eof, 0xffffffff)
	eof = u16(eof, 0)
	tail := append(append(append(cd, rec...), loc...), eof...)
	if _, e = f64.WriteAt(tail, int64(cdOff)); e != nil {
		t.Fatal(e)
	}
	st, e := f64.Stat()
	if e != nil {
		t.Fatal(e)
	}
	compareZip641567(t, f64, st.Size(), "sparse-wide-size-offset")
}
