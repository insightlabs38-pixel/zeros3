package main

import (
	"fmt"
	"testing"
)

func TestMA121BudgetParity(t *testing.T) {
	for _, rows := range []uint32{0, 10, (2 << 20) - 1, 2 << 20, (2 << 20) + 1} {
		f := &repCLFile{HasBlob: true}
		var table, refsPerRow int
		for z, schema := range repCLschema {
			n := 0
			for _, cd := range schema {
				if cd.K != repCLKConst {
					n++
				}
			}
			if n == 1 {
				table, refsPerRow = z, n
				break
			}
		}
		if refsPerRow != 1 {
			t.Fatal("missing one-slot test table")
		}
		f.Tables[table].Rows = rows
		d := &repCLclrSource{}
		for _, token := range [][]byte{{0x12, 4}, {0x12, 0x80, 4}, {0x12, 0xc0, 0, 0, 4}, {0x08}, {0x12}} {
			es := []repCLBlobEntry{{Len: uint32(len(token))}}
			marks := []byte{repCLBlobType}
			n, _ := repCLCountSigStock121(repCLBlobType, token, false)
			c := &repCLCtx{F: f, blob: token, Blobs: es}
			got, e := counted121(c, d, marks, n, nil)
			want, q := repCLcountCompactSlotsAtStock121(f, d, token, es, marks, nil)
			if got != want || fmt.Sprint(e) != fmt.Sprint(q) {
				t.Fatal(rows, token, got, want, e, q)
			}
		}
	}
}

func TestMA121ConflictingKindParity(t *testing.T) {
	var data [256]byte
	f := &repCLFile{}
	j := 0
	var fields []int
	for z, schema := range repCLschema {
		var defs []repCLColLayout
		for i, cd := range schema {
			defs = append(defs, repCLColLayout{Off: 2 * i, W: 2})
			if cd.Sig == repCLSigMethod || cd.Sig == repCLSigField {
				f.Tables[z] = repCLTable{Rows: 1, Off: int64(j), RowSize: 2 * len(schema), Cols: defs}
				data[j+2*i] = 1
				if cd.Sig == repCLSigField {
					fields = append(fields, j+2*i)
				}
			}
		}
		if f.Tables[z].Rows != 0 {
			f.Tables[z].Cols = defs
			j += 2 * len(schema)
		}
	}
	h := &repCLHeapView{Blob: []byte{0, 0, 1}, Blobs: []repCLBlobEntry{{Off: 1, Len: 3}}}
	h.BlobAt = repCLMakeHeapIndex(h.Blobs)
	c := &repCLCtx{F: f, D: data[:], HV: h}
	mark, refs := marked121(c)
	prior := repCLderiveMarksAtStock121(c)
	if len(mark) != 1 || mark[0] != repCLBlobOpaque || len(prior) != 1 || prior[0] != mark[0] || refs != 0 {
		t.Fatalf("mark=%v stock=%v refs=%d", mark, prior, refs)
	}
	for _, off := range fields {
		data[off] = 0
	}
	mark, _ = marked121(c)
	if mark[0] != repCLBlobMethod {
		t.Fatalf("method-only marker = %v", mark)
	}
}
