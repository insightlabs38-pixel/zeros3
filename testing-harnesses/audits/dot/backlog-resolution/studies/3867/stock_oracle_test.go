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
	"os"
	"path/filepath"
	"slices"
	"testing"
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

func TestBacklogNativeParquetIncrementalProof3839(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type rq struct {
		Offset, Length int64
		SHA            string
	}
	var input []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []rq
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &input))
	if len(input) != 5 {
		t.Fatal("actual file count")
	}
	source := t.TempDir()
	for _, x := range input {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual source")
		}
		must(os.WriteFile(filepath.Join(source, x.Name), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(source, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(source))
	root, e = s.FileTreeRootAt(root.Tree, root.Gen)
	must(e)
	m := ViewMember{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: hex.EncodeToString(root.commit[:])}
	if root.woven || sha256.Sum256(root.raw) != root.commit {
		t.Fatal("ordinary commitment scope")
	}
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, x := range input {
		caches := []*proofCache3839{{cap: 0}, {cap: 64 << 10}, {cap: 1 << 20}, {cap: 4 << 20}, {cap: 1 << 60}}
		var totals [5]int64
		var fullTotal int64
		f, e := r.Open("/" + x.Name)
		must(e)
		if f.Info.Size != x.Size {
			t.Fatal("native exact source size")
		}
		for _, q := range x.Queries {
			p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			var requested int64
			for _, rg := range q.Ranges {
				data, yes, e := p.read("/"+x.Name, rg.Offset, rg.Length)
				must(e)
				if !yes || int64(len(data)) != rg.Length || fmt.Sprintf("%x", sha256.Sum256(data)) != rg.SHA {
					t.Fatal("native proof source range")
				}
				native := make([]byte, rg.Length)
				n, e := f.ReadAt(native, rg.Offset)
				must(e)
				if n != len(native) || !bytes.Equal(native, data) {
					t.Fatal("native actual range")
				}
				requested += rg.Length
			}
			wire := proofWire1707(root.raw, p.pieces)
			offline, e := proofOpen1707(wire, m)
			must(e)
			for _, rg := range q.Ranges {
				b, yes, e := offline.read("/"+x.Name, rg.Offset, rg.Length)
				must(e)
				if !yes || int64(len(b)) != rg.Length || fmt.Sprintf("%x", sha256.Sum256(b)) != rg.SHA {
					t.Fatal("offline exact native proof")
				}
			}
			bad := bytes.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, e = proofOpen1707(bad, m); e == nil {
				t.Fatal("altered local proof")
			}
			t.Logf("actual file=%s group=%d columns=%d requested=%d rooted proof=%d map=%d wholeCAS=%d entries=%d", x.Name, q.Group, q.Cols, requested, len(wire), p.mapBytes, p.dataBytes, len(p.pieces))
			fullTotal += int64(len(wire))
			for i, cache := range caches {
				missing := map[[32]byte][]byte{}
				for id, v := range p.pieces {
					if _, ok := cache.pieces[id]; !ok {
						missing[id] = v
					}
				}
				partial := proofWire1707(root.raw, missing)
				recipient, e := proofOpen1707(partial, m)
				must(e)
				for id, v := range cache.pieces {
					// Entries were independently SHA checked when received.
					// Never overwrite newly verified proof entries.
					if _, ok := recipient.pieces[id]; !ok {
						recipient.pieces[id] = v
					}
				}
				for _, rg := range q.Ranges {
					got, yes, e := recipient.read("/"+x.Name, rg.Offset, rg.Length)
					must(e)
					if !yes || fmt.Sprintf("%x", sha256.Sum256(got)) != rg.SHA {
						t.Fatal("incremental rooted proof")
					}
				}
				totals[i] += int64(len(partial))
				if len(partial) > len(wire) {
					t.Fatal("incremental transfer cost")
				}
				if i == 0 && len(partial) != len(wire) {
					t.Fatal("empty cache control")
				}
				ids := slices.Collect(maps.Keys(p.pieces))
				slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
				for _, id := range ids {
					v, ok := recipient.pieces[id]
					if !ok || sha256.Sum256(v) != id {
						t.Fatal("verified possession identity")
					}
					cache.admit(id, v)
				}
				if cache.used > cache.cap {
					t.Fatal("cache bound")
				}
			}

		}
		t.Logf("actual incremental file=%s queries=%d full=%d empty/64KiB/1MiB/4MiB/unlimited=%v retained=%v", x.Name, len(x.Queries), fullTotal, totals, []int64{caches[0].used, caches[1].used, caches[2].used, caches[3].used, caches[4].used})
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}

// Query-granular recency; deterministic per-query identity order, no
// claim of true per-piece-access LRU. Copies avoid retaining wire backing storage.
type proofCache3839 struct {
	cap, used int64
	pieces    map[[32]byte][]byte
	order     [][32]byte
}

func (c *proofCache3839) admit(id [32]byte, v []byte) {
	if c.pieces == nil {
		c.pieces = map[[32]byte][]byte{}
	}
	if old, yes := c.pieces[id]; yes {
		if !bytes.Equal(old, v) {
			panic("immutable possession")
		}
		for i, x := range c.order {
			if x == id {
				copy(c.order[i:], c.order[i+1:])
				c.order = c.order[:len(c.order)-1]
				break
			}
		}
		c.order = append(c.order, id)
		return
	}
	if int64(len(v)) > c.cap {
		return
	}
	for c.used+int64(len(v)) > c.cap {
		old := c.order[0]
		c.order = c.order[1:]
		c.used -= int64(len(c.pieces[old]))
		delete(c.pieces, old)
	}
	c.pieces[id] = bytes.Clone(v)
	c.order = append(c.order, id)
	c.used += int64(len(v))
}
