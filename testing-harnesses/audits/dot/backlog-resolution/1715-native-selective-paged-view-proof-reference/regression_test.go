package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func proofWire1715(root []byte, pieces map[[32]byte][]byte) []byte {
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

type snapProof1715 struct {
	catalog               *snapCatalog
	desc                  *snapshotDescriptorV1
	pieces                map[[32]byte][]byte
	load                  func([32]byte) ([]byte, error)
	manifest              func(string, [32]byte) ([]byte, error)
	nodes                 map[[32]byte]*ftNode
	maps, manifests, data int64
}

func (p *snapProof1715) get(sum [32]byte, n int, kind int, id string) ([]byte, error) {
	if b, ok := p.pieces[sum]; ok {
		if n >= 0 && len(b) != n {
			return nil, fmt.Errorf("proof length")
		}
		return b, nil
	}
	if p.load == nil {
		return nil, fmt.Errorf("proof missing")
	}
	var b []byte
	var e error
	if kind == 1 {
		b, e = p.manifest(id, sum)
	} else {
		b, e = p.load(sum)
	}
	if e != nil {
		return nil, e
	}
	if n >= 0 && len(b) != n || sha256.Sum256(b) != sum {
		return nil, fmt.Errorf("proof bytes")
	}
	p.pieces[sum] = b
	switch kind {
	case 0:
		p.maps += int64(len(b))
	case 1:
		p.manifests += int64(len(b))
	case 2:
		p.data += int64(len(b))
	}
	return b, nil
}
func (p *snapProof1715) entry(key string) (snapshotEntryV1, bool, error) {
	if p.catalog == nil {
		d := p.desc
		i, ok := slices.BinarySearchFunc(d.Entries, key, func(e snapshotEntryV1, k string) int { return strings.Compare(e.Key, k) })
		if !ok {
			return snapshotEntryV1{}, false, nil
		}
		return d.Entries[i], true, nil
	}
	for ref := p.catalog.tree; ref.n > 0; {
		node := p.nodes[ref.sum]
		if node == nil {
			b, e := p.get(ref.sum, int(ref.n), 0, "")
			if e != nil {
				return snapshotEntryV1{}, false, e
			}
			node, e = snapMap.parse(b, ref.level)
			if e != nil {
				return snapshotEntryV1{}, false, e
			}
			p.nodes[ref.sum] = node
		}
		if ref.level == 0 {
			i, ok := slices.BinarySearch(node.keys, key)
			if !ok {
				return snapshotEntryV1{}, false, nil
			}
			r, e := snapDecodeRow(node.vals[i])
			return r.entry(key), e == nil, e
		}
		if len(node.keys) == 0 || key < node.keys[0] {
			break
		}
		ref = node.kids[node.at(key)]
	}
	return snapshotEntryV1{}, false, nil
}
func (p *snapProof1715) read(key string, off, n int64) ([]byte, bool, error) {
	entry, yes, e := p.entry(key)
	if e != nil || !yes {
		return nil, yes, e
	}
	if off < 0 || n < 0 {
		return nil, false, fmt.Errorf("range")
	}
	n = max(0, min(n, entry.Size-off))
	out := make([]byte, n)
	if n == 0 {
		return out, true, nil
	}
	sum, e := decodeHexSHA256(entry.ManifestSHA256)
	if e != nil {
		return nil, false, e
	}
	raw, e := p.get(sum, -1, 1, entry.ManifestUUID)
	if e != nil {
		return nil, false, e
	}
	if len(raw) > maxManifestBin {
		return nil, false, fmt.Errorf("manifest budget")
	}
	var m manifestV1
	if isPagedManifest(raw) {
		m, _, e = expandManifest(raw, true, true, nil, func(r *listRef) ([]byte, error) { return p.get(r.sum, int(r.n), 0, "") }, nil)
	} else {
		e = unmarshalManifest(raw, &m)
	}
	if e != nil || m.ManifestUUID != entry.ManifestUUID || m.TotalLength != entry.Size {
		return nil, false, fmt.Errorf("native manifest identity %v", e)
	}
	pos := int64(0)
	for _, ref := range m.Chunks {
		if ref.Length <= 0 || ref.Length > m.TotalLength-pos {
			return nil, false, fmt.Errorf("manifest geometry")
		}
		end := pos + ref.Length
		lo, hi := max(off, pos), min(off+n, end)
		if lo < hi {
			d, e := decodeHexSHA256(ref.SHA256)
			if e != nil {
				return nil, false, e
			}
			b, e := p.get(d, int(ref.Length), 2, "")
			if e != nil {
				return nil, false, e
			}
			copy(out[lo-off:hi-off], b[lo-pos:hi-pos])
		}
		pos = end
	}
	if pos != m.TotalLength {
		return nil, false, fmt.Errorf("manifest length")
	}
	return out, true, nil
}
func proofRoot1715(raw []byte, m ViewMember) (*snapProof1715, error) {
	if m.Kind != "snapshot" || m.Commitment != fmt.Sprintf("%x", sha256.Sum256(raw)) {
		return nil, fmt.Errorf("trusted snapshot commitment")
	}
	p := &snapProof1715{pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}}
	if c, e := parseSnapCatalog(raw); e == nil {
		if c.id != m.ID || c.bucket != m.Bucket || c.prefix != m.Prefix {
			return nil, fmt.Errorf("catalog identity")
		}
		p.catalog = c
		return p, nil
	}
	d, e := decodeSnapshotDescriptor(raw)
	if e != nil {
		return nil, e
	}
	if d.SnapshotID != m.ID || d.SourceBucket != m.Bucket || d.SourcePrefix != m.Prefix {
		return nil, fmt.Errorf("descriptor identity")
	}
	p.desc = &d
	return p, nil
}
func proofOpen1715(w []byte, m ViewMember) (*snapProof1715, error) {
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
	n, e := num()
	if e != nil {
		return nil, e
	}
	raw, e := take(n)
	if e != nil {
		return nil, e
	}
	p, e := proofRoot1715(raw, m)
	if e != nil {
		return nil, e
	}
	count, e := num()
	if e != nil || count > len(w)/36 {
		return nil, fmt.Errorf("proof count")
	}
	for range count {
		b, e := take(32)
		if e != nil {
			return nil, e
		}
		id := [32]byte(b)
		sz, e := num()
		if e != nil || sz <= 0 || sz > max(maxManifestBin, cdcMaxChunkSize) {
			return nil, fmt.Errorf("proof length")
		}
		b, e = take(sz)
		if e != nil {
			return nil, e
		}
		if _, ok := p.pieces[id]; ok || sha256.Sum256(b) != id {
			return nil, fmt.Errorf("proof duplicate/hash")
		}
		p.pieces[id] = b
	}
	if len(w) != 0 {
		return nil, fmt.Errorf("trailing proof bytes")
	}
	return p, nil
}

