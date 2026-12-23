package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df140Small shrinks the writer's bounds so that small volumes reach every path: runs, folds, uncommitted flushes.
func df140Small(t *testing.T, rows int, stage int64, pending int) {
	t.Helper()
	a, b, c, d := volOverlayRows, volStageBytes, volPendingRows, volCacheBytes
	volOverlayRows, volStageBytes, volPendingRows, volCacheBytes = rows, stage, pending, 64<<10
	t.Cleanup(func() { volOverlayRows, volStageBytes, volPendingRows, volCacheBytes = a, b, c, d })
}

// df140Ref is an independent exact reader of the documented formats. It shares no decoding code with the engine:
// it reads the root file and fetches every chunk by digest, checking each digest itself.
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

// df140At is where a data block's bytes are.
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

// set maps blocks [at, at+n) to a state; a hole removes them.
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

// list applies a row list that ends b. count: its data rows are edges of the node or run it is in.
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

// df140Model is the byte oracle: a flat image and the allocation state of every block.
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

// df140Check compares one generation with the oracle through the engine's reader, its extents and the reference.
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

// df140Step applies one random operation to the writer and the oracle.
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

func TestDF140VolumeDifferential(t *testing.T) {
	for i, c := range []struct {
		geo     VolumeGeometry
		rows    int
		stage   int64
		pending int
	}{
		{VolumeGeometry{4096, 16}, 0, 32 << 20, 1 << 16},
		{VolumeGeometry{4096, 16}, 24, 64 << 10, 12},
		{VolumeGeometry{4096, 16}, 4096, 48 << 10, 6},
		{VolumeGeometry{16384, 32}, 40, 256 << 10, 1 << 16},
		{VolumeGeometry{}, 4096, 32 << 20, 1 << 16},
		{VolumeGeometry{4096, 16}, 30, 64 << 10, 20}, // loose chunks: a store without segments
	} {
		t.Run(fmt.Sprintf("%d-%d-%d", c.geo.Block, c.geo.Fanout, c.rows), func(t *testing.T) {
			if i == 5 {
				smallObjectSegments = false
				defer func() { smallObjectSegments = true }()
			}
			df140Small(t, c.rows, c.stage, c.pending)
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			rng := rand.New(rand.NewPCG(140, uint64(i)))
			bs := int64(cmp.Or(c.geo.Block, volDefaultBlock))
			maxSize := bs * 700
			size := maxSize/2 + 77
			r, err := s.VolumeCreate(size, c.geo)
			mustOK(t, err)
			m := df140Model{make([]byte, size), make([]byte, (size+bs-1)/bs), bs}
			want := map[uint64]df140Model{1: m.clone()}
			w, err := s.VolumeOpenWriter(r.Volume, 1)
			mustOK(t, err)
			folds, runs := 0, 0
			for range 60 {
				for range rng.IntN(12) + 1 {
					df140Step(t, w, &m, rng, maxSize)
				}
				h, err := w.Commit()
				mustOK(t, err)
				want[h.Gen] = m.clone()
				if st := w.LastCommit(); st.Folded {
					folds++
				} else if h.Rows > 0 {
					runs++
				}
				if h.Rows > 2*c.rows || // merging runs can split rows
					len(h.runs) > volMaxRuns {
					t.Fatalf("overlay of %d rows in %d runs", h.Rows, len(h.runs))
				}
				df140Check(t, s, r.Volume, h.Gen, m, rng)
				if rng.IntN(6) == 0 { // staged changes that are never committed leave no trace
					side := m.clone()
					for range 4 {
						df140Step(t, w, &side, rng, maxSize)
					}
					mustOK(t, w.Close())
					if rng.IntN(2) == 0 {
						mustOK(t, s.Close())
						s, err = OpenStore(dir)
						mustOK(t, err)
					}
					w, err = s.VolumeOpenWriter(r.Volume, h.Gen)
					mustOK(t, err)
				}
			}
			if folds == 0 || c.rows > 0 && runs == 0 {
				t.Fatalf("%d folds, %d overlay commits: the fixture misses a path", folds, runs)
			}
			mustOK(t, w.Close())
			mustOK(t, s.Close())
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			s, err = OpenStore(dir)
			mustOK(t, err)
			defer s.Close()
			var parent [32]byte
			for _, g := range slices.Sorted(maps.Keys(want)) {
				df140Check(t, s, r.Volume, g, want[g], rng)
				ref := df140Read(t, s, r.Volume, g, map[[32]byte]int{}, nil)
				if ref.parent != parent {
					t.Fatalf("generation %d does not name its parent's commitment", g)
				}
				parent = ref.commit
			}
			if res, err := s.Verify(true); err != nil || !res.OK() || res.VolumeRootCount != len(want) {
				t.Fatalf("verify: %v %+v", err, res)
			}
			sum, _, err := s.VolumeDigest(r.Volume, 0)
			if err != nil || sum != sha256.Sum256(m.data) {
				t.Fatalf("digest: %v", err)
			}
		})
	}
}

// TestDF140TreeCanonical: whatever the history, folding everything gives the one tree of the content's rows, and
// huge zero and hole ranges cost a few nodes.
func TestDF140TreeCanonical(t *testing.T) {
	df140Small(t, 0, 32<<20, 1<<16) // eager: every commit folds
	defer func(d, x int) { volPatchDiv, volExtentBytes = d, x }(volPatchDiv, volExtentBytes)
	volPatchDiv, volExtentBytes = 0, 0 // patches and extents depend on the history
	s := newTestStore(t)
	rng := rand.New(rand.NewPCG(140, 40))
	const size = int64(40) << 40
	build := func(shuffle bool) *VolumeRoot {
		w, err := s.volumeCreateWriter(size, VolumeGeometry{4096, 64})
		mustOK(t, err)
		defer w.Close()
		at := []int64{0, 4096 * 63, 4096 * 64, 1 << 30, 5<<40 + 8192, size - 4096}
		if shuffle {
			mustOK(t, w.WriteZeroes(1<<35, 1<<41))
			_, err := w.WriteAt(bytes.Repeat([]byte{9}, 1<<20), 3<<40)
			mustOK(t, err)
			_, err = w.Commit()
			mustOK(t, err)
			mustOK(t, w.Resize(1<<30))
			_, err = w.Commit()
			mustOK(t, err)
			mustOK(t, w.Resize(size))
			rng.Shuffle(len(at), func(i, j int) { at[i], at[j] = at[j], at[i] })
		}
		for i, off := range at {
			_, err := w.WriteAt(bytes.Repeat([]byte{byte(off>>12) | 1}, 4096), off)
			mustOK(t, err)
			if shuffle && i%2 == 0 {
				_, err = w.Commit()
				mustOK(t, err)
			}
		}
		r, err := w.Commit()
		mustOK(t, err)
		return r
	}
	a, b := build(false), build(true)
	if a.tree != b.tree || a.Data != 6 || b.Data != 6 || b.Zero != 0 {
		t.Fatalf("trees differ: %+v / %+v", a, b)
	}
	w, err := s.VolumeOpenWriter(b.Volume, 0)
	mustOK(t, err)
	defer w.Close()
	mustOK(t, w.WriteZeroes(0, size))
	r, err := w.Commit()
	mustOK(t, err)
	if st := w.LastCommit(); r.Zero != uint64(size/4096) || r.Data != 0 || st.NodesNew > 16 {
		t.Fatalf("zeroing 40 TiB: %+v, %+v", r, st)
	}
	mustOK(t, w.Discard(0, size))
	if r, err = w.Commit(); err != nil || r.tree.n != 0 || r.Zero+r.Data != 0 {
		t.Fatalf("discarding everything: %+v %v", r, err)
	}
}

