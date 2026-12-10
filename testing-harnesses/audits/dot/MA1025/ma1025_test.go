package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestMA1025DetachedScratch(t *testing.T) {
	family := [][]string{
		{"jq-1.6.tar.gz", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"},
		{"curl-8_10_1.tar.gz", "curl-8_15_0.tar.gz", "curl-8_17_0.tar.gz"},
	}
	for _, names := range family {
		t.Run(names[0], func(t *testing.T) {
			l := newAuthLab(t)
			var inputs []detachedDeflateInput
			for i, name := range names {
				raw, e := os.ReadFile("../../ma849/archives/" + name)
				mustOK(t, e)
				key := fmt.Sprintf("edition-%d", i)
				l.put(key, raw)
				inputs = append(inputs, detachedDeflateInput{manifest: l.man(key), wire: raw})
			}
			plans, e := parseDetachedDeflate(t.Context(), inputs)
			mustOK(t, e)
			price := newCompressor(true)
			cat, e := buildDetachedDeflateCatalog(t.Context(), inputs, plans, detachedDeflateCellTokens, price)
			mustOK(t, e)
			pages, table, e := detachedDeflateMakePages(t.Context(), cat.cells)
			mustOK(t, e)
			if len(cat.cells) == 0 || len(pages) == 0 {
				t.Fatal("no native detached cells")
			}
			all := make(map[int]bool, len(pages))
			for i := range pages {
				all[i] = true
			}
			offsets := detachedDeflateOffsets(pages, all)
			for _, cell := range cat.cells {
				h, n := ma1025OldCellKey(cell.tokens)
				got, gn := detachedDeflateCellKey(cell.tokens)
				if got != h || gn != n {
					t.Fatal("detached cell-key encoding changed")
				}
			}
			packets := 0
			for _, p := range plans {
				for _, b := range p.blocks {
					if !bytes.Equal(detachedDeflatePacket(b, offsets), ma1025OldPacket(b, offsets)) {
						t.Fatal("detached correction packet changed")
					}
					packets++
				}
			}
			restored := 0
			for i, in := range inputs {
				q, e := detachedDeflateCandidate(t.Context(), in, plans[i], pages, table, price)
				mustOK(t, e)
				if q == nil {
					continue
				}
				rr, e := unmarshalRep(q.records[q.root.Rep], repProdLimits)
				mustOK(t, e)
				p, e := parseDeflateTranslate(rr.Recipe)
				mustOK(t, e)
				direct := func(h [32]byte) ([]byte, error) {
					if b, ok := q.records[h]; ok {
						return b, nil
					}
					return nil, errRepMissing
				}
				out, _, e := p.read(0, len(in.wire), len(rr.Recipe), direct)
				mustOK(t, e)
				if !bytes.Equal(out, in.wire) {
					t.Fatal("native detached restore differs")
				}
				restored++
			}
			if restored == 0 || packets == 0 {
				t.Fatal("positive detached replay not exercised")
			}
			t.Logf("MA1025 exact cells=%d packets=%d archived_restores=%d", len(cat.cells), packets, restored)
		})
	}
}
