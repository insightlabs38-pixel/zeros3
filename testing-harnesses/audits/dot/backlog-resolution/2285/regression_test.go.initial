package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"
	"unsafe"
)

type compactRoot2285 struct {
	wire    []byte
	offsets []uint32
}

func scanDesc2285(b []byte) (int, error) {
	size, n, e := repMinUvarint(b)
	if e != nil {
		return 0, e
	}
	pos := n
	nref, n, e := repMinUvarint(b[pos:])
	if e != nil {
		return 0, e
	}
	pos += n
	if size > uint64(repMaxDescSize) || size <= repDirectMax || nref < 2 || nref > repMaxDescRefs || nref > uint64(len(b)-pos)/33 {
		return 0, errRepDescriptor
	}
	var sum uint64
	for range nref {
		if len(b)-pos < 33 {
			return 0, errRepDescriptor
		}
		pos += 32
		v, n, e := repMinUvarint(b[pos:])
		if e != nil || v == 0 || v > repDirectMax {
			return 0, errRepDescriptor
		}
		pos += n
		sum += v
	}
	if size != sum {
		return 0, errRepDescriptor
	}
	return pos, nil
}
func compactOpen2285(b []byte) (*compactRoot2285, error) {
	if len(b) < 9 || len(b) > repMaxRootSize {
		return nil, errRepDescriptor
	}
	body := b[:len(b)-4]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) || string(body[:4]) != repRootMagic || body[4] != repRootVersion {
		return nil, errRepDescriptor
	}
	pos := 5
	u, n, e := repMinUvarint(body[pos:])
	if e != nil {
		return nil, e
	}
	pos += n
	if u == 0 || u > repMaxUUIDLen || uint64(len(body)-pos) < u+32 {
		return nil, errRepDescriptor
	}
	pos += int(u) + 32
	size, n, e := repMinUvarint(body[pos:])
	if e != nil || size > 1<<62 {
		return nil, errRepDescriptor
	}
	pos += n
	if len(body)-pos < 32 {
		return nil, errRepDescriptor
	}
	pos += 32
	nd, n, e := repMinUvarint(body[pos:])
	if e != nil {
		return nil, e
	}
	pos += n
	if nd > uint64(len(body)-pos)/36 {
		return nil, errRepDescriptor
	}
	out := &compactRoot2285{}
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {
		if len(body)-pos < 32 {
			return nil, errRepDescriptor
		}
		id := [32]byte(body[pos : pos+32])
		if i > 0 && bytes.Compare(id[:], prev[:]) <= 0 {
			return nil, errRepDescriptor
		}
		prev = id
		out.offsets = append(out.offsets, uint32(pos))
		pos += 32
		n, e := scanDesc2285(body[pos:])
		if e != nil {
			return nil, e
		}
		pos += n
	}
	if pos != len(body) {
		return nil, errRepDescriptor
	}
	out.wire = bytes.Clone(b)
	return out, nil
}

type restart2285 struct {
	pos uint32
	at  int64
}
type sparseRoot2285 struct {
	*compactRoot2285
	starts []uint32
	rst    []restart2285
}

