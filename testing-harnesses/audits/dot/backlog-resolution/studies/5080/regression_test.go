package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParquetLogicalPathAnnotations5080(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_LOGICAL5080"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	files, leaves, annot, variantGroups := 0, 0, 0, 0
	for sc.Scan() {
		var x struct {
			Path, SHA256 string
			Bytes        int64
			Leaves       []struct {
				Path  []string
				Marks []*struct {
					ID      int16
					Version *int8
				}
			}
		}
		if e := json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5080"), x.Path))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if int64(len(b)) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
			t.Fatal("source identity")
		}
		m, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
		if e != nil || len(m.Columns) != len(x.Leaves) {
			t.Fatal(x.Path, e)
		}
		for i, c := range m.Columns {
			w := x.Leaves[i]
			if !slices.Equal(c.Path, w.Path) {
				t.Fatal("path", x.Path, c.Path, w.Path)
			}
			any := false
			for _, a := range w.Marks {
				if a != nil {
					any = true
				}
			}
			if !any {
				if c.PathLogical != nil {
					t.Fatal("unexpected annotation", x.Path, c)
				}
				continue
			}
			if len(c.PathLogical) != len(w.Marks) {
				t.Fatal("annotation path extent", x.Path, c)
			}
			for j, a := range c.PathLogical {
				v := w.Marks[j]
				if v == nil {
					if a.State != 0 {
						t.Fatal("absent", x.Path, c)
					}
				} else {
					if a.State != 1 || a.ID != v.ID || a.HasVersion != (v.Version != nil) || v.Version != nil && a.Version != *v.Version {
						t.Fatal("physical annotation", x.Path, c, v)
					}
					annot++
					if a.ID == 16 {
						variantGroups++
					}
				}
			}
		}
		files++
		leaves += len(m.Columns)
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if files != 28 || variantGroups != 4 {
		t.Fatal(files, variantGroups)
	}
	t.Logf("actual files=%d leaves=%d annotated path components=%d Variant group references=%d exact independent physical Thrift", files, leaves, annot, variantGroups)
}
