package main

import (
	"bytes"
	"crypto/sha256"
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

func TestBacklogNativeCrossGenerationProof3867(t *testing.T) {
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
	for _, budget := range []int64{0, 64 << 10, 1 << 20, 4 << 20, 1 << 60} {
		for _, persistent := range []bool{false, true} {
			cache := &proofCache3839{cap: budget}
			for phase, rr := range []*FileTreeRoot{r1, r2, r1} {
				if !persistent {
					cache = &proofCache3839{cap: budget}
				}
				root, e := s.FileTreeRootAt(rr.Tree, rr.Gen)
				must(e)
				if root.woven || sha256.Sum256(root.raw) != root.commit {
					t.Fatal("ordinary source scope")
				}
				member := ViewMember{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit)}
				vals := old
				if phase == 1 {
					vals = newer
				}
				var full, narrow, hits, newBytes int64
				for j, q := range qs {
					p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
					z, yes, e := p.readBounded3840("/fragmented", q.off, q.n)
					must(e)
					if !yes || !bytes.Equal(z, vals[j]) {
						t.Fatal("actual source", phase, j)
					}
					missing := map[[32]byte][]byte{}
					for id, b := range p.pieces {
						if _, ok := cache.pieces[id]; !ok {
							missing[id] = b
							newBytes += int64(len(b))
						} else {
							hits++
						}
					}
					all := proofWire1707(root.raw, p.pieces)
					wire := proofWire1707(root.raw, missing)
					recipient, e := proofOpen1707(wire, member)
					must(e)
					for id, b := range cache.pieces {
						if _, ok := recipient.pieces[id]; !ok {
							recipient.pieces[id] = b
						}
					}
					got, yes, e := recipient.readBounded3840("/fragmented", q.off, q.n)
					must(e)
					if !yes || !bytes.Equal(got, vals[j]) {
						t.Fatal("cross-generation recipient", phase, j)
					}
					// A previously verified piece is not a substitute for the current trusted root identity.
					if j == 0 {
						wrong := member
						if phase == 1 {
							wrong.Generation = r1.Gen
							wrong.Commitment = fmt.Sprintf("%x", r1.commit)
						} else {
							wrong.Generation = r2.Gen
							wrong.Commitment = fmt.Sprintf("%x", r2.commit)
						}
						if _, e = proofOpen1707(wire, wrong); e == nil {
							t.Fatal("other root accepted")
						}
					}
					ids := slices.Collect(maps.Keys(p.pieces))
					slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					if budget == 0 && !persistent {
						trace := make([]string, 0, len(ids))
						for _, id := range ids {
							trace = append(trace, fmt.Sprintf("%x:%d", id, len(p.pieces[id])))
						}
						t.Logf("proof-trace3867 phase=%d query=%d pieces=%v", phase, j, trace)
					}

					for _, id := range ids {
						b, ok := recipient.pieces[id]
						if !ok || sha256.Sum256(b) != id {
							t.Fatal("immutable piece identity")
						}
						cache.admit(id, b)
					}
					if cache.used > cache.cap || len(wire) > len(all) {
						t.Fatal("bounded cache or wire")
					}
					if budget == 0 && len(wire) != len(all) {
						t.Fatal("empty exact control")
					}
					full += int64(len(all))
					narrow += int64(len(wire))
				}
				t.Logf("actual phase=%d generation=%d budget=%d persistent=%t queries=%d fullWire=%d incrementalWire=%d reusedPieces=%d newData=%d retained=%d", phase, root.Gen, budget, persistent, len(qs), full, narrow, hits, newBytes, cache.used)
			}
		}
	}
}