func sparseOpen2285(b []byte, step uint64) (*sparseRoot2285, error) {
	c, e := compactOpen2285(b)
	if e != nil {
		return nil, e
	}
	x := &sparseRoot2285{compactRoot2285: c}
	for _, o := range c.offsets {
		pos := int(o) + 32
		_, n, e := repMinUvarint(c.wire[pos:])
		if e != nil {
			return nil, e
		}
		pos += n
		count, n, e := repMinUvarint(c.wire[pos:])
		if e != nil {
			return nil, e
		}
		pos += n
		x.starts = append(x.starts, uint32(len(x.rst)))
		var at int64
		for i := uint64(0); i < count; i++ {
			if i%step == 0 {
				x.rst = append(x.rst, restart2285{uint32(pos), at})
			}
			pos += 32
			l, n, e := repMinUvarint(c.wire[pos:])
			if e != nil {
				return nil, e
			}
			pos += n
			at += int64(l)
		}
	}
	x.starts = append(x.starts, uint32(len(x.rst)))
	return x, nil
}
func stockSelect2285(d *repDesc, at int64) (repChunkRef, int64) {
	o := d.offsets()
	i := sort.Search(len(d.Refs), func(i int) bool { return o[i+1] > at })
	return d.Refs[i], at - o[i]
}
func (x *sparseRoot2285) pick(id [32]byte, at int64) (repChunkRef, int64, error) {
	i := sort.Search(len(x.offsets), func(i int) bool { o := x.offsets[i]; return bytes.Compare(x.wire[o:o+32], id[:]) >= 0 })
	if i == len(x.offsets) || !bytes.Equal(x.wire[x.offsets[i]:x.offsets[i]+32], id[:]) {
		return repChunkRef{}, 0, errRepDescriptor
	}
	o := int(x.offsets[i]) + 32
	size, _, e := repMinUvarint(x.wire[o:])
	if e != nil || at < 0 || uint64(at) >= size {
		return repChunkRef{}, 0, errRepDescriptor
	}
	r := x.rst[x.starts[i]:x.starts[i+1]]
	j := sort.Search(len(r), func(j int) bool { return r[j].at > at }) - 1
	pos, off := int(r[j].pos), r[j].at
	for {
		sum := [32]byte(x.wire[pos : pos+32])
		pos += 32
		len, n, e := repMinUvarint(x.wire[pos:])
		if e != nil {
			return repChunkRef{}, 0, e
		}
		pos += n
		if at < off+int64(len) {
			return repChunkRef{SHA: sum, Len: uint32(len)}, at - off, nil
		}
		off += int64(len)
	}
}
func (c *compactRoot2285) pick(id [32]byte, at int64) (repChunkRef, int64, error) {
	i := sort.Search(len(c.offsets), func(i int) bool { o := c.offsets[i]; return bytes.Compare(c.wire[o:o+32], id[:]) >= 0 })
	if i == len(c.offsets) || !bytes.Equal(c.wire[c.offsets[i]:c.offsets[i]+32], id[:]) {
		return repChunkRef{}, 0, errRepDescriptor
	}
	d, _, e := parseRepDesc(c.wire[c.offsets[i]+32:])
	if e != nil {
		return repChunkRef{}, 0, e
	}
	r, o := stockSelect2285(d, at)
	return r, o, nil
}

