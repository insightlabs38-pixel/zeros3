package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"
)

type rangeProof1713 struct {
	root                *VolumeRoot
	pieces              map[[32]byte][]byte
	load                func([32]byte) ([]byte, error) // nil on offline verifier
	nodes               map[[32]byte]*volNode
	runs                map[[32]byte][]volRow
	mapBytes, dataBytes int64
	mapKeys             map[[32]byte]bool
}

func (p *rangeProof1713) get(sum [32]byte, n int, mapPiece bool) ([]byte, error) {
	if mapPiece && p.mapKeys != nil {
		p.mapKeys[sum] = true
	}
	if b, ok := p.pieces[sum]; ok {
		if len(b) != n {
			return nil, fmt.Errorf("proof bytes")
		}
		return b, nil
	}
	if p.load == nil {
		return nil, fmt.Errorf("proof missing")
	}
	b, e := p.load(sum)
	if e != nil {
		return nil, e
	}
	if len(b) != n || sha256.Sum256(b) != sum {
		return nil, fmt.Errorf("chunk identity")
	}
	p.pieces[sum] = b
	if mapPiece {
		p.mapBytes += int64(len(b))
	} else {
		p.dataBytes += int64(len(b))
	}
	return b, nil
}
func (p *rangeProof1713) node(ref volRef, depth int) (*volNode, error) {
	if depth > int(p.root.geo.maxLevel())+2 {
		return nil, fmt.Errorf("proof node chain")
	}
	if n := p.nodes[ref.sum]; n != nil {
		return n, nil
	}
	b, e := p.get(ref.sum, int(ref.n), true)
	if e != nil {
		return nil, e
	}
	n, e := parseVolNode(b, p.root.geo, int(ref.level))
	if e != nil {
		return nil, e
	}
	if n.base.n > 0 {
		base, e := p.node(n.base, depth+1)
		if e != nil {
			return nil, e
		}
		if e = n.onto(base); e != nil {
			return nil, e
		}
	}
	p.nodes[ref.sum] = n
	return n, nil
}
func (p *rangeProof1713) row(block uint64) (volRow, error) {
	for i := len(p.root.runs) - 1; i >= 0; i-- {
		ref := p.root.runs[i]
		rows := p.runs[ref.sum]
		if rows == nil {
			b, e := p.get(ref.sum, int(ref.n), true)
			if e != nil {
				return volRow{}, e
			}
			rows, e = parseVolRun(b, p.root.geo)
			if e != nil {
				return volRow{}, e
			}
			if len(rows) != p.root.rows[i] || rows[len(rows)-1].end() > p.root.geo.blocks(p.root.Size) {
				return volRow{}, fmt.Errorf("run geometry")
			}
			p.runs[ref.sum] = rows
		}
		if r, ok := volFind(rows, block); ok {
			return r.part(block, block+1), nil
		}
	}
	ref, base := p.root.tree, uint64(0)
	for ref.n > 0 && block >= base && block-base < p.root.geo.span(int(ref.level)) {
		n, e := p.node(ref, 0)
		if e != nil {
			return volRow{}, e
		}
		if n.leaf {
			if r, ok := volFind(n.rows, block-base); ok {
				r = r.part(block-base, block-base+1)
				r.start = block
				return r, nil
			}
			break
		}
		if n.level <= 0 {
			return volRow{}, fmt.Errorf("node level")
		}
		span := p.root.geo.span(n.level - 1)
		i := (block - base) / span
		c, _ := n.kid(int(i))
		ref, base = c.ref, base+i*span
	}
	return volRow{start: block, n: 1, kind: volHole}, nil
}
func (p *rangeProof1713) read(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > p.root.Size {
		return nil, fmt.Errorf("range")
	}
	n = min(n, p.root.Size-off)
	out := make([]byte, n)
	bs := p.root.geo.block()
	for at := off; at < off+n; {
		block := uint64(at / bs)
		within := at % bs
		k := min(bs-within, off+n-at)
		r, e := p.row(block)
		if e != nil {
			return nil, e
		}
		if r.kind == volData {
			b, e := p.get(r.sum, int(r.clen), false)
			if e != nil {
				return nil, e
			}
			start := int64(r.off) + within
			end := min(int64(len(b)), start+k)
			if start < end {
				copy(out[at-off:at-off+(end-start)], b[start:end])
			}
		}
		at += k
	}
	return out, nil
}
func proofWire1713(root []byte, pieces map[[32]byte][]byte) []byte {
	var b []byte
	b = binary.LittleEndian.AppendUint32(b, uint32(len(root)))
	b = append(b, root...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(pieces)))
	ids := slices.Collect(maps.Keys(pieces))
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for _, id := range ids {
		v := pieces[id]
		b = append(b, id[:]...)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(v)))
		b = append(b, v...)
	}
	return b
}
func proofOpen1713(w []byte, m ViewMember) (*rangeProof1713, error) {
	take := func(n int) ([]byte, error) {
		if n < 0 || n > len(w) {
			return nil, io.ErrUnexpectedEOF
		}
		b := w[:n]
		w = w[n:]
		return b, nil
	}
	num := func() (int, error) {
		b, e := take(4)
		if e != nil {
			return 0, e
		}
		return int(binary.LittleEndian.Uint32(b)), nil
	}
	size, e := num()
	if e != nil || size > volRootMaxSize {
		return nil, fmt.Errorf("root size")
	}
	raw, e := take(size)
	if e != nil {
		return nil, e
	}
	root, e := parseVolumeRoot(raw)
	if e != nil {
		return nil, e
	}
	hash := sha256.Sum256(raw)
	if m.Kind != "volume" || m.ID != root.Volume || m.Generation != root.Gen || m.Commitment != hex.EncodeToString(hash[:]) {
		return nil, fmt.Errorf("named root commitment")
	}
	n, e := num()
	if e != nil || n > len(w)/36 {
		return nil, fmt.Errorf("proof count")
	}
	p := &rangeProof1713{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}}
	for range n {
		b, e := take(32)
		if e != nil {
			return nil, e
		}
		id := [32]byte(b)
		sz, e := num()
		if e != nil || sz <= 0 || sz > cdcMaxChunkSize {
			return nil, fmt.Errorf("piece size")
		}
		raw, e := take(sz)
		if e != nil {
			return nil, e
		}
		if _, ok := p.pieces[id]; ok || sha256.Sum256(raw) != id {
			return nil, fmt.Errorf("proof duplicate/digest")
		}
		p.pieces[id] = raw
	}
	if len(w) != 0 {
		return nil, fmt.Errorf("trailing proof bytes")
	}
	return p, nil
}