// TestDF140RunFitsAChunk: an overlay run that would not fit in one chunk is folded, whatever the row bound says.
func TestDF140RunFitsAChunk(t *testing.T) {
	df140Small(t, 1<<20, 32<<20, 1<<16)
	s := newTestStore(t)
	const blocks = 1 << 20
	w, err := s.volumeCreateWriter(blocks*4096, VolumeGeometry{})
	mustOK(t, err)
	defer w.Close()
	mustOK(t, w.WriteZeroes(0, blocks*4096)) // every written block splits a row
	_, err = w.Commit()
	mustOK(t, err)
	want := map[int64][]byte{}
	folds := 0
	for c := range 6 {
		for i := range int64(2000) {
			b := make([]byte, 4096)
			binary.LittleEndian.PutUint64(b, uint64(c)<<32|uint64(i)|1<<63)
			off := (i*511 + int64(c)*37) * 4096
			_, err := w.WriteAt(b, off)
			mustOK(t, err)
			want[off] = b
		}
		r, err := w.Commit()
		mustOK(t, err)
		if w.LastCommit().Folded {
			folds++
		}
		for _, ref := range r.runs {
			if ref.n > cdcMaxChunkSize {
				t.Fatalf("a run of %d bytes", ref.n)
			}
		}
	}
	if folds == 0 || folds == 6 {
		t.Fatalf("%d of 6 commits folded", folds)
	}
	rd, err := s.VolumeOpenReader(w.vol, 0)
	mustOK(t, err)
	defer rd.Close()
	b := make([]byte, 4096)
	for off, x := range want {
		if _, err := rd.ReadAt(b, off); err != nil || !bytes.Equal(b, x) {
			t.Fatalf("offset %d: %v", off, err)
		}
	}
}

func TestDF140ShrinkExpandReadsZeros(t *testing.T) {
	for _, rows := range []int{0, 4096} {
		df140Small(t, rows, 32<<20, 1<<16)
		s := newTestStore(t)
		r, err := s.VolumeCreate(1<<20, VolumeGeometry{4096, 16})
		mustOK(t, err)
		w, err := s.VolumeOpenWriter(r.Volume, 0)
		mustOK(t, err)
		defer w.Close()
		full := bytes.Repeat([]byte{0xee}, 1<<20)
		_, err = w.WriteAt(full, 0)
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
		read := func(n int) []byte {
			t.Helper()
			rd, err := s.VolumeOpenReader(r.Volume, 0)
			mustOK(t, err)
			defer rd.Close()
			b := make([]byte, n)
			if k, err := rd.ReadAt(b, 0); k != n || err != nil {
				t.Fatalf("read %d of %d: %v", k, n, err)
			}
			return b
		}
		want := make([]byte, 1<<20)
		copy(want, full[:300_001])
		// Shrink and expand in one commit, then in separate commits, then twice before a commit.
		for _, commits := range [][]bool{{false, true}, {true, true}} {
			mustOK(t, w.Resize(300_001))
			if commits[0] {
				_, err = w.Commit()
				mustOK(t, err)
			}
			mustOK(t, w.Resize(1<<20))
			_, err = w.Commit()
			mustOK(t, err)
			if !bytes.Equal(read(1<<20), want) {
				t.Fatal("old bytes came back")
			}
		}
		_, err = w.WriteAt(full[:8192], 700_000)
		mustOK(t, err)
		mustOK(t, w.Resize(100))
		mustOK(t, w.Resize(1<<20))
		mustOK(t, w.Resize(50))
		mustOK(t, w.Resize(1<<20))
		_, err = w.Commit()
		mustOK(t, err)
		clear(want[50:])
		if !bytes.Equal(read(1<<20), want) {
			t.Fatal("old bytes came back")
		}
	}
}

func TestDF140VolumeLifetimeRules(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	v := r.Volume
	w, err := s.VolumeOpenWriter(v, 1)
	mustOK(t, err)
	if _, err := s.VolumeOpenWriter(v, 0); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("second writer: %v", err)
	}
	for i := range 3 {
		_, err := w.WriteAt([]byte{byte(i + 1)}, 5000)
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
	}
	if h, err := w.Commit(); err != nil || h.Gen != 4 {
		t.Fatalf("an empty commit made generation %d (%v)", h.Gen, err)
	}
	rd, err := s.VolumeOpenReader(v, 2)
	mustOK(t, err)
	for _, c := range []struct {
		what string
		err  error
		want error
	}{
		{"head", s.VolumeDeleteGeneration(v, 4), errVolumeBusy},
		{"open reader", s.VolumeDeleteGeneration(v, 2), errVolumeBusy},
		{"volume with a writer", s.VolumeDelete(v), errVolumeBusy},
		{"missing", s.VolumeDeleteGeneration(v, 9), errNoSuchVolume},
		{"bad name", s.VolumeDelete("../x"), errNoSuchVolume},
	} {
		if !errors.Is(c.err, c.want) {
			t.Fatalf("delete %s: %v", c.what, c.err)
		}
	}
	if n, err := s.VolumeRetain(v, 1); err != nil || n != 2 {
		t.Fatalf("retain deleted %d: %v", n, err)
	}
	b := make([]byte, 1)
	if _, err := rd.ReadAt(b, 5000); err != nil || b[0] != 1 {
		t.Fatalf("the pinned generation changed: %v %v", b, err)
	}
	f, err := s.VolumeFork(v, 2)
	mustOK(t, err)
	mustOK(t, rd.Close())
	mustOK(t, s.VolumeDeleteGeneration(v, 2))
	if f.OriginVol != v || f.OriginGen != 2 || f.Gen != 1 || f.Volume == v {
		t.Fatalf("fork: %+v", f)
	}
	if _, err := w.WriteAt(b, 1<<20); !errors.Is(err, errVolumeRange) {
		t.Fatalf("write past the end: %v", err)
	}
	mustOK(t, w.Close())
	if _, err := w.Commit(); !errors.Is(err, errVolumeClosed) {
		t.Fatalf("commit after close: %v", err)
	}
	if _, err := s.VolumeOpenWriter(v, 3); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("stale expected generation: %v", err)
	}
	mustOK(t, s.VolumeDelete(v))
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = OpenStoreT(t, dir)
	fr, err := s.VolumeOpenReader(f.Volume, 0)
	mustOK(t, err)
	defer fr.Close()
	if _, err := fr.ReadAt(b, 5000); err != nil || b[0] != 1 {
		t.Fatalf("the fork lost its content: %v %v", b, err)
	}
	if vols, err := s.Volumes(); err != nil || !slices.Equal(vols, []string{f.Volume}) {
		t.Fatalf("volumes: %v %v", vols, err)
	}
	// Nothing about volumes shows in the namespace.
	s.mu.Lock()
	n := len(s.buckets)
	s.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d buckets", n)
	}
	for _, g := range []VolumeGeometry{{2048, 128}, {4096, 100}, {512 << 10, 128}, {4096, 2048}} {
		if _, err := s.VolumeCreate(1<<20, g); err == nil {
			t.Fatalf("geometry %+v accepted", g)
		}
	}
}

