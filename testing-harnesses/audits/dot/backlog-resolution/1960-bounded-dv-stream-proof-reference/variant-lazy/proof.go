package dvproof

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math/bits"
	"sort"
	"strconv"
)

type proofDecoder struct {
	r    io.Reader
	at   uint64
	err  error
	word [8]byte
}

func (d *proofDecoder) take(p []byte) {
	if d.err != nil {
		return
	}
	_, d.err = io.ReadFull(d.r, p)
	if d.err == nil {
		d.at += uint64(len(p))
	}
}
func (d *proofDecoder) u16() uint16 { d.take(d.word[:2]); return binary.LittleEndian.Uint16(d.word[:]) }
func (d *proofDecoder) u32() uint32 { d.take(d.word[:4]); return binary.LittleEndian.Uint32(d.word[:]) }
func (d *proofDecoder) u64() uint64 { d.take(d.word[:]); return binary.LittleEndian.Uint64(d.word[:]) }

type proofScratch struct {
	f            []byte
	desc, offset []uint32
	bitmap       []byte
}

func grow32(x []uint32, n int) []uint32 {
	if cap(x) < n {
		return make([]uint32, n)
	}
	return x[:n]
}
func grow8(x []byte, n int) []byte {
	if cap(x) < n {
		return make([]byte, n)
	}
	return x[:n]
}

// Validate a portable bitmap without producing a list of set positions.
func (s *proofScratch) map32(d *proofDecoder) (count uint64, largest uint32, err error) {
	bad := fmt.Errorf("invalid portable bitmap geometry")
	start := d.at
	cookie := d.u32()
	n := 0
	run := false
	switch {
	case cookie == 12346:
		v := d.u32()
		if v == 0 || v > 65536 {
			return 0, 0, bad
		}
		n = int(v)
	case cookie&65535 == 12347:
		n = int(cookie>>16) + 1
		run = true
		s.f = grow8(s.f, (n+7)/8)
		d.take(s.f)
	default:
		return 0, 0, bad
	}
	s.desc = grow32(s.desc, n)
	lastKey := -1
	for i := range s.desc {
		v := d.u32()
		k := int(v & 65535)
		if d.err != nil || k <= lastKey {
			return 0, 0, bad
		}
		lastKey = k
		s.desc[i] = v
	}
	hasOffsets := !run || n >= 4
	if hasOffsets {
		s.offset = grow32(s.offset, n)
		for i := range s.offset {
			s.offset[i] = d.u32()
		}
	}
	if d.err != nil {
		return 0, 0, bad
	}
	for i, v := range s.desc {
		if hasOffsets && uint64(s.offset[i]) != d.at-start {
			return 0, 0, bad
		}
		k := v & 65535
		card := int(v>>16) + 1
		got, last := 0, -1
		switch {
		case run && s.f[i/8]&(1<<uint(i%8)) != 0:
			nr := int(d.u16())
			if nr == 0 {
				return 0, 0, bad
			}
			for j := 0; j < nr; j++ {
				lo := int(d.u16())
				hi := lo + int(d.u16())
				if d.err != nil || lo <= last || hi > 65535 {
					return 0, 0, bad
				}
				got += hi - lo + 1
				last = hi
			}
		case card <= 4096:
			for j := 0; j < card; j++ {
				lo := int(d.u16())
				if d.err != nil || lo <= last {
					return 0, 0, bad
				}
				last = lo
				got++
			}
		default:
			s.bitmap = grow8(s.bitmap, 8192)
			d.take(s.bitmap)
			if d.err != nil {
				return 0, 0, bad
			}
			for j := 0; j < 1024; j++ {
				w := binary.LittleEndian.Uint64(s.bitmap[j*8:])
				if w != 0 {
					got += bits.OnesCount64(w)
					last = j*64 + bits.Len64(w) - 1
				}
			}
		}
		if got != card || last < 0 {
			return 0, 0, bad
		}
		count += uint64(got)
		largest = k<<16 | uint32(last)
	}
	return count, largest, nil
}

