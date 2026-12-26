package dvref

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

type span [2]uint64
type container struct {
	key    uint16
	ranges []span
	card   uint32
	run    bool
}

func addSpan(out *[]span, s span) {
	if len(*out) > 0 && (*out)[len(*out)-1][1] == s[0] {
		(*out)[len(*out)-1][1] = s[1]
		return
	}
	*out = append(*out, s)
}
func roaring32(cs []container) ([]byte, error) {
	run := false
	for i := range cs {
		c := &cs[i]
		size := min(2*int(c.card), 8192)
		c.run = 2+4*len(c.ranges) < size
		run = run || c.run
	}
	b := []byte{}
	if run {
		b = binary.LittleEndian.AppendUint32(b, 12347|uint32(len(cs)-1)<<16)
		start := len(b)
		b = append(b, make([]byte, (len(cs)+7)/8)...)
		for i, c := range cs {
			if c.run {
				b[start+i/8] |= 1 << uint(i%8)
			}
		}
	} else {
		b = binary.LittleEndian.AppendUint32(b, 12346)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(cs)))
	}
	for _, c := range cs {
		b = binary.LittleEndian.AppendUint16(b, c.key)
		b = binary.LittleEndian.AppendUint16(b, uint16(c.card-1))
	}
	offsets := -1
	if !run || len(cs) >= 4 {
		offsets = len(b)
		b = append(b, make([]byte, 4*len(cs))...)
	}
	for i, c := range cs {
		if offsets >= 0 {
			if uint64(len(b)) > 1<<32-1 {
				return nil, fmt.Errorf("offset too large")
			}
			binary.LittleEndian.PutUint32(b[offsets+i*4:], uint32(len(b)))
		}
		switch {
		case c.run:
			b = binary.LittleEndian.AppendUint16(b, uint16(len(c.ranges)))
			for _, r := range c.ranges {
				b = binary.LittleEndian.AppendUint16(b, uint16(r[0]))
				b = binary.LittleEndian.AppendUint16(b, uint16(r[1]-r[0]-1))
			}
		case c.card <= 4096:
			for _, r := range c.ranges {
				for j := r[0]; j < r[1]; j++ {
					b = binary.LittleEndian.AppendUint16(b, uint16(j))
				}
			}
		default:
			var w [1024]uint64
			for _, r := range c.ranges {
				for j := r[0]; j < r[1]; {
					k := j / 64
					take := min(r[1]-j, 64-j%64)
					w[k] |= (^uint64(0) >> (64 - take)) << uint(j%64)
					j += take
				}
			}
			for _, v := range w {
				b = binary.LittleEndian.AppendUint64(b, v)
			}
		}
	}
	return b, nil
}

