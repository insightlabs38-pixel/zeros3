package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type rangeProof1703 struct {
	root                *VolumeRoot
	pieces              map[[32]byte][]byte
	load                func([32]byte) ([]byte, error) // nil on offline verifier
	nodes               map[[32]byte]*volNode
	runs                map[[32]byte][]volRow
	mapBytes, dataBytes int64
}

func (p *rangeProof1703) get(sum [32]byte, n int, mapPiece bool) ([]byte, error) {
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
func (p *rangeProof1703) node(ref volRef, depth int) (*volNode, error) {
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
func (p *rangeProof1703) row(block uint64) (volRow, error) {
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
func (p *rangeProof1703) read(off, n int64) ([]byte, error) {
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
func proofWire1703(root []byte, pieces map[[32]byte][]byte) []byte {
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
func proofOpen1703(w []byte, m ViewMember) (*rangeProof1703, error) {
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
	p := &rangeProof1703{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}}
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
func TestBacklogNativeViewVolumeProof1703(t *testing.T) {
	for _, family := range []string{"source", "elf"} {
		t.Run(family, func(t *testing.T) { runViewVolumeProof1703(t, family) })
	}
}
func runViewVolumeProof1703(t *testing.T, family string) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	path := "/tmp/zs-base207/zeros3.go"
	if family == "elf" {
		path = os.Getenv("ZEROS3_1703_ELF")
	}
	source, e := os.ReadFile(path)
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
	for i := range 5 {
		w, e = s.VolumeOpenWriter(head.Volume, head.Gen)
		ok(e)
		_, e = w.WriteAt(source[i*(4096):(i+1)*4096], int64(i*384)<<10)
		ok(e)
		ok(w.WriteZeroes(int64(i*384+64)<<10, 4096))
		ok(w.Discard(int64(i*384+8)<<10, 4096))
		head, e = w.Commit()
		ok(e)
		ok(w.Close())
	}
	for _, gen := range []uint64{2, head.Gen} {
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
			p := &rangeProof1703{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}, load: func(sum [32]byte) ([]byte, error) { return s.casRead(sum) }}
			t0 := time.Now()
			individual := 0
			var expected []byte
			for i, q := range reads {
				b, e := p.read(q.Offset, h.Results[i].Length)
				ok(e)
				expected = append(expected, b...)
				single := &rangeProof1703{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*volNode{}, runs: map[[32]byte][]volRow{}, load: p.load}
				_, e = single.read(q.Offset, h.Results[i].Length)
				ok(e)
				individual += len(proofWire1703(r.raw, single.pieces))
			}
			if !bytes.Equal(expected, raw) {
				t.Fatal("native actual output")
			}
			wire := proofWire1703(r.raw, p.pieces)
			gather := time.Since(t0)
			start := time.Now()
			v, e := proofOpen1703(wire, m)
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
			t.Logf("view1703 gen=%d runs=%d tree=%d pattern=%s requested=%d map=%d chunks=%d proof=%d per_range_sum=%d entries=%d gather_ns=%d verify_ns=%d", gen, len(r.runs), r.tree.n, pattern, len(raw), p.mapBytes, p.dataBytes, len(wire), individual, len(p.pieces), gather.Nanoseconds(), time.Since(start).Nanoseconds())
			for _, level := range []int{flate.BestSpeed, flate.DefaultCompression} {
				for trial := range 3 {
					runtime.GC()
					var b bytes.Buffer
					// Send exactly decoded length plus a lossless compressed stream.
					// No separate raw view response payload: verifier derives bytes.
					t0 := time.Now()
					b.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(wire))))
					fw, e := flate.NewWriter(&b, level)
					ok(e)
					_, e = fw.Write(wire)
					ok(e)
					ok(fw.Close())
					enc := time.Since(t0)
					start := time.Now()
					body := b.Bytes()
					declared := binary.LittleEndian.Uint64(body)
					if declared != uint64(len(wire)) || declared > 64<<20 {
						t.Fatal("proof envelope")
					}
					fr := flate.NewReader(bytes.NewReader(body[8:]))
					decodedWire, e := io.ReadAll(io.LimitReader(fr, int64(declared)+1))
					ce := fr.Close()
					ok(e)
					ok(ce)
					if uint64(len(decodedWire)) != declared || !bytes.Equal(decodedWire, wire) {
						t.Fatal("lossless proof envelope")
					}
					verifier, e := proofOpen1703(decodedWire, m)
					ok(e)
					var reconstructed []byte
					for i, q := range reads {
						v, e := verifier.read(q.Offset, h.Results[i].Length)
						ok(e)
						reconstructed = append(reconstructed, v...)
					}
					if !bytes.Equal(reconstructed, raw) {
						t.Fatal("compressed proof output")
					}
					t.Logf("compressed1703 family=%s gen=%d pattern=%s trial=%d level=%d requested=%d raw_proof=%d compressed=%d encode_ns=%d decode_verify_ns=%d", family, gen, pattern, trial, level, len(raw), len(wire), b.Len(), enc.Nanoseconds(), time.Since(start).Nanoseconds())
				}
			}

			// Reference refuses malformed proof and mismatched trusted commitment.
			bad := bytes.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, e := proofOpen1703(bad, m); e == nil {
				t.Fatal("changed proof accepted")
			}
			wrong := m
			wrong.Generation++
			if _, e := proofOpen1703(wire, wrong); e == nil {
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
