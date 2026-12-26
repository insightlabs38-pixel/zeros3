package main

import (
	"bytes"
	"context"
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
	"strings"
	"testing"
	"time"
)

func proofWire1712(root []byte, pieces map[[32]byte][]byte) []byte {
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

type snapProof1712 struct {
	catalog               *snapCatalog
	desc                  *snapshotDescriptorV1
	pieces                map[[32]byte][]byte
	load                  func([32]byte) ([]byte, error)
	manifest              func(string, [32]byte) ([]byte, error)
	nodes                 map[[32]byte]*ftNode
	maps, manifests, data int64
}

func (p *snapProof1712) get(sum [32]byte, n int, kind int, id string) ([]byte, error) {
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
func (p *snapProof1712) entry(key string) (snapshotEntryV1, bool, error) {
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
func (p *snapProof1712) read(key string, off, n int64) ([]byte, bool, error) {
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
func proofRoot1712(raw []byte, m ViewMember) (*snapProof1712, error) {
	if m.Kind != "snapshot" || m.Commitment != fmt.Sprintf("%x", sha256.Sum256(raw)) {
		return nil, fmt.Errorf("trusted snapshot commitment")
	}
	p := &snapProof1712{pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}}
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
func proofOpen1712(w []byte, m ViewMember) (*snapProof1712, error) {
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
	p, e := proofRoot1712(raw, m)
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
func TestBacklogNativeViewSnapshotProof1712(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	s.writeManifestPages = true
	s.writeSnapCatalogs = true
	for _, num := range []int{16, 512} {
		bucket := fmt.Sprintf("fixture-%d", num)
		ok(s.CreateBucket(bucket))
		var sources []ComposeSource
		for i := range num {
			off := (i % 256) * 4096
			key := fmt.Sprintf("group/key-%04d", i)
			_, e = s.PutObject(bucket, key, src[off:off+4096], "", nil)
			ok(e)
			sources = append(sources, ComposeSource{Bucket: bucket, Key: key})
		}
		req := ComposeRequest{Version: 2, Bucket: bucket, Key: "group/large", Sources: sources, CutAtRanges: true}
		for i := range 520 {
			j := i % len(sources)
			req.Ranges = append(req.Ranges, ComposeRange{Source: &j})
		}
		_, e = s.Compose(context.Background(), req)
		ok(e)
		v, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: bucket, Prefix: "group"}}}, nil)
		ok(e)
		m := v.Members[0]
		if viewCut(v.Members) != v.Cut {
			t.Fatal("view cut")
		}
		cat, e := s.snapCatalogAt(m.ID)
		ok(e)
		var root []byte
		if cat != nil {
			root = cat.raw
		} else {
			_, root, e = s.readSnapshotFrame(m.ID)
			ok(e)
		}
		x, done, e := s.views.use(v.View, nil)
		ok(e)
		for _, kind := range []string{"shared", "distinct", "large-paged", "missing"} {
			var requests []ViewRead
			for i := range 24 {
				key := fmt.Sprintf("key-%04d", i%num)
				off, n := int64(i%4*73), int64(512)
				switch kind {
				case "shared":
					key = "key-0000"
				case "large-paged":
					key = "large"
					off = int64(i*17*4096 + 63)
					n = 4096
				case "missing":
					key = fmt.Sprintf("absent-%d", i)
				}
				requests = append(requests, ViewRead{Path: m.Path + key, Offset: off, Length: n})
			}
			rr := httptest.NewRecorder()
			ok(x.read(rr, requests))
			body := rr.Body.Bytes()
			if len(body) < 4 {
				t.Fatal("native header")
			}
			hlen := int(binary.BigEndian.Uint32(body))
			var h ViewReadHead
			ok(json.Unmarshal(body[4:4+hlen], &h))
			payload := body[4+hlen:]
			if h.Cut != v.Cut {
				t.Fatal("native cut")
			}
			proof, e := proofRoot1712(root, m)
			ok(e)
			proof.load = s.casRead
			proof.manifest = s.loadManifestBytes
			var expect []byte
			missing := 0
			for i, q := range requests {
				key := snapListPrefix(m.Prefix) + strings.TrimPrefix(q.Path, m.Path)
				b, yes, e := proof.read(key, q.Offset, q.Length)
				ok(e)
				if yes != (h.Results[i].Error == "") || int64(len(b)) != h.Results[i].Length {
					t.Fatal("native result")
				}
				if !yes {
					missing++
				}
				expect = append(expect, b...)
			}
			if !bytes.Equal(expect, payload) {
				t.Fatal("native exact")
			}
			encoded := proofWire1712(root, proof.pieces)
			start := time.Now()
			offline, e := proofOpen1712(encoded, m)
			ok(e)
			var got []byte
			for i, q := range requests {
				key := snapListPrefix(m.Prefix) + strings.TrimPrefix(q.Path, m.Path)
				b, yes, e := offline.read(key, q.Offset, q.Length)
				ok(e)
				if yes != (h.Results[i].Error == "") {
					t.Fatal("offline absent")
				}
				got = append(got, b...)
			}
			if !bytes.Equal(got, payload) {
				t.Fatal("offline bytes")
			}
			t.Logf("snapproof1712 objects=%d catalog=%v kind=%s requested=%d missing=%d root=%d map=%d manifests=%d data=%d proof=%d entries=%d verify_ns=%d", num, cat != nil, kind, len(payload), missing, len(root), proof.maps, proof.manifests, proof.data, len(encoded), len(proof.pieces), time.Since(start).Nanoseconds())
			wrong := m
			wrong.ID = newUUIDv7()
			if _, e := proofOpen1712(encoded, wrong); e == nil {
				t.Fatal("wrong snapshot accepted")
			}
		}
		done()
		ok(s.ViewEnd(v.View, nil))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
