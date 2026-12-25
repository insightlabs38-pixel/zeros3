package main

// Exact owner test helper declarations extracted from zeros3_df140_test.go.
import (
	"encoding/binary"
	"bytes"
	"hash/crc32"
	"path/filepath"
	"fmt"
	"encoding/hex"
	"io"
	"os"
	"math/rand/v2"
	"crypto/sha256"
	"slices"
	"strings"
	"testing"
)

func df140Small(t *testing.T, rows int, stage int64, pending int) {
	t.Helper()
	a, b, c, d := volOverlayRows, volStageBytes, volPendingRows, volCacheBytes
	volOverlayRows, volStageBytes, volPendingRows, volCacheBytes = rows, stage, pending, 64<<10
	t.Cleanup(func() { volOverlayRows, volStageBytes, volPendingRows, volCacheBytes = a, b, c, d })
}

type df140Ref struct {
	v2    int // version 2 nodes read, by form (patches, extents and row nodes are the ones a fixture must reach)
	parts int // blocks mapped to a part of a larger chunk

	t      testing.TB
	s      *Store
	size   int64
	block  int64
	fan    int
	state  map[uint64]byte // 1 zero, 2 data
	sums   map[uint64]df140At
	chunks map[[32]byte]int // the live graph's count: once per distinct node, once per data entry of a distinct node
	seen   map[[32]byte]bool
	commit [32]byte
	parent [32]byte
}

type df140At struct {
	sum    [32]byte
	n, off int
}

func (r *df140Ref) chunk(sum [32]byte, n int) []byte {
	r.t.Helper()
	b, err := r.s.casRead(sum)
	if err != nil || len(b) != n || sha256.Sum256(b) != sum {
		r.t.Fatalf("reference reader: chunk %x: %d bytes, want %d: %v", sum[:6], len(b), n, err)
	}
	return b
}

func df140Read(t testing.TB, s *Store, vol string, gen uint64, chunks map[[32]byte]int, seen map[[32]byte]bool) *df140Ref {
	t.Helper()
	le := binary.LittleEndian
	b, err := os.ReadFile(filepath.Join(s.root, "volumes", vol, fmt.Sprintf("%016x.zvr", gen)))
	if err != nil {
		t.Fatal(err)
	}
	if string(b[:8]) != "ZS3VROOT" || le.Uint16(b[8:]) != 2 && le.Uint16(b[8:]) != 1 || crc32.Checksum(b[:len(b)-4], crc32.MakeTable(crc32.Castagnoli)) != le.Uint32(b[len(b)-4:]) {
		t.Fatal("reference reader: root frame")
	}
	r := &df140Ref{t: t, s: s, block: 1 << b[10], fan: 1 << b[11], state: map[uint64]byte{}, sums: map[uint64]df140At{},
		chunks: chunks, seen: seen, commit: sha256.Sum256(b)}
	if hex.EncodeToString(b[16:32]) != strings.ReplaceAll(vol, "-", "") || le.Uint64(b[32:]) != gen {
		t.Fatal("reference reader: identity")
	}
	r.size = int64(le.Uint64(b[40:]))
	copy(r.parent[:], b[64:96])
	at := 152 // after created, parent and origin
	if n := int(le.Uint32(b[at+32:])); n > 0 {
		r.node([32]byte(b[at:at+32]), n, int(b[at+36]), 0)
	}
	nd, nz := 0, 0
	for _, k := range r.state {
		if k == 2 {
			nd++
		} else {
			nz++
		}
	}
	if at += 37; le.Uint64(b[at:]) != uint64(nd) || le.Uint64(b[at+8:]) != uint64(nz) {
		t.Fatalf("reference reader: counts %d/%d, root says %d/%d", nd, nz, le.Uint64(b[at:]), le.Uint64(b[at+8:]))
	}
	at += 16
	for range le.Uint32(b[at:]) {
		at0 := at + 4
		r.run([32]byte(b[at0:at0+32]), int(le.Uint32(b[at0+32:])), int(le.Uint32(b[at0+37:])))
		at += 41
	}
	return r
}

func (r *df140Ref) note(sum [32]byte) bool {
	if r.seen == nil || r.seen[sum] {
		return false
	}
	r.seen[sum] = true
	r.chunks[sum]++
	return true
}

func (r *df140Ref) set(at, n uint64, kind byte, d df140At) {
	for i := range n {
		delete(r.sums, at+i)
		if kind == 0 {
			delete(r.state, at+i)
			continue
		}
		r.state[at+i] = kind
		if kind == 2 {
			x := d
			x.off += int(i) * int(r.block)
			r.sums[at+i] = x
			if int64(d.n) != r.block {
				r.parts++
			}
		}
	}
}