type digest1713 = [32]byte
type merkle1713 [][]digest1713
type merklePos1713 struct{ level, index int }

func hashPair1713(a, b digest1713) digest1713 {
	var p [65]byte
	p[0] = 1
	copy(p[1:], a[:])
	copy(p[33:], b[:])
	return sha256.Sum256(p[:])
}
func leaf1713(i int, b []byte) digest1713 {
	h := sha256.New()
	h.Write([]byte{0})
	var n [8]byte
	binary.LittleEndian.PutUint32(n[:], uint32(i))
	binary.LittleEndian.PutUint32(n[4:], uint32(len(b)))
	h.Write(n[:])
	h.Write(b)
	var d digest1713
	copy(d[:], h.Sum(nil))
	return d
}
func tree1713(leaves []digest1713) merkle1713 {
	n := 1
	for n < len(leaves) {
		n *= 2
	}
	base := make([]digest1713, n)
	copy(base, leaves)
	for i := len(leaves); i < n; i++ {
		base[i] = sha256.Sum256([]byte{2})
	}
	t := merkle1713{base}
	for len(base) > 1 {
		out := make([]digest1713, len(base)/2)
		for i := range out {
			out[i] = hashPair1713(base[i*2], base[i*2+1])
		}
		t = append(t, out)
		base = out
	}
	return t
}
func (t merkle1713) root() digest1713 { return t[len(t)-1][0] }
func (t merkle1713) proof(ids []int) map[merklePos1713]digest1713 {
	curr := map[int]bool{}
	for _, i := range ids {
		curr[i] = true
	}
	out := map[merklePos1713]digest1713{}
	for level := 0; level < len(t)-1; level++ {
		next := map[int]bool{}
		for i := range curr {
			if !curr[i^1] {
				out[merklePos1713{level, i ^ 1}] = t[level][i^1]
			}
			next[i/2] = true
		}
		curr = next
	}
	return out
}
func writeMulti1713(b []byte, m map[merklePos1713]digest1713) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(m)))
	pos := slices.Collect(maps.Keys(m))
	slices.SortFunc(pos, func(a, b merklePos1713) int {
		if a.level != b.level {
			return a.level - b.level
		}
		return a.index - b.index
	})
	for _, p := range pos {
		b = append(b, byte(p.level))
		b = binary.LittleEndian.AppendUint32(b, uint32(p.index))
		d := m[p]
		b = append(b, d[:]...)
	}
	return b
}
func verifyMulti1713(n int, leaves map[int]digest1713, proof map[merklePos1713]digest1713, want digest1713) bool {
	if n < 1 || len(leaves) == 0 {
		return false
	}
	width := 1
	for width < n {
		width *= 2
	}
	curr := maps.Clone(leaves)
	for i := range curr {
		if i < 0 || i >= n {
			return false
		}
	}
	used := 0
	for l := 0; width > 1; l++ {
		next := map[int]digest1713{}
		for i, h := range curr {
			if i < 0 || i >= width {
				return false
			}
			other, ok := curr[i^1]
			if !ok {
				other, ok = proof[merklePos1713{l, i ^ 1}]
				if !ok {
					return false
				}
				used++
			}
			left, right := h, other
			if i&1 != 0 {
				left, right = other, h
			}
			v := hashPair1713(left, right)
			if old, ok := next[i/2]; ok && old != v {
				return false
			}
			next[i/2] = v
		}
		curr = next
		width /= 2
	}
	return len(curr) == 1 && curr[0] == want && used == len(proof)
}

