package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
)

// Only existing healthy canonical object rows are transformed. Layout of
// the original prefix and footer is retained byte-for-byte, not synthesized.
func identityOffset983(payload []byte, strs []string) (int, bool) {
	r := nsReader{b: payload, strs: strs}
	r.skipRef()
	fl := r.take(1)
	r.take(sha256.Size)
	r.uv()
	r.uv()
	if r.err != nil || len(fl) != 1 || fl[0]&(nsFlagUUID|nsFlagETag) != (nsFlagUUID|nsFlagETag) || len(r.b) != 32 {
		return 0, false
	}
	return len(payload) - 32, true
}
func prefix983(b []byte) int64 {
	var x [8]byte
	copy(x[2:], b[:6])
	return int64(binary.BigEndian.Uint64(x[:]))
}

type pageDict983 struct {
	m    map[[16]byte]uint64
	tags [][16]byte
}

func dict983(pages [][]byte, strs []string) pageDict983 {
	freq := map[[16]byte]int{}
	var order [][16]byte
	for _, b := range pages {
		p, e := nsParsePage(b)
		if e != nil {
			panic(e)
		}
		var k, payload []byte
		for at := 0; at < len(p.rows); {
			at, k, payload, e = p.row(at, k)
			if e != nil {
				panic(e)
			}
			if pos, ok := identityOffset983(payload, strs); ok {
				tag := [16]byte(payload[pos+16:])
				if freq[tag] == 0 {
					order = append(order, tag)
				}
				freq[tag]++
			}
		}
	}
	d := pageDict983{m: map[[16]byte]uint64{}}
	for _, tag := range order {
		if freq[tag] > 1 {
			d.m[tag] = uint64(len(d.tags) + 1)
			d.tags = append(d.tags, tag)
		}
	}
	return d
}
func encodePage983(b []byte, strs []string, d *pageDict983) ([]byte, error) {
	p, e := nsParsePage(b)
	if e != nil {
		return nil, e
	}
	n := int(binary.LittleEndian.Uint32(b[len(b)-8:]))
	groupN := (n + nsRestartEvery - 1) / nsRestartEvery
	base := make([]int64, groupN)
	has := make([]bool, groupN)
	mark := make([]byte, (n+7)/8)
	// Store one explicit restart base, then exact per-row wire and original footer.
	wire := binary.AppendUvarint(nil, uint64(n))
	wire = binary.AppendUvarint(wire, uint64(len(p.rows)))
	wire = binary.AppendUvarint(wire, uint64(len(p.restarts)+12))
	start := len(wire)
	wire = append(wire, make([]byte, groupN*6+len(mark))...)
	var key, payload []byte
	for at, row := 0, 0; at < len(p.rows); row++ {
		old := at
		at, key, payload, e = p.row(at, key)
		if e != nil {
			return nil, e
		}
		idx, ok := identityOffset983(payload, strs)
		if !ok {
			wire = append(wire, p.rows[old:at]...)
			continue
		}
		mark[row/8] |= 1 << uint(row%8)
		group := row / nsRestartEvery
		uuid := payload[idx : idx+16]
		v := prefix983(uuid)
		if !has[group] {
			base[group] = v
			has[group] = true
			var x [8]byte
			binary.BigEndian.PutUint64(x[:], uint64(v))
			copy(wire[start+group*6:], x[2:])
		}
		wire = append(wire, p.rows[old:at-32]...)
		wire = binary.AppendVarint(wire, v-base[group])
		wire = append(wire, uuid[6:]...)
		etag := [16]byte(payload[idx+16:])
		if d == nil {
			wire = append(wire, etag[:]...)
		} else {
			q := d.m[etag]
			wire = binary.AppendUvarint(wire, q)
			if q == 0 {
				wire = append(wire, etag[:]...)
			}
		}
	}
	copy(wire[start+groupN*6:], mark)
	wire = append(wire, b[len(p.rows):]...)
	return wire, nil
}
func decodePage983(wire []byte, d *pageDict983, dst []byte) ([]byte, error) {
	takeNum := func(p *[]byte) (int, error) {
		v, n := binary.Uvarint(*p)
		if n <= 0 || v > uint64(nsMaxPage) {
			return 0, fmt.Errorf("reference varint")
		}
		*p = (*p)[n:]
		return int(v), nil
	}
	p := wire
	n, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	rowBytes, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	footer, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	groups := (n + nsRestartEvery - 1) / nsRestartEvery
	nb := groups * 6
	nm := (n + 7) / 8
	if nb+nm+footer > len(p) {
		return nil, io.ErrUnexpectedEOF
	}
	bases, mark := p[:nb], p[nb:nb+nm]
	p = p[nb+nm:]
	out := dst[:0]
	if cap(out) < rowBytes+footer {
		out = make([]byte, 0, rowBytes+footer)
	}
	for row := 0; row < n; row++ {
		hdr := p
		_, a := binary.Uvarint(p)
		if a <= 0 {
			return nil, fmt.Errorf("reference row shared")
		}
		suffix, b := binary.Uvarint(p[a:])
		if b <= 0 {
			return nil, fmt.Errorf("reference row suffix")
		}
		plen, c := binary.Uvarint(p[a+b:])
		if c <= 0 {
			return nil, fmt.Errorf("reference row length")
		}
		length := a + b + c + int(suffix) + int(plen)
		if mark[row/8]&(1<<uint(row%8)) == 0 {
			if length > len(p) {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, p[:length]...)
			p = p[length:]
			continue
		}
		pre := length - 32
		if pre < 0 || pre > len(p) {
			return nil, io.ErrUnexpectedEOF
		}
		out = append(out, hdr[:pre]...)
		p = p[pre:]
		delta, k := binary.Varint(p)
		if k <= 0 || len(p) < k+10 {
			return nil, io.ErrUnexpectedEOF
		}
		p = p[k:]
		var b8 [8]byte
		copy(b8[2:], bases[(row/nsRestartEvery)*6:])
		v := int64(binary.BigEndian.Uint64(b8[:])) + delta
		binary.BigEndian.PutUint64(b8[:], uint64(v))
		out = append(out, b8[2:]...)
		out = append(out, p[:10]...)
		p = p[10:]
		if d == nil {
			if len(p) < 16 {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, p[:16]...)
			p = p[16:]
		} else {
			q, k := binary.Uvarint(p)
			if k <= 0 || q > uint64(len(d.tags)) {
				return nil, fmt.Errorf("reference dictionary index")
			}
			p = p[k:]
			if q == 0 {
				if len(p) < 16 {
					return nil, io.ErrUnexpectedEOF
				}
				out = append(out, p[:16]...)
				p = p[16:]
			} else {
				out = append(out, d.tags[q-1][:]...)
			}
		}
	}
	if len(out) != rowBytes || len(p) != footer {
		return nil, fmt.Errorf("reference extent")
	}
	return append(out, p...), nil
}