func TestDF140VolumeCrashCuts(t *testing.T) {
	df140Small(t, 64, 128<<10, 1<<16)
	for _, point := range []string{hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		for _, skip := range []int{0, 1} { // the first or a later occurrence (an uncommitted flush, the commit)
			t.Run(fmt.Sprintf("%s-%d", point, skip), func(t *testing.T) {
				dir := t.TempDir()
				s, err := OpenStore(dir)
				mustOK(t, err)
				r, err := s.VolumeCreate(2<<20, VolumeGeometry{4096, 16})
				mustOK(t, err)
				w, err := s.VolumeOpenWriter(r.Volume, 0)
				mustOK(t, err)
				old := make([]byte, 2<<20)
				a := bytes.Repeat([]byte("A"), 300000)
				copy(old[5000:], a)
				_, err = w.WriteAt(a, 5000)
				mustOK(t, err)
				g2, err := w.Commit()
				mustOK(t, err)
				b := bytes.Repeat([]byte("B"), 200000)
				neu := slices.Clone(old)
				copy(neu[1<<20:], b)
				crashed, n := false, 0
				func() {
					defer func() { testHook = nil; crashed = recover() != nil }()
					testHook = func(p string) {
						if p == point {
							if n++; n > skip {
								panic("crash")
							}
						}
					}
					w.WriteAt(b, 1<<20)
					w.Commit()
				}()
				if !crashed && (skip == 0 || point == hookVolumeBlocksStored) {
					t.Fatal("the cut was not reached")
				}
				s.Close()
				_, err = gcCollect(dir, true)
				mustOK(t, err)
				s = OpenStoreT(t, dir)
				h, err := s.VolumeRootAt(r.Volume, 0)
				mustOK(t, err)
				got := make([]byte, 2<<20)
				rd, err := s.VolumeOpenReader(r.Volume, 0)
				mustOK(t, err)
				_, err = rd.ReadAt(got, 0)
				mustOK(t, err)
				rd.Close()
				isNew := !crashed || point == hookVolumeRootRenamed
				if want := map[bool][]byte{false: old, true: neu}[isNew]; !bytes.Equal(got, want) || (h.Gen == g2.Gen) == isNew {
					t.Fatalf("after the cut the head is generation %d (new=%v)", h.Gen, isNew)
				}
				if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
					t.Fatalf("verify: %v %+v", err, res)
				}
				w, err = s.VolumeOpenWriter(r.Volume, 0)
				mustOK(t, err)
				defer w.Close()
				_, err = w.WriteAt([]byte("again"), 9)
				mustOK(t, err)
				_, err = w.Commit()
				mustOK(t, err)
			})
		}
	}
	// A crash while a volume is deleted leaves its head.
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	_, err = w.WriteAt([]byte("x"), 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	func() {
		defer func() { testHook = nil; recover() }()
		testHook = func(p string) {
			if p == hookVolumeDelete {
				panic("crash")
			}
		}
		s.VolumeDelete(r.Volume)
	}()
	s.Close()
	s = OpenStoreT(t, dir)
	if h, err := s.VolumeRootAt(r.Volume, 0); err != nil || h.Gen != 2 {
		t.Fatalf("head after an interrupted delete: %+v %v", h, err)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// df140Fixture is a closed store with one volume of several generations and one object.
func df140Fixture(t *testing.T, seed uint64) (dir, vol string, want map[uint64][]byte) {
	t.Helper()
	dir = t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(140, seed))
	r, err := s.VolumeCreate(6<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	defer w.Close()
	want = map[uint64][]byte{1: make([]byte, 6<<20)}
	cur := make([]byte, 6<<20)
	for range 5 {
		for range 25 {
			p := make([]byte, 1+rng.IntN(20000))
			for i := range p {
				p[i] = byte(rng.Uint32())
			}
			off := rng.Int64N(int64(len(cur) - len(p)))
			_, err := w.WriteAt(p, off)
			mustOK(t, err)
			copy(cur[off:], p)
		}
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = slices.Clone(cur)
	}
	_, err = s.PutObject("b", "o", cur[:100000], "", nil)
	mustOK(t, err)
	return dir, r.Volume, want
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

// df140Drop removes every stored copy of sum by rewriting the store without it: the chunk's pack record is
// damaged in place, or its loose file is removed.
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

func TestDF140DamageFailsClosed(t *testing.T) {
	for _, what := range []string{"root bit", "root truncated", "root renamed", "stray file", "node", "run", "block"} {
		t.Run(what, func(t *testing.T) {
			dir, vol, want := df140Fixture(t, 7)
			s, err := OpenStore(dir)
			mustOK(t, err)
			head := uint64(len(want))
			r, err := s.VolumeRootAt(vol, 0)
			mustOK(t, err)
			path := s.volPath(vol, 3)
			b, err := os.ReadFile(path)
			mustOK(t, err)
			switch what {
			case "root bit":
				b[70] ^= 1
				mustOK(t, os.WriteFile(path, b, 0o644))
			case "root truncated":
				mustOK(t, os.WriteFile(path, b[:len(b)-9], 0o644))
			case "root renamed": // a valid root under another generation's name
				mustOK(t, os.WriteFile(s.volPath(vol, 2), b, 0o644))
			case "stray file":
				mustOK(t, os.WriteFile(filepath.Join(s.volDir(vol), "note.txt"), nil, 0o644))
			case "node":
				df140Damage(t, s, r.tree.sum)
			case "run":
				if len(r.runs) == 0 {
					t.Fatal("the fixture's head has no run")
				}
				df140Damage(t, s, r.runs[0].sum)
			case "block":
				ref := df140Read(t, s, vol, head, map[[32]byte]int{}, nil)
				for _, d := range ref.sums {
					df140Damage(t, s, d.sum)
					break
				}
			}
			mustOK(t, s.Close())
			s, err = OpenStore(dir)
			mustOK(t, err)
			res, err := s.Verify(true)
			if err != nil || res.OK() {
				t.Fatalf("deep verify passed: %v", err)
			}
			if what == "node" || what == "run" || what == "block" {
				rd, err := s.VolumeOpenReader(vol, head)
				if err == nil {
					_, err = rd.ReadAt(make([]byte, 6<<20), 0)
					rd.Close()
				}
				if err == nil {
					t.Fatal("damaged content was read")
				}
			}
			s.sealSegments() // as gc does before it decides
			mustOK(t, s.Close())
			before := df140Files(t, dir)
			if what != "block" { // an unread block names nothing, so only the block itself is damage
				if _, err := gcCollect(dir, true); err == nil {
					t.Fatal("gc ran over an unreadable root")
				}
				if !maps.Equal(before, df140Files(t, dir)) {
					t.Fatal("a refused gc changed the store")
				}
			}
			if _, err := s.VolumeRootAt(vol, 3); (err != nil) != (what == "root bit" || what == "root truncated") {
				t.Fatalf("root 3: %v", err)
			}
		})
	}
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

func TestDF140FeatureFence(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	if slices.Contains(s.formatSnapshot().Features, volumeFeature) {
		t.Fatal("a store without volumes carries the feature")
	}
	_, err = s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	mustOK(t, s.Close())
	var f storeFormat
	b, err := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	mustOK(t, err)
	mustOK(t, json.Unmarshal(b, &f))
	if !slices.Contains(f.Features, volumeFeature) {
		t.Fatalf("features %v", f.Features)
	}
	// The incumbent engine (before this feature) must refuse the store. DF140_OLD_ENGINE names such a binary.
	if old := os.Getenv("DF140_OLD_ENGINE"); old != "" {
		if out, err := exec.Command(old, "verify", "-store", dir).CombinedOutput(); err == nil || !strings.Contains(string(out), volumeFeature) {
			t.Fatalf("the old engine did not refuse: %v\n%s", err, out)
		}
	}
	if err := copyLegacyStore(dir, filepath.Join(t.TempDir(), "legacy")); err == nil {
		t.Fatal("a legacy copy dropped the volume")
	}
	s, err = OpenStoreShared(dir)
	mustOK(t, err)
	defer s.Close()
	if _, err := s.VolumeCreate(1<<20, VolumeGeometry{}); err == nil {
		t.Fatal("a read-only store created a volume")
	}
}

func TestDF140ImportExport(t *testing.T) {
	df140Small(t, 4096, 1<<20, 300)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	const size = 9<<20 + 1234
	raw := filepath.Join(t.TempDir(), "in.raw")
	f, err := os.Create(raw)
	mustOK(t, err)
	mustOK(t, f.Truncate(size))
	rng := rand.New(rand.NewPCG(140, 3))
	for range 30 {
		_, err := f.WriteAt(df140Payload(rng, 1+rng.IntN(200000)), rng.Int64N(size-200000))
		mustOK(t, err)
	}
	_, err = f.WriteAt([]byte("tail"), size-4)
	mustOK(t, err)
	mustOK(t, f.Close())
	want, err := os.ReadFile(raw)
	mustOK(t, err)
	a, err := s.VolumeImportFile(raw, VolumeGeometry{})
	mustOK(t, err)
	b, err := s.VolumeImport(bytes.NewReader(want), size, VolumeGeometry{16384, 64})
	mustOK(t, err)
	if a.Gen != 1 || b.Gen != 1 || a.Data == 0 {
		t.Fatalf("import: %+v %+v", a, b)
	}
	if _, err := s.VolumeImport(bytes.NewReader(want[:100]), size, VolumeGeometry{}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("short import: %v", err)
	}
	if vols, _ := s.Volumes(); len(vols) != 2 {
		t.Fatalf("a failed import left a volume: %v", vols)
	}
	for _, r := range []*VolumeRoot{a, b} {
		df140Exact(t, s, r.Volume, map[uint64][]byte{1: want})
		out := filepath.Join(t.TempDir(), "out.raw")
		_, n, err := s.VolumeExportRaw(r.Volume, 0, out)
		mustOK(t, err)
		got, err := os.ReadFile(out)
		if err != nil || !bytes.Equal(got, want) || n >= size {
			t.Fatalf("raw export differs (%v, %d written)", err, n)
		}
		if _, _, err := s.VolumeExportRaw(r.Volume, 0, out); err == nil {
			t.Fatal("export overwrote a file")
		}
	}
	mustOK(t, s.CreateBucket("b"))
	e, err := s.VolumeExportObject(a.Volume, 0, "b", "image")
	mustOK(t, err)
	_, got, err := s.GetObject("b", "image")
	if err != nil || !bytes.Equal(got, want) || e.size != size {
		t.Fatalf("object export: %v", err)
	}
}

func TestDF140VolumeBundle(t *testing.T) {
	dir, vol, want := df140Fixture(t, 11)
	s := OpenStoreT(t, dir)
	export := func(gen, base uint64) []byte {
		t.Helper()
		var b bytes.Buffer
		_, err := s.VolumeBundleExport(vol, gen, base, &b)
		mustOK(t, err)
		return b.Bytes()
	}
	full, d34, d46, head := export(3, 0), export(4, 3), export(6, 4), export(6, 0)
	if len(d34) >= len(full) || len(d46) >= len(head) {
		t.Fatalf("incremental bundles are not smaller: %d/%d, %d/%d", len(d34), len(full), len(d46), len(head))
	}
	dst := t.TempDir()
	d := OpenStoreT(t, dst)
	imp := func(b []byte) (VolumeBundleResult, error) { return d.VolumeBundleImport(bytes.NewReader(b), false) }
	if _, err := imp(d34); !errors.Is(err, errNoSuchVolume) {
		t.Fatalf("an incremental bundle without its volume: %v", err)
	}
	for i, b := range [][]byte{full, d34, d46} {
		if res, err := imp(b); err != nil || res.Status != "imported" {
			t.Fatalf("import %d: %+v %v", i, res, err)
		}
	}
	df140Exact(t, d, vol, map[uint64][]byte{3: want[3], 4: want[4], 6: want[6]})
	for _, g := range []uint64{3, 4, 6} {
		x, err := s.VolumeRootAt(vol, g)
		mustOK(t, err)
		y, err := d.VolumeRootAt(vol, g)
		if err != nil || x.Commitment() != y.Commitment() {
			t.Fatalf("generation %d lost its identity: %v", g, err)
		}
	}
	if res, err := imp(head); err != nil || res.Status != "present" {
		t.Fatalf("repeated import: %+v %v", res, err)
	}
	if _, err := imp(export(5, 0)); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("an older full generation: %v", err)
	}
	if _, err := imp(export(5, 4)); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a base that is not the head: %v", err)
	}
	// A diverged replica refuses.
	w, err := d.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	_, err = w.WriteAt([]byte("diverged"), 0)
	mustOK(t, err)
	if _, err := imp(d46); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("import under a writer: %v", err)
	}
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	sw, err := s.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	_, err = sw.WriteAt([]byte("next"), 0)
	mustOK(t, err)
	_, err = sw.Commit()
	mustOK(t, err)
	mustOK(t, sw.Close())
	if _, err := imp(export(7, 6)); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("diverged generation: %v", err)
	}
	res, err := d.VolumeBundleImport(bytes.NewReader(head), true)
	mustOK(t, err)
	df140Exact(t, d, res.Root.Volume, map[uint64][]byte{1: want[6]})
	if res.Root.OriginVol != vol || res.Root.OriginGen != 6 {
		t.Fatalf("adopted import: %+v", res.Root)
	}
	if v, err := d.Verify(true); err != nil || !v.OK() {
		t.Fatalf("verify: %v %+v", err, v)
	}

	// Every damaged or truncated bundle is refused and publishes nothing.
	rng := rand.New(rand.NewPCG(140, 12))
	e := OpenStoreT(t, t.TempDir())
	for i := range 120 {
		b := slices.Clone(full)
		if i%4 == 0 {
			b = b[:rng.IntN(len(b))]
		} else {
			at := rng.IntN(len(b))
			if i%4 == 1 {
				at = rng.IntN(1000)
			}
			b[at] ^= 1 << rng.IntN(8)
		}
		if _, err := e.VolumeBundleImport(bytes.NewReader(b), false); err == nil {
			t.Fatalf("damaged bundle %d accepted", i)
		}
	}
	// A well-formed bundle that lacks a needed chunk, or carries another, is refused too.
	for _, extra := range []bool{false, true} {
		if _, err := e.VolumeBundleImport(bytes.NewReader(df140Reframe(t, full, extra)), false); err == nil || !strings.Contains(err.Error(), "bundle") {
			t.Fatalf("reframed bundle (extra=%v): %v", extra, err)
		}
	}
	if vols, err := e.Volumes(); err != nil || len(vols) != 0 {
		t.Fatalf("refused bundles left %v (%v)", vols, err)
	}
	if _, err := e.VolumeBundleImport(bytes.NewReader(full), false); err != nil {
		t.Fatal(err)
	}
	df140Exact(t, e, vol, map[uint64][]byte{3: want[3]})
	if _, err := readBundle(bytes.NewReader(full), bundleSink{}); err == nil {
		t.Fatal("the snapshot bundle reader accepted a volume bundle")
	}
}

