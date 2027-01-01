package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyNestedProjectionReference5113(t *testing.T) {
	root := os.Getenv("ZS_ROOT5113")
	out := os.Getenv("ZS_OUT5113")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(root, "studies/5106/out/source.jsonl"))
	must(e)
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	matched := false
	for sc.Scan() {
		var pin struct {
			Name, SHA256 string
			Size         int
		}
		must(json.Unmarshal(sc.Bytes(), &pin))
		b, e := os.ReadFile(filepath.Join("/tmp/zs-nested5106", pin.Name))
		must(e)
		h := sha256.Sum256(b)
		if len(b) != pin.Size || hex.EncodeToString(h[:]) != pin.SHA256 {
			t.Fatal("source pin")
		}
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
		if e != nil {
			t.Logf("source=%s physical_refused=%v", pin.Name, e)
			continue
		}
		spans, e := f.Spans()
		must(e)
		var at int64
		for _, x := range spans {
			if x.Off != at {
				t.Fatal("span gap", pin.Name, x)
			}
			at += x.Len
		}
		if at != int64(len(b)) {
			t.Fatal("span cover")
		}
		var groupRows int64
		for _, g := range f.RowGroups {
			groupRows += g.NumRows
		}
		read := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
				return nil, errPQDamaged
			}
			return b[off : off+n], nil
		}
		_, semanticErr := pqRead(int64(len(b)), read)
		parts, total, e := pqProject(int64(len(b)), read, nil, nil)
		if e != nil {
			t.Logf("source=%s footer_rows=%d group_rows=%d semantic=%v projection_refused=%v", pin.Name, f.NumRows, groupRows, semanticErr, e)
			continue
		}
		var raw bytes.Buffer
		for _, p := range parts {
			if p.Source == nil {
				raw.Write(p.Data)
			} else {
				raw.Write(b[p.Offset : p.Offset+*p.Length])
			}
		}
		if int64(raw.Len()) != total {
			t.Fatal("projection length")
		}
		projected, e := repPQOpen(bytes.NewReader(raw.Bytes()), total, repStructuredParquetLimits())
		must(e)
		if projected.NumRows != groupRows || len(projected.RowGroups) != len(f.RowGroups) {
			t.Fatal("projected count", pin.Name, projected.NumRows, groupRows)
		}
		chunks := 0
		for i, g := range f.RowGroups {
			pg := projected.RowGroups[i]
			if len(g.Chunks) != len(pg.Chunks) || g.NumRows != pg.NumRows {
				t.Fatal("group geometry")
			}
			for j, c := range g.Chunks {
				y := pg.Chunks[j]
				if !bytes.Equal(b[c.Start:c.End], raw.Bytes()[y.Start:y.End]) {
					t.Fatal("physical chunk changed", pin.Name, i, j)
				}
				chunks++
			}
		}
		if pin.Name == "repeated_no_annotation.parquet" {
			if f.NumRows != 0 || groupRows != 6 || semanticErr == nil {
				t.Fatal("legacy boundary changed", f.NumRows, groupRows, semanticErr)
			}
			matched = true
		}
		must(os.WriteFile(filepath.Join(out, pin.Name), raw.Bytes(), 0600))
		t.Logf("source=%s footer_rows=%d group_rows=%d semantic_err=%v projected_rows=%d chunks_exact=%d source_bytes=%d projected_bytes=%d", pin.Name, f.NumRows, groupRows, semanticErr, projected.NumRows, chunks, len(b), total)
		n++
	}
	must(sc.Err())
	if !matched || n == 0 {
		t.Fatal("missing legacy projection")
	}
}
