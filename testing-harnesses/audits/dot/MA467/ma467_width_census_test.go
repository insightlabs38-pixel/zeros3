package main

import (
	"math/bits"
	"path/filepath"
	"testing"
)

func TestMA467WidthCensus(t *testing.T) {
	for _, f := range ma465Files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			_, _, q, get, lim := ma465Build(t, f)
			d := repPQnewDecoder(q, get, lim, false)
			defs, dicts := map[int]int{}, map[int]int{}
			dictPages := 0
			for _, s := range q.Segs {
				if s.Kind != repPQSegData {
					continue
				}
				col := q.Cols[s.Col]
				if col.MaxDef > 0 {
					defs[bits.Len(uint(col.MaxDef))] += int(s.Page.NumValues)
				}
				if !repPQdictEnc(s.Page.Enc) || s.DictSeg < 0 {
					continue
				}
				dd, e := d.dictOf(s.DictSeg)
				if e != nil || dd == nil {
					t.Fatalf("dictionary definition: %v", e)
				}
				w := dd.indexWidth()
				if s.Lay.ValWidth || s.Lay.ValExpl {
					w = s.Lay.ValBW
				}
				dicts[w] += s.Present
				dictPages++
			}
			t.Logf("definition-values-by-width=%v dictionary-values-by-width=%v dictionary-pages=%d", defs, dicts, dictPages)
		})
	}
}
