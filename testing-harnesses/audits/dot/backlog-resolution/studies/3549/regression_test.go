package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeNARProjection3549(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source         string
		Wire, Logical, Paths int64
		WireSHA              string `json:"wire_sha"`
	}
	var panel struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	var extra []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/3545/out/result.json")
	must(e)
	must(json.Unmarshal(b, &extra))
	panel.Rows = append(panel.Rows, extra...)
	base := "/workspace/scratch/59970b1bf780/zs-nar3543"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	ctx := context.Background()
	for _, x := range panel.Rows {
		p := filepath.Join(base, x.Name+".nar")
		vr, e := s.VolumeImportFile(p, g)
		must(e)
		st, e := os.Lstat(x.Source)
		must(e)
		rootName := ""
		rootPath := "/"
		if !st.IsDir() {
			rootName = "entry"
			rootPath = "/entry"
		}
		before, e := s.FileTrees()
		must(e)
		if x.Name == "control" {
			if _, e = s.ProjectNAR(ctx, vr.Volume, vr.Gen, 0, 0, rootName, fmt.Sprintf("%064x", 0), true); e == nil {
				t.Fatal("wrong expected NAR SHA published")
			}
			after, e := s.FileTrees()
			must(e)
			if len(before) != len(after) {
				t.Fatal("wrong SHA tree publication")
			}
		}
		if rootName != "" {
			if _, e = s.ProjectNAR(ctx, vr.Volume, vr.Gen, 0, 0, "", x.WireSHA, true); e == nil {
				t.Fatal("root file implicit path accepted")
			}
		}
		out, e := s.ProjectNAR(ctx, vr.Volume, vr.Gen, 0, 0, rootName, x.WireSHA, true)
		must(e)
		if out.Path != rootPath || out.NARSHA256 != x.WireSHA || out.Generation != 1 || out.SourceGeneration != vr.Gen || out.VerifiedBytes != out.LogicalBytes {
			t.Fatal("projected result", out)
		}
		must(s.VolumeDelete(vr.Volume))
		r, e := s.FileTreeOpenReader(out.Tree, out.Generation)
		must(e)
		var paths, logical int64
		must(filepath.WalkDir(x.Source, func(p string, z fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(x.Source, p)
			if e != nil {
				return e
			}
			name := rootPath
			if rel != "." {
				if name == "/" {
					name += filepath.ToSlash(rel)
				} else {
					name += "/" + filepath.ToSlash(rel)
				}
			}
			n, e := r.Stat(name)
			if e != nil {
				return e
			}
			st, e := os.Lstat(p)
			if e != nil {
				return e
			}
			paths++
			if n.UID != 0 || n.GID != 0 || n.Mtime.Unix() != 0 {
				return fmt.Errorf("normalized attrs %s", name)
			}
			switch {
			case z.IsDir():
				if n.Type != fs.ModeDir {
					return fmt.Errorf("directory type")
				}
			case z.Type()&fs.ModeSymlink != 0:
				target, e := os.Readlink(p)
				if e != nil || n.Type != fs.ModeSymlink || n.Target != target {
					return fmt.Errorf("raw symlink")
				}
			default:
				if n.Type != 0 || n.Size != st.Size() || (n.Mode&0100 != 0) != (st.Mode()&0100 != 0) || n.Nlink != 1 {
					return fmt.Errorf("normalized regular/independent inode %s", name)
				}
				logical += n.Size
				f, e := r.Open(name)
				if e != nil {
					return e
				}
				h := sha256.New()
				k, e := io.CopyBuffer(h, io.NewSectionReader(f, 0, n.Size), make([]byte, 64<<10))
				if e != nil {
					return e
				}
				q, e := os.Open(p)
				if e != nil {
					return e
				}
				hh := sha256.New()
				j, e := io.Copy(hh, q)
				q.Close()
				if e != nil || k != j || !bytes.Equal(h.Sum(nil), hh.Sum(nil)) {
					return fmt.Errorf("source-retired regular SHA %s", name)
				}
			}
			return nil
		}))
		if paths != out.Files+out.Directories+out.Symlinks || logical != out.LogicalBytes || x.Paths > 0 && (paths != x.Paths || logical != x.Logical) {
			t.Fatal(paths, logical, out)
		}
		if x.Name == "original" || x.Name == "holdout" {
			a, e := r.Stat("/large.bin")
			must(e)
			b, e := r.Stat("/nested/hard.bin")
			must(e)
			if a.Ino == b.Ino {
				t.Fatal("invented hardlink alias")
			}
		}
		must(r.Close())
		t.Logf("actual NAR projection %s nodes=%d logical=%d named=%d copied=%d verified=%d source retired", x.Name, paths, logical, out.NamedBytes, out.CopiedBytes, out.VerifiedBytes)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