// DVProof checks one framed deletion vector in a Puffin region. It never
// allocates one element per deleted row. A known file row count is optional.
func DVProof(r io.Reader, size int64, expected uint64, dataRows int64) (uint64, uint64, error) {
	bad := fmt.Errorf("invalid deletion vector framing or cardinality")
	if size < 20 || size > int64(1<<32)+7 {
		return 0, 0, bad
	}
	br := bufio.NewReaderSize(r, int(min(size, 64<<10)))
	var word [4]byte
	if _, e := io.ReadFull(br, word[:]); e != nil || int64(binary.BigEndian.Uint32(word[:])) != size-8 {
		return 0, 0, bad
	}
	h := crc32.NewIEEE()
	lim := &io.LimitedReader{R: br, N: size - 8}
	d := proofDecoder{r: io.TeeReader(lim, h)}
	if d.u32() != 0x6439d3d1 {
		return 0, 0, bad
	}
	maps := d.u64()
	if d.err != nil || maps > 1<<32-1 || maps > uint64(lim.N/8) {
		return 0, 0, bad
	}
	var s proofScratch
	var total, largest uint64
	prev := uint32(0)
	for i := uint64(0); i < maps; i++ {
		k := d.u32()
		if d.err != nil || k >= 1<<31 || i > 0 && k <= prev {
			return 0, 0, bad
		}
		prev = k
		n, max, e := s.map32(&d)
		if e != nil {
			return 0, 0, e
		}
		if n > expected-total {
			return 0, 0, bad
		}
		total += n
		largest = uint64(k)<<32 | uint64(max)
	}
	if d.err != nil || lim.N != 0 || total != expected || dataRows >= 0 && total > 0 && largest >= uint64(dataRows) {
		return 0, 0, bad
	}
	if _, e := io.ReadFull(br, word[:]); e != nil || binary.BigEndian.Uint32(word[:]) != h.Sum32() {
		return 0, 0, bad
	}
	return total, largest, nil
}

type Blob struct {
	Type        string            `json:"type"`
	Fields      []int             `json:"fields"`
	Snapshot    int64             `json:"snapshot-id"`
	Sequence    int64             `json:"sequence-number"`
	Offset      int64             `json:"offset"`
	Length      int64             `json:"length"`
	Compression string            `json:"compression-codec,omitempty"`
	Properties  map[string]string `json:"properties"`
}
type Reference struct {
	Path           string
	Offset, Length int64
	Cardinality    uint64
	DataRows       int64
}

func readExact(r io.ReaderAt, off int64, p []byte) error {
	n, e := r.ReadAt(p, off)
	if n != len(p) {
		if e != nil {
			return e
		}
		return io.ErrUnexpectedEOF
	}
	return nil
}

// Check selected live manifest references only; extra obsolete vectors may
// remain in a Puffin file. Directory entries use offset, never path alone.
func PuffinProof(r io.ReaderAt, size, footerBudget int64, refs []Reference) error {
	bad := fmt.Errorf("invalid Puffin metadata or manifest reference")
	if size < 20 {
		return bad
	}
	var head [4]byte
	var tail [12]byte
	if readExact(r, 0, head[:]) != nil || readExact(r, size-12, tail[:]) != nil || string(head[:]) != "PFA1" || string(tail[8:]) != "PFA1" || binary.LittleEndian.Uint32(tail[4:]) != 0 {
		return bad
	}
	fn := int64(binary.LittleEndian.Uint32(tail[:]))
	if fn > size-20 || fn > footerBudget {
		return bad
	}
	at := size - 12 - fn
	if readExact(r, at-4, head[:]) != nil || string(head[:]) != "PFA1" {
		return bad
	}
	raw := make([]byte, fn)
	if e := readExact(r, at, raw); e != nil {
		return e
	}
	var meta struct {
		Blobs []Blob `json:"blobs"`
	}
	if e := json.Unmarshal(raw, &meta); e != nil {
		return e
	}
	sort.Slice(meta.Blobs, func(i, j int) bool { return meta.Blobs[i].Offset < meta.Blobs[j].Offset })
	last := int64(4)
	by := make(map[int64]Blob, len(meta.Blobs))
	for _, v := range meta.Blobs {
		if v.Offset < last || v.Length < 0 || v.Offset > at-4 || v.Length > at-4-v.Offset {
			return bad
		}
		if _, dup := by[v.Offset]; dup {
			return bad
		}
		by[v.Offset] = v
		last = v.Offset + v.Length
	}
	seen := map[int64]Reference{}
	for _, x := range refs {
		if prior, ok := seen[x.Offset]; ok {
			if prior != x {
				return bad
			}
			continue
		}
		seen[x.Offset] = x
		v, ok := by[x.Offset]
		if !ok || v.Type != "deletion-vector-v1" || v.Length != x.Length || v.Snapshot != -1 || v.Sequence != -1 || v.Compression != "" || v.Properties["referenced-data-file"] != x.Path {
			return bad
		}
		count, e := strconv.ParseUint(v.Properties["cardinality"], 10, 64)
		if e != nil || count != x.Cardinality {
			return bad
		}
		if _, _, e = DVProof(io.NewSectionReader(r, x.Offset, x.Length), x.Length, x.Cardinality, x.DataRows); e != nil {
			return e
		}
	}
	return nil
}
