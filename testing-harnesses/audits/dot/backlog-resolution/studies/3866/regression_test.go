package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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

type rangeScope3866 struct {
	path   string
	off, n int64
	sha    string
}
type queryScope3866 []rangeScope3866

// Measurement envelope binds the exact caller-provided ordered scope list.
// This is not a production serialization contract.
func batchScopeWire3866(q []queryScope3866) []byte {
	b := []byte("ZS3TEST-BATCH1")
	b = binary.LittleEndian.AppendUint32(b, uint32(len(q)))
	for _, query := range q {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(query)))
		for _, s := range query {
			b = binary.LittleEndian.AppendUint32(b, uint32(len(s.path)))
			b = append(b, s.path...)
			b = binary.LittleEndian.AppendUint64(b, uint64(s.off))
			b = binary.LittleEndian.AppendUint64(b, uint64(s.n))
		}
	}
	return b
}
func batchOpen3866(wire []byte, q []queryScope3866, member ViewMember) (*treeProof1707, error) {
	head := batchScopeWire3866(q)
	if !bytes.HasPrefix(wire, head) {
		return nil, fmt.Errorf("batch scope mismatch")
	}
	return proofOpen1707(wire[len(head):], member)
}
func TestBacklogNativeBatchProof3866(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []struct {
				Offset, Length int64
				SHA            string
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &files))
	if len(files) != 5 {
		t.Fatal("exact Arrow inputs")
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
		t.Fatal("ordinary scoped source")
	}
	member := ViewMember{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit)}
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	var queries []queryScope3866
	for _, x := range files {
		f, e := rd.Open("/" + x.Name)
		must(e)
		for _, q := range x.Queries {
			var scope queryScope3866
			for _, rg := range q.Ranges {
				b := make([]byte, rg.Length)
				n, e := f.ReadAt(b, rg.Offset)
				must(e)
				if n != len(b) || fmt.Sprintf("%x", sha256.Sum256(b)) != rg.SHA {
					t.Fatal("native source")
				}
				scope = append(scope, rangeScope3866{"/" + x.Name, rg.Offset, rg.Length, rg.SHA})
			}
			queries = append(queries, scope)
		}
	}
	if len(queries) != 75 {
		t.Fatal("exact query count", len(queries))
	}
	for order, qs := range [][]queryScope3866{queries, append(append([]queryScope3866{}, queries[37:]...), queries[:37]...)} {
		for _, width := range []int{1, 2, 4, 8, 16, 75} {
			var total, maxWire, mapData, bodyData, ranges int64
			for start := 0; start < len(qs); start += width {
				group := qs[start:min(len(qs), start+width)]
				p := &treeProof1707{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead}
				for _, q := range group {
					for _, rg := range q {
						v, yes, e := p.readBounded3840(rg.path, rg.off, rg.n)
						must(e)
						if !yes || fmt.Sprintf("%x", sha256.Sum256(v)) != rg.sha {
							t.Fatal("sender source")
						}
						ranges++
					}
				}
				if width == 1 && order == 0 {
					ids := slices.Collect(maps.Keys(p.pieces))
					slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					trace := make([]string, 0, len(ids))
					for _, id := range ids {
						trace = append(trace, fmt.Sprintf("%x:%d", id, len(p.pieces[id])))
					}
					t.Logf("proof-trace3866 query=%d pieces=%v", start, trace)
				}
				wire := append(batchScopeWire3866(group), proofWire1707(root.raw, p.pieces)...)
				other, e := batchOpen3866(wire, group, member)
				must(e)
				for _, q := range group {
					for _, rg := range q {
						v, yes, e := other.readBounded3840(rg.path, rg.off, rg.n)
						must(e)
						if !yes || fmt.Sprintf("%x", sha256.Sum256(v)) != rg.sha {
							t.Fatal("independent batch recipient")
						}
					}
				}
				// Exact caller scope binding, separate from root authority: no changed
				// offset may be silently treated as the original request.
				if start == 0 {
					changed := append([]queryScope3866(nil), group...)
					changed[0] = append(queryScope3866(nil), changed[0]...)
					changed[0][0].off++
					if _, e = batchOpen3866(wire, changed, member); e == nil {
						t.Fatal("different request scope accepted")
					}
				}
				total += int64(len(wire))
				maxWire = max(maxWire, int64(len(wire)))
				mapData += p.mapBytes
				bodyData += p.dataBytes
			}
			t.Logf("actual batch order=%d width=%d queries=%d ranges=%d totalWire=%d maxEnvelope=%d mapBytes=%d bodyBytes=%d", order, width, len(qs), ranges, total, maxWire, mapData, bodyData)
		}
	}
}