type chunkCommit1713 struct {
	sum  digest1713
	n    int
	root digest1713
	raw  []byte
	tree merkle1713
}

func (c chunkCommit1713) hash() digest1713 {
	var b [69]byte
	b[0] = 3
	copy(b[1:], c.sum[:])
	binary.LittleEndian.PutUint32(b[33:], uint32(c.n))
	copy(b[37:], c.root[:])
	return sha256.Sum256(b[:])
}

type proofRead1713 struct {
	raw []byte
	bad bool
}

func (r *proofRead1713) take(n int) []byte {
	if n < 0 || n > len(r.raw) {
		r.bad = true
		return nil
	}
	b := r.raw[:n]
	r.raw = r.raw[n:]
	return b
}
func (r *proofRead1713) num() int {
	b := r.take(4)
	if len(b) != 4 {
		return 0
	}
	return int(binary.LittleEndian.Uint32(b))
}
func (r *proofRead1713) digest() digest1713 { var d digest1713; copy(d[:], r.take(32)); return d }
func (r *proofRead1713) multi() map[merklePos1713]digest1713 {
	out := map[merklePos1713]digest1713{}
	n := r.num()
	if n < 0 || n > len(r.raw)/37 {
		r.bad = true
		return out
	}
	for range n {
		l := r.take(1)
		if l == nil {
			break
		}
		p := merklePos1713{int(l[0]), r.num()}
		d := r.digest()
		if _, old := out[p]; old {
			r.bad = true
		}
		out[p] = d
	}
	return out
}

type authBlocks1713 struct {
	n      int
	blocks map[int][]byte
}