// df140Reframe drops a bundle's last chunk record or adds one, with counts, statistics and hash made right.
func df140Reframe(t *testing.T, b []byte, extra bool) []byte {
	t.Helper()
	be := binary.BigEndian
	hdr := slices.Clone(b[:volBundleHeader])
	at := volBundleHeader + int(be.Uint32(hdr[12:]))
	out := slices.Clone(b[volBundleHeader:at])
	var stored, raw, packed int64
	n := int(be.Uint64(hdr[16:]))
	bytesLeft := int64(be.Uint64(hdr[24:]))
	add := func(rec []byte) {
		out = append(out, rec...)
		stored += int64(be.Uint32(rec[36:]))
		if rec[40] == bundleCodecDeflate {
			packed++
		} else {
			raw++
		}
	}
	for i := range n {
		end := at + bundleChunkHdr + int(be.Uint32(b[at+36:]))
		if i == n-1 && !extra {
			bytesLeft -= int64(be.Uint32(b[at+32:]))
		} else {
			add(b[at:end])
		}
		at = end
	}
	n--
	if extra {
		data := []byte("not part of the generation")
		sum := sha256.Sum256(data)
		for i := 0; bytes.Compare(sum[:], out[len(out)-1:]) <= 0 || sum[0] != 0xff; i++ { // sort last
			data = fmt.Appendf(nil, "extra %d", i)
			sum = sha256.Sum256(data)
		}
		var rec bytes.Buffer
		mustOK(t, writeBundleChunkRecord(&rec, make([]byte, bundleChunkHdr), bundleChunkDesc{sum, uint32(len(data))}, data, 0))
		add(rec.Bytes())
		bytesLeft += int64(len(data))
		n += 2
	}
	be.PutUint64(hdr[16:], uint64(n))
	be.PutUint64(hdr[24:], uint64(bytesLeft))
	out = append(append(hdr, out...), volBundleFooter(stored, raw, packed)...)
	sum := sha256.Sum256(out)
	return append(out, sum[:]...)
}

