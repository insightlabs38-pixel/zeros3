package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeAPFSImport4579(t *testing.T) {
	var q struct {
		Rows []struct {
			XID       uint64
			SourceSHA string
			Rows      []struct {
				Path, SHA, TargetSHA string
				Mode                 uint16
				Size                 int64
				TargetBytes          int
				TerminalNUL          bool
				Xattrs               []struct {
					Name, SHA string
					Size      int64
				}
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4578/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &q); e != nil {
		t.Fatal(e)
	}
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	must(w.Apply(&FileTreeOp{Op: "put", Path: "/apfs.img", File: filepath.Join(os.Getenv("ZS4553_INPUT"), "apfs.raw")}))
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/apfs.img"}
	var rows, attrs, files, links int
	for _, x := range q.Rows {
		root, e := s.FileTreeImportAPFSAt(ctx, src, id(x.SourceSHA), x.XID, 16<<20, 4<<20, 4<<20, 4096, 1000, 1000, 1000, 20)
		must(e)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		for _, v := range x.Rows {
			info, e := rd.Stat(v.Path)
			must(e)
			if info.Mode != uint32(v.Mode&0xfff) {
				t.Fatal("permission bits", v.Path, info.Mode, v.Mode)
			}
			switch v.Mode & 0xf000 {
			case 0x4000:
				if !info.IsDir() {
					t.Fatal("directory")
				}
			case 0x8000:
				f, e := rd.Open(v.Path)
				must(e)
				if f.Info.Size != v.Size {
					t.Fatal("size")
				}
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if n != v.Size || fmt.Sprintf("%x", h.Sum(nil)) != v.SHA {
					t.Fatal("exact destination payload")
				}
				files++
			case 0xa000:
				if !v.TerminalNUL || len(info.Target) != v.TargetBytes || sha256.Sum256([]byte(info.Target)) != id(v.TargetSHA) {
					t.Fatal("literal symlink")
				}
				links++
			default:
				t.Fatal("unexpected original type")
			}
			xa, e := rd.Xattrs(v.Path)
			must(e)
			if len(xa) != len(v.Xattrs) {
				t.Fatal("xattr count", v.Path)
			}
			for _, p := range v.Xattrs {
				found := false
				for _, a := range xa {
					if a.Name == p.Name {
						found = true
						if int64(len(a.Value)) != p.Size || sha256.Sum256(a.Value) != id(p.SHA) {
							t.Fatal("exact xattr data", p.Name)
						}
					}
				}
				if !found {
					t.Fatal("missing xattr", p.Name)
				}
				attrs++
			}
			rows++
		}
		if x.XID == 2 {
			if _, e := rd.Stat("/a_link"); e == nil {
				t.Fatal("later entry visible in older root")
			}
		}
		must(rd.Close())
	}
	for _, xid := range []uint64{0, 1, 5, 100} {
		if r, e := s.FileTreeImportAPFSAt(ctx, src, id(q.Rows[0].SourceSHA), xid, 16<<20, 4<<20, 4<<20, 4096, 1000, 1000, 1000, 20); e == nil || r != nil {
			t.Fatal("nonexistent checkpoint published")
		}
	}
	bad := id(q.Rows[0].SourceSHA)
	bad[0] ^= 1
	if r, e := s.FileTreeImportAPFSAt(ctx, src, bad, 4, 16<<20, 4<<20, 4<<20, 4096, 1000, 1000, 1000, 20); e == nil || r != nil {
		t.Fatal("wrong original source")
	}
	src.Generation = 0
	if r, e := s.FileTreeImportAPFSAt(ctx, src, id(q.Rows[0].SourceSHA), 4, 16<<20, 4<<20, 4<<20, 4096, 1000, 1000, 1000, 20); e == nil || r != nil {
		t.Fatal("mutable source")
	}
	vr, e := s.Verify(true)
	must(e)
	if rows != 23 || attrs != 8 || files != 14 || links != 2 {
		t.Fatal("inventory", rows, attrs, files, links)
	}
	t.Logf("actual APFS checkpoint imports=3 rows=%d files=%d original xattrs=%d links=%d deep=%+v", rows, files, attrs, links, vr)
}
