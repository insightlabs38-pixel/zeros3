package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/bits"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type idx881 struct {
	rows                          []byte
	rest                          []uint64
	step, width, offBytes, lb, sb int
	v2                            bool
}

func putN881(b []byte, v uint64) {
	for i := range b {
		b[i] = byte(v)
		v >>= 8
	}
}
func getN881(b []byte) uint64 {
	switch len(b) {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(binary.LittleEndian.Uint16(b))
	case 3:
		return uint64(binary.LittleEndian.Uint16(b)) | uint64(b[2])<<16
	case 4:
		return uint64(binary.LittleEndian.Uint32(b))
	case 5:
		return uint64(binary.LittleEndian.Uint32(b)) | uint64(b[4])<<32
	case 6:
		return uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint16(b[4:]))<<32
	case 7:
		return uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint16(b[4:]))<<32 | uint64(b[6])<<48
	case 8:
		return binary.LittleEndian.Uint64(b)
	default:
		panic("geometry width")
	}
}
func stockAt881(b []byte, v2 bool) (e packEntry) {
	e.v2 = v2
	copy(e.sha[:], b[:32])
	e.off = binary.LittleEndian.Uint64(b[32:40])
	e.stored = binary.LittleEndian.Uint32(b[40:44])
	e.logical = binary.LittleEndian.Uint32(b[44:48])
	e.codec = b[48]
	return
}
func mix881(e packEntry) uint64 {
	return binary.LittleEndian.Uint64(e.sha[:]) ^ binary.LittleEndian.Uint64(e.sha[8:]) ^ binary.LittleEndian.Uint64(e.sha[16:]) ^ binary.LittleEndian.Uint64(e.sha[24:]) ^ e.off ^ uint64(e.stored)<<32 ^ uint64(e.logical)<<8 ^ uint64(e.codec)
}
func make881(es []packEntry, step int) (x idx881) {
	x.step = step
	x.v2 = es[0].v2
	var mxL, mxS uint32
	maxO := uint64(0)
	for _, e := range es {
		mxL = max(mxL, e.logical)
		mxS = max(mxS, e.stored)
		maxO = max(maxO, e.off)
	}
	x.lb, x.sb = bits.Len32(mxL), bits.Len32(mxS)
	if x.lb+x.sb+8 > 64 {
		panic("length geometry")
	}
	x.offBytes = 4
	if maxO > 1<<32-1 {
		x.offBytes = 8
	}
	packed := (x.lb + x.sb + 8 + 7) / 8
	x.width = 32 + packed
	if step == 0 {
		x.width += x.offBytes
	}
	x.rows = make([]byte, len(es)*x.width)
	for i, e := range es {
		r := x.rows[i*x.width : (i+1)*x.width]
		copy(r, e.sha[:])
		at := 32
		if step == 0 {
			putN881(r[at:at+x.offBytes], e.off)
			at += x.offBytes
		} else if i%step == 0 {
			x.rest = append(x.rest, e.off)
		}
		v := uint64(e.stored) | uint64(e.logical)<<x.sb | uint64(e.codec)<<(x.lb+x.sb)
		putN881(r[at:], v)
	}
	return
}
func (x idx881) lens(i int) (s, l uint32, c byte) {
	r := x.rows[i*x.width : (i+1)*x.width]
	at := 32
	if x.step == 0 {
		at += x.offBytes
	}
	v := getN881(r[at:])
	s = uint32(v & ((uint64(1) << x.sb) - 1))
	l = uint32(v >> x.sb & ((uint64(1) << x.lb) - 1))
	c = byte(v >> (x.lb + x.sb))
	return
}
func (x idx881) at(i int) (e packEntry) {
	r := x.rows[i*x.width : (i+1)*x.width]
	copy(e.sha[:], r)
	e.v2 = x.v2
	e.stored, e.logical, e.codec = x.lens(i)
	if x.step == 0 {
		e.off = getN881(r[32 : 32+x.offBytes])
	} else {
		e.off = x.rest[i/x.step]
		for j := i / x.step * x.step; j < i; j++ {
			stored, _, _ := x.lens(j)
			e.off += uint64(stored) + uint64(e.recHdr())
		}
	}
	return
}
func (x idx881) bytes() int { return 24 + len(x.rows) + 8*len(x.rest) } // candidate header 24 incl per-pack geometry/count/CRC
func fixedRow881(x idx881, r []byte) (e packEntry) {
	copy(e.sha[:], r[:32])
	e.v2 = x.v2
	e.off = getN881(r[32 : 32+x.offBytes])
	v := getN881(r[32+x.offBytes:])
	e.stored = uint32(v & ((uint64(1) << x.sb) - 1))
	e.logical = uint32(v >> x.sb & ((uint64(1) << x.lb) - 1))
	e.codec = byte(v >> (x.lb + x.sb))
	return
}
func TestBacklogPackGeometryIO881(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_881_ROOT")
	raw, e := os.ReadFile(filepath.Join(work, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{64, 512, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			count := 4096
			if size >= 4096 {
				count = 1024
			}
			wanted := map[string][]byte{}
			for j := 0; j < count; j++ {
				at := (j*7919 + size*11) % (len(raw) - size)
				body := raw[at : at+size]
				k := fmt.Sprintf("k%04d", j)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				wanted[k] = body
			}
			s.sealSegments()
			st := s.packSnap()
			var total, oldIndex, sumFixed int64
			var nP, records int
			var maxWidth int
			for i, p := range st.packs {
				if p.open || st.isGone(uint32(i)) {
					continue
				}
				info, es, e := loadPackFile(p.path)
				if e != nil || len(es) == 0 {
					t.Fatal("actual native pack", p.path, e)
				}
				nP++
				records += len(es)
				total += info.size
				oldIndex += int64(len(es) * packIndexEntrySize)
				wide := append([]packEntry(nil), es...)
				for i := range wide {
					wide[i].off += 1 << 32
				}
				z := make881(wide, 0)
				if z.offBytes != 8 {
					t.Fatal("wide offset selection")
				}
				for i, w := range wide {
					if z.at(i) != w {
						t.Fatal("wide offset geometry")
					}
				}

				stock := make([]byte, len(es)*packIndexEntrySize)
				for j, q := range es {
					putPackIndexEntry(stock[j*packIndexEntrySize:], q)
				}
				x := make881(es, 0)
				maxWidth = max(maxWidth, x.width)
				sumFixed += int64(x.bytes())
				replay := make([]byte, len(stock))
				for j, e := range es {
					got := x.at(j)
					if got != e {
						t.Fatal("exact fixed row")
					}
					putPackIndexEntry(replay[j*packIndexEntrySize:], got)
				}
				if !bytes.Equal(replay, stock) || sha256.Sum256(replay) != sha256.Sum256(stock) || crc32.Checksum(replay, packCRC) != crc32.Checksum(stock, packCRC) {
					t.Fatal("canonical index exact")
				}
				native, e := os.Open(p.path)
				if e != nil {
					t.Fatal(e)
				}
				identity, e := readPackIndexIdentity(native, info.size)
				if e != nil || identity.count != uint64(len(es)) {
					t.Fatal("actual native index identity", e)
				}
				side, e := os.CreateTemp(t.TempDir(), "candidate-compact-index")
				if e != nil {
					t.Fatal(e)
				}
				hdr := make([]byte, 24)
				binary.LittleEndian.PutUint64(hdr, uint64(len(es)))
				hdr[8] = byte(x.width)
				hdr[9] = byte(x.offBytes)
				hdr[10] = byte(x.lb)
				hdr[11] = byte(x.sb)
				binary.LittleEndian.PutUint32(hdr[12:], crc32.Checksum(x.rows, packCRC))
				binary.LittleEndian.PutUint32(hdr[16:], crc32.Checksum(stock, packCRC))
				if _, e = side.Write(hdr); e != nil {
					t.Fatal(e)
				}
				if _, e = side.Write(x.rows); e != nil {
					t.Fatal(e)
				}
				if e = side.Sync(); e != nil {
					t.Fatal(e)
				}
				for _, cold := range []bool{false, true} {
					for rep := 0; rep < 6; rep++ {
						var sum [2]uint64
						for j := 0; j < 2; j++ {
							mode := (j + rep) % 2
							file := native
							off := int64(identity.offset)
							width := packIndexEntrySize
							if mode == 1 {
								file = side
								off = 24
								width = x.width
							}
							advised := false
							if cold {
								_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, file.Fd(), uintptr(off), uintptr(len(es)*width), 4, 0, 0)
								advised = errno == 0
							}
							var buf [packIndexEntrySize]byte
							start := time.Now()
							var accum uint64
							for k := 0; k < 8192; k++ {
								idx := (k*8191 + 17) % len(es)
								n, e := file.ReadAt(buf[:width], off+int64(idx*width))
								if e != nil || n != width {
									t.Fatal("actual index ReadAt", n, e)
								}
								var got packEntry
								if mode == 0 {
									got = stockAt881(buf[:width], x.v2)
								} else {
									got = fixedRow881(x, buf[:width])
								}
								if got != es[idx] {
									t.Fatal("actual row identity", idx)
								}
								accum ^= mix881(got) + uint64(k)
							}
							sum[mode] = accum
							t.Logf("io881 size=%d rows=%d cold_hint=%v advised=%v rep=%d mode=%d requested_bytes=%d wall=%s", size, len(es), cold, advised, rep, mode, 8192*width, time.Since(start))
						}
						if sum[0] != sum[1] {
							t.Fatal("actual equal row checks")
						}
					}
				}
				if e = native.Close(); e != nil {
					t.Fatal(e)
				}
				if e = side.Close(); e != nil {
					t.Fatal(e)
				}
			}

			if nP == 0 || records == 0 {
				t.Fatal("no actual sealed packs")
			}
			t.Logf("summary881 size=%d packs=%d records=%d file_bytes=%d original_index=%d compact_fixed=%d max_width=%d", size, nP, records, total, oldIndex, sumFixed, maxWidth)
			for k, w := range wanted {
				_, sm, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(sm, 0, int64(len(w)))
				if e != nil || !bytes.Equal(got, w) {
					t.Fatal("original body", k, e)
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native deep", e, deep.Issues)
			}
		})
	}
}
