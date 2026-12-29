package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type narCount3546 struct {
	r io.ReaderAt
	n int64
}

func (r *narCount3546) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeNAR3546(t *testing.T) {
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
	type match struct {
		Type            string
		Size, NarOffset int64
		Executable      bool
		Target          string
	}
	var ref []struct {
		Name                 string
		Paths, Logical, Wire int64
		Selected             map[string]match
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3544/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ref))
	d := "/workspace/scratch/59970b1bf780/zs-nar3543"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, x := range panel.Rows {
		p := filepath.Join(d, x.Name+".nar")
		f, e := os.Open(p)
		must(e)
		c := &narCount3546{r: f}
		v, e := OpenNAR(c, x.Wire, 0, 0)
		must(e)
		reads := c.n
		must(f.Close())
		if x.Paths > 0 && int64(v.NodeCount()) != x.Paths {
			t.Fatal(x.Name, "index node count")
		}
		if x.Name == "holdout" && reads > 1<<20 {
			t.Fatal("selector metadata read amplification", reads)
		}
		vr, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		v, e = s.VolumeOpenNAR(vr.Volume, vr.Gen, 0, 0)
		must(e)
		var logical, paths int64
		must(filepath.WalkDir(x.Source, func(p string, z fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(x.Source, p)
			if e != nil {
				return e
			}
			if rel == "." {
				rel = ""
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
			paths++
			switch {
			case z.IsDir():
				if n.Kind != "directory" {
					return fmt.Errorf("directory %s", name)
				}
				actual := []string{}
				if e = v.ListDir(n.ID, func(n NARNode) error {
					a, e := v.Name(n.ID)
					if e != nil {
						return e
					}
					actual = append(actual, a)
					return nil
				}); e != nil {
					return e
				}
				entries, e := os.ReadDir(p)
				if e != nil {
					return e
				}
				if len(actual) != len(entries) {
					return fmt.Errorf("directory count")
				}
				for i, a := range actual {
					if a != entries[i].Name() {
						return fmt.Errorf("directory order")
					}
				}
			case z.Type()&fs.ModeSymlink != 0:
				if n.Kind != "symlink" {
					return fmt.Errorf("symlink kind")
				}
				a, e := v.Readlink(n.ID)
				if e != nil {
					return e
				}
				b, e := os.Readlink(p)
				if e != nil || a != b {
					return fmt.Errorf("raw symlink target")
				}
			default:
				if n.Kind != "regular" || n.Size != st.Size() || n.Executable != (st.Mode()&0100 != 0) {
					return fmt.Errorf("file metadata %s", name)
				}
				logical += n.Size
				r, e := v.OpenFile(n.ID)
				if e != nil {
					return e
				}
				h := sha256.New()
				k, e := io.CopyBuffer(h, io.NewSectionReader(r, 0, r.Size()), make([]byte, 64<<10))
				if e != nil {
					return e
				}
				q, e := os.Open(p)
				if e != nil {
					return e
				}
				hh := sha256.New()
				kk, e := io.Copy(hh, q)
				q.Close()
				if e != nil || k != kk || !bytes.Equal(h.Sum(nil), hh.Sum(nil)) {
					return fmt.Errorf("actual file digest %s", name)
				}
			}
			for _, rr := range ref {
				if rr.Name != x.Name {
					continue
				}
				if a, ok := rr.Selected[name]; ok {
					if a.Type != n.Kind || a.Size != n.Size || a.NarOffset != n.DataOffset || a.Executable != n.Executable {
						return fmt.Errorf("official selected NAR offset %s", name)
					}
				}
			}
			return nil
		}))
		if paths != int64(v.NodeCount()) || x.Paths > 0 && (paths != x.Paths || logical != x.Logical) {
			t.Fatal(x.Name, paths, logical)
		}
		w, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
		must(e)
		_, e = w.WriteAt([]byte{0}, 8)
		must(e)
		_, e = w.Commit()
		must(e)
		must(w.Close())
		if fresh, e := s.VolumeOpenNAR(vr.Volume, 0, 0, 0); e == nil {
			fresh.Close()
			t.Fatal("changed latest magic accepted")
		}
		if n, e := v.Node(0); e != nil || n.ID != 0 {
			t.Fatal("retained source")
		}
		must(v.Close())
		t.Logf("actual %s nodes=%d logical=%d wire=%d index reads=%d", x.Name, paths, logical, x.Wire, reads)
	}
	// Actual non-UTF8 names and deep paths are exercised by the source walk,
	// never JSON-normalized. Independent malformed canonical controls:
	tok := func(s string) []byte {
		b := make([]byte, 8+(len(s)+7)&^7)
		binary.LittleEndian.PutUint64(b, uint64(len(s)))
		copy(b[8:], s)
		return b
	}
	cat := func(xs ...string) []byte {
		var b []byte
		for _, x := range xs {
			b = append(b, tok(x)...)
		}
		return b
	}
	leaf := []string{"(", "type", "regular", "contents", "x", ")"}
	entry := func(name string) []string {
		return append(append([]string{"entry", "(", "name", name, "node"}, leaf...), ")")
	}
	directory := func(names ...string) []byte {
		x := []string{"nix-archive-1", "(", "type", "directory"}
		for _, n := range names {
			x = append(x, entry(n)...)
		}
		x = append(x, ")")
		return cat(x...)
	}
	for _, q := range [][]byte{directory("b", "a"), directory("a", "a"), directory("."), directory(".."), directory("a/b"), directory("a\x00b"), directory("")} {
		if _, e := OpenNAR(bytes.NewReader(q), int64(len(q)), 0, 0); e == nil {
			t.Fatal("invalid directory accepted")
		}
	}
	good := directory("a", "z")
	v, e := OpenNAR(bytes.NewReader(good), int64(len(good)), 0, 0)
	must(e)
	n, e := v.Lookup("/z")
	must(e)
	r, e := v.OpenFile(n.ID)
	must(e)
	q := make([]byte, 2)
	k, e := r.ReadAt(q, 0)
	if k != 1 || e != io.EOF || q[0] != 'x' {
		t.Fatal("file boundary", k, e, q)
	}
	if _, e := v.Lookup("/a/.."); e == nil {
		t.Fatal("noncanonical path")
	}
	if _, e := v.Lookup("/missing"); !os.IsNotExist(e) {
		t.Fatal("missing path", e)
	}
	for _, bad := range [][]byte{append(bytes.Clone(good), 0), bytes.Clone(good[:len(good)-1]), bytes.Clone(good)} {
		if len(bad) == len(good) {
			bad[23] = 1
		}
		if _, e := OpenNAR(bytes.NewReader(bad), int64(len(bad)), 0, 0); e == nil {
			t.Fatal("bad extent/padding accepted")
		}
	}
	// Explicit view offset/length selects the NAR rather than outer bytes.
	outer := append([]byte("prefix"), good...)
	outer = append(outer, []byte("suffix")...)
	v, e = OpenNAR(bytes.NewReader(outer), int64(len(outer)), 6, int64(len(good)))
	must(e)
	if v.NodeCount() != 3 {
		t.Fatal("selected NAR extent")
	}
	if _, e := v.Lookup(strings.Repeat("/", 3)); e == nil {
		t.Fatal("noncanonical path")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