func (r *df140Ref) list(b []byte, base uint64, count, v1 bool) {
	rd := bytes.NewReader(b[4:])
	at := base
	for range binary.LittleEndian.Uint32(b) {
		gap, _ := binary.ReadUvarint(rd)
		v, err := binary.ReadUvarint(rd)
		if err != nil {
			r.t.Fatal(err)
		}
		at += gap
		d := df140At{n: int(r.block)}
		if v&3 == 3 {
			if v1 {
				r.t.Fatal("reference reader: a chunk part in a version 1 run")
			}
			n, _ := binary.ReadUvarint(rd)
			off, _ := binary.ReadUvarint(rd)
			d.n, d.off = int(n), int(off)
		}
		if v&3 >= 2 {
			io.ReadFull(rd, d.sum[:])
			if count {
				r.chunks[d.sum]++
			}
		}
		r.set(at, v>>2+1, min(byte(v&3), 2), d)
		at += v>>2 + 1
	}
	if rd.Len() != 0 {
		r.t.Fatal("reference reader: row list length")
	}
}

func (r *df140Ref) node(sum [32]byte, n, level int, base uint64) (data, zero uint64) {
	b := r.chunk(sum, n)
	fresh := r.note(sum)
	if int(b[4]) != level || int64(1)<<b[5] != r.block || 1<<b[6] != r.fan {
		r.t.Fatalf("reference reader: node header at level %d", level)
	}
	step := uint64(1)
	for range level {
		step *= uint64(r.fan)
	}
	m := r.fan / 8
	bit := func(b []byte, i int) bool { return b[i/8]&(1<<(i%8)) != 0 }
	u48 := func(b []byte) uint64 {
		var x [8]byte
		copy(x[:6], b)
		return binary.LittleEndian.Uint64(x[:])
	}
	kids := map[int][]byte{} // slot -> entry
	tally := func() (data, zero uint64) {
		for at := base; at < base+step*uint64(r.fan) && len(kids) == 0; at++ {
			switch r.state[at] {
			case 1:
				zero++
			case 2:
				data++
			}
		}
		for slot, e := range kids {
			d, z := r.node([32]byte(e), int(binary.LittleEndian.Uint32(e[32:])), level-1, base+uint64(slot)*step)
			if d != u48(e[36:]) || z != u48(e[42:]) {
				r.t.Fatal("reference reader: child counts")
			}
			data, zero = data+d, zero+z
		}
		return data, zero
	}
	entries := func(have, e []byte) {
		for i := range r.fan {
			if bit(have, i) {
				kids[i], e = e[:48], e[48:]
			}
		}
		if len(e) != 0 {
			r.t.Fatal("reference reader: node length")
		}
	}
	if string(b[:4]) == "ZVN1" {
		if level > 0 {
			entries(b[8:8+m], b[8+m:])
			return tally()
		}
		p := b[8+2*m:]
		for i := range r.fan {
			switch at := base + uint64(i); {
			case bit(b[8:], i):
				r.set(at, 1, 2, df140At{[32]byte(p), int(r.block), 0})
				if fresh {
					r.chunks[[32]byte(p)]++
				}
				p = p[32:]
			case bit(b[8+m:], i):
				r.set(at, 1, 1, df140At{})
			}
		}
		if len(p) != 0 {
			r.t.Fatal("reference reader: node length")
		}
		return tally()
	}
	if string(b[:4]) != "ZVN2" {
		r.t.Fatal("reference reader: node magic")
	}
	r.v2 |= 1 << b[7]
	form, body := b[7], b[8:]
	var full []byte // the base's body
	if form >= 2 {
		x := r.chunk([32]byte(body), int(binary.LittleEndian.Uint32(body[32:])))
		if int(x[4]) != level || !bytes.Equal(x[5:7], b[5:7]) || string(x[:4]) != "ZVN1" && x[7] != form-2 {
			r.t.Fatal("reference reader: base node")
		}
		if fresh {
			r.chunks[[32]byte(body)]++
		}
		full, body = x[8:], body[36:]
		if string(x[:4]) == "ZVN1" && level == 0 {
			p := full[2*m:]
			for i := range r.fan {
				if bit(full, i) {
					r.set(base+uint64(i), 1, 2, df140At{[32]byte(p), int(r.block), 0})
					p = p[32:]
				} else if bit(full[m:], i) {
					r.set(base+uint64(i), 1, 1, df140At{})
				}
			}
			full = nil
		}
	}
	switch form {
	case 0:
		r.list(body, base, fresh, false)
	case 1:
		entries(body[:m], body[m:])
	case 2:
		if full != nil {
			r.list(full, base, false, false)
		}
		r.list(body, base, false, false)
		if fresh { // the edges are the rows of the result: one per run of blocks that go on in one chunk
			for at := base; at < base+step*uint64(r.fan); at++ {
				d, ok := r.sums[at]
				if p, pok := r.sums[at-1]; ok && !(at > base && pok && p.sum == d.sum && p.off+int(r.block) == d.off) {
					r.chunks[d.sum]++
				}
			}
		}
	case 3:
		entries(full[:m], full[m:])
		changed := body[:m]
		for i := range r.fan {
			if bit(changed, i) {
				delete(kids, i)
			}
		}
		entries(body[m:2*m], body[2*m:])
	}
	return tally()
}

