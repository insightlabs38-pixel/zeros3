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

type rangeProof1705 struct {
	root                *VolumeRoot
	pieces              map[[32]byte][]byte
	load                func([32]byte) ([]byte, error) // nil on offline verifier
	nodes               map[[32]byte]*volNode
	runs                map[[32]byte][]volRow
	mapBytes, dataBytes int64
	skipRun             func(int, uint64) bool
}

func (p *rangeProof1705) get(sum [32]byte, n int, mapPiece bool) ([]byte, error) {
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
func (p *rangeProof1705) node(ref volRef, depth int) (*volNode, error) {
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
func (p *rangeProof1705) row(block uint64) (volRow, error) {
	for i := len(p.root.runs) - 1; i >= 0; i-- {
		if p.skipRun != nil && p.skipRun(i, block) {
			continue
		}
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
func (p *rangeProof1705) read(off, n int64) ([]byte, error) {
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
func proofWire1705(root []byte, pieces map[[32]byte][]byte) []byte {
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
func proofOpen1705(w []byte, m ViewMember) (*rangeProof1705, error) {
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
	p := &rangeProof1705{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}}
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
func TestBacklogNativeViewVolumeProof1705(t *testing.T) {
	for _, mode := range []string{"clustered-edits", "scattered-edits"} {
		t.Run(mode, func(t *testing.T) { runOverlayProof1705(t, mode) })
	}
}
func runOverlayProof1705(t *testing.T, mode string) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	// Real source and sparse holes with a many-node native tree, followed by
	// actual overlay runs and explicit zero/discard edits.
	head, e := s.VolumeCreate(64<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(head.Volume, head.Gen)
	ok(e)
	for i := range 128 {
		off := int64(i*384) << 10
		b := source[(i%96)*(64<<10) : (i%96+1)*(64<<10)]
		n, e := w.WriteAt(b, off)
		ok(e)
		if n != len(b) {
			t.Fatal("write")
		}
	}
	head, e = w.Commit()
	ok(e)
	ok(w.Close())
	// Decreasing run lengths prevent automatic small-run coalescing.
	for phase, count := range []int{256, 64, 16, 4, 1} {
		w, e = s.VolumeOpenWriter(head.Volume, head.Gen)
		ok(e)
		for j := range count {
			block := uint64(phase*2048 + j*3)
			if mode == "scattered-edits" {
				block = uint64((phase*613 + j*67) % (64 << 20 / 4096))
			}
			data := source[(j%384)*4096 : (j%384+1)*4096]
			_, e = w.WriteAt(data, int64(block)*4096)
			ok(e)
		}
		head, e = w.Commit()
		ok(e)
		ok(w.Close())
	}
	if len(head.runs) < 3 {
		t.Fatalf("expected actual multiple runs, got %d", len(head.runs))
	}
	for _, gen := range []uint64{head.Gen} {
		r, e := s.VolumeRootAt(head.Volume, gen)
		ok(e)
		q := ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "disk", Kind: "volume", ID: head.Volume, Generation: gen}}}
		result, e := s.ViewOpen(q, nil)
		ok(e)
		if len(result.Members) != 1 || viewCut(result.Members) != result.Cut || result.Members[0].Commitment != fmt.Sprintf("%x", r.Commitment()) {
			t.Fatal("actual view cut")
		}
		m := result.Members[0]
		x, done, e := s.views.use(result.View, nil)
		ok(e)
		for _, pattern := range []string{"clustered", "fragmented", "holes", "wide"} {
			var reads []ViewRead
			for i := range 24 {
				off := int64(i*384) << 10
				n := int64(4096)
				switch pattern {
				case "clustered":
					off = int64(i * 1024)
				case "fragmented":
					off += 1024
				case "holes":
					off += 160 << 10
				case "wide":
					off += 2048
					n = 128 << 10
				}
				reads = append(reads, ViewRead{Path: m.Path, Offset: off, Length: n})
			}
			rec := httptest.NewRecorder()
			ok(x.read(rec, reads))
			response := rec.Body.Bytes()
			if len(response) < 4 {
				t.Fatal("view frame")
			}
			n := int(binary.BigEndian.Uint32(response))
			var h ViewReadHead
			ok(json.Unmarshal(response[4:4+n], &h))
			if h.Cut != result.Cut || len(h.Results) != len(reads) {
				t.Fatal("view identity")
			}
			raw := response[4+n:]
			p := &rangeProof1705{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}, load: func(sum [32]byte) ([]byte, error) { return s.casRead(sum) }}
			t0 := time.Now()
			individual := 0
			var expected []byte
			for i, q := range reads {
				b, e := p.read(q.Offset, h.Results[i].Length)
				ok(e)
				expected = append(expected, b...)
				single := &rangeProof1705{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}, load: p.load}
				_, e = single.read(q.Offset, h.Results[i].Length)
				ok(e)
				individual += len(proofWire1705(r.raw, single.pieces))
			}
			if !bytes.Equal(expected, raw) {
				t.Fatal("native actual output")
			}
			wire := proofWire1705(r.raw, p.pieces)
			gather := time.Since(t0)
			start := time.Now()
			v, e := proofOpen1705(wire, m)
			ok(e)
			var decoded []byte
			for i, q := range reads {
				b, e := v.read(q.Offset, h.Results[i].Length)
				ok(e)
				decoded = append(decoded, b...)
			}
			if !bytes.Equal(decoded, raw) {
				t.Fatal("independent proof exact")
			}
			t.Logf("view1705 gen=%d runs=%d tree=%d pattern=%s requested=%d map=%d chunks=%d proof=%d per_range_sum=%d entries=%d gather_ns=%d verify_ns=%d", gen, len(r.runs), r.tree.n, pattern, len(raw), p.mapBytes, p.dataBytes, len(wire), individual, len(p.pieces), gather.Nanoseconds(), time.Since(start).Nanoseconds())
			// Hypothetical root-committed summaries: measure actual encoded
			// occupancy representation and bytes saved, but do not call this a
			// proof against the incumbent native root commitment.
			for _, region := range []uint64{0, 16, 256, 4096} {
				summaries := make([]map[uint64]bool, len(r.runs))
				var header []byte
				for i, ref := range r.runs {
					rows, e := s.volRunRows(ref, r.geo)
					ok(e)
					if region == 0 {
						header = binary.AppendUvarint(header, rows[0].start)
						header = binary.AppendUvarint(header, rows[len(rows)-1].end())
						// membership via bounds below; store endpoint pair as synthetic index
						summaries[i] = map[uint64]bool{rows[0].start: true, rows[len(rows)-1].end(): true}
					} else {
						seen := map[uint64]bool{}
						for _, row := range rows {
							for j := row.start / region; j <= (row.end()-1)/region; j++ {
								seen[j] = true
							}
						}
						ids := slices.Sorted(maps.Keys(seen))
						header = binary.AppendUvarint(header, uint64(len(ids)))
						prior := uint64(0)
						for _, id := range ids {
							header = binary.AppendUvarint(header, id-prior)
							prior = id
						}
						summaries[i] = seen
					}
				}
				skip := func(i int, b uint64) bool {
					v := summaries[i]
					if region != 0 {
						return !v[b/region]
					}
					ids := slices.Sorted(maps.Keys(v))
					return b < ids[0] || b >= ids[len(ids)-1]
				}
				pp := &rangeProof1705{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}, load: p.load, skipRun: skip}
				var got []byte
				for i, q := range reads {
					b, e := pp.read(q.Offset, h.Results[i].Length)
					ok(e)
					got = append(got, b...)
				}
				if !bytes.Equal(got, raw) {
					t.Fatal("hypothetical summary exact")
				}
				reduced := proofWire1705(r.raw, pp.pieces)
				t.Logf("overlay1705 mode=%s runs=%d pattern=%s region_blocks=%d summary_bytes=%d incumbent_map=%d reduced_map=%d incumbent_proof=%d reduced_plus_summary=%d", mode, len(r.runs), pattern, region, len(header), p.mapBytes, pp.mapBytes, len(wire), len(reduced)+len(header))
			}

			// Reference refuses malformed proof and mismatched trusted commitment.
			bad := bytes.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, e := proofOpen1705(bad, m); e == nil {
				t.Fatal("changed proof accepted")
			}
			wrong := m
			wrong.Generation++
			if _, e := proofOpen1705(wire, wrong); e == nil {
				t.Fatal("wrong generation")
			}
		}
		done()
		ok(s.ViewEnd(result.View, nil))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
