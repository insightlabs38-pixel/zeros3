package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type expectedExtent5253 struct {
	Label, Mode string
	Generation  uint64
	Extents     []OCDBTSelectedExtent
}

func extentExpected5253(t *testing.T) []expectedExtent5253 {
	t.Helper()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5204"), "studies/5252/out/expected.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	d := json.NewDecoder(z)
	a := []expectedExtent5253{}
	for {
		var x expectedExtent5253
		e = d.Decode(&x)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, x)
	}
	if len(a) != 28 {
		t.Fatal("actual extent count", len(a))
	}
	return a
}
func compareExtent5253(t *testing.T, r *OCDBTPlanReceipt, x expectedExtent5253, hashed bool) {
	t.Helper()
	if r.Generation != x.Generation || len(r.Extents) != len(x.Extents) {
		t.Fatal("extent coverage", x.Label, x.Mode, x.Generation, len(r.Extents), len(x.Extents))
	}
	var atomic, union, end uint64
	last := ""
	all := true
	for i, v := range x.Extents {
		w := v
		if !hashed && w.Kind == "value" {
			w.SHA256 = ""
			all = false
		}
		if r.Extents[i] != w {
			t.Fatal("actual exact extent", x.Label, x.Mode, x.Generation, i, r.Extents[i], w)
		}
		atomic += v.Length
		if v.Path != last {
			last = v.Path
			end = 0
		}
		z := v.Offset + v.Length
		if z > end {
			union += z - max(end, v.Offset)
			end = z
		}
	}
	if r.ExtentsHashed != all || r.AtomicExtentBytes != atomic || r.ExtentBytes != union {
		t.Fatal("extent summary scope", r.ExtentsHashed, all, r.AtomicExtentBytes, atomic, r.ExtentBytes, union)
	}
}
func TestActualExtentPortable5253(t *testing.T) {
	roots := map[string]string{"uncompressed": os.Getenv("ZS_UNCOMP5238"), "compressed": os.Getenv("ZS_COMP5238")}
	for _, x := range extentExpected5253(t) {
		root := filepath.Join(roots[x.Label], x.Mode)
		files := map[string][]byte{}
		e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			files[filepath.ToSlash(rel)] = b
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		a := ocPlanAccess{open: func(p string) (io.ReaderAt, int64, error) {
			b, ok := files[p]
			if !ok {
				return nil, 0, os.ErrNotExist
			}
			return bytes.NewReader(b), int64(len(b)), nil
		}, list: func() ([]string, error) {
			v := []string{}
			for p := range files {
				v = append(v, p)
			}
			return v, nil
		}}
		o := OCDBTPlanOptions{Generation: x.Generation, HashValues: true, IncludeExtents: true, MaxExtents: len(x.Extents)}
		r, e := ocPlanRun(a, o)
		if e != nil {
			t.Fatal(x.Label, x.Mode, x.Generation, e)
		}
		compareExtent5253(t, r, x, true)
		o.HashValues = false
		p, e := ocPlanRun(a, o)
		if e != nil {
			t.Fatal(e)
		}
		compareExtent5253(t, p, x, false)
		o.IncludeExtents = false
		z, e := ocPlanRun(a, o)
		if e != nil || len(z.Extents) != 0 || !reflect.DeepEqual(z.Files, p.Files) {
			t.Fatal("unchanged default", e)
		}
		if len(x.Extents) > 1 {
			o.IncludeExtents = true
			o.MaxExtents--
			if _, e = ocPlanRun(a, o); e == nil {
				t.Fatal("one-under extent cap")
			}
		}
		t.Logf("actual %s %s gen=%d spans=%d extent_bytes=%d exact=true", x.Label, x.Mode, x.Generation, len(r.Extents), r.ExtentBytes)
	}
}
