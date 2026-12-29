package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogNativeReleaseSharedNodes3984(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		name string
		body []byte
	}
	readZip := func(f *zip.File) []byte {
		r, e := f.Open()
		must(e)
		defer r.Close()
		b, e := io.ReadAll(r)
		must(e)
		return b
	}
	readWheel := func(p string) []file {
		z, e := zip.OpenReader(p)
		must(e)
		defer z.Close()
		rec := map[string][]string{}
		for _, f := range z.File {
			if strings.HasSuffix(f.Name, ".dist-info/RECORD") {
				r := csv.NewReader(strings.NewReader(string(readZip(f))))
				rows, e := r.ReadAll()
				must(e)
				for _, x := range rows {
					if len(x) != 3 {
						t.Fatal("record")
					}
					rec[x[0]] = x
				}
			}
		}
		var out []file
		for _, f := range z.File {
			if strings.HasPrefix(f.Name, "sqlalchemy/") && strings.HasSuffix(f.Name, ".py") {
				b := readZip(f)
				x := rec[f.Name]
				sum := sha256.Sum256(b)
				if len(x) != 3 || x[1] != "sha256="+base64.RawURLEncoding.EncodeToString(sum[:]) || x[2] != strconv.Itoa(len(b)) {
					t.Fatal("verified source file")
				}
				out = append(out, file{"/" + f.Name, b})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
		return out
	}
	var vendor []struct{ Version, File, SHA256 string }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3975/out/vendor.json")
	must(e)
	must(json.Unmarshal(raw, &vendor))
	if len(vendor) != 15 {
		t.Fatal("actual release count")
	}
	source, e := OpenStore(t.TempDir())
	must(e)
	defer source.Close()
	type rootRec struct {
		root  *FileTreeRoot
		files []file
		needs map[[32]byte]uint32
	}
	var roots []rootRec
	verify := func(s *Store, r *FileTreeRoot, fs []file) {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		defer rd.Close()
		for _, f := range fs {
			h, e := rd.Open(f.name)
			must(e)
			x := sha256.New()
			n, e := io.Copy(x, io.NewSectionReader(h, 0, h.Info.Size))
			must(e)
			if n != int64(len(f.body)) || fmt.Sprintf("%x", x.Sum(nil)) != fmt.Sprintf("%x", sha256.Sum256(f.body)) {
				t.Fatal("actual file read", f.name)
			}
		}
	}
	lines := map[string]int{}
	var parent []int
	var selected int = -1
	for i, v := range vendor {
		p := filepath.Join(os.Getenv("ZS3976_WHEELS"), v.File)
		b, e := os.ReadFile(p)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
			t.Fatal("wheel SHA")
		}
		fs := readWheel(p)
		w, e := source.fileTreeNew()
		must(e)
		must(w.MkdirAll("/sqlalchemy", 0755))
		dirs := map[string]bool{"/sqlalchemy": true}
		for _, f := range fs {
			dir := filepath.ToSlash(filepath.Dir(f.name))
			if !dirs[dir] {
				must(w.MkdirAll(dir, 0755))
				dirs[dir] = true
			}
			op := FileTreeOp{Op: "put", Path: f.name, Data: f.body}
			must(w.Apply(&op))
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		source.sealSegments()
		verify(source, r, fs)
		n, e := source.ftNeeds(r, nil)
		must(e)
		m := map[[32]byte]uint32{}
		for _, x := range n {
			m[x.sha] = x.length
		}
		roots = append(roots, rootRec{r, fs, m})
		line := strings.Join(strings.Split(v.Version, ".")[:2], ".")
		j, ok := lines[line]
		if !ok {
			j = -1
		}
		parent = append(parent, j)
		if line == "1.4" && j >= 0 && j != i-1 {
			selected = i
		}
		lines[line] = i
	}
	if selected < 0 {
		t.Fatal("actual interleave")
	}

	// Independent direct structural traversal: the same root set as the native closure reference.
	type nodeRecord struct {
		ref  volRef
		data map[[32]byte]uint32
		kids []volRef
	}
	visited := map[[32]byte]nodeRecord{}
	var demand, unique, logicalDemand, logicalUnique uint64
	union := map[[32]byte]uint32{}
	for ri, rr := range roots {
		local := map[[32]byte]bool{}
		have := map[[32]byte]uint32{}
		put := func(m map[[32]byte]uint32, sha [32]byte, length uint32) {
			if n, ok := m[sha]; ok && n != length {
				t.Fatal("different length")
			}
			m[sha] = length
		}
		var walk func(volRef)
		walk = func(ref volRef) {
			if local[ref.sum] {
				return
			}
			local[ref.sum] = true
			demand++
			nr, ok := visited[ref.sum]
			if !ok {
				n, e := source.ftNode(ref)
				must(e)
				nr = nodeRecord{ref: ref, data: map[[32]byte]uint32{}, kids: append([]volRef(nil), n.kids...)}
				if ref.level == 0 || ref.level == volRunLevel {
					for i, v := range n.vals {
						k := n.keys[i]
						if len(v) > 0 && k[8] == ftKindExtent && v[0] != ftInline {
							e, err := ftDecodeExtent(k, v)
							must(err)
							e.chunks(func(sum [32]byte, n int64) { put(nr.data, sum, uint32(n)) })
						}
					}
				}
				visited[ref.sum] = nr
				unique++
			}
			if nr.ref != ref {
				t.Fatal("descriptor disagreement")
			}
			for h, n := range nr.data {
				put(have, h, n)
			}
			put(have, ref.sum, ref.n)
			if ref.level != 0 && ref.level != volRunLevel {
				for _, child := range nr.kids {
					walk(child)
				}
			}
		}
		for _, ref := range rr.root.refs() {
			walk(ref)
		}
		if len(have) != len(rr.needs) {
			t.Fatal("direct closure size", len(have), len(rr.needs))
		}
		for h, n := range rr.needs {
			if have[h] != n {
				t.Fatal("independent traversal disagreement")
			}
			logicalDemand += uint64(n)
			if _, ok := union[h]; !ok {
				logicalUnique += uint64(n)
			}
			put(union, h, n)
		}
		t.Logf("rootOrdinal=%d generation=%d nodes=%d closure=%d uniqueNodesCumulative=%d", ri, rr.root.Gen, len(local), len(have), unique)
	}
	t.Logf("actualRoots=%d perRootDistinctNodes=%d unionNodes=%d repeatedNodes=%d summedNamedBytes=%d uniqueNamedBytes=%d", len(roots), demand, unique, demand-unique, logicalDemand, logicalUnique)

	z, e := source.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