// df140GraphCheck compares a mark's live set and the graph's counts with the reference reader's.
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

// TestDF140GraphFollowsVolumes: with volumes present, scheduled marks stay deltas (no full scan), read only what
// changed, and count exactly what an independent walk of every root counts.
func TestDF140GraphFollowsVolumes(t *testing.T) {
	df140Small(t, 48, 96<<10, 40)
	df49Verify(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	rng := rand.New(rand.NewPCG(140, 5))
	const size = 4 << 20
	type vol struct {
		w *VolumeWriter
		m df140Model
	}
	var vols []*vol
	open := func(r *VolumeRoot, m df140Model) {
		w, err := s.VolumeOpenWriter(r.Volume, 0)
		mustOK(t, err)
		vols = append(vols, &vol{w, m})
	}
	r, err := s.VolumeCreate(size, VolumeGeometry{4096, 16})
	mustOK(t, err)
	open(r, df140Model{make([]byte, size), make([]byte, size/4096), 4096})
	rr, rep := df49Mark(t, s, true)
	if !strings.HasPrefix(rep.GraphMark, "rebuild") || !rr.OK() {
		t.Fatalf("first mark: %q %+v", rep.GraphMark, rr.Issues)
	}
	reads := 0
	for i := range 60 {
		v := vols[rng.IntN(len(vols))]
		for range 1 + rng.IntN(6) {
			df140Step(t, v.w, &v.m, rng, size)
		}
		_, err := v.w.Commit()
		mustOK(t, err)
		switch id := v.w.vol; rng.IntN(5) {
		case 0:
			gens, err := s.VolumeGenerations(id)
			mustOK(t, err)
			if len(gens) > 1 {
				mustOK(t, s.VolumeDeleteGeneration(id, gens[rng.IntN(len(gens)-1)]))
			}
		case 1:
			f, err := s.VolumeFork(id, 0)
			mustOK(t, err)
			open(f, v.m.clone())
		case 2:
			if len(vols) > 2 {
				k := slices.Index(vols, v)
				mustOK(t, v.w.Close())
				mustOK(t, s.VolumeDelete(id))
				vols = slices.Delete(vols, k, k+1)
			}
		}
		reuse := i%7 != 6 // some explicit passes: the full scan must agree with the graph (audit)
		rr, rep := df49Mark(t, s, reuse)
		if want := map[bool]string{true: "delta", false: "audit"}[reuse]; rep.GraphMark != want || !rr.OK() {
			t.Fatalf("mark %d: %q, want %q; %+v", i, rep.GraphMark, want, rr.Issues)
		}
		reads += rep.GraphVolumeReads
		df140GraphCheck(t, s, rr, nil)
	}
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" || rep.GraphVolumeReads > 40 {
		t.Fatalf("an idle mark read %d volume records (%q)", rep.GraphVolumeReads, rep.GraphMark)
	}
	t.Logf("60 marks read %d volume records", reads)

	// Uncommitted, already stored blocks and trees of an open writer are live, then become garbage when it closes.
	v := vols[0]
	mustOK(t, v.w.Resize(size))
	p := make([]byte, 1<<20)
	for i := range p {
		p[i] = byte(rng.Uint32())
	}
	_, err = v.w.WriteAt(p, 0)
	mustOK(t, err)
	if len(v.w.capSums) == 0 && len(v.w.capRefs) == 0 {
		t.Fatal("the fixture stored nothing uncommitted")
	}
	for _, reuse := range []bool{true, false} {
		rr, rep = df49Mark(t, s, reuse)
		if !rr.OK() || strings.HasPrefix(rep.GraphMark, "none") {
			t.Fatalf("mark with an open writer: %q %+v", rep.GraphMark, rr.Issues)
		}
		live := rr.liveSet()
		for _, sum := range v.w.capSums {
			if !live.has(sum.sum) {
				t.Fatal("an uncommitted block is not live")
			}
		}
		for _, ref := range v.w.capRefs {
			if !live.has(ref.sum) {
				t.Fatal("an uncommitted tree is not live")
			}
		}
	}
	for _, v := range vols {
		mustOK(t, v.w.Close())
	}
	rr, rep = df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("mark after close: %q", rep.GraphMark)
	}
	df140GraphCheck(t, s, rr, nil)

	// A diverged replica imported over a deleted volume: the same name and generation, other content.
	src := OpenStoreT(t, t.TempDir())
	x, err := src.VolumeCreate(1<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	var empty bytes.Buffer
	_, err = src.VolumeBundleExport(x.Volume, 1, 0, &empty)
	mustOK(t, err)
	var diverged [2]bytes.Buffer
	for i := range diverged {
		d := OpenStoreT(t, t.TempDir())
		_, err := d.VolumeBundleImport(bytes.NewReader(empty.Bytes()), false)
		mustOK(t, err)
		w, err := d.VolumeOpenWriter(x.Volume, 1)
		mustOK(t, err)
		for j := range int64(40) { // enough rows for a tree
			_, err = w.WriteAt([]byte{byte(i + 1), byte(j)}, j*5000)
			mustOK(t, err)
		}
		_, err = w.Commit()
		mustOK(t, err)
		mustOK(t, w.Close())
		_, err = d.VolumeBundleExport(x.Volume, 2, 0, &diverged[i])
		mustOK(t, err)
	}
	for i := range diverged {
		if _, err := s.VolumeRootAt(x.Volume, 0); err == nil {
			mustOK(t, s.VolumeDelete(x.Volume))
		}
		_, err := s.VolumeBundleImport(bytes.NewReader(diverged[i].Bytes()), false)
		mustOK(t, err)
		if rr, rep = df49Mark(t, s, true); rep.GraphMark != "delta" || !rr.OK() {
			t.Fatalf("mark after an import: %q %+v", rep.GraphMark, rr.Issues)
		}
		df140GraphCheck(t, s, rr, nil)
	}

	// A damaged node stops the graph and all deletion.
	h, err := s.VolumeRootAt(vols[0].w.vol, 0)
	mustOK(t, err)
	f, err := s.VolumeFork(h.Volume, 0)
	mustOK(t, err)
	mustOK(t, os.WriteFile(s.volPath(f.Volume, 1), f.raw[:len(f.raw)-1], 0o644))
	if rr, _ := df49Mark(t, s, true); rr.OK() || rr.deletionSafe() || s.graph != nil {
		t.Fatalf("a damaged root passed a mark: %+v", rr.Issues)
	}
}