// Span-first: no materialization of a deleted row per ordinal for long runs.
func encodeDV(rs []span) ([]byte, uint64, error) {
	b := make([]byte, 8)
	var keys uint64
	var high uint64
	var cs []container
	var count uint64
	flush := func() error {
		if len(cs) == 0 {
			return nil
		}
		b = binary.LittleEndian.AppendUint32(b, uint32(high))
		v, e := roaring32(cs)
		if e != nil {
			return e
		}
		b = append(b, v...)
		keys++
		cs = nil
		return nil
	}
	var last uint64
	for i, r := range rs {
		if r[0] >= r[1] || r[1] > 1<<63 || i > 0 && r[0] <= last {
			return nil, 0, fmt.Errorf("unsorted unmerged spans")
		}
		last = r[1]
		count += r[1] - r[0]
		for p := r[0]; p < r[1]; {
			h := p >> 32
			if len(cs) != 0 && h != high {
				if e := flush(); e != nil {
					return nil, 0, e
				}
			}
			high = h
			k := uint16(p >> 16)
			end := min(r[1], (p|65535)+1)
			if len(cs) == 0 || cs[len(cs)-1].key != k {
				cs = append(cs, container{key: k})
			}
			c := &cs[len(cs)-1]
			start := p & 65535
			addSpan(&c.ranges, span{start, start + end - p})
			c.card += uint32(end - p)
			p = end
		}
	}
	if e := flush(); e != nil {
		return nil, 0, e
	}
	binary.LittleEndian.PutUint64(b, keys)
	if uint64(len(b)) > 1<<32-5 {
		return nil, 0, fmt.Errorf("blob length")
	}
	out := binary.BigEndian.AppendUint32(nil, uint32(len(b)+4))
	out = append(out, 0xd1, 0xd3, 0x39, 0x64)
	out = append(out, b...)
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
	return out, count, nil
}
func decode32(b []byte, high uint64, out *[]span) (int, error) {
	bad := fmt.Errorf("invalid bitmap")
	if len(b) < 4 {
		return 0, bad
	}
	cookie := binary.LittleEndian.Uint32(b)
	at := 4
	n := 0
	var flags []byte
	switch {
	case cookie == 12346:
		if len(b) < 8 {
			return 0, bad
		}
		v := binary.LittleEndian.Uint32(b[4:])
		if v > 65536 {
			return 0, bad
		}
		n = int(v)
		at = 8
	case cookie&65535 == 12347:
		n = int(cookie>>16) + 1
		end := at + (n+7)/8
		if end > len(b) {
			return 0, bad
		}
		flags = b[at:end]
		at = end
	default:
		return 0, bad
	}
	if n == 0 || n > (len(b)-at)/4 {
		return 0, bad
	}
	desc := b[at : at+4*n]
	at += 4 * n
	var offs []byte
	if flags == nil || n >= 4 {
		if n > (len(b)-at)/4 {
			return 0, bad
		}
		offs = b[at : at+4*n]
		at += 4 * n
	}
	prevKey := -1
	for i := 0; i < n; i++ {
		k := int(binary.LittleEndian.Uint16(desc[i*4:]))
		card := int(binary.LittleEndian.Uint16(desc[i*4+2:])) + 1
		if k <= prevKey || offs != nil && uint64(binary.LittleEndian.Uint32(offs[4*i:])) != uint64(at) {
			return 0, bad
		}
		prevKey = k
		base := high<<32 | uint64(k)<<16
		got, prev := 0, -1
		emit := func(lo, hi int) bool {
			if lo <= prev || lo < 0 || hi <= lo || hi > 65536 {
				return false
			}
			prev = hi - 1
			got += hi - lo
			addSpan(out, span{base + uint64(lo), base + uint64(hi)})
			return true
		}
		switch {
		case flags != nil && flags[i/8]&(1<<uint(i%8)) != 0:
			if len(b)-at < 2 {
				return 0, bad
			}
			runs := int(binary.LittleEndian.Uint16(b[at:]))
			at += 2
			if runs == 0 || runs > (len(b)-at)/4 {
				return 0, bad
			}
			for j := 0; j < runs; j++ {
				lo := int(binary.LittleEndian.Uint16(b[at:]))
				hi := lo + 1 + int(binary.LittleEndian.Uint16(b[at+2:]))
				at += 4
				if !emit(lo, hi) {
					return 0, bad
				}
			}
		case card <= 4096:
			if card > (len(b)-at)/2 {
				return 0, bad
			}
			for j := 0; j < card; j++ {
				lo := int(binary.LittleEndian.Uint16(b[at:]))
				at += 2
				if !emit(lo, lo+1) {
					return 0, bad
				}
			}
		default:
			if len(b)-at < 8192 {
				return 0, bad
			}
			for j := 0; j < 1024; j++ {
				w := binary.LittleEndian.Uint64(b[at:])
				at += 8
				for w != 0 {
					lo := bits.TrailingZeros64(w)
					ones := bits.TrailingZeros64(^(w >> lo))
					if ones > 64-lo {
						ones = 64 - lo
					}
					if !emit(j*64+lo, j*64+lo+ones) {
						return 0, bad
					}
					w &^= (^uint64(0) >> (64 - ones)) << uint(lo)
				}
			}
		}
		if got != card {
			return 0, bad
		}
	}
	return at, nil
}
func decodeDV(b []byte) ([]span, error) {
	bad := fmt.Errorf("invalid deletion vector")
	if len(b) < 20 || uint64(binary.BigEndian.Uint32(b)) != uint64(len(b)-8) || !bytes.Equal(b[4:8], []byte{0xd1, 0xd3, 0x39, 0x64}) || binary.BigEndian.Uint32(b[len(b)-4:]) != crc32.ChecksumIEEE(b[4:len(b)-4]) {
		return nil, bad
	}
	body := b[8 : len(b)-4]
	n := binary.LittleEndian.Uint64(body)
	body = body[8:]
	if n > 1<<32-1 || n > uint64(len(body)/8) {
		return nil, bad
	}
	var out []span
	var prev uint64
	for i := uint64(0); i < n; i++ {
		if len(body) < 4 {
			return nil, bad
		}
		key := uint64(binary.LittleEndian.Uint32(body))
		body = body[4:]
		if key >= 1<<31 || i > 0 && key <= prev {
			return nil, bad
		}
		prev = key
		before := len(out)
		used, e := decode32(body, key, &out)
		if e != nil || used <= 0 || used > len(body) {
			return nil, bad
		}
		body = body[used:]
		// Cross-key contiguous runs may extend the previous final span.
		if len(out) == before && before == 0 {
			return nil, bad
		}
	}
	if len(body) != 0 {
		return nil, bad
	}
	return out, nil
}

