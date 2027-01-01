package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type closureOC5239 struct {
	Label, Mode string
	Generation  uint64
	Files       []string
	Versions    []OCDBTVersion
}

func closureOC5239Read(t *testing.T) []closureOC5239 {
	t.Helper()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5238"), "studies/5239/out/expected.jsonl.gz"))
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
	a := []closureOC5239{}
	for {
		var x closureOC5239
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
		t.Fatal("actual closure count", len(a))
	}
	return a
}
func TestPortableClosure5239(t *testing.T) {
	all := closureOC5239Read(t)
	roots := map[string]string{"uncompressed": os.Getenv("ZS_UNCOMP5238"), "compressed": os.Getenv("ZS_COMP5238")}
	for _, x := range all {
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
		p, e := ocPlanRun(a, OCDBTPlanOptions{Generation: x.Generation})
		if e != nil {
			t.Fatal(x.Label, x.Mode, x.Generation, e)
		}
		if !slices.Equal(p.Files, x.Files) || !slices.Equal(p.Versions, x.Versions) {
			t.Fatal("exact independent closure/version metadata", x.Label, x.Mode, x.Generation, p.Files, x.Files, p.Versions, x.Versions)
		}
		t.Logf("actual %s %s generation=%d files=%d versions=%d exact=true", x.Label, x.Mode, x.Generation, len(p.Files), len(p.Versions))
	}
}