// TestDF140ReclaimIsExact: blocks shared by volumes and objects die with their last reference and not before.
func TestDF140ReclaimIsExact(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(140, 6))
	block := make([]byte, 4096)
	for i := range block {
		block[i] = byte(rng.Uint32())
	}
	_, err = s.PutObject("b", "o", block, "", nil) // one chunk: the volume's block
	mustOK(t, err)
	a, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(a.Volume, 0)
	mustOK(t, err)
	_, err = w.WriteAt(block, 8192)
	mustOK(t, err)
	_, err = w.WriteAt(bytes.Repeat([]byte{7}, 4096), 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	if st := w.LastCommit(); st.BlocksNew != 1 && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" { // that lane retires the object's chunk
		t.Fatalf("the shared block was stored again: %+v", st)
	}
	mustOK(t, w.Close())
	f, err := s.VolumeFork(a.Volume, 0)
	mustOK(t, err)
	hx := func(sum [32]byte) string { return hex.EncodeToString(sum[:]) }
	none := [32]byte{1}
	counts, elsewhere, err := s.queryChunkRootMembership(rootRef{"current", "b/o"},
		[]string{hx(sha256.Sum256(block)), hx(sha256.Sum256(bytes.Repeat([]byte{7}, 4096))), hx(none)})
	if err != nil || !slices.Equal(counts, []int{3, 2, 0}) || !slices.Equal(elsewhere, []bool{true, true, false}) {
		t.Fatalf("root membership: %v %v %v", counts, elsewhere, err)
	}
	mustOK(t, s.DeleteObject("b", "o"))
	zero := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	mustOK(t, s.VolumeDelete(a.Volume))
	seven, shared := sha256.Sum256(bytes.Repeat([]byte{7}, 4096)), sha256.Sum256(block)
	for _, step := range []struct {
		del  bool
		want bool
	}{{false, true}, {true, false}} {
		if step.del {
			mustOK(t, s.VolumeDelete(f.Volume))
		}
		mustOK(t, s.Close())
		_, err := gcCollect(dir, true)
		mustOK(t, err)
		_, err = repackStore(dir, repackOptions{MaxLivePercent: 100, TargetBytes: 1 << 20})
		mustOK(t, err)
		s, err = OpenStore(dir)
		mustOK(t, err)
		for _, sum := range [][32]byte{seven, shared} {
			if _, err := s.casRead(sum); (err == nil) != step.want {
				t.Fatalf("after deleting fork=%v: read %x: %v", step.del, sum[:4], err)
			}
		}
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("verify: %v %+v", err, res)
		}
	}
	s.Close()
}

// TestDF140OnlineMaintenance: passes run while writers commit, stage past their memory bound, fork and delete.
func TestDF140OnlineMaintenance(t *testing.T) {
	df140Small(t, 128, 256<<10, 200)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	const size = 8 << 20
	r, err := s.VolumeCreate(size, VolumeGeometry{4096, 32})
	mustOK(t, err)
	stop, done := make(chan struct{}), make(chan error, 1)
	passes, deltas := 0, 0
	go func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			opt := b4Opts()
			opt.reuse = i%5 != 4
			rep, err := s.maintainOnline(context.Background(), opt)
			if err != nil && !errors.Is(err, errMaintWait) {
				done <- fmt.Errorf("%w (%+v)", err, rep.Issues)
				return
			}
			if passes++; rep.GraphMark == "delta" {
				deltas++
			}
		}
	}()
	rng := rand.New(rand.NewPCG(140, 8))
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	cur := make([]byte, size)
	want := map[uint64][]byte{1: slices.Clone(cur)}
	forks := map[string][]byte{}
	end := time.Now().Add(4 * time.Second)
	for i := 0; time.Now().Before(end) || i < 10; i++ {
		for range 1 + rng.IntN(20) {
			p := df140Payload(rng, 1+rng.IntN(60000))
			off := rng.Int64N(size - int64(len(p)))
			_, err := w.WriteAt(p, off)
			mustOK(t, err)
			copy(cur[off:], p)
		}
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = slices.Clone(cur)
		if gens, err := s.VolumeGenerations(r.Volume); err != nil {
			t.Fatal(err)
		} else if len(gens) > 5 {
			g := gens[rng.IntN(len(gens)-1)]
			if i%4 == 0 {
				f, err := s.VolumeFork(r.Volume, g)
				mustOK(t, err)
				forks[f.Volume] = want[g]
			}
			mustOK(t, s.VolumeDeleteGeneration(r.Volume, g))
			delete(want, g)
		}
		if len(forks) > 3 {
			for f := range forks {
				mustOK(t, s.VolumeDelete(f))
				delete(forks, f)
				break
			}
		}
	}
	close(stop)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if passes < 3 || deltas == 0 {
		t.Fatalf("%d passes, %d by delta", passes, deltas)
	}
	t.Logf("%d passes, %d by delta, %d generations kept", passes, deltas, len(want))
	mustOK(t, w.Close())
	_, err = s.maintainOnline(context.Background(), b4Opts())
	mustOK(t, err)
	df140Exact(t, s, r.Volume, want)
	for f, b := range forks {
		df140Exact(t, s, f, map[uint64][]byte{1: b})
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

func TestDF140ManagedBackupCarriesVolumes(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df140/base", 4, 0)
	s, err := OpenStore(dir)
	mustOK(t, err)
	v, err := s.VolumeCreate(3<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(140, 9))
	cur := make([]byte, 3<<20)
	want := map[uint64][]byte{1: slices.Clone(cur)}
	for range 4 {
		p := make([]byte, 90000)
		for i := range p {
			p[i] = byte(rng.Uint32())
		}
		off := rng.Int64N(2 << 20)
		_, err := w.WriteAt(p, off)
		mustOK(t, err)
		copy(cur[off:], p)
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = slices.Clone(cur)
	}
	mustOK(t, w.Close())
	mustOK(t, s.Close())
	art := filepath.Join(t.TempDir(), "a")
	df38Backup(t, dir, art)
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "r")
	df38Restore(t, art, dst, remoteRoleReader)
	df38Read(t, dst, bodies)
	d := OpenStoreT(t, dst)
	df140Exact(t, d, v.Volume, want)
	// A backup without a root it inventoried is refused.
	mustOK(t, os.Remove(filepath.Join(art, backupImageDir, "volumes", v.Volume, fmt.Sprintf("%016x.zvr", 3))))
	if _, err := RemoteBackupVerify(art, false); err == nil {
		t.Fatal("an artifact without a volume root verifies")
	}
}

func TestDF140RepairVolumeFromPeer(t *testing.T) {
	dir, vol, want := df140Fixture(t, 13)
	peerDir := filepath.Join(t.TempDir(), "peer")
	mustOK(t, exec.Command("cp", "-a", dir, peerDir).Run())
	peer := df120Peer(t, peerDir, nil)
	for _, mode := range []string{"packs", "nodes"} {
		d := filepath.Join(t.TempDir(), mode)
		mustOK(t, exec.Command("cp", "-a", dir, d).Run())
		s, err := OpenStore(d)
		mustOK(t, err)
		s.sealSegments()
		if mode == "nodes" {
			seen, chunks := map[[32]byte]bool{}, map[[32]byte]int{}
			for g := range want {
				df140Read(t, s, vol, g, chunks, seen)
			}
			for sum := range seen {
				df140Damage(t, s, sum)
			}
		}
		mustOK(t, s.Close())
		if mode == "packs" { // every pack, and with them every map node and block
			for _, p := range df120Packs(t, d) {
				mustOK(t, os.Remove(filepath.Join(d, p)))
			}
		}
		s, err = OpenStore(d)
		mustOK(t, err)
		st, err := s.repairFromPeer(repairConfig{Peer: peer})
		if err != nil || !st.PostRepairOK || st.Repaired == 0 {
			t.Fatalf("%s: repair: %v %+v", mode, err, st)
		}
		df140Exact(t, s, vol, want)
		mustOK(t, s.Close())
	}
}

