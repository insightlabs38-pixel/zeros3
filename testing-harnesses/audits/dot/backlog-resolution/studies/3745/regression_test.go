package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativePufferIndexSnapshots3745(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type fixture struct {
		Stage string
		Files []struct {
			Path, SHA string
			Size      int64
		}
		Queries []struct {
			ID   string
			Keys []uint64
			Hit  bool
		}
		Hits int
		Tags []string
	}
	var fixtures []fixture
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3744/out/native-fixture.json")
	must(e)
	must(json.Unmarshal(raw, &fixtures))
	if len(fixtures) != 3 {
		t.Fatal("three actual snapshots")
	}
	source := "/workspace/scratch/59970b1bf780/zs-puffer3744-fixture"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var roots []*FileTreeRoot
	for k, x := range fixtures {
		dir := t.TempDir()
		for _, f := range x.Files {
			if f.Path != filepath.Base(f.Path) {
				t.Fatal("fixture path")
			}
			b, e := os.ReadFile(filepath.Join(source, x.Stage, f.Path))
			must(e)
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != f.SHA || int64(len(b)) != f.Size {
				t.Fatal("fixture sha", f.Path)
			}
			must(os.WriteFile(filepath.Join(dir, f.Path), b, 0600))
		}
		var w *FileTree
		if k == 0 {
			w, e = s.fileTreeNew()
		} else {
			p := roots[k-1]
			w, e = s.FileTreeOpen(p.Tree, p.Gen)
		}
		must(e)
		z, e := w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
		must(e)
		p, e := w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, p)
		// Remove only the private duplicate used for ingestion. All subsequent reads use native roots.
		must(os.RemoveAll(dir))
		t.Logf("stage=%s gen=%d created=%d removed=%d updated=%d", x.Stage, p.Gen, z.Created, z.Removed, z.Updated)
	}
	verify := func(k int, full bool) {
		x := fixtures[k]
		p := roots[k]
		r, e := s.FileTreeOpenReader(p.Tree, p.Gen)
		must(e)
		defer r.Close()
		names, e := r.ReadDir("/")
		must(e)
		if len(names) != len(x.Files) {
			t.Fatal("native membership", k, len(names), len(x.Files))
		}
		files := map[string]*FileTreeFileReader{}
		for _, f := range x.Files {
			q, e := r.Open("/" + f.Path)
			must(e)
			if q.Info.Size != f.Size {
				t.Fatal("length", f.Path)
			}
			files[f.Path] = q
			if full {
				b, e := io.ReadAll(io.NewSectionReader(q, 0, q.Info.Size))
				must(e)
				h := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != f.SHA {
					t.Fatal("native physical digest", f.Path)
				}
				if strings.HasSuffix(f.Path, ".bin") {
					if len(b)%8 != 0 {
						t.Fatal("unaligned")
					}
					for off := 8; off < len(b); off += 8 {
						if binary.LittleEndian.Uint64(b[off-8:]) >= binary.LittleEndian.Uint64(b[off:]) {
							t.Fatal("not strictly sorted", f.Path, off)
						}
					}
				}
			}
		}
		manifest := files["manifest.json"]
		if manifest == nil {
			t.Fatal("missing manifest")
		}
		b, e := io.ReadAll(io.NewSectionReader(manifest, 0, manifest.Info.Size))
		must(e)
		var m struct {
			Segments []struct{ Tags, Files []string }
			Sidecars map[string][]string
		}
		must(json.Unmarshal(b, &m))
		if len(m.Sidecars) != len(x.Tags) {
			t.Fatal("lineage count")
		}
		for _, tag := range x.Tags {
			if len(m.Sidecars[tag]) != 8 {
				t.Fatal("tag sidecar", tag)
			}
		}
		for _, seg := range m.Segments {
			if len(seg.Files) != 8 {
				t.Fatal("band count")
			}
			for _, tag := range seg.Tags {
				if len(m.Sidecars[tag]) != 8 {
					t.Fatal("missing segment tag", tag)
				}
			}
		}
		var counter int
		has := func(f *FileTreeFileReader, key uint64) bool {
			if f == nil {
				t.Fatal("missing band")
			}
			lo, hi := int64(0), f.Info.Size/8
			var b [8]byte
			for lo < hi {
				mid := (lo + hi) / 2
				n, e := f.ReadAt(b[:], mid*8)
				must(e)
				if n != 8 {
					t.Fatal("short band read")
				}
				counter++
				v := binary.LittleEndian.Uint64(b[:])
				if v < key {
					lo = mid + 1
				} else if v > key {
					hi = mid
				} else {
					return true
				}
			}
			return false
		}
		hits := 0
		for _, q := range x.Queries {
			if len(q.Keys) != 8 {
				t.Fatal("query bands")
			}
			hit := false
			for band, key := range q.Keys {
				for _, seg := range m.Segments {
					if has(files[seg.Files[band]], key) {
						hit = true
						break
					}
				}
				if hit {
					break
				}
			}
			if hit != q.Hit {
				t.Fatal("exact configured membership", x.Stage, q.ID, hit, q.Hit)
			}
			if hit {
				hits++
			}
		}
		if hits != x.Hits {
			t.Fatal("actual hits", hits, x.Hits)
		}
		t.Logf("stage=%s gen=%d queries=%d exact hits=%d comparisons=%d full=%v", x.Stage, p.Gen, len(x.Queries), hits, counter, full)
	}
	for k := range roots {
		verify(k, true)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	storePath := s.root
	must(s.Close())
	s = nil
	s, e = OpenStore(storePath)
	must(e)
	for k := range roots {
		verify(k, false)
	}
}
