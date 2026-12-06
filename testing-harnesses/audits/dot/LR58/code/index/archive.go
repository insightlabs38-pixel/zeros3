package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"sort"
)

const headerSize = 128
const entrySize = 80

type anchor struct {
	root, source, policy [32]byte
	size                 int
	rootLen              int
}
type item struct {
	lo, hi, r0, r1       uint64
	start, n, at, length int
	sha                  [32]byte
}
type archive struct {
	root              []item
	topology          int
	count             int
	orig, data, nrows uint64
	read              *meter
	ref               anchor
}
type point struct {
	index              int
	start, end, record uint64
}
type meter struct {
	r        io.ReaderAt
	calls, n int
}

func (m *meter) read(at, n int) ([]byte, error) {
	if at < 0 || n < 0 || n > 1<<24 {
		return nil, errIndex
	}
	b := make([]byte, n)
	k, e := m.r.ReadAt(b, int64(at))
	m.calls++
	m.n += k
	if k != n || (e != nil && e != io.EOF) {
		return nil, errIndex
	}
	return b, nil
}

var LE = binary.LittleEndian
var policyID = sha256.Sum256([]byte("DF41:7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187:SST 65536,16MiB,16MiB,262144,16MiB,16MiB,1MiB,16MiB;projection-1"))

func writeItem(b []byte, x item) {
	for i, v := range []uint64{x.lo, x.hi, x.r0, x.r1} {
		LE.PutUint64(b[8*i:], v)
	}
	for i, v := range []int{x.start, x.n, x.at, x.length} {
		LE.PutUint32(b[32+i*4:], uint32(v))
	}
	copy(b[48:], x.sha[:])
}
func readItem(b []byte) item {
	var h [32]byte
	copy(h[:], b[48:80])
	return item{LE.Uint64(b), LE.Uint64(b[8:]), LE.Uint64(b[16:]), LE.Uint64(b[24:]), int(LE.Uint32(b[32:])), int(LE.Uint32(b[36:])), int(LE.Uint32(b[40:])), int(LE.Uint32(b[44:])), h}
}

