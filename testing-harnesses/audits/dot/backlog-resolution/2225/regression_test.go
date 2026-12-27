package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeActionMapping2225(t *testing.T) {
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
			var m ActionsMapping
			for at := 0; at < len(raw); {
				n := min(len(raw)-at, 256<<10)
				if c.cdc {
					n = findCDCBoundary(raw[at:])
				}
				m.Parts = append(m.Parts, ActionsMappingPart{fmt.Sprintf("%x", sha256.Sum256(raw[at:at+n])), int64(n)})
				at += n
			}
			raw = append(raw, raw[:m.Parts[0].Length]...)
			m.Parts = append(m.Parts, m.Parts[0])
			m.Size = int64(len(raw))
			sum := sha256.Sum256(raw)
			m.Parent = fmt.Sprintf("%x", sum)
			wire, e := m.encode()
			must(e)
			got, e := parseActionsMapping(wire)
			must(e)
			if !reflect.DeepEqual(got, m) {
				t.Fatal("mapping wire")
			}
			for _, b := range [][]byte{wire[:len(wire)-1], append(bytes.Clone(wire), 0)} {
				if _, e = parseActionsMapping(b); e == nil {
					t.Fatal("invalid map accepted")
				}
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			rt, e := s.FileTreeCreate()
			must(e)
			tree := rt.Tree
			head := func() uint64 { r, e := s.FileTreeOpenReader(tree, 0); must(e); defer r.Close(); return r.root.Gen }
			apply := func(ops ...FileTreeOp) {
				r, e := s.FileTreeOpenReader(tree, 0)
				must(e)
				defer r.Close()
				_, e = s.FileTreeApply(tree, FileTreeApplyOptions{Expect: r.root.Gen, Commitment: r.root.commit}, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
				must(e)
			}
			pname := actPath(actCASDir, sum)
			mp := actPath(actMappingDir, sum)
			// Begin with only independently named components. Reverse composition creates
			// the parent atomically, without requiring a duplicate upload.
			var ops []FileTreeOp
			seen := map[string]bool{}
			dirs := map[string]bool{}
			var at int64
			for _, p := range m.Parts {
				if !seen[p.SHA256] {
					seen[p.SHA256] = true
					h, _ := actSumOf(p.SHA256)
					n := actPath(actCASDir, h)
					d := path.Dir(n)
					if !dirs[d] {
						dirs[d] = true
						ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
					}
					ops = append(ops, FileTreeOp{Op: "put", Path: n, Data: raw[at : at+p.Length]})
				}
				at += p.Length
			}
			apply(ops...)
			before := head()
			bad := m
			bad.Parts = append([]ActionsMappingPart(nil), m.Parts...)
			bad.Parts[0].SHA256 = m.Parts[1].SHA256
			if _, e = s.ActionsRegisterMapping(tree, bad, before); e == nil || head() != before {
				t.Fatal("wrong ordered parent published", e)
			}
			if _, e = s.ActionsRegisterMapping(tree, m, before+1); e == nil || head() != before {
				t.Fatal("stale expected generation")
			}
			reg, e := s.ActionsRegisterMapping(tree, m, before)
			must(e)
			if reg.Generation != before+1 || reg.Present != len(m.Parts) || !reg.ParentPresent {
				t.Fatal("register", reg)
			}
			first := reg.Generation
			verify := func(gen uint64, ok bool) {
				r, e := s.FileTreeOpenReader(tree, gen)
				must(e)
				defer r.Close()
				v, e := s.actVerify(r)
				must(e)
				if v.OK != ok {
					t.Fatal("mapping verify", v)
				}
			}
			check := func() {
				r, e := s.FileTreeOpenReader(tree, 0)
				must(e)
				defer r.Close()
				f, e := r.Open(pname)
				must(e)
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if !bytes.Equal(b, raw) {
					t.Fatal("exact parent")
				}
				var out bytes.Buffer
				for _, p := range m.Parts {
					h, _ := actSumOf(p.SHA256)
					f, e := r.Open(actPath(actCASDir, h))
					must(e)
					n, e := io.Copy(&out, io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					if n != p.Length {
						t.Fatal("part length")
					}
				}
				if !bytes.Equal(out.Bytes(), raw) {
					t.Fatal("ordered parts")
				}
			}
			check()
			verify(0, true)
			again, e := s.ActionsRegisterMapping(tree, m, first)
			must(e)
			if again.Generation != first {
				t.Fatal("identical map generation", again.Generation, first)
			}
			h, _ := actSumOf(m.Parts[0].SHA256)
			child := actPath(actCASDir, h)
			apply(FileTreeOp{Op: "remove", Path: child})
			show, e := s.ActionsShowMapping(tree, 0, m.Parent)
			must(e)
			if show.Present >= len(m.Parts) || !show.ParentPresent {
				t.Fatal("missing named occurrence", show)
			}
			verify(0, true)
			_, e = s.ActionsRestoreMapping(tree, m.Parent, show.Generation)
			must(e)
			check()
			apply(FileTreeOp{Op: "remove", Path: pname})
			show, e = s.ActionsShowMapping(tree, 0, m.Parent)
			must(e)
			if show.ParentPresent {
				t.Fatal("parent still named")
			}
			verify(0, false)
			_, e = s.ActionsRestoreMapping(tree, m.Parent, show.Generation)
			must(e)
			check()
			verify(0, true)
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			check()
			old, e := s.ActionsShowMapping(tree, first, m.Parent)
			must(e)
			if old.Generation != first || !reflect.DeepEqual(old.Mapping, m) {
				t.Fatal("historical map")
			}
			// Exact mapping errors are reported by ordinary verification, not hidden.
			apply(FileTreeOp{Op: "put", Path: mp, Data: []byte("malformed")})
			verify(0, false)
			_, e = s.ActionsRegisterMapping(tree, m, head())
			must(e)
			verify(0, true)
			// Ordinary age trim retires the mapping together with the parent, without
			// creating independent retention pins.
			var age []FileTreeOp
			past := time.Now().Add(-2 * time.Hour).Format(time.RFC3339Nano)
			for k := range seen {
				h, _ := actSumOf(k)
				age = append(age, FileTreeOp{Op: "setattr", Path: actPath(actCASDir, h), Mtime: past})
			}
			age = append(age, FileTreeOp{Op: "setattr", Path: pname, Mtime: past})
			apply(age...)
			tr, e := s.actCommitAs(tree, &actSet{}, time.Hour, 0, 0, false)
			must(e)

			if _, e = s.ActionsShowMapping(tree, 0, m.Parent); e == nil {
				t.Fatal("mapping survived trimmed parent")
			}
			verify(0, true)
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("actual parent=%d ordered=%d unique=%d record=%d removed=%d exact lifecycle", len(raw), len(m.Parts), len(seen), len(wire), tr.TrimmedBlobs)
		})
	}
}