// TestDF140UnderOptimizer: authority conversion of objects that share blocks with a volume leaves both exact.
func TestDF140UnderOptimizer(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(140, 21))
	base := make([]byte, 1<<20)
	for i := range base {
		base[i] = byte(rng.Uint32() % 7)
	}
	r, err := s.VolumeCreate(4<<20, VolumeGeometry{4096, 64})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	cur := make([]byte, 4<<20)
	want, objs := map[uint64][]byte{}, map[string][]byte{}
	for g := range 6 {
		v := slices.Clone(base)
		for range 20 {
			v[rng.IntN(len(v))] = byte(rng.Uint32())
		}
		k := fmt.Sprintf("o%d", g)
		_, err := s.PutObject("b", k, v, "", nil)
		mustOK(t, err)
		_, err = s.PutObject("b", k+"-block", v[4096:8192], "", nil)
		mustOK(t, err)
		objs[k], objs[k+"-block"] = v, v[4096:8192]
		_, err = w.WriteAt(v[:64<<10], int64(g)<<16)
		mustOK(t, err)
		copy(cur[g<<16:], v[:64<<10])
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = slices.Clone(cur)
	}
	mustOK(t, w.Close())
	_, err = s.AuthorityOptimize(context.Background(), OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, AllowDelta: true, AllowRep: true, Apply: true}})
	mustOK(t, err)
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = OpenStoreT(t, dir)
	df140Exact(t, s, r.Volume, want)
	for k, v := range objs {
		if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, v) {
			t.Fatalf("object %s: %v", k, err)
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res.Issues)
	}
}

func df140Snap(t *testing.T, s *Store, bucket string) string {
	t.Helper()
	entries, err := s.captureSnapshotEntries(bucket, "")
	if err != nil {
		t.Fatal(err)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, Entries: entries}
	if err := s.publishSnapshot(d); err != nil {
		t.Fatal(err)
	}
	return d.SnapshotID
}

// df140ViewRestore rebuilds key -> bytes from an export directory and its catalog only (no ZeroS3 reads).
func df140ViewRestore(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, snapViewMeta, snapViewCatalogName))
	if err != nil {
		t.Fatal(err)
	}
	var cat snapViewCatalog
	if err := json.Unmarshal(b, &cat); err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, r := range cat.Rows {
		var data []byte
		switch {
		case r.Dir:
			if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(r.Path))); err != nil || !fi.IsDir() {
				t.Fatalf("%q: directory missing", r.Key)
			}
		case r.Path != "":
			data, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(r.Path)))
		default:
			data, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(r.Object)))
		}
		if err != nil {
			t.Fatalf("%q: %v", r.Key, err)
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != r.SHA256 || int64(len(data)) != r.Size {
			t.Fatalf("%q: exported bytes do not match the catalog", r.Key)
		}
		out[r.Key] = data
	}
	return out
}

func TestDF140SnapshotViewExport(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(46, 2))
	big := make([]byte, 3<<20)
	for i := range big {
		big[i] = byte(rng.Uint32())
	}
	objs := map[string][]byte{
		"src/main.go":                       []byte("package main\n"),
		"src/lib/a.go":                      []byte("package lib\n"),
		"data/big.bin":                      big,
		"empty.txt":                         {},
		"docs/":                             {}, // folder marker
		"full/":                             []byte("a marker with bytes"),
		"/lead/x":                           []byte("empty first component"),
		"a":                                 []byte("file a"),
		"a/b":                               []byte("a key under a"),
		"x//y":                              []byte("empty component"),
		"README":                            []byte("upper"),
		"Readme":                            []byte("mixed"),
		"caf\u00e9.txt":                     []byte("NFC"),
		"cafe\u0301.txt":                    []byte("NFD"),
		strings.Repeat("l", 300) + "/f.txt": []byte("long component"),
		".zeros3/catalog.json":              []byte("a key that looks like the catalog"),
	}
	for k, v := range objs {
		if _, err := s.PutObject("b", k, v, "application/octet-stream", map[string]string{"k": "v"}); err != nil {
			t.Fatal(err)
		}
	}
	id := df140Snap(t, s, "b")
	// Strict: refused, nothing written.
	out := filepath.Join(t.TempDir(), "strict")
	if _, err := s.SnapshotExport(id, out, SnapshotExportOptions{}); !errors.Is(err, errSnapExportConflict) {
		t.Fatalf("strict export: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("strict refusal left files")
	}
	// Catalog: every key back exactly, from files alone.
	for _, portable := range []bool{false, true} {
		out := filepath.Join(t.TempDir(), "cat")
		res, err := s.SnapshotExport(id, out, SnapshotExportOptions{Catalog: true, Portable: portable})
		if err != nil {
			t.Fatal(err)
		}
		got := df140ViewRestore(t, out)
		if len(got) != len(objs) {
			t.Fatalf("restored %d keys of %d", len(got), len(objs))
		}
		for k, v := range objs {
			if !bytes.Equal(got[k], v) {
				t.Fatalf("%q differs", k)
			}
		}
		wantOpaque := 6 // a (also a dir), x//y, long component, .zeros3/..., full/, /lead/x
		if portable {
			wantOpaque += 2 // README/Readme
		}
		if res.Opaque != wantOpaque {
			t.Fatalf("portable=%v: %d opaque keys, want %d (%v)", portable, res.Opaque, wantOpaque, res.Conflicts)
		}
		if b, _ := os.ReadFile(filepath.Join(out, "src", "main.go")); string(b) != "package main\n" {
			t.Fatal("plain path not written")
		}
		if fi, err := os.Stat(filepath.Join(out, "docs")); err != nil || !fi.IsDir() {
			t.Fatal("folder marker not a directory")
		}
	}
	// A clean subtree exports strictly.
	out = filepath.Join(t.TempDir(), "src")
	if res, err := s.SnapshotExport(id, out, SnapshotExportOptions{Prefix: "src", Portable: true}); err != nil || res.Files != 2 {
		t.Fatalf("strict subtree: %v %+v", err, res)
	}
	// The prefix's own marker is the destination; a marker with bytes is refused, never dropped.
	out = filepath.Join(t.TempDir(), "docs")
	if res, err := s.SnapshotExport(id, out, SnapshotExportOptions{Prefix: "docs/"}); err != nil || res.CatalogRow != 1 || len(df140ViewRestore(t, out)) != 1 {
		t.Fatalf("marker subtree: %v %+v", err, res)
	}
	out = filepath.Join(t.TempDir(), "full")
	if _, err := s.SnapshotExport(id, out, SnapshotExportOptions{Prefix: "full"}); !errors.Is(err, errSnapExportConflict) {
		t.Fatalf("marker with bytes: %v", err)
	}
	out = filepath.Join(t.TempDir(), "lead")
	if res, err := s.SnapshotExport(id, out, SnapshotExportOptions{Prefix: "/lead"}); err != nil || res.Files != 1 {
		t.Fatalf("prefix with a leading slash: %v %+v", err, res)
	}
	// Ranged reads from the pinned snapshot, after the live objects are gone and gc ran.
	for k := range objs {
		if err := s.DeleteObject("b", k); err != nil {
			t.Fatal(err)
		}
	}
	zero := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyHistoryPrune(&plan); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	s2 := OpenStoreT(t, dir)
	f, err := s2.SnapshotOpenFile(id, "data/big.bin")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		off := rng.Int64N(int64(len(big)))
		n := min(rng.Int64N(300000)+1, int64(len(big))-off)
		p := make([]byte, n)
		if _, err := f.ReadAt(p, off); err != nil && n+off < int64(len(big)) {
			t.Fatal(err)
		}
		if !bytes.Equal(p, big[off:off+n]) {
			t.Fatalf("range %d+%d differs", off, n)
		}
	}
	out = filepath.Join(t.TempDir(), "after")
	if _, err := s2.SnapshotExport(id, out, SnapshotExportOptions{Catalog: true}); err != nil {
		t.Fatal(err)
	}
	got := df140ViewRestore(t, out)
	keys := slices.Sorted(func(y func(string) bool) {
		for k := range got {
			if !y(k) {
				return
			}
		}
	})
	if len(keys) != len(objs) {
		t.Fatal("export after gc lost keys")
	}
}