func TestBacklogSparseLongDescriptors2285(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	hold := s.maintRun.hold()
	defer hold()
	done := s.beginOp()
	defer done()
	b := s.newRepBuilder(512<<20, nil, nil)
	defer b.close()
	var ids [][32]byte
	var data [][]byte
	for i := 0; i < 96; i++ {
		size := 384 << 10
		if i >= 80 {
			size = 8 << 20
		}
		off := i * 337111 % (len(raw) - size)
		p := raw[off : off+size]
		id, e := b.putBlob(p)
		must(e)
		if b.descs[id] == nil {
			t.Fatal("native virtual descriptor")
		}
		ids = append(ids, id)
		data = append(data, p)
	}
	must(b.flush())
	src := s.newRepSource(b.descs, nil)
	defer src.close()
	root := &repRoot{ManifestUUID: newUUIDv7(), ObjSHA: ids[0], ObjSize: int64(len(data[0])), Rep: ids[0], Descs: b.descs}
	frame, e := root.marshal()
	must(e)
	eager, e := unmarshalRepRoot(frame)
	must(e)
	var lower int
	longMax := 0
	for _, d := range eager.Descs {
		lower += int(unsafe.Sizeof(*d)) + cap(d.Refs)*int(unsafe.Sizeof(repChunkRef{})) + cap(d.offs)*8
		longMax = max(longMax, len(d.Refs))
	}
	if longMax < 60 {
		t.Fatal("actual long descriptors insufficient", longMax)
	}
	t.Logf("actual root descriptors=%d maxrefs=%d wire=%d eager payload lower=%d", len(eager.Descs), longMax, len(frame), lower)
	type query struct {
		id  [32]byte
		at  int64
		idx int
	}
	rng := rand.New(rand.NewPCG(227, 2285))
	for _, profile := range []string{"small", "long", "alternating", "repeated"} {
		var qs []query
		for i := 0; i < 2048; i++ {
			j := 0
			switch profile {
			case "small":
				j = rng.IntN(80)
			case "long":
				j = 80 + rng.IntN(16)
			case "alternating":
				if i%2 == 0 {
					j = rng.IntN(80)
				} else {
					j = 80 + rng.IntN(16)
				}
			case "repeated":
				j = 80
			}
			at := int64(rng.IntN(len(data[j])))
			qs = append(qs, query{ids[j], at, j})
		}
		// Actual independent full read samples and exact selected native CAS byte.
		for i, q := range qs {
			if i%97 == 0 {
				want, off := stockSelect2285(eager.Descs[q.id], q.at)
				p, e := s.casRead(want.SHA)
				must(e)
				if p[off] != data[q.idx][q.at] {
					t.Fatal("native chunk exact")
				}
				buf := make([]byte, min(4096, len(data[q.idx])-int(q.at)))
				n, e := src.ReadAt(q.id, buf, q.at)
				must(e)
				if n != len(buf) || !bytes.Equal(buf, data[q.idx][q.at:q.at+int64(n)]) {
					t.Fatal("native range exact")
				}
			}
		}
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 4; j++ {
				arm := (rep + j) % 4
				var pick func([32]byte, int64) (repChunkRef, int64, error)
				charge := lower
				runtime.GC()
				var m0, m1, m2 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				switch arm {
				case 0:
					rr, e := unmarshalRepRoot(frame)
					must(e)
					pick = func(id [32]byte, at int64) (repChunkRef, int64, error) {
						r, o := stockSelect2285(rr.Descs[id], at)
						return r, o, nil
					}
				case 1:
					rr, e := compactOpen2285(frame)
					must(e)
					charge = cap(rr.wire) + cap(rr.offsets)*4
					pick = rr.pick
				default:
					step := uint64(8)
					if arm == 3 {
						step = 16
					}
					rr, e := sparseOpen2285(frame, step)
					must(e)
					charge = cap(rr.wire) + cap(rr.offsets)*4 + cap(rr.starts)*4 + cap(rr.rst)*int(unsafe.Sizeof(restart2285{}))
					pick = rr.pick
				}
				open := time.Since(start)
				runtime.ReadMemStats(&m1)
				start = time.Now()
				for _, q := range qs {
					r, o, e := pick(q.id, q.at)
					must(e)
					want, wo := stockSelect2285(eager.Descs[q.id], q.at)
					if r != want || o != wo {
						t.Fatal("full ref/offset identity", q, r, o, want, wo)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m2)
				t.Logf("profile=%s arm=%d rep=%d charge/lower=%d open=%s open_alloc=%d select=%s select_alloc=%d", profile, arm, rep, charge, open, m1.TotalAlloc-m0.TotalAlloc, elapsed, m2.TotalAlloc-m1.TotalAlloc)
			}
		}
	}
	// Whole source SHA and complete native proof already retained; root CRC
	// failure must be refused by every compact path.
	bad := bytes.Clone(frame)
	bad[len(bad)/2] ^= 1
	if _, e = compactOpen2285(bad); e == nil {
		t.Fatal("corrupt root accepted")
	}
	if _, e = sparseOpen2285(bad, 8); e == nil {
		t.Fatal("corrupt sparse root accepted")
	}
	if sha256.Sum256(data[0]) != ids[0] {
		t.Fatal("real source identity")
	}
}
