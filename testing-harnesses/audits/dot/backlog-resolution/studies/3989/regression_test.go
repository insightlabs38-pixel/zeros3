package main

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogNativeReleaseClosureClasses3989(t *testing.T) {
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

	type incidence struct {
		mask uint64
		n    uint32
	}
	all := map[[32]byte]incidence{}
	var memberships int
	for i, rr := range roots {
		for h, n := range rr.needs {
			v := all[h]
			if v.mask != 0 && v.n != n {
				t.Fatal("native contradictory name length")
			}
			v.mask |= uint64(1) << i
			v.n = n
			all[h] = v
			memberships++
		}
	}
	names := make([][32]byte, 0, len(all))
	classSet := map[uint64]bool{}
	for h, v := range all {
		names = append(names, h)
		classSet[v.mask] = true
	}
	sort.Slice(names, func(i, j int) bool { return bytes.Compare(names[i][:], names[j][:]) < 0 })
	classes := make([]uint64, 0, len(classSet))
	for m := range classSet {
		classes = append(classes, m)
	}
	sort.Slice(classes, func(i, j int) bool { return classes[i] < classes[j] })
	ix := map[uint64]int{}
	for i, m := range classes {
		ix[m] = i
	}
	width := bits.Len(uint(len(classes) - 1))
	if width < 1 {
		width = 1
	}
	rootBytes := (len(roots) + 7) / 8
	code := make([]byte, (len(names)*width+7)/8)
	table := make([]byte, len(classes)*rootBytes)
	for i, m := range classes {
		for j := 0; j < rootBytes; j++ {
			table[i*rootBytes+j] = byte(m >> uint(8*j))
		}
	}
	for i, h := range names {
		v := ix[all[h].mask]
		for j := 0; j < width; j++ {
			if v&(1<<j) != 0 {
				k := i*width + j
				code[k/8] |= 1 << uint(k%8)
			}
		}
	}
	decode := func(i int) int {
		v := 0
		for j := 0; j < width; j++ {
			k := i*width + j
			if code[k/8]&(1<<uint(k%8)) != 0 {
				v |= 1 << j
			}
		}
		if v >= len(classes) {
			t.Fatal("class code")
		}
		return v
	}
	masks := make([]uint64, len(classes))
	for i := range masks {
		for j := 0; j < rootBytes; j++ {
			masks[i] |= uint64(table[i*rootBytes+j]) << uint(j*8)
		}
		if masks[i] != classes[i] {
			t.Fatal("table roundtrip")
		}
	}
	members := make([]int, len(names))
	for i, h := range names {
		members[i] = decode(i)
		if masks[members[i]] != all[h].mask {
			t.Fatal("class roundtrip")
		}
		for j, rr := range roots {
			n, ok := rr.needs[h]
			if ok != (masks[members[i]]&(1<<j) != 0) || ok && n != all[h].n {
				t.Fatal("native closure mismatch")
			}
		}
	}
	compress := func(b []byte) int {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		_, e := w.Write(b)
		must(e)
		must(w.Close())
		r, e := zlib.NewReader(bytes.NewReader(z.Bytes()))
		must(e)
		got, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if !bytes.Equal(got, b) {
			t.Fatal("compression roundtrip")
		}
		return z.Len()
	}
	var bitmapZlib int
	for i := range roots {
		b := make([]byte, (len(names)+7)/8)
		for j, h := range names {
			if _, ok := roots[i].needs[h]; ok {
				b[j/8] |= 1 << uint(j%8)
			}
		}
		bitmapZlib += compress(b)
	}
	var queries, exact int
	hits := make([]bool, len(classes))
	for mask := uint64(0); mask < uint64(1)<<len(roots); mask++ {
		for i, m := range masks {
			hits[i] = m&mask != 0
		}
		for i, h := range names {
			if hits[members[i]] != (all[h].mask&mask != 0) {
				t.Fatal("query")
			}
			exact++
		}
		queries++
	}
	t.Logf("actualRoots=%d names=%d memberships=%d classes=%d classWidth=%d direct=%d dictionary=%d classTable=%d packedCodes=%d packedZlib=%d rawRootBitmaps=%d rootBitmapZlib=%d allQueries=%d exact=%d", len(roots), len(names), memberships, len(classes), width, memberships*36, len(names)*36, len(table), len(code), compress(code), len(roots)*((len(names)+7)/8), bitmapZlib, queries, exact)
	z, e := source.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
