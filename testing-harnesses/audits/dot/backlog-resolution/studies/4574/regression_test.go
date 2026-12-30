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

func TestBacklogNativeF2FSImport4574(t *testing.T) {
	type op struct {
		Op, Path, To, SHA, TargetSHA string
		Inode                        uint32
		Bytes                        int64
	}
	var m struct {
		Rows []struct {
			Feature, FileSHA   string
			LogicalUniqueBytes int64
			Ops                []op
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4572/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &m); e != nil {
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
	for _, q := range m.Rows {
		p := filepath.Join(os.Getenv("ZS4566_INPUT"), q.Feature, "source.f2fs")
		must(w.Apply(&FileTreeOp{Op: "put", Path: "/" + q.Feature + ".img", File: p}))
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	for _, q := range m.Rows {
		src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/" + q.Feature + ".img"}
		root, e := s.FileTreeImportF2FS(ctx, src, id(q.FileSHA), 256<<20, 8<<20, 32<<20, 2000, 1000, 1000, 20, 10000)
		must(e)
		if root == nil {
			t.Fatal("imported root")
		}
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		for _, x := range q.Ops {
			info, e := rd.Stat(x.Path)
			must(e)
			switch x.Op {
			case "mkdir":
				if !info.IsDir() {
					t.Fatal("directory")
				}
			case "compose":
				f, e := rd.Open(x.Path)
				must(e)
				if f.Info.Size != x.Bytes {
					t.Fatal("size")
				}
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if n != x.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
					t.Fatal("exact destination content")
				}
			case "link":
				target, e := rd.Stat(x.To)
				must(e)
				if info.Ino != target.Ino {
					t.Fatal("hardlink identity")
				}
			case "symlink":
				if sha256.Sum256([]byte(info.Target)) != id(x.TargetSHA) {
					t.Fatal("literal symlink target")
				}
			}
		}
		must(rd.Close())
		bad := id(q.FileSHA)
		bad[0] ^= 1
		if r, e := s.FileTreeImportF2FS(ctx, src, bad, 256<<20, 8<<20, 32<<20, 2000, 1000, 1000, 20, 10000); e == nil || r != nil {
			t.Fatal("wrong source published")
		}
		src.Generation = 0
		if r, e := s.FileTreeImportF2FS(ctx, src, id(q.FileSHA), 256<<20, 8<<20, 32<<20, 2000, 1000, 1000, 20, 10000); e == nil || r != nil {
			t.Fatal("mutable source accepted")
		}
	}
	vr, e := s.Verify(true)
	must(e)
	t.Logf("actual original F2FS tree imports=%d deep=%+v", len(m.Rows), vr)
}