func (r *df140Ref) run(sum [32]byte, n, rows int) {
	b := r.chunk(sum, n)
	if string(b[:4]) != "ZVR2" && string(b[:4]) != "ZVR1" || int(binary.LittleEndian.Uint32(b[8:])) != rows {
		r.t.Fatal("reference reader: run header")
	}
	r.list(b[8:], 0, r.note(sum), string(b[:4]) == "ZVR1")
}

func (r *df140Ref) bytes() []byte {
	out := make([]byte, (r.size+r.block-1)/r.block*r.block)
	chunks := map[[32]byte][]byte{}
	for b, d := range r.sums {
		if int64(b)*r.block >= int64(len(out)) {
			r.t.Fatalf("reference reader: block %d past the size", b)
		}
		if chunks[d.sum] == nil {
			chunks[d.sum] = r.chunk(d.sum, d.n)
		}
		copy(out[int64(b)*r.block:], chunks[d.sum][d.off:min(d.off+int(r.block), d.n)]) // a chunk may end inside its last block
	}
	for _, x := range out[r.size:] {
		if x != 0 {
			r.t.Fatal("reference reader: bytes past the size")
		}
	}
	return out[:r.size]
}

type df140Model struct {
	data  []byte
	alloc []byte // per block: 0 hole, 1 zero, 2 data
	bs    int64
}

func (m *df140Model) clone() df140Model {
	return df140Model{slices.Clone(m.data), slices.Clone(m.alloc), m.bs}
}

func (m *df140Model) write(p []byte, off int64) {
	copy(m.data[off:], p)
	for b := off / m.bs; b*m.bs < off+int64(len(p)); b++ {
		m.alloc[b] = 2
	}
}

func (m *df140Model) clear(off, n int64, kind byte) {
	clear(m.data[off : off+n])
	for b := off / m.bs; b*m.bs < off+n; b++ {
		if b*m.bs >= off && min((b+1)*m.bs, int64(len(m.data))) <= off+n {
			m.alloc[b] = kind
		}
	}
}

func (m *df140Model) resize(n int64) {
	k := int((n + m.bs - 1) / m.bs)
	if n < int64(len(m.data)) {
		m.data, m.alloc = m.data[:n:n], m.alloc[:k:k]
		return
	}
	m.data = append(m.data, make([]byte, n-int64(len(m.data)))...)
	m.alloc = append(m.alloc, make([]byte, k-len(m.alloc))...)
}

