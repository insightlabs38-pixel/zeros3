package main

import (
	"archive/zip"
	"bytes"
	"context"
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

func TestBacklogNativeHeldRootsPlan3983(t *testing.T) {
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
	missing := func(r rootRec, held ...int) (count, logical int64) {
		have := map[[32]byte]uint32{}
		for _, i := range held {
			if i < 0 {
				continue
			}
			for h, n := range roots[i].needs {
				if v, ok := have[h]; ok && v != n {
					t.Fatal("contradictory closure")
				}
				have[h] = n
			}
		}
		for h, n := range r.needs {
			if v, ok := have[h]; ok {
				if v != n {
					t.Fatal("length")
				}
			} else {
				count++
				logical += int64(n)
			}
		}
		return
	}
	idOf := func(rr rootRec) FileTreePlanRoot {
		return FileTreePlanRoot{Tree: rr.root.Tree, Generation: rr.root.Gen, Commitment: rr.root.Commitment()}
	}
	actualPlan := func(rr rootRec, indices ...int) {
		ctx := context.Background()
		var ids []FileTreePlanRoot
		have := map[[32]byte]uint32{}
		for _, i := range indices {
			if i < 0 {
				continue
			}
			ids = append(ids, idOf(roots[i]))
			for h, n := range roots[i].needs {
				have[h] = n
			}
		}
		count, logical := missing(rr, indices...)
		maxOutput := int(count)
		v, e := source.FileTreePlanHeldRoots(ctx, idOf(rr), ids, maxOutput)
		must(e)
		if v.Target != idOf(rr) || v.NamedChunks != int64(len(rr.needs)) || v.MissingBytes != logical || int64(len(v.Missing)) != count {
			t.Fatal("exact held plan")
		}
		var total int64
		for _, n := range rr.needs {
			total += int64(n)
		}
		if v.NamedBytes != total {
			t.Fatal("named bytes")
		}
		for i, n := range v.Missing {
			if rr.needs[n.SHA] != n.Length || have[n.SHA] != 0 {
				t.Fatal("held exclusion")
			}
			if i > 0 && bytes.Compare(v.Missing[i-1].SHA[:], n.SHA[:]) >= 0 {
				t.Fatal("sorted unique")
			}
		}
		if len(ids) > 0 {
			dup := append(append([]FileTreePlanRoot{}, ids...), ids[0])
			other, e := source.FileTreePlanHeldRoots(ctx, idOf(rr), dup, 0)
			must(e)
			if other.MissingBytes != logical || len(other.Missing) != int(count) {
				t.Fatal("duplicate root changed complement")
			}
		}
		reject := func(ctx context.Context, target FileTreePlanRoot, held []FileTreePlanRoot, budget int) {
			r, e := source.FileTreePlanHeldRoots(ctx, target, held, budget)
			if e == nil || len(r.Missing) != 0 || r.NamedChunks != 0 {
				t.Fatal("partial invalid plan")
			}
		}
		if count > 1 {
			reject(ctx, idOf(rr), ids, int(count)-1)
		}
		bad := idOf(rr)
		bad.Commitment[0] ^= 1
		reject(ctx, bad, ids, 0)
		reject(ctx, idOf(rr), append(append([]FileTreePlanRoot{}, ids...), bad), 0)
		c, cancel := context.WithCancel(ctx)
		cancel()
		reject(c, idOf(rr), ids, 0)
	}
	var adj, ser, hyb, global int64
	var previous []int
	for i, r := range roots {
		_, a := missing(r, i-1)
		_, b := missing(r, parent[i])
		_, c := missing(r, i-1, parent[i])
		_, g := missing(r, previous...)
		actualPlan(r, i-1)
		actualPlan(r, parent[i])
		actualPlan(r, i-1, parent[i])
		// Full target held by itself has an exact empty named difference.
		own, e := source.FileTreePlanHeldRoots(context.Background(), idOf(r), []FileTreePlanRoot{idOf(r)}, 0)
		must(e)
		if len(own.Missing) != 0 || own.MissingBytes != 0 {
			t.Fatal("self held")
		}
		adj += a
		ser += b
		hyb += c
		global += g
		previous = append(previous, i)
	}
	t.Logf("actual ordinary native root closure all chronological logical global=%d adjacent=%d series=%d hybrid=%d", global, adj, ser, hyb)
	target := roots[selected]
	var bundle bytes.Buffer
	exp, e := source.FileTreeBundleExport(target.root.Tree, target.root.Gen, 0, &bundle)
	must(e)
	if int64(bundle.Len()) != exp.BundleBytes {
		t.Fatal("wire")
	}
	for _, v := range []struct {
		name string
		held []int
	}{{"previous-release", []int{selected - 1}}, {"same-series", []int{parent[selected]}}, {"hybrid", []int{selected - 1, parent[selected]}}} {
		dst, e := OpenStore(t.TempDir())
		must(e)
		for _, j := range v.held {
			var pack bytes.Buffer
			rr := roots[j]
			_, e = source.FileTreeBundleExport(rr.root.Tree, rr.root.Gen, 0, &pack)
			must(e)
			b, e := dst.FileTreeBundleImport(bytes.NewReader(pack.Bytes()), false)
			must(e)
			verify(dst, b.Root, rr.files)
		}
		want, logical := missing(target, v.held...)
		var actualMissing int64
		for h, n := range target.needs {
			v, e := dst.casStat(h)
			if os.IsNotExist(e) {
				actualMissing++
			} else {
				must(e)
				if v != int64(n) {
					t.Fatal("receiver length")
				}
			}
		}
		if want != actualMissing {
			t.Fatal("actual held closure union", want, actualMissing)
		}
		before, e := dst.Usage(UsageOptions{})
		must(e)
		got, e := dst.FileTreeBundleImport(bytes.NewReader(bundle.Bytes()), false)
		must(e)
		if got.ChunksNew != want || got.Root.Commitment() != target.root.Commitment() {
			t.Fatal("actual import accounting")
		}
		verify(dst, got.Root, target.files)
		dst.sealSegments()
		after, e := dst.Usage(UsageOptions{})
		must(e)
		z, e := dst.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		t.Logf("target=%s receiver=%s named=%d missingChunks=%d missingLogical=%d actualNew=%d fullWire=%d growthAllocated=%d", vendor[selected].Version, v.name, len(target.needs), want, logical, got.ChunksNew, got.BundleBytes, after.Allocated-before.Allocated)
		must(dst.Close())
	}
	z, e := source.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
