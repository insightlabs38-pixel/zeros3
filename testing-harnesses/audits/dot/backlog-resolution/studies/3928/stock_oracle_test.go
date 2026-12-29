package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeMetadataProof3921(t *testing.T) {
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
	must(w.SetXattr("/gzip.py", "user.old", []byte("first")))
	must(w.SetXattr("/gzip.py", "user.keep", []byte("kept")))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{root}
	for g := 1; g <= 2; g++ {
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		if g == 1 {
			must(w.RemoveXattr("/gzip.py", "user.old"))
			must(w.SetXattr("/gzip.py", "user.new", []byte("second")))
			must(w.Rename("/proof-hardlink", "/asyncio/proof-hardlink"))
			must(w.Remove("/asyncio/base_events.py"))
			must(w.Symlink("/gzip.py", "/asyncio/proof-new"))
		} else {
			must(w.Remove("/proof-symlink"))
			must(w.Symlink("/asyncio", "/proof-symlink"))
			must(w.Remove("/asyncio/proof-new"))
			must(w.SetXattr("/gzip.py", "user.new", bytes.Repeat([]byte{7}, 4096)))
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
	}
	q := []FileTreeMetadataProofScope{{"/gzip.py", true, false}, {"/proof-hardlink", true, false}, {"/asyncio/proof-hardlink", true, false}, {"/proof-symlink", true, false}, {"/missing", false, false}, {"/asyncio/base_events.py", false, false}, {"/asyncio", true, true}, {"/", true, true}, {"/gzip.py/child", false, false}}
	type receipt struct {
		root           *FileTreeRoot
		want           []FileTreeMetadataProofResult
		wire           []byte
		rows, variable int64
	}
	var receipts []receipt
	for _, root := range roots {
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		r := receipt{root: root}
		for _, x := range q {
			var v FileTreeMetadataProofResult
			r.rows++
			info, e := rd.Stat(x.Path)
			if e == nil {
				v.Found = true
				v.Info = info
				r.variable += int64(len(info.Path) + len(info.Target))
				if x.Xattrs {
					v.Xattrs, e = rd.Xattrs(x.Path)
					must(e)
					for _, a := range v.Xattrs {
						r.rows++
						r.variable += int64(len(a.Name) + len(a.Value))
					}
				}
				if x.List {
					v.Entries, e = rd.ReadDir(x.Path)
					must(e)
					for _, a := range v.Entries {
						r.rows++
						r.variable += int64(len(a.Path) + len(a.Target))
					}
				}
			} else {
				if x.Path != "/gzip.py/child" && !os.IsNotExist(e) {
					must(e)
				}
			}
			r.want = append(r.want, v)
		}
		must(rd.Close())
		r.wire, e = s.FileTreeMetadataProof(root.Tree, root.Gen, q, 32<<20, r.rows, r.variable)
		must(e)
		exact, e := s.FileTreeMetadataProof(root.Tree, root.Gen, q, int64(len(r.wire)), r.rows, r.variable)
		must(e)
		if !bytes.Equal(exact, r.wire) {
			t.Fatal("canonical wire")
		}
		if _, e = s.FileTreeMetadataProof(root.Tree, root.Gen, q, int64(len(r.wire))-1, r.rows, r.variable); e == nil {
			t.Fatal("wire budget")
		}
		if _, e = s.FileTreeMetadataProof(root.Tree, root.Gen, q, 32<<20, r.rows-1, r.variable); e == nil {
			t.Fatal("row budget")
		}
		if _, e = s.FileTreeMetadataProof(root.Tree, root.Gen, q, 32<<20, r.rows, r.variable-1); e == nil {
			t.Fatal("variable budget")
		}
		if _, e = s.FileTreeMetadataProof(root.Tree, root.Gen, []FileTreeMetadataProofScope{{"/gzip.py", false, true}}, 32<<20, 100, 10000); e == nil {
			t.Fatal("list non-directory")
		}
		receipts = append(receipts, r)
		t.Logf("actual gen=%d scopes=%d rows=%d variable=%d wire=%d", root.Gen, len(q), r.rows, r.variable, len(r.wire))
	}
	empty, e := s.FileTreeMetadataProof(root.Tree, root.Gen, nil, 32<<20, 0, 0)
	must(e)
	got, e := VerifyFileTreeMetadataProof(root.Tree, root.Gen, root.commit, nil, empty, int64(len(empty)), 0, 0)
	must(e)
	if len(got) != 0 {
		t.Fatal("empty")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	for _, r := range receipts {
		verify := func(q []FileTreeMetadataProofScope, wire []byte, rows, variable int64) ([]FileTreeMetadataProofResult, error) {
			return VerifyFileTreeMetadataProof(r.root.Tree, r.root.Gen, r.root.commit, q, wire, int64(len(r.wire)), rows, variable)
		}
		got, e := verify(q, r.wire, r.rows, r.variable)
		must(e)
		if !reflect.DeepEqual(got, r.want) {
			t.Fatal("source retired exact metadata", r.root.Gen)
		}
		if _, e = verify(q, r.wire, r.rows-1, r.variable); e == nil {
			t.Fatal("verify rows")
		}
		if _, e = verify(q, r.wire, r.rows, r.variable-1); e == nil {
			t.Fatal("verify variable")
		}
		bad := append([]FileTreeMetadataProofScope(nil), q...)
		bad[0].Xattrs = false
		if _, e = verify(bad, r.wire, r.rows, r.variable); e == nil {
			t.Fatal("scope")
		}
		if _, e = verify(q, r.wire[:len(r.wire)-1], r.rows, r.variable); e == nil {
			t.Fatal("truncated")
		}
		if _, e = VerifyFileTreeMetadataProof(r.root.Tree, r.root.Gen+1, r.root.commit, q, r.wire, int64(len(r.wire)), r.rows, r.variable); e == nil {
			t.Fatal("root generation")
		}
	}
}
