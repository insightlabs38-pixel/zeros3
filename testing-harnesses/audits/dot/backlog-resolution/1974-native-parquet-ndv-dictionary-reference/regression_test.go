package main

import (
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ndvMix1974(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}
func ndvHash1974(b []byte, seed uint64) uint64 {
	const c1 uint64 = 0x87c37b91114253d5
	const c2 uint64 = 0x4cf5ad432745937f
	h1, h2 := seed, seed
	n := uint64(len(b))
	for len(b) >= 16 {
		k1 := binary.LittleEndian.Uint64(b)
		k2 := binary.LittleEndian.Uint64(b[8:])
		b = b[16:]
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
		h1 = bits.RotateLeft64(h1, 27)
		h1 += h2
		h1 = h1*5 + 0x52dce729
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
		h2 = bits.RotateLeft64(h2, 31)
		h2 += h1
		h2 = h2*5 + 0x38495ab5
	}
	var k1, k2 uint64
	for i, x := range b {
		if i < 8 {
			k1 |= uint64(x) << uint(8*i)
		} else {
			k2 |= uint64(x) << uint(8*(i-8))
		}
	}
	if len(b) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(b) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}
	h1 ^= n
	h2 ^= n
	h1 += h2
	h2 += h1
	h1 = ndvMix1974(h1)
	h2 = ndvMix1974(h2)
	return h1 + h2
}

type ndvHeap1974 []uint64

func (h ndvHeap1974) Len() int           { return len(h) }
func (h ndvHeap1974) Less(i, j int) bool { return h[i] > h[j] }
func (h ndvHeap1974) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ndvHeap1974) Push(x any)        { *h = append(*h, x.(uint64)) }
func (h *ndvHeap1974) Pop() any          { a := *h; x := a[len(a)-1]; *h = a[:len(a)-1]; return x }

const ndvMaxTheta1974 = uint64(math.MaxInt64)

type ndvSketch1974 struct {
	k     int
	theta uint64
	empty bool
	h     ndvHeap1974
	seen  map[uint64]bool
}

func newNDV1974(k int) *ndvSketch1974 {
	return &ndvSketch1974{k: k, theta: ndvMaxTheta1974, empty: true, seen: make(map[uint64]bool)}
}
func (s *ndvSketch1974) addHash(h uint64) {
	s.empty = false
	if h == 0 || h >= s.theta || s.seen[h] {
		return
	}
	if len(s.h) < s.k {
		heap.Push(&s.h, h)
		s.seen[h] = true
		return
	}
	if h >= s.h[0] {
		s.theta = h
		return
	}
	old := s.h[0]
	delete(s.seen, old)
	s.theta = old
	s.h[0] = h
	s.seen[h] = true
	heap.Fix(&s.h, 0)
}
func (s *ndvSketch1974) add(b []byte) {
	if len(b) > 0 {
		s.addHash(ndvHash1974(b, 9001) >> 1)
	}
}
func (s *ndvSketch1974) merge(v *ndvSketch1974) {
	if v.empty {
		return
	}
	s.empty = false
	if v.theta < s.theta {
		s.theta = v.theta
		for len(s.h) > 0 && s.h[0] >= s.theta {
			delete(s.seen, heap.Pop(&s.h).(uint64))
		}
	}
	for _, h := range v.h {
		s.addHash(h)
	}
}
func (s *ndvSketch1974) entries() []uint64 {
	a := slices.Clone([]uint64(s.h))
	slices.Sort(a)
	return a
}
func (s *ndvSketch1974) estimate() float64 {
	if s.empty {
		return 0
	}
	return float64(len(s.h)) * float64(ndvMaxTheta1974) / float64(s.theta)
}
func (s *ndvSketch1974) encode() []byte {
	pre := 2
	flag := byte(0x1a)
	if s.empty {
		pre = 1
		flag |= 4
	} else if s.theta != ndvMaxTheta1974 {
		pre = 3
	} else if len(s.h) == 1 {
		pre = 1
	}
	b := make([]byte, 8*pre+8*len(s.h))
	b[0] = byte(pre)
	b[1] = 3
	b[2] = 3
	b[5] = flag
	binary.LittleEndian.PutUint16(b[6:], 0x93cc)
	if pre >= 2 {
		binary.LittleEndian.PutUint32(b[8:], uint32(len(s.h)))
	}
	if pre == 3 {
		binary.LittleEndian.PutUint64(b[16:], s.theta)
	}
	for i, h := range s.entries() {
		binary.LittleEndian.PutUint64(b[8*(pre+i):], h)
	}
	return b
}
func parseNDV1974(b []byte, k int) (*ndvSketch1974, error) {
	bad := func() (*ndvSketch1974, error) {
		return nil, fmt.Errorf("unsupported compact v3 ordered little-endian geometry")
	}
	if len(b) < 8 || b[1] != 3 || b[2] != 3 || b[3] != 0 || b[4] != 0 || binary.LittleEndian.Uint16(b[6:]) != 0x93cc || b[5]&^byte(4) != 0x1a {
		return bad()
	}
	s := newNDV1974(k)
	pre := int(b[0])
	count := 0
	switch pre {
	case 1:
		if b[5]&4 != 0 {
			if len(b) != 8 {
				return bad()
			}
			return s, nil
		}
		count = 1
	case 2, 3:
		if len(b) < 8*pre || b[5]&4 != 0 {
			return bad()
		}
		count = int(binary.LittleEndian.Uint32(b[8:]))
		if pre == 3 {
			s.theta = binary.LittleEndian.Uint64(b[16:])
			if s.theta == 0 || s.theta >= ndvMaxTheta1974 {
				return bad()
			}
		} else if count < 2 {
			return bad()
		}
	default:
		return bad()
	}
	if count > (len(b)-8*pre)/8 || len(b) != 8*(pre+count) {
		return bad()
	}
	s.empty = false
	var prev uint64
	for i := 0; i < count; i++ {
		h := binary.LittleEndian.Uint64(b[8*(pre+i):])
		if h <= prev || h >= s.theta {
			return bad()
		}
		prev = h
		s.addHash(h)
	}
	return s, nil
}