func (p *snapProof1715) readSelected(key string, off, n int64) ([]byte, bool, error) {
	entry, yes, e := p.entry(key)
	if e != nil || !yes {
		return nil, yes, e
	}
	if off < 0 || n < 0 {
		return nil, false, fmt.Errorf("range")
	}
	n = max(0, min(n, entry.Size-off))
	if n == 0 {
		return []byte{}, true, nil
	}
	sum, e := decodeHexSHA256(entry.ManifestSHA256)
	if e != nil {
		return nil, false, e
	}
	raw, e := p.get(sum, -1, 1, entry.ManifestUUID)
	if e != nil {
		return nil, false, e
	}
	if !isPagedManifest(raw) {
		return p.read(key, off, n)
	}
	m, tail, e := decodePagedManifest(raw, false, true, nil)
	if e != nil || m.ManifestUUID != entry.ManifestUUID || m.TotalLength != entry.Size {
		return nil, false, fmt.Errorf("paged identity %v", e)
	}
	out := make([]byte, n)
	copied := int64(0)
	var first error
	consume := func(rows []byte, at int64) {
		if first != nil {
			return
		}
		for len(rows) > 0 {
			if len(rows) < manifestBinChunk {
				first = fmt.Errorf("row geometry")
				return
			}
			length := int64(binary.LittleEndian.Uint32(rows[32:]))
			if length <= 0 || length > m.TotalLength-at {
				first = fmt.Errorf("chunk geometry")
				return
			}
			end := at + length
			lo, hi := max(off, at), min(off+n, end)
			if hi > lo {
				data, e := p.get([32]byte(rows[:32]), int(length), 2, "")
				if e != nil {
					first = e
					return
				}
				copied += int64(copy(out[lo-off:hi-off], data[lo-at:hi-at]))
			}
			at = end
			rows = rows[manifestBinChunk:]
		}
	}
	l := &m.pages.list
	if off < l.bytes {
		e = listWalk(l, 0, off, min(off+n, l.bytes), func(r *listRef) ([]byte, error) { return p.get(r.sum, int(r.n), 0, "") }, func(r *listRef, _, rows []byte, at int64, err error) {
			if err == nil && r.level == 0 {
				consume(rows, at)
			}
		})
		if e != nil {
			return nil, false, e
		}
	}
	if off+n > l.bytes {
		consume(tail, l.bytes)
	}
	if first != nil {
		return nil, false, first
	}
	if copied != n {
		return nil, false, fmt.Errorf("coverage %d/%d", copied, n)
	}
	return out, true, nil
}

