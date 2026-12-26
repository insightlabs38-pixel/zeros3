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
	"strings"
	"testing"
	"time"
)

func proofWire1707(root []byte, pieces map[[32]byte][]byte) []byte {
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

type treeProof1707 struct {
	root                *FileTreeRoot
	pieces              map[[32]byte][]byte
	load                func([32]byte) ([]byte, error)
	nodes               map[[32]byte]*ftNode
	mapBytes, dataBytes int64
}

func (p *treeProof1707) getPiece(sum [32]byte, n int, mapPiece bool) ([]byte, error) {
	if b, ok := p.pieces[sum]; ok {
		if len(b) != n {
			return nil, fmt.Errorf("proof length")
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
		return nil, fmt.Errorf("proof digest")
	}
	p.pieces[sum] = b
	if mapPiece {
		p.mapBytes += int64(n)
	} else {
		p.dataBytes += int64(n)
	}
	return b, nil
}
func (p *treeProof1707) node(ref volRef) (*ftNode, error) {
	if n := p.nodes[ref.sum]; n != nil {
		if n.level != int(ref.level) {
			return nil, fmt.Errorf("node level")
		}
		return n, nil
	}
	b, e := p.getPiece(ref.sum, int(ref.n), true)
	if e != nil {
		return nil, e
	}
	n, e := parseFTNode(b, ref.level)
	if e == nil {
		p.nodes[ref.sum] = n
	}
	return n, e
}
func (p *treeProof1707) key(key string) ([]byte, bool, error) {
	for i := len(p.root.runs) - 1; i >= 0; i-- {
		n, e := p.node(p.root.runs[i])
		if e != nil {
			return nil, false, e
		}
		if j, ok := slices.BinarySearch(n.keys, key); ok {
			return n.vals[j], n.vals[j] != nil, nil
		}
	}
	for ref := p.root.tree; ref.n > 0; {
		n, e := p.node(ref)
		if e != nil {
			return nil, false, e
		}
		if ref.level == 0 {
			if j, ok := slices.BinarySearch(n.keys, key); ok {
				return n.vals[j], n.vals[j] != nil, nil
			}
			break
		}
		if len(n.keys) == 0 || key < n.keys[0] {
			break
		}
		ref = n.kids[n.at(key)]
	}
	return nil, false, nil
}

// A conservative exact proof of the entire inode extent-key interval, with
// base leaf intervals selected from authenticated parent keys, then complete
// overlay runs applied in native oldest-to-newest order.
func (p *treeProof1707) extents(ino uint64) ([]ftExt, error) {
	lo, hi := ftKey(ino, ftKindExtent), ftKey(ino, ftKindExtent+1)
	rows := map[string][]byte{}
	var walk func(volRef, string, string) error
	walk = func(ref volRef, lower, upper string) error {
		if ref.n == 0 || (upper != "" && upper <= lo) || lower >= hi {
			return nil
		}
		n, e := p.node(ref)
		if e != nil {
			return e
		}
		if len(n.keys) == 0 {
			return fmt.Errorf("empty map node")
		}
		if lower != "" && n.keys[0] != lower {
			return fmt.Errorf("child low key")
		}
		if upper != "" && n.keys[len(n.keys)-1] >= upper {
			return fmt.Errorf("child upper interval")
		}
		if ref.level == 0 {
			for i, k := range n.keys {
				if k >= lo && k < hi {
					rows[k] = n.vals[i]
				}
			}
			return nil
		}
		for i, k := range n.keys {
			up := upper
			if i+1 < len(n.keys) {
				up = n.keys[i+1]
			}
			if e := walk(n.kids[i], k, up); e != nil {
				return e
			}
		}
		return nil
	}
	if e := walk(p.root.tree, "", ""); e != nil {
		return nil, e
	}
	for _, ref := range p.root.runs {
		n, e := p.node(ref)
		if e != nil {
			return nil, e
		}
		for i, k := range n.keys {
			if k >= lo && k < hi {
				if n.vals[i] == nil {
					delete(rows, k)
				} else {
					rows[k] = n.vals[i]
				}
			}
		}
	}
	var out []ftExt
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		e, err := ftDecodeExtent(k, rows[k])
		if err != nil {
			return nil, err
		}
		if len(out) > 0 && e.start() < out[len(out)-1].end {
			return nil, fmt.Errorf("overlap")
		}
		out = append(out, e)
	}
	return out, nil
}
func (p *treeProof1707) read(path string, off, n int64) ([]byte, bool, error) {
	names, e := ftSplit("proof", path)
	if e != nil {
		return nil, false, e
	}
	ino, typ := uint64(ftRootIno), uint8(ftDir)
	for _, name := range names {
		if typ != ftDir {
			return nil, false, nil
		}
		v, yes, e := p.key(ftEntryKey(ino, name))
		if e != nil {
			return nil, false, e
		}
		if !yes {
			return nil, false, nil
		}
		typ, ino, e = ftDecodeEntry(v)
		if e != nil {
			return nil, false, e
		}
	}
	v, yes, e := p.key(ftKey(ino, ftKindInode))
	if e != nil {
		return nil, false, e
	}
	if !yes {
		return nil, false, fmt.Errorf("inode absent")
	}
	in, e := ftDecodeInode(v)
	if e != nil || in.typ != ftFile || typ != ftFile {
		return nil, false, fmt.Errorf("ordinary file proof only")
	}
	if off < 0 || n < 0 {
		return nil, false, fmt.Errorf("range")
	}
	n = max(0, min(n, in.size-off))
	b := make([]byte, n)
	if n == 0 {
		return b, true, nil
	}
	ext, e := p.extents(ino)
	if e != nil {
		return nil, false, e
	}
	for _, x := range ext {
		if x.end > in.size {
			return nil, false, fmt.Errorf("extent beyond inode")
		}
		lo, hi := max(off, x.start()), min(off+n, x.end)
		if lo >= hi {
			continue
		}
		at := lo - x.start()
		switch x.flags {
		case ftInline:
			copy(b[lo-off:hi-off], x.data[at:at+hi-lo])
		case ftChunk, ftChunkOp:
			data, e := p.getPiece(x.sum, int(x.clen), false)
			if e != nil {
				return nil, false, e
			}
			at += x.off
			copy(b[lo-off:hi-off], data[at:at+hi-lo])
		default:
			return nil, false, fmt.Errorf("woven extent needs separate proof")
		}
	}
	return b, true, nil
}
func proofOpen1707(w []byte, m ViewMember) (*treeProof1707, error) {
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
	root, e := parseFileTreeRoot(raw)
	if e != nil {
		return nil, e
	}
	if m.Kind != "tree" || m.ID != root.Tree || m.Generation != root.Gen || m.Commitment != fmt.Sprintf("%x", sha256.Sum256(raw)) {
		return nil, fmt.Errorf("trusted commitment")
	}
	count, e := num()
	if e != nil || count > len(w)/36 {
		return nil, fmt.Errorf("proof count")
	}
	p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}}
	for range count {
		b, e := take(32)
		if e != nil {
			return nil, e
		}
		id := [32]byte(b)
		n, e := num()
		if e != nil || n <= 0 || n > cdcMaxChunkSize {
			return nil, fmt.Errorf("piece length")
		}
		b, e = take(n)
		if e != nil {
			return nil, e
		}
		if _, ok := p.pieces[id]; ok || sha256.Sum256(b) != id {
			return nil, fmt.Errorf("duplicate/digest")
		}
		p.pieces[id] = b
	}
	if len(w) != 0 {
		return nil, fmt.Errorf("trailing proof")
	}
	return p, nil
}
func TestBacklogNativeViewFileTreeProof1707(t *testing.T) {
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
	head, e := s.FileTreeCreate()
	ok(e)
	w, e := s.FileTreeOpen(head.Tree, head.Gen)
	ok(e)
	ok(w.MkdirAll("dir", 0755))
	for i := range 256 {
		off := (i % 128) * 4096
		data := src[off : off+4096]
		if i%4 == 0 {
			data = data[:80]
		}
		ok(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("dir/file-%03d", i), Data: data}))
	}
	ok(w.Apply(&FileTreeOp{Op: "put", Path: "dir/sparse", Data: src[:64<<10]}))
	ok(w.Apply(&FileTreeOp{Op: "write", Path: "dir/sparse", Offset: 4 << 20, Data: src[64<<10 : 128<<10]}))
	size := int64(8 << 20)
	ok(w.Apply(&FileTreeOp{Op: "truncate", Path: "dir/sparse", Size: &size}))
	ok(w.Link("dir/sparse", "alias"))
	head, e = w.Commit()
	ok(e)
	ok(w.Close())
	old := head.Gen
	w, e = s.FileTreeOpen(head.Tree, head.Gen)
	ok(e)
	ok(w.Apply(&FileTreeOp{Op: "rename", Path: "dir/file-000", To: "dir/moved"}))
	ok(w.Remove("dir/file-001"))
	ok(w.Apply(&FileTreeOp{Op: "write", Path: "dir/sparse", Offset: 1024, Data: src[128<<10 : 132<<10]}))
	head, e = w.Commit()
	ok(e)
	ok(w.Close())
	for _, gen := range []uint64{old, head.Gen} {
		root, e := s.FileTreeRootAt(head.Tree, gen)
		ok(e)
		vr, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "files", Kind: "tree", ID: head.Tree, Generation: gen}}}, nil)
		ok(e)
		m := vr.Members[0]
		if viewCut(vr.Members) != vr.Cut || m.Commitment != hex.EncodeToString(root.commit[:]) {
			t.Fatal("trusted cut")
		}
		x, done, e := s.views.use(vr.View, nil)
		ok(e)
		for _, pattern := range []string{"small", "sparse", "alias", "rename-missing"} {
			var req []ViewRead
			for i := range 24 {
				p := fmt.Sprintf("dir/file-%03d", i*7)
				off, n := int64(i%3*17), int64(128)
				switch pattern {
				case "sparse":
					p = "dir/sparse"
					off = int64(i * (256 << 10))
					n = 4096
				case "alias":
					if i%2 == 0 {
						p = "alias"
					} else {
						p = "dir/sparse"
					}
					off = int64(i * 1024)
					n = 4096
				case "rename-missing":
					p = []string{"dir/file-000", "dir/file-001", "dir/moved", "dir/absent"}[i%4]
					off = 0
					n = 128
				}
				req = append(req, ViewRead{Path: m.Path + p, Offset: off, Length: n})
			}
			rr := httptest.NewRecorder()
			ok(x.read(rr, req))
			raw := rr.Body.Bytes()
			if len(raw) < 4 {
				t.Fatal("view header")
			}
			hlen := int(binary.BigEndian.Uint32(raw))
			var h ViewReadHead
			ok(json.Unmarshal(raw[4:4+hlen], &h))
			payload := raw[4+hlen:]
			if h.Cut != vr.Cut {
				t.Fatal("cut")
			}
			p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			var expect []byte
			missing := 0
			var singleBytes int
			for i, q := range req {
				relative := strings.TrimPrefix(q.Path, m.Path)
				b, yes, e := p.read(relative, q.Offset, q.Length)
				ok(e)
				if yes != (h.Results[i].Error == "") || int64(len(b)) != h.Results[i].Length {
					t.Fatal("native response status", q.Path)
				}
				if !yes {
					missing++
				}
				expect = append(expect, b...)
				single := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
				_, _, e = single.read(relative, q.Offset, q.Length)
				ok(e)
				singleBytes += len(proofWire1707(root.raw, single.pieces))
			}
			if !bytes.Equal(payload, expect) {
				t.Fatal("native response")
			}
			wire := proofWire1707(root.raw, p.pieces)
			begin := time.Now()
			offline, e := proofOpen1707(wire, m)
			ok(e)
			var actual []byte
			for i, q := range req {
				b, yes, e := offline.read(strings.TrimPrefix(q.Path, m.Path), q.Offset, q.Length)
				ok(e)
				if yes != (h.Results[i].Error == "") {
					t.Fatal("offline path absence")
				}
				actual = append(actual, b...)
			}
			if !bytes.Equal(actual, payload) {
				t.Fatal("offline bytes")
			}
			t.Logf("treeproof1707 gen=%d runs=%d pattern=%s requested=%d absent=%d map=%d data=%d proof=%d individual=%d entries=%d verify_ns=%d", gen, len(root.runs), pattern, len(payload), missing, p.mapBytes, p.dataBytes, len(wire), singleBytes, len(p.pieces), time.Since(begin).Nanoseconds())
			bad := bytes.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, e := proofOpen1707(bad, m); e == nil {
				t.Fatal("modified proof")
			}
		}
		done()
		ok(s.ViewEnd(vr.View, nil))
	}
	result, e := s.Verify(true)
	ok(e)
	if !result.OK() {
		t.Fatal(result.Issues)
	}
}