type ndvReceipt1974 struct{ rows, nulls, empty, hashes, dictEntries, dictValues, bytes int64 }
type ndvReader1974 struct {
	r io.ReaderAt
	n int64
}

func (r *ndvReader1974) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(b, o)
	r.n += int64(n)
	return n, e
}
func ndvSelected1974(r io.ReaderAt, size int64, field, kind string, k int, direct bool) (*ndvSketch1974, ndvReceipt1974, error) {
	var m ndvReceipt1974
	rr := &ndvReader1974{r: r}
	f, e := repPQOpen(rr, size, repStructuredParquetLimits())
	if e != nil {
		return nil, m, e
	}
	col := -1
	for i, c := range f.Columns {
		if slices.Equal(c.Path, strings.Split(field, ".")) {
			if col >= 0 {
				return nil, m, fmt.Errorf("ambiguous field")
			}
			col = i
		}
	}
	if col < 0 {
		return nil, m, fmt.Errorf("missing field")
	}
	c := f.Columns[col]
	if c.MaxRep != 0 {
		return nil, m, fmt.Errorf("repeated NDV leaf not covered")
	}
	switch kind {
	case "binary":
		if c.Phys != repPQTByteArr || c.Logical != "" || c.Converted != -1 {
			return nil, m, fmt.Errorf("binary type mismatch")
		}
	case "int":
		if c.Phys != repPQTInt32 || c.Logical != "" || c.Converted != -1 {
			return nil, m, fmt.Errorf("int type mismatch")
		}
	case "fixed":
		if c.Phys != repPQTFixedLen || c.TypeLen < 1 || c.Logical != "" || c.Converted != -1 {
			return nil, m, fmt.Errorf("fixed type mismatch")
		}
	default:
		return nil, m, fmt.Errorf("unsupported explicit type")
	}
	s := newNDV1974(k)
	spec := repPQcolSpec{Phys: c.Phys, TypeLen: c.TypeLen, MaxDef: c.MaxDef}
	payloadValue := func(v []byte) ([]byte, error) {
		if c.Phys == repPQTByteArr {
			if len(v) < 4 || int64(binary.LittleEndian.Uint32(v)) != int64(len(v)-4) {
				return nil, errPQDamaged
			}
			return v[4:], nil
		}
		return v, nil
	}
	for _, rg := range f.RowGroups {
		if col >= len(rg.Chunks) {
			return nil, m, errPQDamaged
		}
		chunk := &rg.Chunks[col]
		if chunk.NumValues != rg.NumRows {
			return nil, m, errPQDamaged
		}
		var dict *repPQdict
		var seen []bool
		var empties []bool
		var rows int64
		pages := 0
		e = f.Pages(rr, chunk, func(p *repPQPage, _ []byte) error {
			payload, e := repPQReadPayload(rr, p)
			if e != nil {
				return e
			}
			if p.HasCRC && crc32.ChecksumIEEE(payload) != uint32(p.CRC) {
				return errPQDamaged
			}
			if p.Type == repPQPageIndex {
				return nil
			}
			var lv []byte
			body := payload
			switch p.Type {
			case repPQPageDict:
				if pages != 0 || dict != nil || p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict {
					return errPQDamaged
				}
				b, e := pqPlain(int64(chunk.Codec), payload, int(p.Uncomp), nil)
				if e != nil {
					return e
				}
				v, n, e := repPQdecodePlain(spec, b, int(p.NumValues), f.lim)
				if e != nil || n != len(b) {
					return errPQDamaged
				}
				dict = repPQnewDict(v)
				m.dictEntries += int64(v.n)
				if direct {
					seen = make([]bool, v.n)
					empties = make([]bool, v.n)
				}
				pages++
				return nil
			case repPQPageDataV2:
				n := int64(p.DefLen)
				empty := p.NumValues == 0 && p.NumRows == 0 && p.NumNulls == 0
				if p.RepLen != 0 || n < 0 || n > int64(len(payload)) || n > int64(p.Uncomp) || (!empty && (spec.MaxDef == 0) != (n == 0)) || empty && n != 0 {
					return errPQDamaged
				}
				lv, body = payload[:n], payload[n:]
				if p.IsComp {
					body, e = pqPlain(int64(chunk.Codec), body, int(int64(p.Uncomp)-n), nil)
					if e != nil {
						return e
					}
				}
				if int64(len(body))+n != int64(p.Uncomp) {
					return errPQDamaged
				}
			case repPQPageData:
				if spec.MaxDef > 0 && p.DefEnc != repPQEncRLE {
					return errPQDamaged
				}
				plain, e := pqPlain(int64(chunk.Codec), payload, int(p.Uncomp), nil)
				if e != nil {
					return e
				}
				lv, body, e = repPQsplitV1(spec, plain)
				if e != nil {
					return e
				}
			default:
				return errPQDamaged
			}
			pages++
			n := int(p.NumValues)
			if n < 0 || n > repPQMaxPageValues {
				return errPQDamaged
			}
			present := n
			if direct && repPQdictEnc(p.Enc) {
				if dict == nil || len(body) < 1 {
					return errPQDamaged
				}
				if spec.MaxDef > 0 {
					hb := lv
					if p.Type == repPQPageData {
						if len(hb) < 4 {
							return errPQDamaged
						}
						hb = hb[4:]
					}
					defs, _, _, used, e := repPQhybridDecode(hb, spec.levelBW(), n)
					if e != nil || used != len(hb) {
						return errPQDamaged
					}
					present = 0
					for _, v := range defs {
						if int(v) > spec.MaxDef {
							return errPQDamaged
						}
						if int(v) == spec.MaxDef {
							present++
						}
					}
				}
				ix, _, _, used, e := repPQhybridDecode(body[1:], int(body[0]), present)
				if e != nil || used+1 != len(body) {
					return errPQDamaged
				}
				m.dictValues += int64(present)
				for _, i := range ix {
					if uint64(i) >= uint64(len(seen)) {
						return errPQDamaged
					}
					if !seen[i] {
						v, e := payloadValue(dict.vals.at(int(i)))
						if e != nil {
							return e
						}
						seen[i] = true
						empties[i] = len(v) == 0
						if len(v) > 0 {
							s.add(v)
							m.hashes++
						}
					}
					if empties[i] {
						m.empty++
					}
				}
			} else {
				if !repPQencodingSupported(spec, p.Enc) {
					return fmt.Errorf("selected encoding unsupported")
				}
				pc, _, e := repPQdecodePage(p, spec, dict, lv, body, f.lim)
				if e != nil {
					return e
				}
				present = pc.present
				if repPQdictEnc(p.Enc) {
					m.dictValues += int64(present)
				}
				for i := 0; i < pc.vals.n; i++ {
					v, e := payloadValue(pc.vals.at(i))
					if e != nil {
						return e
					}
					if len(v) == 0 {
						m.empty++
					} else {
						s.add(v)
						m.hashes++
					}
				}
			}
			if p.Type == repPQPageDataV2 && (n-present != int(p.NumNulls) || n != int(p.NumRows)) {
				return errPQDamaged
			}
			rows += int64(n)
			m.nulls += int64(n - present)
			return nil
		})
		if e != nil {
			return nil, m, e
		}
		if rows != rg.NumRows {
			return nil, m, errPQDamaged
		}
		m.rows += rows
	}
	if m.rows != f.NumRows {
		return nil, m, errPQDamaged
	}
	m.bytes = rr.n
	return s, m, nil
}
func TestBacklogReferenceNativeNDV1974(t *testing.T) {
	root := "/tmp/zs-resume/studies/1974/data"
	b, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	type row struct {
		Name, Field, Kind, SHA string
		Rows, Nulls, Empty     int64
		StreamSHA              string `json:"stream_sha"`
	}
	var rows []row
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		t.Run(r.Name+"/"+r.Field, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, r.Name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(body)) != r.SHA {
				t.Fatal("source hash")
			}
			data, e := os.ReadFile(filepath.Join(root, r.Name+"-"+r.Field+".bin"))
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(data)) != r.StreamSHA {
				t.Fatal("oracle source hash")
			}
			want := newNDV1974(256)
			for len(data) > 0 {
				if len(data) < 4 {
					t.Fatal("stream length")
				}
				n := int(binary.LittleEndian.Uint32(data))
				data = data[4:]
				if n > len(data) {
					t.Fatal("stream bounds")
				}
				want.add(data[:n])
				data = data[n:]
			}
			var got [2]ndvReceipt1974
			var alloc [2]uint64
			var elapsed [2]time.Duration
			for mode := 0; mode <= 1; mode++ {
				for rep := 0; rep < 3; rep++ {
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					v, m, e := ndvSelected1974(bytes.NewReader(body), int64(len(body)), r.Field, r.Kind, 256, mode == 1)
					elapsed[mode] += time.Since(at)
					runtime.ReadMemStats(&after)
					alloc[mode] += after.TotalAlloc - before.TotalAlloc
					if e != nil {
						t.Fatal(e)
					}
					if !bytes.Equal(v.encode(), want.encode()) || m.rows != r.Rows || m.nulls != r.Nulls || m.empty != r.Empty {
						t.Fatal("exact NDV or counters", m, r)
					}
					got[mode] = m
				}
			}
			if got[1].hashes > got[0].hashes || got[1].bytes != got[0].bytes {
				t.Fatal("dictionary optimization accounting")
			}
			if r.Name == "unused-dictionary" && (got[1].hashes != 2 || got[1].dictEntries != 5 || want.estimate() != 2) {
				t.Fatal("unused dictionary hashed", got[1], want.estimate())
			}
			t.Logf("rows=%d nulls=%d empty=%d bytes=%d dictionary=%d/%d values=%d hashes=%d/%d allocated=%d/%d elapsed=%s/%s", r.Rows, r.Nulls, r.Empty, got[0].bytes, got[0].dictEntries, got[1].dictEntries, got[1].dictValues, got[0].hashes, got[1].hashes, alloc[0]/3, alloc[1]/3, elapsed[0]/3, elapsed[1]/3)
		})
	}
	if len(rows) != 27 {
		t.Fatal("actual coverage", len(rows))
	}
}