func TestDF140CLI(t *testing.T) {
	bin, dir := buildZeros3Binary(t), t.TempDir()
	st, d2 := filepath.Join(dir, "store"), filepath.Join(dir, "replica")
	run := func(stdin string, ok bool, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	vol := func(stdin string, ok bool, cmd string, args ...string) string {
		t.Helper()
		return run(stdin, ok, append([]string{"volume", cmd, "-store", st}, args...)...)
	}
	img := make([]byte, 300_000)
	copy(img[100_000:], strings.Repeat("volume ", 9000))
	raw := filepath.Join(dir, "in.raw")
	mustOK(t, os.WriteFile(raw, img, 0o644))
	vol("", false, "list") // no store is created by a command that reads
	if _, err := os.Stat(st); !os.IsNotExist(err) {
		t.Fatal("a reading command created a store")
	}
	var r struct{ Volume string }
	mustOK(t, json.Unmarshal([]byte(vol("", true, "import", raw)), &r))
	vol("hello", true, "write", "-offset", "4K", "-expect", "1", r.Volume)
	copy(img[4096:], "hello")
	vol("late", false, "write", "-offset", "0", "-expect", "1", r.Volume)
	if got := vol("", true, "read", "-offset", "4096", "-length", "5", r.Volume); got != "hello" {
		t.Fatalf("read %q", got)
	}
	sum := sha256.Sum256(img)
	full, inc := filepath.Join(dir, "full.zv"), filepath.Join(dir, "inc.zv")
	vol("", true, "bundle-export", "-gen", "1", "-out", full, r.Volume)
	vol("", true, "bundle-export", "-base", "1", "-out", inc, r.Volume)
	run("", true, "volume", "bundle-import", "-store", d2, full)
	run("", true, "volume", "bundle-import", "-store", d2, inc)
	if got := run("", true, "volume", "digest", "-store", d2, r.Volume); !strings.Contains(got, hex.EncodeToString(sum[:])) {
		t.Fatalf("replica digest: %s", got)
	}
	vol("", false, "nonsense", r.Volume)
	run("", true, "gc", "-store", st, "-apply")
	run("", true, "verify", "-store", st, "-deep")

	s, err := OpenStore(st)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.VolumeExportObject(r.Volume, 0, "b", "dir/image")
	mustOK(t, err)
	id := df140Snap(t, s, "b")
	mustOK(t, s.Close())
	if got := run("", true, "snapshot", "cat", "-store", st, "-offset", "4K", "-length", "5", id, "dir/image"); got != "hello" {
		t.Fatalf("snapshot cat %q", got)
	}
	out := filepath.Join(dir, "view")
	run("", true, "snapshot", "export", "-store", st, "-out", out, id)
	if b, err := os.ReadFile(filepath.Join(out, "dir", "image")); err != nil || !bytes.Equal(b, img) {
		t.Fatalf("snapshot export differs: %v", err)
	}
}

func FuzzDF140Decoders(f *testing.F) {
	geo := volGeo{12, 4}
	r := &VolumeRoot{Volume: "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", Gen: 2, Size: 9 << 12, geo: geo, Created: time.Unix(1, 2),
		ParentGen: 1, Parent: [32]byte{1}, tree: volRef{[32]byte{2}, 90, 0}, Data: 2, runs: []volRef{{[32]byte{3}, 60, volRunLevel}}, rows: []int{2}}
	r.seal()
	f.Add(r.raw)
	f.Add(appendVolRun(nil, geo, []volRow{{start: 0, n: 5, kind: volZero}, {start: 7, n: 1, kind: volData, sum: [32]byte{4}}, {start: 8, n: 3}}))
	f.Add(appendVolRun(nil, geo, []volRow{{start: 1, n: 3, kind: volData, sum: [32]byte{5}, clen: 5 << 12, off: 77, log: 12},
		{start: 9, n: 1, kind: volData, sum: [32]byte{6}, clen: 5, log: 12}}))
	leaf := append([]byte("ZVN1\x00\x0c\x04\x00"), 1, 0, 2, 0) // one zero block after one data block
	f.Add(append(leaf, make([]byte, 32)...))
	in := append([]byte("ZVN1\x01\x0c\x04\x00"), 1, 0)
	in = binary.LittleEndian.AppendUint32(append(in, make([]byte, 32)...), 44)
	f.Add(volAppendU48(volAppendU48(in, 1), 1))
	row, kid := geo.blockRow(3, [32]byte{6}), volKid{2, volChild{volRef{[32]byte{7}, 50, 0}, 3, 1}}
	for _, n := range []*volNode{{level: 1, leaf: true, rows: []volRow{row}}, {level: 1, kids: []volKid{kid}},
		{level: 0, leaf: true, base: volRef{n: 90}, dRows: []volRow{{n: 2}, row}}, {level: 1, base: volRef{n: 90}, dKids: []volKid{{slot: 1}, kid}}} {
		n.geo = geo
		f.Add(n.encode())
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if r, err := parseVolumeRoot(b); err == nil && !bytes.Equal(r.raw, b) {
			t.Fatal("root accepted but not canonical")
		}
		if rows, err := parseVolRun(b, geo); err == nil {
			if !bytes.Equal(appendVolRun(nil, geo, rows), b) {
				t.Fatal("run accepted but not canonical")
			}
			for i := 1; i < len(rows); i++ {
				if rows[i].start < rows[i-1].end() {
					t.Fatal("rows overlap")
				}
			}
		}
		for level := range 3 {
			n, err := parseVolNode(b, geo, level)
			if err != nil {
				continue
			}
			if string(b[:4]) == volNodeMagic && !bytes.Equal(n.encode(), b) {
				t.Fatal("node accepted but not canonical")
			}
			if d, z := n.counts(); n.base.n == 0 && (d+z == 0 || d+z > geo.span(level)) {
				t.Fatalf("a node of %d blocks at level %d", d+z, level)
			}
			base := &volNode{geo: geo, level: level, leaf: n.leaf, rows: []volRow{{n: 2, kind: volZero}}}
			if !n.leaf {
				base.rows, base.kids = nil, []volKid{kid}
			}
			if n.base.n > 0 && n.onto(base) == nil {
				if d, z := n.counts(); d+z == 0 {
					t.Fatal("a patch that leaves nothing")
				}
			}
		}
	})
}