type rec struct {
	Name, Path   string
	Ranges       []span
	Count        uint64
	ParquetBytes int
}

func puffin(rows []rec, blobs [][]byte) []byte {
	b := []byte("PFA1")
	meta := []any{}
	for i, r := range rows {
		meta = append(meta, map[string]any{"type": "deletion-vector-v1", "fields": []int{2147483645}, "snapshot-id": -1, "sequence-number": -1, "offset": len(b), "length": len(blobs[i]), "properties": map[string]string{"referenced-data-file": r.Path, "cardinality": strconv.FormatUint(r.Count, 10)}})
		b = append(b, blobs[i]...)
	}
	js, _ := json.Marshal(map[string]any{"blobs": meta, "properties": map[string]string{"created-by": "ZeroS3 independent span reference"}})
	b = append(b, "PFA1"...)
	b = append(b, js...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(js)))
	b = append(b, 0, 0, 0, 0)
	return append(b, "PFA1"...)
}
func TestPortableDV1959(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1959/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []rec
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	var real []rec
	var blobs [][]byte
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, count, e := encodeDV(r.Ranges)
			if e != nil || count != r.Count {
				t.Fatal(e, count, r.Count)
			}
			got, e := decodeDV(b)
			if e != nil || !slices.Equal(got, r.Ranges) {
				t.Fatal("self exact", e)
			}
			ref, e := os.ReadFile(filepath.Join(dir, r.Name+".external.dv"))
			if e != nil {
				t.Fatal(e)
			}
			got, e = decodeDV(ref)
			if e != nil || !slices.Equal(got, r.Ranges) {
				t.Fatal("independent producer exact", e)
			}
			corrupt := bytes.Clone(b)
			corrupt[len(corrupt)-1] ^= 1
			if _, e = decodeDV(corrupt); e == nil {
				t.Fatal("CRC")
			}
			if e = os.WriteFile(filepath.Join(dir, r.Name+".native.dv"), b, 0600); e != nil {
				t.Fatal(e)
			}
			pf := puffin([]rec{r}, [][]byte{b})
			if e = os.WriteFile(filepath.Join(dir, r.Name+".native.puffin"), pf, 0600); e != nil {
				t.Fatal(e)
			}
			if r.ParquetBytes > 0 && count > 0 {
				real = append(real, r)
				blobs = append(blobs, b)
			}
			t.Logf("positions=%d spans=%d native_blob=%d external_blob=%d puffin=%d actual_parquet=%d", count, len(r.Ranges), len(b), len(ref), len(pf), r.ParquetBytes)
		})
	}
	if e = os.WriteFile(filepath.Join(dir, "actual-multi.native.puffin"), puffin(real, blobs), 0600); e != nil {
		t.Fatal(e)
	}
}
