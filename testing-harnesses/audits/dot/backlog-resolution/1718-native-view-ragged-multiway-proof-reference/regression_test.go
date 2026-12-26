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

type rangeProof1718 struct {
	root                *VolumeRoot
	pieces              map[[32]byte][]byte
	load                func([32]byte) ([]byte, error) // nil on offline verifier
	nodes               map[[32]byte]*volNode
	runs                map[[32]byte][]volRow
	mapBytes, dataBytes int64
	mapKeys             map[[32]byte]bool
}

func (p *rangeProof1718) get(sum [32]byte, n int, mapPiece bool) ([]byte, error) {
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
func (p *rangeProof1718) node(ref volRef, depth int) (*volNode, error) {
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
func (p *rangeProof1718) row(block uint64) (volRow, error) {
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
func (p *rangeProof1718) read(off, n int64) ([]byte, error) {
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
func proofWire1718(root []byte, pieces map[[32]byte][]byte) []byte {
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
func proofOpen1718(w []byte, m ViewMember) (*rangeProof1718, error) {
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
	p := &rangeProof1718{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}}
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

type digest1718 = [32]byte
type merkle1718 struct {
	levels [][]digest1718
	arity  int
}
type merklePos1718 struct{ level, index int }

func hashGroup1718(arity int, children []digest1718) digest1718 {
	h := sha256.New()
	h.Write([]byte{1, byte(arity), byte(len(children))})
	for _, d := range children {
		h.Write(d[:])
	}
	var out digest1718
	copy(out[:], h.Sum(nil))
	return out
}
func leaf1718(i int, b []byte) digest1718 {
	h := sha256.New()
	h.Write([]byte{0})
	var n [8]byte
	binary.LittleEndian.PutUint32(n[:], uint32(i))
	binary.LittleEndian.PutUint32(n[4:], uint32(len(b)))
	h.Write(n[:])
	h.Write(b)
	var d digest1718
	copy(d[:], h.Sum(nil))
	return d
}
func tree1718(leaves []digest1718, arity int) merkle1718 {
	base := slices.Clone(leaves)
	t := merkle1718{[][]digest1718{base}, arity}
	for len(base) > 1 {
		out := make([]digest1718, (len(base)+arity-1)/arity)
		for i := range out {
			out[i] = hashGroup1718(arity, base[i*arity:min(len(base), (i+1)*arity)])
		}
		t.levels = append(t.levels, out)
		base = out
	}
	return t
}
func (t merkle1718) root() digest1718 { return t.levels[len(t.levels)-1][0] }
func (t merkle1718) proof(ids []int) map[merklePos1718]digest1718 {
	curr := map[int]bool{}
	for _, i := range ids {
		curr[i] = true
	}
	out := map[merklePos1718]digest1718{}
	for level := 0; level < len(t.levels)-1; level++ {
		next := map[int]bool{}
		for i := range curr {
			g := i / t.arity
			if next[g] {
				continue
			}
			next[g] = true
			for j := g * t.arity; j < min(len(t.levels[level]), (g+1)*t.arity); j++ {
				if !curr[j] {
					out[merklePos1718{level, j}] = t.levels[level][j]
				}
			}
		}
		curr = next
	}
	return out
}
func writeMulti1718(b []byte, m map[merklePos1718]digest1718) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(m)))
	pos := slices.Collect(maps.Keys(m))
	slices.SortFunc(pos, func(a, b merklePos1718) int {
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
func verifyMulti1718(n int, leaves map[int]digest1718, proof map[merklePos1718]digest1718, want digest1718, arity int) bool {
	if n < 1 || len(leaves) == 0 || arity < 2 || arity > 128 {
		return false
	}
	curr := maps.Clone(leaves)
	for i := range curr {
		if i < 0 || i >= n {
			return false
		}
	}
	used := 0
	width := n
	for level := 0; width > 1; level++ {
		next := map[int]digest1718{}
		for i := range curr {
			group := i / arity
			if _, ok := next[group]; ok {
				continue
			}
			children := make([]digest1718, 0, min(width-group*arity, arity))
			for j := group * arity; j < min(width, (group+1)*arity); j++ {
				v, ok := curr[j]
				if !ok {
					v, ok = proof[merklePos1718{level, j}]
					if !ok {
						return false
					}
					used++
				}
				children = append(children, v)
			}
			next[group] = hashGroup1718(arity, children)
		}
		curr = next
		width = (width + arity - 1) / arity
	}
	return len(curr) == 1 && curr[0] == want && used == len(proof)
}

type chunkCommit1718 struct {
	sum  digest1718
	n    int
	root digest1718
	raw  []byte
	tree merkle1718
}

func (c chunkCommit1718) hash() digest1718 {
	var b [69]byte
	b[0] = 3
	copy(b[1:], c.sum[:])
	binary.LittleEndian.PutUint32(b[33:], uint32(c.n))
	copy(b[37:], c.root[:])
	return sha256.Sum256(b[:])
}

type proofRead1718 struct {
	raw []byte
	bad bool
}

func (r *proofRead1718) take(n int) []byte {
	if n < 0 || n > len(r.raw) {
		r.bad = true
		return nil
	}
	b := r.raw[:n]
	r.raw = r.raw[n:]
	return b
}
func (r *proofRead1718) num() int {
	b := r.take(4)
	if len(b) != 4 {
		return 0
	}
	return int(binary.LittleEndian.Uint32(b))
}
func (r *proofRead1718) digest() digest1718 { var d digest1718; copy(d[:], r.take(32)); return d }
func (r *proofRead1718) multi() map[merklePos1718]digest1718 {
	out := map[merklePos1718]digest1718{}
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
		p := merklePos1718{int(l[0]), r.num()}
		d := r.digest()
		if _, old := out[p]; old {
			r.bad = true
		}
		out[p] = d
	}
	return out
}

type authBlocks1718 struct {
	n      int
	blocks map[int][]byte
}

func openSupplement1718(w []byte, trusted digest1718, blockSize, arity int) (map[digest1718]authBlocks1718, error) {
	r := &proofRead1718{raw: w}
	total, count := r.num(), r.num()
	if total < 1 || count < 1 || count > total || count > len(w)/72 {
		return nil, fmt.Errorf("supplement geometry")
	}
	topLeaves := map[int]digest1718{}
	out := map[digest1718]authBlocks1718{}
	for range count {
		idx := r.num()
		c := chunkCommit1718{sum: r.digest(), n: r.num(), root: r.digest()}
		if c.n <= 0 || c.n > cdcMaxChunkSize || idx < 0 || idx >= total {
			return nil, fmt.Errorf("chunk descriptor")
		}
		nleaves := (c.n + blockSize - 1) / blockSize
		nb := r.num()
		if nb < 1 || nb > nleaves {
			return nil, fmt.Errorf("selected block count")
		}
		x := authBlocks1718{n: c.n, blocks: map[int][]byte{}}
		leaves := map[int]digest1718{}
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
			leaves[i] = leaf1718(i, b)
		}
		if !verifyMulti1718(nleaves, leaves, r.multi(), c.root, arity) {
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
	if r.bad || len(r.raw) != 0 || !verifyMulti1718(total, topLeaves, top, trusted, arity) {
		return nil, fmt.Errorf("index commitment")
	}
	return out, nil
}
func supplement1718(commits []chunkCommit1718, top merkle1718, needed map[digest1718]map[int]bool, blockSize int) []byte {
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
		b = writeMulti1718(b, c.tree.proof(ids))
	}
	return writeMulti1718(b, top.proof(selected))
}
func visits1718(p *rangeProof1718, off, n int64, bsu int, needed map[digest1718]map[int]bool, auth map[digest1718]authBlocks1718) ([]byte, error) {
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
func TestBacklogNativeViewSubunitProof1718(t *testing.T) {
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
			path = os.Getenv("ZEROS3_1718_ELF")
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
		unique := map[digest1718]int{}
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
		slices.SortFunc(ids, func(a, b digest1718) int { return bytes.Compare(a[:], b[:]) })
		for _, arity := range []int{2, 4, 8, 16, 128} {
			bsu := 4096
			start := time.Now()
			var commits []chunkCommit1718
			var topLeaves []digest1718
			var rawBytes, nodeBytes int64
			for _, id := range ids {
				b, e := s.casRead(id)
				ok(e)
				if len(b) != unique[id] || sha256.Sum256(b) != id {
					t.Fatal("inventory proof")
				}
				var leaves []digest1718
				for at := 0; at < len(b); at += bsu {
					leaves = append(leaves, leaf1718(at/bsu, b[at:min(len(b), at+bsu)]))
				}
				tr := tree1718(leaves, arity)
				c := chunkCommit1718{id, len(b), tr.root(), b, tr}
				commits = append(commits, c)
				topLeaves = append(topLeaves, c.hash())
				rawBytes += int64(len(b))
				for _, level := range tr.levels {
					nodeBytes += int64(len(level) * 32)
				}
			}
			top := tree1718(topLeaves, arity)
			for _, level := range top.levels {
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
				collector := &rangeProof1718{root: r.root, pieces: map[digest1718][]byte{}, nodes: map[digest1718]*volNode{}, runs: map[digest1718][]volRow{}, mapKeys: map[digest1718]bool{}, load: s.casRead}
				needed := map[digest1718]map[int]bool{}
				for i, q := range ranges {
					_, e = collector.read(q.Offset, h.Results[i].Length)
					ok(e)
					_, e = visits1718(collector, q.Offset, h.Results[i].Length, bsu, needed, nil)
					ok(e)
				}
				meta := map[digest1718][]byte{}
				for id := range collector.mapKeys {
					meta[id] = collector.pieces[id]
				}
				nativeWire := proofWire1718(r.root.raw, collector.pieces)
				metadata := proofWire1718(r.root.raw, meta)
				wire := supplement1718(commits, top, needed, bsu)
				start = time.Now()
				verified, e := openSupplement1718(wire, top.root(), bsu, arity)
				ok(e)
				reader, e := proofOpen1718(metadata, m)
				ok(e)
				var out []byte
				for i, q := range ranges {
					b, e := visits1718(reader, q.Offset, h.Results[i].Length, bsu, nil, verified)
					ok(e)
					out = append(out, b...)
				}
				if !bytes.Equal(out, actual) {
					t.Fatal("subunit proof output")
				}
				bad := bytes.Clone(wire)
				bad[len(bad)-1] ^= 1
				if _, e := openSupplement1718(bad, top.root(), bsu, arity); e == nil {
					t.Fatal("altered supplement")
				}
				t.Logf("subunit1718 family=%s arity=%d leaf=%d kind=%s inventory=%d all_data=%d all_merkle_nodes=%d build_ns=%d request=%d native_proof=%d supplemental_total=%d metadata=%d selected_chunks=%d verify_ns=%d", family, arity, bsu, kind, len(commits), rawBytes, nodeBytes, build.Nanoseconds(), len(actual), len(nativeWire), len(metadata)+len(wire)+32, len(metadata), len(needed), time.Since(start).Nanoseconds())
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
