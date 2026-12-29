package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Test-only reference; the original exact proof helper is copied without changes
// at qualification from studies/3839/regression_test.go.
func (p *treeProof1707) extentsBounded3840(ino uint64, off, end, size int64) ([]ftExt, error) {
	if p.root.woven || off < 0 || off >= end || end > size || size > ftMaxFile {
		return nil, fmt.Errorf("ordinary bounded extent scope")
	}
	// Every accepted ordinary row extent is at most cdcMaxChunkSize.
	// An intersecting integer interval ends at most end+cap-1.
	lo := ftExtentKey(ino, off+1)
	hi := ftExtentKey(ino, min(size, end+int64(cdcMaxChunkSize)-1)+1)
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
		if e.flags == ftWoven || e.end > size || e.n > cdcMaxChunkSize {
			return nil, fmt.Errorf("ordinary extent scope")
		}
		if len(out) > 0 && e.start() < out[len(out)-1].end {
			return nil, fmt.Errorf("overlap")
		}
		out = append(out, e)
	}
	return out, nil
}
func (p *treeProof1707) readBounded3840(path string, off, n int64) ([]byte, bool, error) {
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
	ext, e := p.extentsBounded3840(ino, off, off+n, in.size)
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

func TestBacklogNativeBoundedExtentProof3840(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if len(src) < 4<<20 {
		t.Fatal("actual source")
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "fragmented")
	f, e := os.Create(name)
	must(e)
	const unit = int64(4096)
	const stride = int64(65536)
	const count = int64(4096)
	const size = count * stride
	for i := int64(0); i < count; i++ {
		at := i * unit % int64(len(src)-int(unit))
		n, e := f.WriteAt(src[at:at+unit], i*stride)
		must(e)
		if n != int(unit) {
			t.Fatal("short fixture write")
		}
	}
	must(f.Truncate(size))
	must(f.Close())
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	r1, e := w.Commit()
	must(e)
	must(w.Close())
	// Independent historical source bytes for selected queries before generation 2.
	type query struct{ off, n int64 }
	var qs []query
	for _, i := range []int64{0, 1, 19, 255, 256, 511, 1023, 2047, 4094, 4095} {
		for _, q := range []query{{i * stride, unit}, {i*stride + unit - 17, 8192}, {i*stride + unit, 1024}, {i*stride + stride - 19, 4096}} {
			qs = append(qs, q)
		}
	}
	qs = append(qs, query{size, 1}, query{size - 13, 30}, query{0, 0}, query{stride*256 - 128, unit + stride*3})
	sourceValues := func() [][]byte {
		f, e := os.Open(name)
		must(e)
		defer f.Close()
		var out [][]byte
		for _, q := range qs {
			n := max(int64(0), min(q.n, size-q.off))
			b := make([]byte, n)
			if n > 0 {
				got, e := f.ReadAt(b, q.off)
				must(e)
				if got != len(b) {
					t.Fatal("source short read")
				}
			}
			out = append(out, b)
		}
		return out
	}
	old := sourceValues()
	f, e = os.OpenFile(name, os.O_RDWR, 0600)
	must(e)
	for _, i := range []int64{19, 255, 256, 1023, 2047, 4095} {
		at := (i*unit + 512) % int64(len(src)-int(unit))
		n, e := f.WriteAt(src[at:at+unit], i*stride)
		must(e)
		if n != int(unit) {
			t.Fatal("short edit")
		}
	}
	must(f.Close())
	w, e = s.FileTreeOpen(r1.Tree, r1.Gen)
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	r2, e := w.Commit()
	must(e)
	must(w.Close())
	newer := sourceValues()
	if bytes.Equal(old[8], newer[8]) {
		t.Fatal("nonvacuous edit")
	}
	must(os.RemoveAll(dir))
	for arm, rr := range []*FileTreeRoot{r1, r2} {
		root, e := s.FileTreeRootAt(rr.Tree, rr.Gen)
		must(e)
		if root.woven || sha256.Sum256(root.raw) != root.commit {
			t.Fatal("ordinary root scope")
		}
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		f, e := r.Open("/fragmented")
		must(e)
		m := ViewMember{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit)}
		vals := [][][]byte{old, newer}[arm]
		var fullBytes, boundedBytes, fullMap, boundedMap int64
		for j, q := range qs {
			p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			b := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			a, yes, e := p.read("/fragmented", q.off, q.n)
			must(e)
			if !yes || !bytes.Equal(a, vals[j]) {
				t.Fatal("full proof source", arm, j)
			}
			c, yes, e := b.readBounded3840("/fragmented", q.off, q.n)
			must(e)
			if !yes || !bytes.Equal(c, a) {
				t.Fatal("selected proof source", arm, j)
			}
			if len(vals[j]) > 0 {
				native := make([]byte, len(vals[j]))
				n, e := f.ReadAt(native, q.off)
				must(e)
				if n != len(native) || !bytes.Equal(native, a) {
					t.Fatal("native mismatch", arm, j)
				}
			}
			all := proofWire1707(root.raw, p.pieces)
			small := proofWire1707(root.raw, b.pieces)
			independent, e := proofOpen1707(small, m)
			must(e)
			d, yes, e := independent.readBounded3840("/fragmented", q.off, q.n)
			must(e)
			if !yes || !bytes.Equal(d, a) {
				t.Fatal("offline selected proof", arm, j)
			}
			fullBytes += int64(len(all))
			boundedBytes += int64(len(small))
			fullMap += p.mapBytes
			boundedMap += b.mapBytes
			if b.mapBytes > p.mapBytes || b.dataBytes != p.dataBytes {
				t.Fatal("bounded map/data attribution", arm, j, p.mapBytes, b.mapBytes, p.dataBytes, b.dataBytes)
			}
		}
		t.Logf("actual ordinary fragmented generation=%d roots=%d runs=%d queries=%d fullWire=%d boundedWire=%d fullMap=%d boundedMap=%d", root.Gen, root.tree.level, len(root.runs), len(qs), fullBytes, boundedBytes, fullMap, boundedMap)
		must(r.Close())
		if boundedMap >= fullMap {
			t.Log("fragmented holdout no material map reduction")
		}
	}
}