func df140Check(t testing.TB, s *Store, vol string, gen uint64, m df140Model, rng *rand.Rand) {
	t.Helper()
	rd, err := s.VolumeOpenReader(vol, gen)
	if err != nil {
		t.Fatal(err)
	}
	defer rd.Close()
	if rd.Size() != int64(len(m.data)) {
		t.Fatalf("generation %d: size %d, want %d", gen, rd.Size(), len(m.data))
	}
	got := make([]byte, len(m.data))
	if n, err := rd.ReadAt(got, 0); err != nil || n != len(got) || !bytes.Equal(got, m.data) {
		t.Fatalf("generation %d: full read differs (n=%d err=%v)", gen, n, err)
	}
	for range 12 {
		off := rng.Int64N(int64(len(m.data)))
		p := make([]byte, 1+rng.IntN(3*int(m.bs)))
		n, err := rd.ReadAt(p, off)
		if want := min(len(p), len(m.data)-int(off)); n != want || (n < len(p)) != (err == io.EOF) || !bytes.Equal(p[:n], m.data[off:off+int64(n)]) {
			t.Fatalf("generation %d: read %d+%d differs (n=%d err=%v)", gen, off, len(p), n, err)
		}
	}
	ref := df140Read(t, s, vol, gen, map[[32]byte]int{}, nil)
	if !bytes.Equal(ref.bytes(), m.data) {
		t.Fatalf("generation %d: the reference reader's bytes differ", gen)
	}
	state := make([]byte, len(m.alloc))
	last := int64(-1)
	err = rd.Extents(func(e VolumeExtent) error {
		if e.Off <= last || e.Len <= 0 {
			return fmt.Errorf("extent %+v after %d", e, last)
		}
		last = e.Off + e.Len - 1
		for b := e.Off / m.bs; b < (e.Off+e.Len)/m.bs; b++ {
			state[b] = 2
			if e.Zero {
				state[b] = 1
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for b, k := range m.alloc {
		if k == 2 && volIsZero(m.data[int64(b)*m.bs:min(int64(b+1)*m.bs, int64(len(m.data)))]) {
			k = 1 // written zeros are stored as an explicit zero
			if state[b] == 2 {
				k = 2
			}
		}
		if state[b] != k || ref.state[uint64(b)] != k {
			t.Fatalf("generation %d: block %d is %d, reference %d, want %d", gen, b, state[b], ref.state[uint64(b)], k)
		}
	}
}

func df140Payload(rng *rand.Rand, n int) []byte {
	p := make([]byte, n)
	switch rng.IntN(4) {
	case 0: // zeros
	case 1: // repeated blocks: shared digests
		for i := range p {
			p[i] = byte(i % 251)
		}
	default:
		for i := range p {
			p[i] = byte(rng.Uint32())
		}
	}
	return p
}

func df140Step(t testing.TB, w *VolumeWriter, m *df140Model, rng *rand.Rand, maxSize int64) {
	t.Helper()
	size := int64(len(m.data))
	off := rng.Int64N(size)
	n := min(1+rng.Int64N(6*m.bs), size-off)
	if rng.IntN(3) == 0 { // aligned
		off = off / m.bs * m.bs
		n = min((1+rng.Int64N(8))*m.bs, size-off)
	}
	var err error
	switch k := rng.IntN(20); {
	case k < 13:
		p := df140Payload(rng, int(n))
		_, err = w.WriteAt(p, off)
		m.write(p, off)
	case k < 15:
		n = min(n*8, size-off)
		// A partly covered hole stays a hole; a partly covered block keeps its data.
		err = w.WriteZeroes(off, n)
		m.clear(off, n, 1)
	case k < 17:
		n = min(n*8, size-off)
		err = w.Discard(off, n)
		m.clear(off, n, 0)
	case k < 19:
		size = 1 + rng.Int64N(maxSize)
		err = w.Resize(size)
		m.resize(size)
	default:
		p := make([]byte, n)
		_, err = w.ReadAt(p, off)
		if err == nil && !bytes.Equal(p, m.data[off:off+n]) {
			t.Fatalf("writer read %d+%d differs from the staged state", off, n)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

func df140Exact(t testing.TB, s *Store, vol string, want map[uint64][]byte) {
	t.Helper()
	for g, b := range want {
		if ref := df140Read(t, s, vol, g, map[[32]byte]int{}, nil); !bytes.Equal(ref.bytes(), b) {
			t.Fatalf("generation %d differs", g)
		}
		rd, err := s.VolumeOpenReader(vol, g)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]byte, len(b))
		_, err = rd.ReadAt(got, 0)
		rd.Close()
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("generation %d differs through the reader: %v", g, err)
		}
	}
}

func df140Damage(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	if loc, ok := s.packLookup(sum); ok {
		p := s.packSnap().packs[loc.pack].path
		b, err := os.ReadFile(p)
		mustOK(t, err)
		b[int(loc.off)+int(loc.stored)/2] ^= 0x40
		mustOK(t, os.WriteFile(p, b, 0o644))
		return
	}
	mustOK(t, os.Remove(s.chunkPath(sum)))
}

func df140Files(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	mustOK(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			fi, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			if rel, _ := filepath.Rel(dir, p); strings.HasPrefix(rel, "packs") || strings.HasPrefix(rel, "chunks") || strings.HasPrefix(rel, "volumes") {
				out[rel] = fi.Size()
			}
		}
		return err
	}))
	return out
}

func df140GraphCheck(t *testing.T, s *Store, rr reachabilityResult, pend map[[32]byte]bool) {
	t.Helper()
	chunks, seen := map[[32]byte]int{}, map[[32]byte]bool{}
	vols, err := s.Volumes()
	mustOK(t, err)
	for _, v := range vols {
		gens, err := s.VolumeGenerations(v)
		mustOK(t, err)
		for _, g := range gens {
			df140Read(t, s, v, g, chunks, seen)
		}
	}
	live, _ := df49Sets(rr)
	for sum := range chunks {
		if _, ok := live[sum]; !ok {
			t.Fatalf("chunk %x of a volume is not live", sum[:6])
		}
	}
	for sum := range live {
		if chunks[sum] == 0 && !pend[sum] {
			t.Fatalf("chunk %x is live but nothing names it", sum[:6])
		}
	}
	if g := s.graph; g != nil && pend == nil {
		if len(g.vnodes) != len(seen) {
			t.Fatalf("graph has %d nodes, want %d", len(g.vnodes), len(seen))
		}
		for sum, n := range chunks {
			if cnt, _ := g.chunks.count(sum); int(cnt) != n {
				t.Fatalf("chunk %x counted %d times, want %d", sum[:6], cnt, n)
			}
		}
	}
}
