package main

import (
	"bytes"
	"maps"
	"path/filepath"
	"testing"
)

func ma466Dicts(rec *repPQRecipe) []int {
	rows := []int{}
	for i, s := range rec.Segs {
		if s.Kind == repPQSegDict && !s.DictExplicit {
			rows = append(rows, i)
		}
	}
	return rows
}

func TestMA466DictIndex(t *testing.T) {
	cases := 0
	for _, f := range ma465Files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			b, raw, rec, get, lim := ma465Build(t, f)
			d := repPQnewDecoder(rec, get, lim, false)
			types := ma466Dicts(rec)
			keys, total := 0, 0
			for _, i := range types {
				a, e := d.dictOf(i)
				if e != nil {
					t.Fatal(e)
				}
				ref := repPQnewDict(a.vals)
				if !maps.Equal(a.idx, ref.idx) || a.dup != ref.dup || a.dup || len(a.idx) != int(rec.Segs[i].Page.NumValues) {
					t.Fatal("inferred dictionary changed exact value to index")
				}
				keys += len(a.idx)
				total += len(a.vals.buf)
			}
			cases += len(types)
			var out bytes.Buffer
			if e := repPQDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), b) {
				t.Fatalf("whole original: %v", e)
			}
			t.Logf("inferred=%d distinct_keys=%d bytes=%d", len(types), keys, total)
		})
	}
	if cases == 0 {
		t.Fatal("fixture panel did not exercise inferred dictionaries")
	}
}

func BenchmarkMA466DictIndex(b *testing.B) {
	for _, f := range ma465Files {
		b.Run(filepath.Base(f), func(b *testing.B) {
			_, _, rec, get, lim := ma465Build(b, f)
			rows := ma466Dicts(rec)
			if len(rows) == 0 {
				b.Skip("no inferred dictionaries")
			}
			d := repPQnewDecoder(rec, get, lim, false)
			for b.Loop() {
				for _, x := range rows {
					cs := d.columnState(rec.Segs[x].Col)
					cs.dictSeg, cs.dict = -1, nil
					if dict, e := d.dictOf(x); e != nil || dict == nil {
						b.Fatalf("dict: %v", e)
					}
				}
			}
		})
	}
}
