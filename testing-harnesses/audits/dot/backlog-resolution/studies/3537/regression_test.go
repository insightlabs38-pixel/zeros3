package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeComposeFSMetadata3537(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type rr struct {
		Profile            string
		Paths              int64
		ExternalObjects    int64 `json:"external_objects"`
		MetacopyPaths      int64 `json:"metacopy_paths"`
		InlineRegularBytes int64 `json:"inline_regular_bytes"`
		ExternalPathBytes  int64 `json:"external_path_bytes"`
	}
	var refs struct{ Rows []rr }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3506/out/result.json")
	must(e)
	must(json.Unmarshal(b, &refs))
	base := "/workspace/scratch/59970b1bf780"
	d := filepath.Join(base, "zs-composefs3503")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, ref := range refs.Rows {
		src := filepath.Join(base, "zs-erofs3448/source")
		if ref.Profile == "holdout" {
			src = filepath.Join(base, "zs-erofs3448/hybrid3495-holdout")
		}
		p := filepath.Join(d, ref.Profile+"-a.cfs")
		vr, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		v, e := s.VolumeOpenComposeFSMetadata(vr.Volume, vr.Gen, 0, 0)
		must(e)
		generic, e := s.VolumeOpenEROFS(vr.Volume, vr.Gen, 0, 0)
		must(e)
		if _, e := generic.Lookup("/page.bin"); e == nil {
			t.Fatal("generic chunk feature absence accepted")
		}
		must(generic.Close())
		ext, e := v.Lookup("/page.bin")
		must(e)
		if !ext.External() || ext.Layout != 4 {
			t.Fatal("actual metadata-only node missing")
		}
		if e := v.v.mapRange(ext.EROFSNode, 0, 1, func(int64, int64, int64, bool) error { return nil }); e == nil {
			t.Fatal("metadata-only layout allowed data mapping")
		}
		objects := map[string]bool{}
		var count, inline, external, meta int64
		var large, hard uint64
		must(filepath.WalkDir(src, func(p string, z fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(src, p)
			if e != nil {
				return e
			}
			if rel == "." {
				rel = ""
			} else {
				count++
			}
			name := "/" + filepath.ToSlash(rel)
			n, e := v.Lookup(name)
			if e != nil {
				return e
			}
			st, e := os.Lstat(p)
			if e != nil {
				return e
			}
			raw := st.Sys().(*syscall.Stat_t)
			if n.Mode != uint16(raw.Mode) || n.UID != raw.Uid || n.GID != raw.Gid || !time.Unix(n.Seconds, int64(n.Nanos)).Equal(st.ModTime()) {
				return fmt.Errorf("metadata differs %s", name)
			}
			switch {
			case z.IsDir():
				if n.Mode&0xf000 != 0x4000 {
					return fmt.Errorf("directory %s", name)
				}
			case z.Type()&fs.ModeSymlink != 0:
				a, e := v.Readlink(name)
				if e != nil {
					return e
				}
				b, e := os.Readlink(p)
				if e != nil || a != b {
					return fmt.Errorf("symlink %s", name)
				}
			default:
				if n.External() {
					meta++
					external += n.Size
					objects[n.Object] = true
					if n.Object != n.Digest[:2]+"/"+n.Digest[2:] {
						return fmt.Errorf("declared object mismatch")
					}
					if q, e := v.OpenInline(name); e == nil || q != nil {
						return fmt.Errorf("external inode exposed as inline")
					}
					p0 := filepath.Join(d, "objects", n.Object)
					a, e := os.Stat(p0)
					if e != nil || a.Size() != n.Size {
						return fmt.Errorf("actual backing object %s", name)
					}
				} else {
					inline += n.Size
					f, e := v.OpenInline(name)
					if e != nil {
						return e
					}
					h := sha256.New()
					k, e := io.Copy(h, io.NewSectionReader(f, 0, n.Size))
					if e != nil {
						return e
					}
					b, e := os.ReadFile(p)
					if e != nil {
						return e
					}
					if k != n.Size || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", sha256.Sum256(b)) {
						return fmt.Errorf("actual inline bytes %s", name)
					}
				}
			}
			if rel == "large.bin" {
				large = n.NID
			}
			if rel == "nested/hard.bin" {
				hard = n.NID
			}
			return nil
		}))
		if count != ref.Paths || int64(len(objects)) != ref.ExternalObjects || meta != ref.MetacopyPaths || inline != ref.InlineRegularBytes || external != ref.ExternalPathBytes || large == 0 || hard == 0 || large == hard {
			t.Fatal("actual composefs projection receipt", count, len(objects), meta, inline, external, large, hard, ref)
		}
		b, e := os.ReadFile(filepath.Join(d, ref.Profile+".objects"))
		must(e)
		for _, x := range strings.Fields(string(b)) {
			if !objects[x] {
				t.Fatal("official object inventory mismatch", x)
			}
		}
		if _, e := v.Lookup("/00"); e == nil {
			t.Fatal("synthetic root whiteout exposed")
		}
		n, e := v.Lookup("/large.bin")
		must(e)
		for _, a := range n.Xattrs() {
			if a.Name == "user.unique" && len(a.Value) > 0 {
				a.Value[0] ^= 255
			}
		}
		m, e := v.Lookup("/large.bin")
		must(e)
		a, b0 := n.Xattrs(), m.Xattrs()
		if len(a) != len(b0) {
			t.Fatal("xattr mutation")
		}
		for i, x := range a {
			if fmt.Sprintf("%x", x.Value) != fmt.Sprintf("%x", b0[i].Value) {
				t.Fatal("xattr mutation")
			}
		}
		w, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
		must(e)
		_, e = w.WriteAt([]byte{0}, 0)
		must(e)
		_, e = w.Commit()
		must(e)
		must(w.Close())
		if bad, e := s.VolumeOpenComposeFSMetadata(vr.Volume, 0, 0, 0); e == nil {
			bad.Close()
			t.Fatal("invalid profile header accepted")
		}
		if q, e := v.Lookup("/large.bin"); e != nil || q.Object != n.Object {
			t.Fatal("retained previous source")
		}
		must(v.Close())
		t.Logf("actual composefs %s paths=%d external objects=%d inline=%d external logical=%d; synthetic whiteouts hidden, image hardlink identity exact", ref.Profile, count, len(objects), inline, external)
	}
	p := filepath.Join(d, "declared-links-a.cfs")
	r, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
	must(e)
	v, e := s.VolumeOpenComposeFSMetadata(r.Volume, r.Gen, 0, 0)
	must(e)
	a, e := v.Lookup("/large.bin")
	must(e)
	b2, e := v.Lookup("/nested/hard.bin")
	must(e)
	if a.NID != b2.NID || a.Links != 2 || b2.Links != 2 {
		t.Fatal("actual explicit image hardlinks not preserved", a, b2)
	}
	must(v.Close())
	p = filepath.Join(d, "declared-whiteout-a.cfs")
	r, e = s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
	must(e)
	if v, e := s.VolumeOpenComposeFSMetadata(r.Volume, r.Gen, 0, 0); e == nil {
		v.Close()
		t.Fatal("unqualified version1 profile accepted")
	}

}
