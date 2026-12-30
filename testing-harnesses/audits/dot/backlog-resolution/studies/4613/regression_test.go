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
	"strings"
	"testing"
)

func TestBacklogNativeXFSImport4613(t *testing.T) {
	type attr struct {
		Name, SHA string
		Size      int64
	}
	type row struct {
		Path, SHA, TargetSHA string
		Inode                uint64
		Mode                 uint16
		UID, GID             uint32
		Size, TargetBytes    int64
		Times                map[string]int64
		Mtime                int64
		Xattrs               []attr
	}
	type panel struct {
		File, FileSHA string
		Rows          []row
	}
	var q struct{ Rows []panel }
	var node panel
	read := func(path string, v any) {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	read("/tmp/zs-resume/studies/4601/out/result.json", &q)
	read("/tmp/zs-resume/studies/4610/out/result.json", &node)
	node.File = "source.xfs"
	panelRows := append(q.Rows, node)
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
	for i, v := range panelRows {
		root := os.Getenv("ZS4600_INPUT")
		if i == 2 {
			root = os.Getenv("ZS4609_INPUT")
		}
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/image-%d", i), File: filepath.Join(root, v.File)}))
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	var rows, attrs, files, links int
	var logical int64
	for i, q := range panelRows {
		src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: fmt.Sprintf("/image-%d", i)}
		root, e := s.FileTreeImportXFS(ctx, src, id(q.FileSHA), 512<<20, 16<<20, 16<<20, 4096, 2000, 20, 20000, 20000, 20000)
		must(e)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		for _, v := range q.Rows {
			info, e := rd.Stat(v.Path)
			must(e)
			wantTime := v.Mtime
			if v.Times != nil {
				wantTime = v.Times["modification_time"]
			}
			if info.Mode != uint32(v.Mode&0xfff) || info.UID != v.UID || info.GID != v.GID || info.Mtime.UnixNano() != wantTime {
				t.Fatal("ordinary metadata", v.Path, info.Mode, info.UID, info.GID, info.Mtime.UnixNano(), wantTime)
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
					t.Fatal("payload proof", v.Path)
				}
				files++
				logical += n
			case 0xa000:
				if int64(len(info.Target)) != v.TargetBytes || sha256.Sum256([]byte(info.Target)) != id(v.TargetSHA) {
					t.Fatal("literal link")
				}
				links++
			default:
				t.Fatal("unsupported original type")
			}
			xa, e := rd.Xattrs(v.Path)
			must(e)
			if len(xa) != len(v.Xattrs) {
				t.Fatal("attribute count", v.Path, len(xa), len(v.Xattrs))
			}
			for _, a := range v.Xattrs {
				name := a.Name
				if strings.HasPrefix(name, "secure.") {
					name = "security." + strings.TrimPrefix(name, "secure.")
				}
				found := false
				for _, b := range xa {
					if b.Name == name {
						found = true
						if int64(len(b.Value)) != a.Size || sha256.Sum256(b.Value) != id(a.SHA) {
							t.Fatal("attribute value", v.Path, name)
						}
					}
				}
				if !found {
					t.Fatal("attribute absent", name)
				}
				attrs++
			}
			rows++
		}
		must(rd.Close())
	}
	src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/image-0"}
	bad := id(panelRows[0].FileSHA)
	bad[0] ^= 1
	if r, e := s.FileTreeImportXFS(ctx, src, bad, 512<<20, 16<<20, 16<<20, 4096, 2000, 20, 20000, 20000, 20000); e == nil || r != nil {
		t.Fatal("wrong source published")
	}
	src.Generation = 0
	if r, e := s.FileTreeImportXFS(ctx, src, id(panelRows[0].FileSHA), 512<<20, 16<<20, 16<<20, 4096, 2000, 20, 20000, 20000, 20000); e == nil || r != nil {
		t.Fatal("mutable source accepted")
	}
	vr, e := s.Verify(true)
	must(e)
	if rows != 917 || files != 908 || links != 3 || attrs != 13 {
		t.Fatal("inventory", rows, files, links, attrs)
	}
	t.Logf("actual XFS native imports=3 rows=%d exact files=%d logical=%d attrs=%d links=%d deep=%+v", rows, files, logical, attrs, links, vr)
}
