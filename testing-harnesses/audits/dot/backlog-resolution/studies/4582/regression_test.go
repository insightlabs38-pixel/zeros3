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

func TestBacklogNativeNTFSBundle4582(t *testing.T) {
	type stream struct {
		Inode, Parent   uint64
		Path, Name, SHA string
		Size            int64
	}
	type row struct {
		Set, File, FileSHA string
		Entries, Opaque    int
		Streams            []stream
	}
	var m struct{ Rows []row }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4580/out/result.json")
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
	var panel []row
	for _, q := range m.Rows {
		if q.Set == "public" && q.File == "ntfs-short_names.raw" || q.Set == "4544" || q.Set == "4550" {
			panel = append(panel, q)
		}
	}
	for i, q := range panel {
		env := "ZS" + q.Set + "_INPUT"
		if q.Set == "public" {
			env = "ZS4553_INPUT"
		}
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/image-%d", i), File: filepath.Join(os.Getenv(env), q.File)}))
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	var streams, opaque, links int
	var logical int64
	for i, q := range panel {
		src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: fmt.Sprintf("/image-%d", i)}
		root, e := s.FileTreeImportNTFSBundle(ctx, src, id(q.FileSHA), 128<<20, 8<<20, 16<<20, 4096, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20, 10000, 10000)
		must(e)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		file, e := rd.Open("/catalog.json")
		must(e)
		if file.Info.Size > 1<<20 {
			t.Fatal("manifest size")
		}
		buf, e := io.ReadAll(io.NewSectionReader(file, 0, file.Info.Size))
		must(e)
		var c NTFSPromotionManifest
		must(json.Unmarshal(buf, &c))
		if c.Version != 1 || c.SourceSHA != id(q.FileSHA) || len(c.Entries) != q.Entries || len(c.Streams) != len(q.Streams) {
			t.Fatal("manifest identity")
		}
		type key struct {
			inode uint64
			name  string
		}
		want := map[key]stream{}
		for _, v := range q.Streams {
			want[key{v.Inode, v.Name}] = v
		}
		for _, v := range c.Streams {
			x, ok := want[key{v.Inode, v.Name}]
			if !ok || v.Bytes != x.Size || v.SHA != id(x.SHA) || v.DataRecordSHA == ([32]byte{}) {
				t.Fatal("stream manifest")
			}
			if v.Name != "" && v.Path != ntfsPromotionStreamPath(v.Inode, v.Sequence, v.Name) {
				t.Fatal("named stream path")
			}
			f, e := rd.Open(v.Path)
			must(e)
			if f.Info.Size != v.Bytes {
				t.Fatal("stream size")
			}
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != v.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
				t.Fatal("exact promoted bytes", v.Name)
			}
			streams++
			logical += v.Bytes
		}
		ids := map[uint64]uint64{}
		for _, v := range c.Entries {
			p := "/data" + v.Path
			if v.Opaque {
				opaque++
				if _, e := rd.Stat(p); e == nil {
					t.Fatal("opaque special materialized")
				}
				continue
			}
			info, e := rd.Stat(p)
			must(e)
			if v.Directory != info.IsDir() {
				t.Fatal("directory type")
			}
			if !v.Directory {
				if prior := ids[v.Inode]; prior != 0 {
					if prior != info.Ino {
						t.Fatal("hardlink identity")
					}
					links++
				} else {
					ids[v.Inode] = info.Ino
				}
			}
		}
		must(rd.Close())
	}
	src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/image-0"}
	bad := id(panel[0].FileSHA)
	bad[0] ^= 1
	if r, e := s.FileTreeImportNTFSBundle(ctx, src, bad, 128<<20, 8<<20, 16<<20, 4096, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20, 10000, 10000); e == nil || r != nil {
		t.Fatal("wrong source published")
	}
	src.Generation = 0
	if r, e := s.FileTreeImportNTFSBundle(ctx, src, id(panel[0].FileSHA), 128<<20, 8<<20, 16<<20, 4096, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20, 10000, 10000); e == nil || r != nil {
		t.Fatal("mutable source accepted")
	}
	vr, e := s.Verify(true)
	must(e)
	if len(panel) != 4 || streams != 128 || opaque != 1 || links != 1 {
		t.Fatal("inventory", len(panel), streams, opaque, links)
	}
	t.Logf("actual NTFS bundle imports=%d exact unique streams=%d logical bytes=%d opaque records=%d hardlink aliases=%d deep=%+v", len(panel), streams, logical, opaque, links, vr)
}