func TestBacklogNativeBoundedParquetProof3840(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type rg struct {
		Offset, Length int64
		SHA            string
	}
	var files []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []rg
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &files))
	if len(files) != 5 {
		t.Fatal("actual producer count")
	}
	dir := t.TempDir()
	for _, x := range files {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("source identity")
		}
		must(os.WriteFile(filepath.Join(dir, x.Name), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	root, e = s.FileTreeRootAt(root.Tree, root.Gen)
	must(e)
	if root.woven || sha256.Sum256(root.raw) != root.commit {
		t.Fatal("ordinary scope")
	}
	m := ViewMember{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit)}
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, x := range files {
		f, e := r.Open("/" + x.Name)
		must(e)
		var full, small, mapFull, mapSmall int64
		for _, q := range x.Queries {
			if q.Cols > 8 {
				continue
			}
			p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			b := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
			for _, rg := range q.Ranges {
				a, yes, e := p.read("/"+x.Name, rg.Offset, rg.Length)
				must(e)
				if !yes || fmt.Sprintf("%x", sha256.Sum256(a)) != rg.SHA {
					t.Fatal("full source")
				}
				z, yes, e := b.readBounded3840("/"+x.Name, rg.Offset, rg.Length)
				must(e)
				if !yes || !bytes.Equal(a, z) {
					t.Fatal("selected source")
				}
				n := make([]byte, rg.Length)
				got, e := f.ReadAt(n, rg.Offset)
				must(e)
				if got != len(n) || !bytes.Equal(n, a) {
					t.Fatal("actual native")
				}
			}
			w1, w2 := proofWire1707(root.raw, p.pieces), proofWire1707(root.raw, b.pieces)
			recipient, e := proofOpen1707(w2, m)
			must(e)
			for _, rg := range q.Ranges {
				z, yes, e := recipient.readBounded3840("/"+x.Name, rg.Offset, rg.Length)
				must(e)
				if !yes || fmt.Sprintf("%x", sha256.Sum256(z)) != rg.SHA {
					t.Fatal("offline selected source")
				}
			}
			if b.mapBytes > p.mapBytes || b.dataBytes != p.dataBytes {
				t.Fatal("actual query attribution")
			}
			full += int64(len(w1))
			small += int64(len(w2))
			mapFull += p.mapBytes
			mapSmall += b.mapBytes
		}
		if full == 0 {
			t.Fatal("nonempty selected queries")
		}
		t.Logf("actual parquet %s fullWire=%d boundedWire=%d fullMap=%d boundedMap=%d", x.Name, full, small, mapFull, mapSmall)
	}
}
