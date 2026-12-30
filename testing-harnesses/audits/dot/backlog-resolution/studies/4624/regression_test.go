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

func TestBacklogNativeUFSImport4624(t *testing.T) {
	type row struct {
		Path, SHA, TargetSHA        string
		Inode, UID, GID             uint32
		Mode                        uint16
		Size, TargetBytes, MtimeSec int64
		MtimeNsec                   int
	}
	var m struct {
		Rows []struct {
			Study, Version  int
			File, SourceSHA string
			Base            int64
			Entries         []row
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4623/out/result.json")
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
	for i, q := range m.Rows {
		root := os.Getenv("ZS4614_INPUT")
		if q.Study == 4621 {
			root = os.Getenv("ZS4619_INPUT")
		}
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/image-%d", i), File: filepath.Join(root, q.File)}))
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	var rows, files, links, aliases int
	var logical int64
	for i, q := range m.Rows {
		src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: fmt.Sprintf("/image-%d", i)}
		mbr, bsd := -1, 0
		if q.Base > 8192 {
			mbr = 0
		}
		if q.Base == 0 {
			bsd = -1
		}
		root, e := s.FileTreeImportUFS(ctx, src, id(q.SourceSHA), mbr, bsd, 128<<20, 16<<20, 32<<20, 4096, 100, 2000, 20, 20000)
		must(e)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		seen := map[uint32]uint64{}
		for _, v := range q.Entries {
			info, e := rd.Stat(v.Path)
			must(e)
			if info.Mode != uint32(v.Mode&0xfff) || info.UID != v.UID || info.GID != v.GID || info.Mtime.Unix() != v.MtimeSec || info.Mtime.Nanosecond() != v.MtimeNsec {
				t.Fatal("native metadata", v.Path)
			}
			switch v.Mode & 0xf000 {
			case 0x4000:
				if !info.IsDir() {
					t.Fatal("native dir")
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
					t.Fatal("exact native payload", v.Path)
				}
				files++
				logical += n
			case 0xa000:
				if int64(len(info.Target)) != v.TargetBytes || sha256.Sum256([]byte(info.Target)) != id(v.TargetSHA) {
					t.Fatal("literal symlink")
				}
				links++
			default:
				t.Fatal("source mode")
			}
			if x := seen[v.Inode]; x != 0 {
				if x != info.Ino {
					t.Fatal("hardlink identity")
				}
				aliases++
			} else {
				seen[v.Inode] = info.Ino
			}
			rows++
		}
		must(rd.Close())
	}
	src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/image-0"}
	bad := id(m.Rows[0].SourceSHA)
	bad[0] ^= 1
	if r, e := s.FileTreeImportUFS(ctx, src, bad, -1, 0, 128<<20, 16<<20, 32<<20, 4096, 100, 2000, 20, 20000); e == nil || r != nil {
		t.Fatal("wrong source published")
	}
	src.Generation = 0
	if r, e := s.FileTreeImportUFS(ctx, src, id(m.Rows[0].SourceSHA), -1, 0, 128<<20, 16<<20, 32<<20, 4096, 100, 2000, 20, 20000); e == nil || r != nil {
		t.Fatal("mutable source accepted")
	}
	vr, e := s.Verify(true)
	must(e)
	if rows != 639 || files != 619 || links != 7 || aliases != 2 {
		t.Fatal("original inventory", rows, files, links, aliases)
	}
	t.Logf("actual native UFS imports=5 rows=%d exact files=%d logical=%d links=%d aliases=%d deep=%+v", rows, files, logical, links, aliases, vr)
}