func buildIndex(a []pair, total uint64, source [32]byte, n, topology, m int) ([]byte, anchor, int, int) {
	if n < 1 || len(a) == 0 || topology != 1 && topology != 2 || m < 0 || m >= len(methods) {
		panic("index geometry")
	}
	var chunks [][]byte
	var items []item
	var pos, records uint64
	var modes int
	for i := 0; i < len(a); i += n {
		e := min(i+n, len(a))
		block := a[i:e]
		x := item{lo: pos, r0: records, start: i, n: e - i}
		for _, v := range block {
			if v.span == 0 || v.span > 1<<24 || v.records > 1<<22 {
				panic("native bounds")
			}
			pos += v.span
			records += v.records
		}
		x.hi, x.r1 = pos, records
		var out []byte
		kind := m
		if m == 5 {
			for j := 0; j < 5; j++ {
				b := encode(block, j)
				if j == 0 || len(b) < len(out) {
					out, kind = b, j
				}
			}
		} else {
			out = encode(block, m)
		}
		modes |= 1 << kind
		out = append([]byte{byte(kind)}, out...)
		x.length = len(out)
		x.sha = sha256.Sum256(out)
		items = append(items, x)
		chunks = append(chunks, out)
	}
	if pos > total {
		panic("native data end exceeds size")
	}
	rootN := len(items)
	if topology == 2 {
		rootN = (len(items) + 15) / 16
	}
	rootBytes := headerSize + rootN*entrySize
	tableBytes := rootBytes
	if topology == 2 {
		tableBytes += len(items) * entrySize
	}
	wire := make([]byte, tableBytes)
	copy(wire, "LR58CIDX")
	wire[8] = byte(topology)
	wire[9] = byte(m)
	wire[10] = 1
	LE.PutUint32(wire[12:], uint32(rootN))
	LE.PutUint32(wire[16:], uint32(len(items)))
	LE.PutUint32(wire[20:], uint32(len(a)))
	LE.PutUint64(wire[24:], total)
	LE.PutUint64(wire[32:], pos)
	LE.PutUint64(wire[40:], records)
	copy(wire[48:80], source[:])
	LE.PutUint64(wire[80:], uint64(tableBytes))
	for i := range items {
		items[i].at = len(wire)
		wire = append(wire, chunks[i]...)
	}
	if topology == 1 {
		for i, v := range items {
			writeItem(wire[headerSize+i*entrySize:], v)
		}
	} else {
		for i := 0; i < rootN; i++ {
			lo, hi := i*16, min((i+1)*16, len(items))
			b := rootBytes + lo*entrySize
			g := items[lo:hi]
			p := wire[b : b+len(g)*entrySize]
			for j, v := range g {
				writeItem(p[j*entrySize:], v)
			}
			x, y := g[0], g[len(g)-1]
			writeItem(wire[headerSize+i*entrySize:], item{x.lo, y.hi, x.r0, y.r1, x.start, y.start + y.n - x.start, b, len(p), sha256.Sum256(p)})
		}
	}
	LE.PutUint64(wire[88:], uint64(len(wire)))
	copy(wire[96:128], policyID[:])
	return wire, anchor{sha256.Sum256(wire[:rootBytes]), source, policyID, len(wire), rootBytes}, tableBytes, modes
}
func openIndex(m *meter, a anchor) (archive, error) {
	b, e := m.read(0, headerSize)
	if e != nil || !bytes.Equal(b[:8], []byte("LR58CIDX")) || b[10] != 1 || b[8] < 1 || b[8] > 2 || b[9] > 5 || !bytes.Equal(b[48:80], a.source[:]) || LE.Uint64(b[88:]) != uint64(a.size) || a.policy != policyID || !bytes.Equal(b[96:128], a.policy[:]) {
		return archive{}, errIndex
	}
	n := int(LE.Uint32(b[12:]))
	g := int(LE.Uint32(b[16:]))
	num := int(LE.Uint32(b[20:]))
	tb := LE.Uint64(b[80:])
	o := archive{topology: int(b[8]), count: num, orig: LE.Uint64(b[24:]), data: LE.Uint64(b[32:]), nrows: LE.Uint64(b[40:]), read: m, ref: a}
	if n == 0 || n > (a.size-headerSize)/entrySize || a.rootLen != n*entrySize+headerSize || g == 0 || g > num || o.data > o.orig || o.data == 0 || o.orig > 1<<40 || o.nrows > 1<<40 {
		return archive{}, errIndex
	}
	if (o.topology == 1 && (n != g || tb != uint64(a.rootLen))) || (o.topology == 2 && (n != (g+15)/16 || tb != uint64(a.rootLen+g*entrySize))) {
		return archive{}, errIndex
	}
	p, e := m.read(headerSize, n*entrySize)
	if e != nil || sha256.Sum256(append(b, p...)) != a.root {
		return archive{}, errIndex
	}
	o.root, e = o.checkDirectory(p, item{0, o.data, 0, o.nrows, 0, num, 0, 0, [32]byte{}}, o.topology == 2, int(tb))
	if e != nil {
		return archive{}, e
	}
	return o, nil
}
func (o archive) checkDirectory(p []byte, expected item, pages bool, minPayload int) ([]item, error) {
	if len(p) < entrySize || len(p)%entrySize != 0 {
		return nil, errIndex
	}
	d := make([]item, len(p)/entrySize)
	lo, r0, k := expected.lo, expected.r0, expected.start
	for i := range d {
		x := readItem(p[i*entrySize:])
		if x.lo != lo || x.hi <= x.lo || x.hi > expected.hi || x.r0 != r0 || x.r1 < x.r0 || x.r1 > expected.r1 || x.start != k || x.n <= 0 || x.n > expected.start+expected.n-k || x.length <= 0 || x.at < o.ref.rootLen || x.at > o.ref.size || x.length > o.ref.size-x.at {
			return nil, errIndex
		}
		if pages {
			if x.length%entrySize != 0 || x.length > 16*entrySize || x.at+x.length > minPayload {
				return nil, errIndex
			}
		} else {
			if x.at < minPayload || x.length > 1<<24 {
				return nil, errIndex
			}
		}
		d[i] = x
		lo, r0, k = x.hi, x.r1, k+x.n
	}
	if lo != expected.hi || r0 != expected.r1 || k != expected.start+expected.n {
		return nil, errIndex
	}
	return d, nil
}
func getItem(d []item, at uint64) (item, error) {
	i := sort.Search(len(d), func(i int) bool { return d[i].hi > at })
	if i >= len(d) || at < d[i].lo {
		return item{}, errIndex
	}
	return d[i], nil
}
func (o archive) locate(m *meter, at uint64) (point, error) {
	if at >= o.orig {
		return point{}, errIndex
	}
	if at >= o.data {
		return point{o.count, o.data, o.orig, o.nrows}, nil
	}
	x, e := getItem(o.root, at)
	if e != nil {
		return point{}, e
	}
	if o.topology == 2 {
		p, e := m.read(x.at, x.length)
		if e != nil || sha256.Sum256(p) != x.sha {
			return point{}, errIndex
		}
		tb := o.root[len(o.root)-1].at + o.root[len(o.root)-1].length
		d, e := o.checkDirectory(p, x, false, tb)
		if e != nil {
			return point{}, e
		}
		x, e = getItem(d, at)
		if e != nil {
			return point{}, e
		}
	}
	p, e := m.read(x.at, x.length)
	if e != nil || sha256.Sum256(p) != x.sha || len(p) == 0 {
		return point{}, errIndex
	}
	a, e := decode(p[1:], x.n, int(p[0]))
	if e != nil {
		return point{}, e
	}
	pos, rec := x.lo, x.r0
	var out point
	ok := false
	for i, v := range a {
		if v.span == 0 || v.span > x.hi-pos || v.records > x.r1-rec {
			return point{}, errIndex
		}
		if !ok && at < pos+v.span {
			out = point{x.start + i, pos, pos + v.span, rec}
			ok = true
		}
		pos += v.span
		rec += v.records
	}
	if !ok || pos != x.hi || rec != x.r1 {
		return point{}, errIndex
	}
	return out, nil
}