func TestBacklogNativeSelectivePagedViewProof1715(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeManifestPages = true
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(s.CreateBucket("fixture"))
	var sources []ComposeSource
	for i := range 512 {
		k := fmt.Sprintf("source-%04d", i)
		_, e = s.PutObject("fixture", k, src[i*4096:(i+1)*4096], "", nil)
		ok(e)
		sources = append(sources, ComposeSource{Bucket: "fixture", Key: k})
	}
	for _, count := range []int{520, 8192, 32768} {
		key := fmt.Sprintf("large-%d", count)
		req := ComposeRequest{Version: 2, Bucket: "fixture", Key: key, Sources: sources, CutAtRanges: true}
		state := uint64(1715)
		for range count {
			state = state*6364136223846793005 + 1442695040888963407
			j := int(state>>32) % len(sources)
			req.Ranges = append(req.Ranges, ComposeRange{Source: &j})
		}
		_, e = s.Compose(context.Background(), req)
		ok(e)
		ob, e := s.lookupObject("fixture", key)
		ok(e)
		raw, e := s.loadManifestBytes(ob.manifestUUID, ob.manifestSHA256)
		ok(e)
		if !isPagedManifest(raw) {
			t.Fatal("expected actual paged manifest", count)
		}
		m, tail, e := decodePagedManifest(raw, false, true, nil)
		ok(e)
		t.Logf("paged1715 rows=%d level=%d treeRows=%d tailRows=%d total=%d", count, m.pages.list.level, m.pages.list.rows, len(tail)/manifestBinChunk, m.TotalLength)
		v, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, nil)
		ok(e)
		member := v.Members[0]
		cat, e := s.snapCatalogAt(member.ID)
		ok(e)
		var root []byte
		if cat != nil {
			root = cat.raw
		} else {
			_, root, e = s.readSnapshotFrame(member.ID)
			ok(e)
		}
		f, e := s.SnapshotOpenFile(member.ID, key)
		ok(e)
		type rangeQ struct{ off, n int64 }
		for _, kind := range []string{"cluster", "distributed", "tail", "wide"} {
			var queries []rangeQ
			for i := range 24 {
				q := rangeQ{int64(i*4096 + 13), 4096}
				switch kind {
				case "cluster":
					q.off += int64(count/2) * 4096
				case "distributed":
					q.off = int64(i)*m.TotalLength/24 + 13
				case "tail":
					q.off = max(0, m.pages.list.bytes-48*1024) + int64(i*4096+13)
				case "wide":
					q.off = int64(i) * m.TotalLength / 24
					q.n = m.TotalLength / 24
				}
				if q.off < m.TotalLength {
					queries = append(queries, q)
				}
			}
			for _, selected := range []bool{false, true} {
				p, e := proofRoot1715(root, member)
				ok(e)
				p.load = s.casRead
				p.manifest = s.loadManifestBytes
				read := func(p *snapProof1715, q rangeQ) ([]byte, bool, error) {
					if selected {
						return p.readSelected(key, q.off, q.n)
					}
					return p.read(key, q.off, q.n)
				}
				var want []byte
				buildStart := time.Now()
				for _, q := range queries {
					b, yes, e := read(p, q)
					ok(e)
					if !yes {
						t.Fatal("missing")
					}
					actual := make([]byte, min(q.n, m.TotalLength-q.off))
					n, e := f.ReadAt(actual, q.off)
					if n != len(actual) || e != nil && e != io.EOF || !bytes.Equal(b, actual) {
						t.Fatal("native body equality", count, kind, selected)
					}
					want = append(want, actual...)
				}
				wire := proofWire1715(root, p.pieces)
				buildElapsed := time.Since(buildStart)
				verifyStart := time.Now()
				offline, e := proofOpen1715(wire, member)
				ok(e)
				var got []byte
				for _, q := range queries {
					b, yes, e := read(offline, q)
					ok(e)
					if !yes {
						t.Fatal("offline missing")
					}
					got = append(got, b...)
				}
				if !bytes.Equal(want, got) {
					t.Fatal("offline body equality")
				}
				t.Logf("paged1715 rows=%d mode=%s selected=%v request=%d map_list=%d manifest=%d data=%d wire=%d entries=%d build_and_compare_ns=%d verify_ns=%d", count, kind, selected, len(want), p.maps, p.manifests, p.data, len(wire), len(p.pieces), buildElapsed.Nanoseconds(), time.Since(verifyStart).Nanoseconds())
			}
		}
		ok(s.ViewEnd(v.View, nil))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
