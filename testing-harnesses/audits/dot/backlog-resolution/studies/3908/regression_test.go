package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"
)

type metaScope3908 struct {
	Path         string
	Xattrs, List bool
}
type metaResult3908 struct {
	Found   bool
	Info    FileTreeInfo
	Xattrs  []FileTreeXattr
	Entries []FileTreeInfo
}

func metaPrefix3908(q []metaScope3908) []byte {
	b := binary.LittleEndian.AppendUint32([]byte("ZS3FTMD1"), uint32(len(q)))
	for _, r := range q {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(r.Path)))
		b = append(b, r.Path...)
		var flags byte
		if r.Xattrs {
			flags |= 1
		}
		if r.List {
			flags |= 2
		}
		b = append(b, flags)
	}
	return b
}
func metaRows3908(p *ftRangeProof, lo, hi string) (map[string][]byte, error) {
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
		if len(n.keys) == 0 || (lower != "" && n.keys[0] != lower) || (upper != "" && n.keys[len(n.keys)-1] >= upper) {
			return fmt.Errorf("metadata proof: interval")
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
	return rows, nil
}
func metaStat3908(p *ftRangeProof, q metaScope3908, remaining *int) (out metaResult3908, e error) {
	names, e := ftSplit("metadata proof", q.Path)
	if e != nil {
		return out, e
	}
	ino, typ := uint64(ftRootIno), uint8(ftDir)
	for _, name := range names {
		if typ != ftDir {
			return out, nil
		}
		v, yes, e := p.key(ftEntryKey(ino, name))
		if e != nil || !yes {
			return out, e
		}
		typ, ino, e = ftDecodeEntry(v)
		if e != nil {
			return out, e
		}
	}
	v, yes, e := p.key(ftKey(ino, ftKindInode))
	if e != nil {
		return out, e
	}
	if !yes {
		return out, fmt.Errorf("metadata proof: inode")
	}
	in, e := ftDecodeInode(v)
	if e != nil {
		return out, e
	}
	if in.typ != typ {
		return out, fmt.Errorf("metadata proof: type")
	}
	if *remaining < 1 {
		return out, fmt.Errorf("metadata proof: row budget")
	}
	*remaining--
	out.Found = true
	out.Info = ftInfo(q.Path, ino, &in)
	if q.Xattrs && p.root.meta {
		rows, e := metaRows3908(p, ftKey(ino, ftKindXattr), ftKey(ino, ftKindXattr+1))
		if e != nil {
			return out, e
		}
		if len(rows) > *remaining {
			return out, fmt.Errorf("metadata proof: row budget")
		}
		*remaining -= len(rows)
		for _, k := range slices.Sorted(maps.Keys(rows)) {
			v := rows[k]
			if e := ftCheckRow(k, v); e != nil {
				return out, e
			}
			out.Xattrs = append(out.Xattrs, FileTreeXattr{k[9:], bytes.Clone(v[1:])})
		}
	}
	if q.List {
		if typ != ftDir {
			return out, fmt.Errorf("metadata proof: not directory")
		}
		rows, e := metaRows3908(p, ftKey(ino, ftKindEntry), ftKey(ino, ftKindEntry+1))
		if e != nil {
			return out, e
		}
		if len(rows) > *remaining {
			return out, fmt.Errorf("metadata proof: row budget")
		}
		*remaining -= len(rows)
		for _, k := range slices.Sorted(maps.Keys(rows)) {
			typ, id, e := ftDecodeEntry(rows[k])
			if e != nil {
				return out, e
			}
			v, yes, e := p.key(ftKey(id, ftKindInode))
			if e != nil {
				return out, e
			}
			if !yes {
				return out, fmt.Errorf("metadata proof: child inode")
			}
			in, e := ftDecodeInode(v)
			if e != nil {
				return out, e
			}
			if in.typ != typ {
				return out, fmt.Errorf("metadata proof: child type")
			}
			out.Entries = append(out.Entries, ftInfo(k[9:], id, &in))
		}
	}
	return out, nil
}
func metaVerify3908(root *FileTreeRoot, q []metaScope3908, wire []byte, maxWire int64, maxRows int) ([]metaResult3908, error) {
	prefix := metaPrefix3908(q)
	if int64(len(wire)) > maxWire || !bytes.HasPrefix(wire, prefix) {
		return nil, fmt.Errorf("scope/budget")
	}
	w := wire[len(prefix):]
	take := func(n uint64) ([]byte, error) {
		if n > uint64(len(w)) {
			return nil, io.ErrUnexpectedEOF
		}
		b := w[:int(n)]
		w = w[int(n):]
		return b, nil
	}
	num := func() (uint64, error) {
		b, e := take(4)
		if e != nil {
			return 0, e
		}
		return uint64(binary.LittleEndian.Uint32(b)), nil
	}
	sz, e := num()
	if e != nil {
		return nil, e
	}
	raw, e := take(sz)
	if e != nil {
		return nil, e
	}
	if sha256.Sum256(raw) != root.commit {
		return nil, fmt.Errorf("root commitment")
	}
	r, e := parseFileTreeRoot(raw)
	if e != nil {
		return nil, e
	}
	if r.Tree != root.Tree || r.Gen != root.Gen || r.woven {
		return nil, fmt.Errorf("root identity")
	}
	n, e := num()
	if e != nil || n > uint64(len(w))/36 {
		return nil, fmt.Errorf("piece count")
	}
	p := &ftRangeProof{root: r, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}}
	var prior [32]byte
	for i := uint64(0); i < n; i++ {
		b, e := take(32)
		if e != nil {
			return nil, e
		}
		id := [32]byte(b)
		if i > 0 && bytes.Compare(prior[:], id[:]) >= 0 {
			return nil, fmt.Errorf("piece order")
		}
		prior = id
		k, e := num()
		if e != nil || k == 0 || k > cdcMaxChunkSize {
			return nil, fmt.Errorf("length")
		}
		b, e = take(k)
		if e != nil {
			return nil, e
		}
		if sha256.Sum256(b) != id {
			return nil, fmt.Errorf("piece digest")
		}
		p.pieces[id] = b
	}
	if len(w) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	var out []metaResult3908
	for _, x := range q {
		v, e := metaStat3908(p, x, &maxRows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, nil
}
func TestBacklogNativeMetadataProof3908(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir("/workspace/scratch/59970b1bf780/zs-workset3718/source", "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	must(w.Link("/gzip.py", "/proof-hardlink"))
	must(w.Symlink("/gzip.py", "/proof-symlink"))
	must(w.SetXattr("/gzip.py", "user.proof", []byte("exact metadata")))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	q := []metaScope3908{{"/gzip.py", true, false}, {"/proof-hardlink", true, false}, {"/proof-symlink", true, false}, {"/missing", false, false}, {"/asyncio", true, true}, {"/", true, true}}
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	var want []metaResult3908
	for _, x := range q {
		var v metaResult3908
		info, e := rd.Stat(x.Path)
		if e != nil {
			if !os.IsNotExist(e) {
				must(e)
			}
		} else {
			v.Found = true
			v.Info = info
			if x.Xattrs {
				v.Xattrs, e = rd.Xattrs(x.Path)
				must(e)
			}
			if x.List {
				v.Entries, e = rd.ReadDir(x.Path)
				must(e)
			}
		}
		want = append(want, v)
	}
	must(rd.Close())
	build := func(scopes []metaScope3908) ([]byte, error) {
		prefix := metaPrefix3908(scopes)
		p := &ftRangeProof{root: root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead, used: int64(len(prefix) + 8 + len(root.raw)), limit: 32 << 20}
		budget := 2000
		defer s.beginRead()()
		for _, x := range scopes {
			if _, e := metaStat3908(p, x, &budget); e != nil {
				return nil, e
			}
		}
		return p.wire(prefix)
	}
	var individual int64
	for _, x := range q {
		b, e := build([]metaScope3908{x})
		must(e)
		individual += int64(len(b))
		t.Logf("actual metadata scope=%s list=%t xattrs=%t wire=%d", x.Path, x.List, x.Xattrs, len(b))
	}
	wire, e := build(q)
	must(e)
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	got, e := metaVerify3908(root, q, wire, int64(len(wire)), 2000)
	must(e)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("exact independent metadata and directory listing")
	}
	if _, e = metaVerify3908(root, q, wire, int64(len(wire)), 1); e == nil {
		t.Fatal("row budget")
	}
	altered := append([]metaScope3908(nil), q...)
	altered[0].Xattrs = false
	if _, e = metaVerify3908(root, altered, wire, int64(len(wire)), 2000); e == nil {
		t.Fatal("different scope")
	}
	t.Logf("actual metadata proof scopes=%d root entries=%d asyncio entries=%d total=%d individual=%d source retired", len(q), len(got[5].Entries), len(got[4].Entries), len(wire), individual)
}
