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

type idx871 struct {
	rows                          []byte
	rest                          []uint64
	step, width, offBytes, lb, sb int
	v2                            bool
}

func putN871(b []byte, v uint64) {
	for i := range b {
		b[i] = byte(v)
		v >>= 8
	}
}
func getN871(b []byte) (v uint64) {
	for i := len(b) - 1; i >= 0; i-- {
		v = v<<8 | uint64(b[i])
	}
	return
}
func make871(es []packEntry, step int) (x idx871) {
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
			putN871(r[at:at+x.offBytes], e.off)
			at += x.offBytes
		} else if i%step == 0 {
			x.rest = append(x.rest, e.off)
		}
		v := uint64(e.stored) | uint64(e.logical)<<x.sb | uint64(e.codec)<<(x.lb+x.sb)
		putN871(r[at:], v)
	}
	return
}
func (x idx871) lens(i int) (s, l uint32, c byte) {
	r := x.rows[i*x.width : (i+1)*x.width]
	at := 32
	if x.step == 0 {
		at += x.offBytes
	}
	v := getN871(r[at:])
	s = uint32(v & ((uint64(1) << x.sb) - 1))
	l = uint32(v >> x.sb & ((uint64(1) << x.lb) - 1))
	c = byte(v >> (x.lb + x.sb))
	return
}
func (x idx871) at(i int) (e packEntry) {
	r := x.rows[i*x.width : (i+1)*x.width]
	copy(e.sha[:], r)
	e.v2 = x.v2
	e.stored, e.logical, e.codec = x.lens(i)
	if x.step == 0 {
		e.off = getN871(r[32 : 32+x.offBytes])
	} else {
		e.off = x.rest[i/x.step]
		for j := i / x.step * x.step; j < i; j++ {
			stored, _, _ := x.lens(j)
			e.off += uint64(stored) + uint64(e.recHdr())
		}
	}
	return
}
func (x idx871) bytes() int { return 24 + len(x.rows) + 8*len(x.rest) } // candidate header 24 incl per-pack geometry/count/CRC
func TestBacklogPackGeometry871(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_871_ROOT")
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
				stock := make([]byte, len(es)*packIndexEntrySize)
				for j, q := range es {
					putPackIndexEntry(stock[j*packIndexEntrySize:], q)
				}
				for _, step := range []int{0, 64, 256} {
					x := make871(es, step)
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
					var dummy uint64
					start := time.Now()
					for j := 0; j < 20000; j++ {
						i := (j*8191 + 17) % len(es)
						g := x.at(i)
						dummy ^= g.off + uint64(g.logical)
					}
					candidate := time.Since(start)
					start = time.Now()
					var stockD uint64
					for j := 0; j < 20000; j++ {
						i := (j*8191 + 17) % len(es)
						r := stock[i*packIndexEntrySize:]
						stockD ^= binary.LittleEndian.Uint64(r[32:40]) + uint64(binary.LittleEndian.Uint32(r[44:48]))
					}
					stockDur := time.Since(start)
					if dummy != stockD {
						t.Fatal("random ordinal identity")
					}
					t.Logf("packgeom871 size=%d native_rows=%d step=%d width=%d stock_index=%d modeled_index=%d stock_lookup=%s candidate_lookup=%s", size, len(es), step, x.width, len(stock), x.bytes(), stockDur, candidate)
				}
			}
			if nP == 0 || records == 0 {
				t.Fatal("no actual sealed packs")
			}
			t.Logf("summary871 size=%d packs=%d records=%d file_bytes=%d original_index=%d compact_fixed=%d restart64=%d restart256=%d max_width=%d", size, nP, records, total, oldIndex, sumFixed, sum64, sum256, maxWidth)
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
