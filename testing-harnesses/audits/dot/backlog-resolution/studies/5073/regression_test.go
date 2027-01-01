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

func TestParquetSchemaFieldIDs5073(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PQIDS5073"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var count, columns, parts int
	for sc.Scan() {
		var x struct {
			Path        string
			SHA256      string
			Bytes, Rows int64
			Columns     []struct {
				Path []string
				IDs  []*int32
			}
		}
		if e := json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		p := x.Path
		if !filepath.IsAbs(p) {
			p = filepath.Join(os.Getenv("ZS_ROOT5073"), p)
		}
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if int64(len(b)) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
			t.Fatal("fixture pin", p)
		}
		m, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
		if e != nil || m.NumRows != x.Rows || len(m.Columns) != len(x.Columns) {
			t.Fatal(p, e)
		}
		for i, c := range m.Columns {
			w := x.Columns[i]
			if !slices.Equal(c.Path, w.Path) {
				t.Fatal("path", p, c.Path, w.Path)
			}
			noIDs := true
			for _, id := range w.IDs {
				if id != nil {
					noIDs = false
				}
			}
			if noIDs {
				if c.PathIDs != nil {
					t.Fatal("all identifiers absent", p, c)
				}
				continue
			}
			if len(c.PathIDs) != len(w.IDs) {
				t.Fatal("path ID cardinality", p, c)
			}
			for j, x := range c.PathIDs {
				want := w.IDs[j]
				if want == nil {
					if x.State != 0 {
						t.Fatal("absent", p, c)
					}
				} else if x.State != 1 || x.ID != *want {
					t.Fatal("field id", p, c, *want)
				}
				parts++
			}
		}
		count++
		columns += len(m.Columns)
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if count != 23 {
		t.Fatal("source inventory", count)
	}
	t.Logf("actual files=%d leaf columns=%d path ID components=%d, exact external PyArrow metadata", count, columns, parts)
}
func TestSchemaFieldIDAmbiguity5073(t *testing.T) {
	for _, x := range []struct {
		raw   []byte
		state uint8
		id    int32
	}{
		{[]byte{0}, 0, 0},
		{[]byte{0x95, 0, 0}, 1, 0},
		{[]byte{0x95, 13, 0}, 1, -7},            // ZigZag -7
		{[]byte{0x95, 2, 0x05, 18, 4, 0}, 2, 0}, // same field tag twice
		{[]byte{0x98, 1, 'x', 0}, 2, 0},         // wrong field type, safely skip
	} {
		q, e := repPQparseSchemaElem(repTCNewReader(x.raw, repTCLimits{}))
		if e != nil || q.fieldID.State != x.state || q.fieldID.ID != x.id {
			t.Fatal(x, q, e)
		}
	}
}
