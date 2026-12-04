package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"slices"
	"sort"
)

// LR19 prototypes: a root admits a view only after validating the complete
// native wire. A wire view receives exclusive ownership of body bytes.
// The native-implementation variant shares the incumbent root header and
// reader, not this test harness's reference envelope walker.
type lr19Mode uint8

const (
	lr19Arena lr19Mode = iota
	lr19Wire
	lr19Prefix
	lr19Eytzinger
	lr19HashDirectory
)

type lr19View struct {
	mode        lr19Mode
	wire        []byte
	rows        []uint32
	keys        [][32]byte
	descriptors []repDesc
	prefix      []uint32
	table       []uint32 // one-based row ordinal; exact full-key comparison at every candidate
}
type lr19Region struct{ ref, off, count uint32 }
type lr19Root struct {
	head repRoot
	view lr19View
}

// lr19Desc validates every existing descriptor field, even when the caller
// later reads only one of its chunks. For an arena it appends into private
// builder storage, so partial state from any refusal is discarded.
func lr19Desc(b []byte, refs *[]repChunkRef, offs *[]int64) (int64, int, uint32, error) {
	size, n, e := repMinUvarint(b)
	if e != nil {
		return 0, 0, 0, e
	}
	pos := n
	count, n, e := repMinUvarint(b[pos:])
	if e != nil {
		return 0, 0, 0, e
	}
	pos += n
	if size > uint64(repMaxDescSize) || count > repMaxDescRefs || count > uint64(len(b)-pos)/33 {
		return 0, 0, 0, fmt.Errorf("%w: size %d count %d", errRepDescriptor, size, count)
	}
	if offs != nil {
		*offs = append(*offs, 0)
	}
	var sum uint64
	var badLen bool
	for j := uint64(0); j < count; j++ {
		if len(b)-pos < 33 {
			return 0, 0, 0, fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		id := b[pos : pos+32]
		pos += 32
		l, n, e := repMinUvarint(b[pos:])
		if e != nil {
			return 0, 0, 0, e
		}
		pos += n
		if l > repDirectMax {
			return 0, 0, 0, fmt.Errorf("%w: chunk length %d", errRepDescriptor, l)
		}
		if l == 0 {
			badLen = true
		}
		sum += l
		if refs != nil {
			*refs = append(*refs, repChunkRef{SHA: [32]byte(id), Len: uint32(l)})
			*offs = append(*offs, int64(sum))
		}
	}
	if size <= repDirectMax {
		return 0, 0, 0, fmt.Errorf("%w: virtual component of %d bytes", errRepDescriptor, size)
	}
	if count < 2 {
		return 0, 0, 0, fmt.Errorf("%w: %d refs", errRepDescriptor, count)
	}
	if badLen {
		return 0, 0, 0, fmt.Errorf("%w: chunk length 0", errRepDescriptor)
	}
	if sum != size {
		return 0, 0, 0, fmt.Errorf("%w: refs sum to %d, size says %d", errRepDescriptor, sum, size)
	}
	return int64(size), pos, uint32(count), nil
}

func lr19Envelope(b []byte) (repRoot, []byte, int, uint64, error) {
	var r repRoot
	if len(b) < len(repRootMagic)+1+4 || len(b) > repMaxRootSize {
		return r, nil, 0, 0, fmt.Errorf("%w: root length %d", errRepDescriptor, len(b))
	}
	body, tail := b[:len(b)-4], b[len(b)-4:]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(tail) {
		return r, nil, 0, 0, fmt.Errorf("%w: root checksum", errRepDescriptor)
	}
	if string(body[:4]) != repRootMagic {
		return r, nil, 0, 0, fmt.Errorf("%w: root magic", errRepDescriptor)
	}
	if body[4] != repRootVersion {
		return r, nil, 0, 0, fmt.Errorf("%w: root version %d", errRepUnsupported, body[4])
	}
	pos := 5
	u, n, e := repMinUvarint(body[pos:])
	if e != nil {
		return r, nil, 0, 0, e
	}
	pos += n
	if u < 1 || u > repMaxUUIDLen || len(body)-pos-int(u) < 32 {
		return r, nil, 0, 0, fmt.Errorf("%w: manifest identity", errRepDescriptor)
	}
	r.ManifestUUID = string(body[pos : pos+int(u)])
	pos += int(u)
	copy(r.ObjSHA[:], body[pos:])
	pos += 32
	size, n, e := repMinUvarint(body[pos:])
	if e != nil || size > 1<<62 {
		return r, nil, 0, 0, fmt.Errorf("%w: object size", errRepDescriptor)
	}
	r.ObjSize = int64(size)
	pos += n
	if len(body)-pos < 32 {
		return r, nil, 0, 0, fmt.Errorf("%w: truncated", errRepDescriptor)
	}
	copy(r.Rep[:], body[pos:])
	pos += 32
	nd, n, e := repMinUvarint(body[pos:])
	if e != nil {
		return r, nil, 0, 0, e
	}
	pos += n
	if nd > uint64(len(body)-pos)/36 {
		return r, nil, 0, 0, fmt.Errorf("%w: %d descriptors in %d bytes", errRepDescriptor, nd, len(body)-pos)
	}
	return r, body, pos, nd, nil
}

func lr19Parse(b []byte, mode lr19Mode) (*lr19Root, error) {
	head, body, pos, nd, e := lr19Envelope(b)
	if e != nil {
		return nil, e
	}
	r := &lr19Root{head: head, view: lr19View{mode: mode}}
	if e := r.view.load(body, pos, nd); e != nil {
		return nil, e
	}
	return r, nil
}

func (v *lr19View) load(body []byte, pos int, nd uint64) error {
	// A small bounded capacity hint mirrors the incumbent. The exact wire
	// may be bigger, but allocation grows only with validated rows.
	hint := int(min(nd, 4096))
	var refs []repChunkRef
	var offs []int64
	var spans []lr19Region
	if v.mode == lr19Arena {
		v.keys = make([][32]byte, 0, hint)
		v.descriptors = make([]repDesc, 0, hint)
		spans = make([]lr19Region, 0, hint)
		refs = make([]repChunkRef, 0, hint*2)
		offs = make([]int64, 0, hint*3)
	} else {
		v.rows = make([]uint32, 0, hint)
		v.wire = body[:len(body):len(body)]
	}
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {
		if len(body)-pos < 32 {
			return fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		row := uint32(pos)
		id := [32]byte(body[pos : pos+32])
		pos += 32
		if i > 0 && bytes.Compare(id[:], prev[:]) <= 0 {
			return fmt.Errorf("%w: descriptors not strictly ascending", errRepDescriptor)
		}
		prev = id
		if v.mode == lr19Arena {
			rs, os := uint32(len(refs)), uint32(len(offs))
			size, used, count, e := lr19Desc(body[pos:], &refs, &offs)
			if e != nil {
				return e
			}
			pos += used
			v.keys = append(v.keys, id)
			v.descriptors = append(v.descriptors, repDesc{Size: size})
			spans = append(spans, lr19Region{rs, os, count})
		} else {
			_, used, _, e := lr19Desc(body[pos:], nil, nil)
			if e != nil {
				return e
			}
			pos += used
			v.rows = append(v.rows, row)
		}
	}
	if pos != len(body) {
		return fmt.Errorf("%w: %d trailing bytes", errRepDescriptor, len(body)-pos)
	}
	if v.mode == lr19Arena {
		// Finalize views only after the builder has completed, making all
		// slices independent of any growth or pointer relocation.
		for i, s := range spans {
			a, b := s.ref, s.ref+s.count
			c, d := s.off, s.off+s.count+1
			v.descriptors[i].Refs = refs[a:b:b]
			v.descriptors[i].offs = offs[c:d:d]
		}
		return nil
	}
	if v.mode == lr19Prefix && len(v.rows) >= 512 {
		v.prefix = make([]uint32, 257)
		i := 0
		for k := 0; k < 256; k++ {
			v.prefix[k] = uint32(i)
			for i < len(v.rows) && int(v.wire[v.rows[i]]) == k {
				i++
			}
		}
		v.prefix[256] = uint32(i)
	}
	if v.mode == lr19Eytzinger {
		arranged := make([]uint32, len(v.rows))
		var lay func(int)
		at := 0
		lay = func(i int) {
			if i >= len(arranged) {
				return
			}
			lay(2*i + 1)
			arranged[i] = v.rows[at]
			at++
			lay(2*i + 2)
		}
		lay(0)
		v.rows = arranged
	}
	if v.mode == lr19HashDirectory && len(v.rows) > 0 {
		// Compact fixed-position hint, inspired by separating identity from
		// pointer width. Full keys remain stored and are checked, not quotiented.
		v.table = make([]uint32, len(v.rows)+(len(v.rows)+2)/3)
		for i, row := range v.rows {
			p := int(binary.LittleEndian.Uint64(v.wire[row:row+8]) % uint64(len(v.table)))
			for probe := 0; v.table[p] != 0; probe++ {
				if probe == 96 {
					// Preserve the sorted exact fallback if displacement
					// becomes too expensive for this root.
					v.table = nil
					return nil
				}
				p++
				if p == len(v.table) {
					p = 0
				}
			}
			v.table[p] = uint32(i + 1)
		}
	}
	return nil
}

func (v *lr19View) wireOffset(id [32]byte) (uint32, bool) {
	if v.mode == lr19Eytzinger {
		for i := 0; i < len(v.rows); {
			off := v.rows[i]
			x := bytes.Compare(id[:], v.wire[off:off+32])
			if x == 0 {
				return off, true
			}
			i = 2*i + 1
			if x > 0 {
				i++
			}
		}
		return 0, false
	}
	if len(v.table) != 0 {
		p := int(binary.LittleEndian.Uint64(id[:8]) % uint64(len(v.table)))
		for n := 0; n <= 96; n++ {
			ix := v.table[p]
			if ix == 0 {
				return 0, false
			}
			off := v.rows[ix-1]
			if [32]byte(v.wire[off:off+32]) == id {
				return off, true
			}
			p++
			if p == len(v.table) {
				p = 0
			}
		}
		// A miss that survived the probe budget uses exact ordered search.
	}
	lo, hi := 0, len(v.rows)
	if len(v.prefix) != 0 {
		lo, hi = int(v.prefix[id[0]]), int(v.prefix[int(id[0])+1])
	}
	for lo < hi {
		i := lo + (hi-lo)/2
		off := v.rows[i]
		n := bytes.Compare(id[:], v.wire[off:off+32])
		if n == 0 {
			return off, true
		}
		if n < 0 {
			hi = i
		} else {
			lo = i + 1
		}
	}
	return 0, false
}

func (v *lr19View) find(id [32]byte) (*repDesc, error) {
	if v.mode == lr19Arena {
		i, ok := slices.BinarySearchFunc(v.keys, id, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
		if !ok {
			return nil, nil
		}
		return &v.descriptors[i], nil
	}
	off, ok := v.wireOffset(id)
	if !ok {
		return nil, nil
	}
	d, _, e := parseRepDesc(v.wire[off+32:])
	return d, e
}

func (v *lr19View) exists(id [32]byte) bool {
	if v.mode == lr19Arena {
		i := sort.Search(len(v.keys), func(i int) bool { return bytes.Compare(v.keys[i][:], id[:]) >= 0 })
		return i < len(v.keys) && v.keys[i] == id
	}
	_, ok := v.wireOffset(id)
	return ok
}
