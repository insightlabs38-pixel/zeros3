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
	"testing"
	"time"
)

type idx878 struct {
	rows                          []byte
	rest                          []uint64
	step, width, offBytes, lb, sb int
	v2                            bool
}

func putN878(b []byte, v uint64) {
	for i := range b {
		b[i] = byte(v)
		v >>= 8
	}
}
func getN878(b []byte) uint64 {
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
func stockAt878(b []byte, v2 bool) (e packEntry) {
	e.v2 = v2
	copy(e.sha[:], b[:32])
	e.off = binary.LittleEndian.Uint64(b[32:40])
	e.stored = binary.LittleEndian.Uint32(b[40:44])
	e.logical = binary.LittleEndian.Uint32(b[44:48])
	e.codec = b[48]
	return
}
func mix878(e packEntry) uint64 {
	return binary.LittleEndian.Uint64(e.sha[:]) ^ binary.LittleEndian.Uint64(e.sha[8:]) ^ binary.LittleEndian.Uint64(e.sha[16:]) ^ binary.LittleEndian.Uint64(e.sha[24:]) ^ e.off ^ uint64(e.stored)<<32 ^ uint64(e.logical)<<8 ^ uint64(e.codec)
}
func make878(es []packEntry, step int) (x idx878) {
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
			putN878(r[at:at+x.offBytes], e.off)
			at += x.offBytes
		} else if i%step == 0 {
			x.rest = append(x.rest, e.off)
		}
		v := uint64(e.stored) | uint64(e.logical)<<x.sb | uint64(e.codec)<<(x.lb+x.sb)
		putN878(r[at:], v)
	}
	return
}
func (x idx878) lens(i int) (s, l uint32, c byte) {
	r := x.rows[i*x.width : (i+1)*x.width]
	at := 32
	if x.step == 0 {
		at += x.offBytes
	}
	v := getN878(r[at:])
	s = uint32(v & ((uint64(1) << x.sb) - 1))
	l = uint32(v >> x.sb & ((uint64(1) << x.lb) - 1))
	c = byte(v >> (x.lb + x.sb))
	return
}
func (x idx878) at(i int) (e packEntry) {
	r := x.rows[i*x.width : (i+1)*x.width]
	copy(e.sha[:], r)
	e.v2 = x.v2
	e.stored, e.logical, e.codec = x.lens(i)
	if x.step == 0 {
		e.off = getN878(r[32 : 32+x.offBytes])
	} else {
		e.off = x.rest[i/x.step]
		for j := i / x.step * x.step; j < i; j++ {
			stored, _, _ := x.lens(j)
			e.off += uint64(stored) + uint64(e.recHdr())
		}
	}
	return
}
func (x idx878) bytes() int { return 24 + len(x.rows) + 8*len(x.rest) } // candidate header 24 incl per-pack geometry/count/CRC
func TestBacklogPackGeometryFair878(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_878_ROOT")
	raw, e := os.ReadFile(filepath.Join(work, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{64, 512, 4096, 65536} {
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
			count := 512
			if size >= 65536 {
				count = 128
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
			var total, oldIndex, sumFixed, sum64, sum256 int64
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
				z := make878(wide, 0)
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
				for _, step := range []int{0, 64, 256} {
					x := make878(es, step)
					maxWidth = max(maxWidth, x.width)
					switch step {
					case 0:
						sumFixed += int64(x.bytes())
					case 64:
						sum64 += int64(x.bytes())
					case 256:
						sum256 += int64(x.bytes())
					}
					replay := make([]byte, len(stock))
					for j, w := range es {
						g := x.at(j)
						if g != w {
							t.Fatal("exact native index row", j, g, w)
						}
						putPackIndexEntry(replay[j*packIndexEntrySize:], g)
					}
					if !bytes.Equal(stock, replay) || sha256.Sum256(stock) != sha256.Sum256(replay) || crc32.Checksum(stock, packCRC) != crc32.Checksum(replay, packCRC) {
						t.Fatal("canonical original index identity")
					}
					// Equivalent full-record field loads and accumulation, paired order.
					for rep := 0; rep < 8; rep++ {
						var result [2]uint64
						for a := 0; a < 2; a++ {
							mode := (a + rep) % 2
							start := time.Now()
							var acc uint64
							for j := 0; j < 40000; j++ {
								i := (j*8191 + 17) % len(es)
								var row packEntry
								if mode == 0 {
									row = stockAt878(stock[i*packIndexEntrySize:], es[0].v2)
								} else {
									row = x.at(i)
								}
								acc ^= mix878(row) + uint64(j)
							}
							result[mode] = acc
							t.Logf("fair878 size=%d rows=%d step=%d rep=%d mode=%d wall=%s", size, len(es), step, rep, mode, time.Since(start))
						}
						if result[0] != result[1] {
							t.Fatal("equivalent full record checksum")
						}
					}
					// For sequential traversal, omitted offset is reconstructed incrementally.
					for rep := 0; rep < 6; rep++ {
						var result [2]uint64
						for a := 0; a < 2; a++ {
							mode := (a + rep) % 2
							start := time.Now()
							var acc uint64
							for round := 0; round < 40; round++ {
								var off uint64
								for i := range es {
									var row packEntry
									if mode == 0 {
										row = stockAt878(stock[i*packIndexEntrySize:], es[0].v2)
									} else if step == 0 {
										row = x.at(i)
									} else {
										r := x.rows[i*x.width : (i+1)*x.width]
										copy(row.sha[:], r)
										row.v2 = x.v2
										row.stored, row.logical, row.codec = x.lens(i)
										if i%step == 0 {
											off = x.rest[i/step]
										}
										row.off = off
										off += uint64(row.stored) + uint64(row.recHdr())
									}
									acc += mix878(row)
								}
							}
							result[mode] = acc
							t.Logf("seq878 size=%d rows=%d step=%d rep=%d mode=%d wall=%s", size, len(es), step, rep, mode, time.Since(start))
						}
						if result[0] != result[1] {
							t.Fatal("sequential full record checksum")
						}
					}

				}
			}
			if nP == 0 || records == 0 {
				t.Fatal("no actual sealed packs")
			}
			t.Logf("summary878 size=%d packs=%d records=%d file_bytes=%d original_index=%d compact_fixed=%d restart64=%d restart256=%d max_width=%d", size, nP, records, total, oldIndex, sumFixed, sum64, sum256, maxWidth)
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
