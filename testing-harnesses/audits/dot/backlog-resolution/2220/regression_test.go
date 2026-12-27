package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path"
	"testing"
)

type mappingPart2220 struct {
	sum  [32]byte
	size int64
}
type mapping2220 struct {
	parent [32]byte
	size   int64
	parts  []mappingPart2220
}

func (m mapping2220) encode() []byte {
	b := append([]byte("Z3AM1"), m.parent[:]...)
	b = binary.AppendUvarint(b, uint64(m.size))
	b = binary.AppendUvarint(b, uint64(len(m.parts)))
	for _, p := range m.parts {
		b = append(b, p.sum[:]...)
		b = binary.AppendUvarint(b, uint64(p.size))
	}
	return b
}
func parseMapping2220(b []byte) (m mapping2220, err error) {
	bad := fmt.Errorf("invalid mapping")
	if len(b) < 37 || string(b[:5]) != "Z3AM1" {
		return m, bad
	}
	copy(m.parent[:], b[5:37])
	b = b[37:]
	read := func() (uint64, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 || n != len(binary.AppendUvarint(nil, v)) {
			return 0, false
		}
		b = b[n:]
		return v, true
	}
	size, ok := read()
	if !ok || size == 0 || size > 1<<63-1 {
		return m, bad
	}
	m.size = int64(size)
	n, ok := read()
	if !ok || n == 0 || n > uint64(len(b)/33) {
		return m, bad
	}
	var total uint64
	for range n {
		if len(b) < 32 {
			return m, bad
		}
		var p mappingPart2220
		copy(p.sum[:], b[:32])
		b = b[32:]
		k, ok := read()
		if !ok || k == 0 || k > size-total {
			return m, bad
		}
		p.size = int64(k)
		total += k
		m.parts = append(m.parts, p)
	}
	if total != size || len(b) != 0 {
		return m, bad
	}
	return m, nil
}
func applyMapping2220(s *Store, tree string, m mapping2220) (FileTreeApplied, error) {
	var empty FileTreeApplied
	rd, e := s.FileTreeOpenReader(tree, 0)
	if e != nil {
		return empty, e
	}
	defer rd.Close()
	parent, e := rd.Open(actPath(actCASDir, m.parent))
	if e != nil {
		return empty, e
	}
	if parent.Info.Size != m.size {
		return empty, fmt.Errorf("parent size")
	}
	h := sha256.New()
	var off int64
	var ops []FileTreeOp
	seen := map[[32]byte]int64{}
	dirs := map[string]bool{}
	ensure := func(p string) {
		d := path.Dir(p)
		if !dirs[d] {
			dirs[d] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
		}
	}
	for _, p := range m.parts {
		ph := sha256.New()
		n, e := io.Copy(io.MultiWriter(h, ph), io.NewSectionReader(parent, off, p.size))
		if e != nil || n != p.size || [32]byte(ph.Sum(nil)) != p.sum {
			return empty, fmt.Errorf("part identity %d", off)
		}
		old, ok := seen[p.sum]
		if ok && old != p.size {
			return empty, fmt.Errorf("duplicate length")
		}
		if !ok {
			seen[p.sum] = p.size
			name := actPath(actCASDir, p.sum)
			fi, exists, e := (&actView{st: &rd.st}).stat(name)
			if e != nil {
				return empty, e
			}
			if exists {
				fh := sha256.New()
				if fi.Size != p.size {
					return empty, fmt.Errorf("existing size")
				}
				n, e := io.Copy(fh, io.NewSectionReader(&FileTreeFileReader{r: rd, Info: fi}, 0, fi.Size))
				if e != nil || n != fi.Size || [32]byte(fh.Sum(nil)) != p.sum {
					return empty, fmt.Errorf("existing identity")
				}
			} else {
				ensure(name)
				from := ComposeSource{Tree: tree, Generation: rd.root.Gen, Commitment: fmt.Sprintf("%x", rd.root.commit), Path: actPath(actCASDir, m.parent)}
				ln := p.size
				ops = append(ops, FileTreeOp{Op: "compose", Path: name, All: true, Ranges: []RootRange{{From: &from, Offset: off, Length: &ln}}, SHA256: fmt.Sprintf("%x", p.sum)})
			}
		}
		off += p.size
	}
	if off != m.size || [32]byte(h.Sum(nil)) != m.parent {
		return empty, fmt.Errorf("parent identity")
	}
	mp := actPath("mapping/", m.parent)
	ensure(mp)
	ops = append(ops, FileTreeOp{Op: "put", Path: mp, Data: m.encode()})
	return s.FileTreeApply(tree, FileTreeApplyOptions{Expect: rd.root.Gen, Commitment: rd.root.commit}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
}
func TestBacklogActionDurableMapping2220(t *testing.T) {
	for _, c := range []struct {
		p   string
		cdc bool
	}{
		{"/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", true},
		{"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", false},
	} {
		t.Run(path.Base(c.p), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(c.p)
			must(e)
			raw = raw[:min(len(raw), 4<<20)]
			// Append a repeated first chunk; for the CDC arm use fixed known small explicit
			// cut only for that repeated ordinal, independent of content cut policy.
			var m mapping2220
			for at := 0; at < len(raw); {
				n := min(len(raw)-at, 256<<10)
				if c.cdc {
					n = findCDCBoundary(raw[at:])
				}
				m.parts = append(m.parts, mappingPart2220{sha256.Sum256(raw[at : at+n]), int64(n)})
				at += n
			}
			raw = append(raw, raw[:m.parts[0].size]...)
			m.parts = append(m.parts, m.parts[0])
			m.size = int64(len(raw))
			m.parent = sha256.Sum256(raw)
			wire := m.encode()
			decoded, e := parseMapping2220(wire)
			must(e)
			if !bytes.Equal(decoded.encode(), wire) {
				t.Fatal("canonical")
			}
			if _, e = parseMapping2220(append(bytes.Clone(wire), 0)); e == nil {
				t.Fatal("trailing accepted")
			}
			if _, e = parseMapping2220(wire[:len(wire)-1]); e == nil {
				t.Fatal("truncated accepted")
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			root, e := s.FileTreeCreate()
			must(e)
			apply := func(ops ...FileTreeOp) {
				rd, e := s.FileTreeOpenReader(root.Tree, 0)
				must(e)
				defer rd.Close()
				_, e = s.FileTreeApply(root.Tree, FileTreeApplyOptions{Expect: rd.root.Gen, Commitment: rd.root.commit}, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
				must(e)
			}
			parent := actPath(actCASDir, m.parent)
			mp := actPath("mapping/", m.parent)
			apply(FileTreeOp{Op: "mkdir", Path: path.Dir(parent), All: true}, FileTreeOp{Op: "put", Path: parent, Data: raw})
			gen := func() uint64 { r, e := s.FileTreeOpenReader(root.Tree, 0); must(e); defer r.Close(); return r.root.Gen }
			before := gen()
			bad := m
			bad.parts = append([]mappingPart2220(nil), m.parts...)
			bad.parts[0].sum[0] ^= 1
			if _, e = applyMapping2220(s, root.Tree, bad); e == nil || gen() != before {
				t.Fatal("bad mapping published", e)
			}
			_, e = applyMapping2220(s, root.Tree, decoded)
			must(e)
			check := func() {
				rd, e := s.FileTreeOpenReader(root.Tree, 0)
				must(e)
				defer rd.Close()
				f, e := rd.Open(mp)
				must(e)
				v, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if !bytes.Equal(v, wire) {
					t.Fatal("mapping bytes")
				}
				var out bytes.Buffer
				for _, p := range m.parts {
					f, e := rd.Open(actPath(actCASDir, p.sum))
					must(e)
					n, e := io.Copy(&out, io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					if n != p.size {
						t.Fatal("length")
					}
				}
				if !bytes.Equal(raw, out.Bytes()) {
					t.Fatal("logical reconstruction")
				}
			}
			check()
			child := actPath(actCASDir, m.parts[0].sum)
			apply(FileTreeOp{Op: "remove", Path: child})
			_, e = applyMapping2220(s, root.Tree, decoded)
			must(e)
			check()
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			check()
			apply(FileTreeOp{Op: "remove", Path: parent})
			before = gen()
			if _, e = applyMapping2220(s, root.Tree, decoded); e == nil || gen() != before {
				t.Fatal("missing parent accepted", e)
			}
			t.Logf("actual parent bytes=%d ordered parts=%d record bytes=%d duplicate ordinal retained, re-created missing name, reopen and absent-parent refusal", len(raw), len(m.parts), len(wire))
		})
	}
}