func openSupplement1713(w []byte, trusted digest1713, blockSize int) (map[digest1713]authBlocks1713, error) {
	r := &proofRead1713{raw: w}
	total, count := r.num(), r.num()
	if total < 1 || count < 1 || count > total || count > len(w)/72 {
		return nil, fmt.Errorf("supplement geometry")
	}
	topLeaves := map[int]digest1713{}
	out := map[digest1713]authBlocks1713{}
	for range count {
		idx := r.num()
		c := chunkCommit1713{sum: r.digest(), n: r.num(), root: r.digest()}
		if c.n <= 0 || c.n > cdcMaxChunkSize || idx < 0 || idx >= total {
			return nil, fmt.Errorf("chunk descriptor")
		}
		nleaves := (c.n + blockSize - 1) / blockSize
		nb := r.num()
		if nb < 1 || nb > nleaves {
			return nil, fmt.Errorf("selected block count")
		}
		x := authBlocks1713{n: c.n, blocks: map[int][]byte{}}
		leaves := map[int]digest1713{}
		for range nb {
			i, n := r.num(), r.num()
			if i < 0 || i >= nleaves || n != min(blockSize, c.n-i*blockSize) {
				return nil, fmt.Errorf("block geometry")
			}
			b := r.take(n)
			if b == nil {
				return nil, fmt.Errorf("block bytes")
			}
			if _, ok := x.blocks[i]; ok {
				return nil, fmt.Errorf("duplicate block")
			}
			x.blocks[i] = b
			leaves[i] = leaf1713(i, b)
		}
		if !verifyMulti1713(nleaves, leaves, r.multi(), c.root) {
			return nil, fmt.Errorf("chunk block proof")
		}
		if _, ok := out[c.sum]; ok {
			return nil, fmt.Errorf("duplicate chunk")
		}
		if _, ok := topLeaves[idx]; ok {
			return nil, fmt.Errorf("duplicate membership")
		}
		out[c.sum] = x
		topLeaves[idx] = c.hash()
	}
	top := r.multi()
	if r.bad || len(r.raw) != 0 || !verifyMulti1713(total, topLeaves, top, trusted) {
		return nil, fmt.Errorf("index commitment")
	}
	return out, nil
}
func supplement1713(commits []chunkCommit1713, top merkle1713, needed map[digest1713]map[int]bool, blockSize int) []byte {
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(commits)))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(needed)))
	var selected []int
	for i, c := range commits {
		ns := needed[c.sum]
		if ns == nil {
			continue
		}
		selected = append(selected, i)
		b = binary.LittleEndian.AppendUint32(b, uint32(i))
		b = append(b, c.sum[:]...)
		b = binary.LittleEndian.AppendUint32(b, uint32(c.n))
		b = append(b, c.root[:]...)
		ids := slices.Sorted(maps.Keys(ns))
		b = binary.LittleEndian.AppendUint32(b, uint32(len(ids)))
		for _, j := range ids {
			raw := c.raw[j*blockSize : min(c.n, (j+1)*blockSize)]
			b = binary.LittleEndian.AppendUint32(b, uint32(j))
			b = binary.LittleEndian.AppendUint32(b, uint32(len(raw)))
			b = append(b, raw...)
		}
		b = writeMulti1713(b, c.tree.proof(ids))
	}
	return writeMulti1713(b, top.proof(selected))
}
func visits1713(p *rangeProof1713, off, n int64, bsu int, needed map[digest1713]map[int]bool, auth map[digest1713]authBlocks1713) ([]byte, error) {
	out := make([]byte, n)
	bs := p.root.geo.block()
	for at := off; at < off+n; {
		block := uint64(at / bs)
		within := at % bs
		k := min(bs-within, off+n-at)
		row, e := p.row(block)
		if e != nil {
			return nil, e
		}
		if row.kind == volData {
			start := int64(row.off) + within
			end := min(int64(row.clen), start+k)
			for pos := start; pos < end; {
				sub := int(pos) / bsu
				inner := int(pos) % bsu
				n := min(int64(bsu-inner), end-pos)
				if needed != nil {
					if needed[row.sum] == nil {
						needed[row.sum] = map[int]bool{}
					}
					needed[row.sum][sub] = true
				}
				if auth != nil {
					x, ok := auth[row.sum]
					if !ok || x.n != int(row.clen) {
						return nil, fmt.Errorf("missing descriptor")
					}
					b := x.blocks[sub]
					if inner+int(n) > len(b) {
						return nil, fmt.Errorf("missing subunit")
					}
					copy(out[at-off+pos-start:at-off+pos-start+n], b[inner:inner+int(n)])
				}
				pos += n
			}
		}
		at += k
	}
	return out, nil
}
func TestBacklogNativeViewSubunitProof1713(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	for _, family := range []string{"source", "elf"} {
		path := "/tmp/zs-base207/zeros3.go"
		if family == "elf" {
			path = os.Getenv("ZEROS3_1713_ELF")
		}
		src, e := os.ReadFile(path)
		ok(e)
		head, e := s.VolumeCreate(64<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		w, e := s.VolumeOpenWriter(head.Volume, head.Gen)
		ok(e)
		for i := range 128 {
			off := int64(i*384) << 10
			b := src[(i%96)*(64<<10) : (i%96+1)*(64<<10)]
			_, e = w.WriteAt(b, off)
			ok(e)
		}
		head, e = w.Commit()
		ok(e)
		ok(w.Close())
		r, e := s.VolumeOpenReader(head.Volume, head.Gen)
		ok(e)
		rows, e := r.view.rows(0, r.root.geo.blocks(r.root.Size))
		ok(e)
		unique := map[digest1713]int{}
		for _, row := range rows {
			if row.kind == volData {
				unique[row.sum] = int(row.clen)
			}
		}
		if len(unique) < 16 {
			t.Fatal("actual inventory", len(unique))
		}
		rec, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "disk", Kind: "volume", ID: head.Volume, Generation: head.Gen}}}, nil)
		ok(e)
		m := rec.Members[0]
		if viewCut(rec.Members) != rec.Cut || m.Commitment != fmt.Sprintf("%x", r.root.commit[:]) {
			t.Fatal("actual root")
		}
		x, done, e := s.views.use(rec.View, nil)
		ok(e)
		ids := slices.Collect(maps.Keys(unique))
		slices.SortFunc(ids, func(a, b digest1713) int { return bytes.Compare(a[:], b[:]) })
		for _, bsu := range []int{4096, 16384} {
			start := time.Now()
			var commits []chunkCommit1713
			var topLeaves []digest1713
			var rawBytes, nodeBytes int64
			for _, id := range ids {
				b, e := s.casRead(id)
				ok(e)
				if len(b) != unique[id] || sha256.Sum256(b) != id {
					t.Fatal("inventory proof")
				}
				var leaves []digest1713
				for at := 0; at < len(b); at += bsu {
					leaves = append(leaves, leaf1713(at/bsu, b[at:min(len(b), at+bsu)]))
				}
				tr := tree1713(leaves)
				c := chunkCommit1713{id, len(b), tr.root(), b, tr}
				commits = append(commits, c)
				topLeaves = append(topLeaves, c.hash())
				rawBytes += int64(len(b))
				for _, level := range tr {
					nodeBytes += int64(len(level) * 32)
				}
			}
			top := tree1713(topLeaves)
			for _, level := range top {
				nodeBytes += int64(len(level) * 32)
			}
			build := time.Since(start)
			for _, kind := range []string{"clustered", "fragmented", "wide"} {
				var ranges []ViewRead
				for i := range 24 {
					off := int64(i*384) << 10
					n := int64(4096)
					switch kind {
					case "clustered":
						off = int64(i * 1024)
					case "fragmented":
						off += 1024
					case "wide":
						off += 2048
						n = 128 << 10
					}
					ranges = append(ranges, ViewRead{Path: m.Path, Offset: off, Length: n})
				}
				rr := httptest.NewRecorder()
				ok(x.read(rr, ranges))
				resp := rr.Body.Bytes()
				if len(resp) < 4 {
					t.Fatal("view")
				}
				hlen := int(binary.BigEndian.Uint32(resp))
				var h ViewReadHead
				ok(json.Unmarshal(resp[4:4+hlen], &h))
				actual := resp[4+hlen:]
				collector := &rangeProof1713{root: r.root, pieces: map[digest1713][]byte{}, nodes: map[digest1713]*volNode{}, runs: map[digest1713][]volRow{}, mapKeys: map[digest1713]bool{}, load: s.casRead}
				needed := map[digest1713]map[int]bool{}
				for i, q := range ranges {
					_, e = collector.read(q.Offset, h.Results[i].Length)
					ok(e)
					_, e = visits1713(collector, q.Offset, h.Results[i].Length, bsu, needed, nil)
					ok(e)
				}
				meta := map[digest1713][]byte{}
				for id := range collector.mapKeys {
					meta[id] = collector.pieces[id]
				}
				nativeWire := proofWire1713(r.root.raw, collector.pieces)
				metadata := proofWire1713(r.root.raw, meta)
				wire := supplement1713(commits, top, needed, bsu)
				start = time.Now()
				verified, e := openSupplement1713(wire, top.root(), bsu)
				ok(e)
				reader, e := proofOpen1713(metadata, m)
				ok(e)
				var out []byte
				for i, q := range ranges {
					b, e := visits1713(reader, q.Offset, h.Results[i].Length, bsu, nil, verified)
					ok(e)
					out = append(out, b...)
				}
				if !bytes.Equal(out, actual) {
					t.Fatal("subunit proof output")
				}
				bad := bytes.Clone(wire)
				bad[len(bad)-1] ^= 1
				if _, e := openSupplement1713(bad, top.root(), bsu); e == nil {
					t.Fatal("altered supplement")
				}
				t.Logf("subunit1713 family=%s leaf=%d kind=%s inventory=%d all_data=%d all_merkle_nodes=%d build_ns=%d request=%d native_proof=%d supplemental_total=%d metadata=%d selected_chunks=%d verify_ns=%d", family, bsu, kind, len(commits), rawBytes, nodeBytes, build.Nanoseconds(), len(actual), len(nativeWire), len(metadata)+len(wire)+32, len(metadata), len(needed), time.Since(start).Nanoseconds())
			}
		}
		done()
		ok(s.ViewEnd(rec.View, nil))
		ok(r.Close())
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
