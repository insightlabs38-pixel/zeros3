package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sort"
	"testing"
)

type lr29PolicyCell struct {
	idx   int
	extra int64
	score float64
}

func lr29PackUnit(b []byte) int64 {
	if len(b) < zsUnitInline {
		return int64(len(b))
	}
	return packPriceLen(b) + packRecordBytes + 32
}

// This is an offline allocation planner, not a new on-disk format.
func TestLR29PackedPolicy(t *testing.T) {
	names := []string{"lua", "nginx", "zstd-src-fragment"}
	if h := os.Getenv("LR29_HOLDOUT"); h != "" {
		names = []string{h}
	}
	for _, name := range names {
		raw, plain := lr29Load(t, name+".tar.zst"), lr29Load(t, name+".tar")
		var ma, ex bytes.Buffer
		m, e := repZSParse(bytes.NewReader(raw), io.Discard, &ma, repZSOptions{})
		if e != nil {
			t.Fatal(e)
		}
		x, e := repZSParse(bytes.NewReader(raw), io.Discard, &ex, repZSOptions{NoSeqModel: true})
		if e != nil || len(m.UnitSizes) != len(x.UnitSizes) {
			t.Fatalf("explicit parse: %v", e)
		}
		reach, e := zsBlockReach(m.Skeleton, bytes.NewReader(ma.Bytes()), bytes.NewReader(plain))
		if e != nil {
			t.Fatal(e)
		}
		sizes, e := zsBlockSizes(bytes.NewReader(raw), int64(len(raw)), m.Skeleton)
		if e != nil {
			t.Fatal(e)
		}
		var cells []lr29PolicyCell
		var base int64
		var a, b, ci, ui int
		// Benefit proxy for an isolated range in a block:
		// uniform requested compressed offsets multiplied by actual plaintext reach.
		for fi := range m.Skeleton.Frames {
			for _, k := range m.Skeleton.Frames[fi].Blocks {
				if k.Type == repZSBlockCompressed {
					ci++
				}
				if !k.HasUnit() {
					continue
				}
				na, nb := int(m.UnitSizes[ui]), int(x.UnitSizes[ui])
				p, q := lr29PackUnit(ma.Bytes()[a:a+na]), lr29PackUnit(ex.Bytes()[b:b+nb])
				base += p
				if k.Model {
					extra := q - p
					value := float64(sizes[ci-1]) * float64(reach[ci-1]+uint64(k.DecLen))
					cells = append(cells, lr29PolicyCell{ui, extra, value / float64(max(1, extra))})
				}
				a, b, ui = a+na, b+nb, ui+1
			}
		}
		sort.Slice(cells, func(i, j int) bool {
			if cells[i].score == cells[j].score {
				return cells[i].idx < cells[j].idx
			}
			return cells[i].score > cells[j].score
		})
		budget := base / 20
		selected := map[int]bool{}
		var charged int64
		for _, c := range cells {
			if charged+c.extra <= budget {
				selected[c.idx] = true
				charged += c.extra
			}
		}
		a, b, ui = 0, 0, 0
		var units bytes.Buffer
		for fi := range m.Skeleton.Frames {
			frame := &m.Skeleton.Frames[fi]
			for bi := range frame.Blocks {
				k := &frame.Blocks[bi]
				if !k.HasUnit() {
					continue
				}
				na, nb := int(m.UnitSizes[ui]), int(x.UnitSizes[ui])
				if selected[ui] {
					k.Model = false
					units.Write(ex.Bytes()[b : b+nb])
					m.UnitSizes[ui] = uint32(nb)
				} else {
					units.Write(ma.Bytes()[a : a+na])
				}
				a, b, ui = a+na, b+nb, ui+1
			}
		}
		// A no-change-to-original-wire proof, including exact derived checkpoint data.
		var out bytes.Buffer
		_, e = repZSReplay(&out, m.Skeleton.Marshal(), bytes.NewReader(units.Bytes()), bytes.NewReader(plain), repZSDefaultLimits())
		if e != nil || !bytes.Equal(raw, out.Bytes()) {
			t.Fatalf("budgeted policy %s: %v", name, e)
		}
		r, e := zsBlockReach(m.Skeleton, bytes.NewReader(units.Bytes()), bytes.NewReader(plain))
		if e != nil {
			t.Fatal(e)
		}
		var weight, old, candidate uint64
		for i, s := range sizes {
			weight += s
			old += s * reach[i]
			candidate += s * r[i]
		}
		if weight == 0 {
			t.Fatal(fmt.Errorf("empty modeled corpus %s", name))
		}
		// Report the actual seek/reach varint bytes separately from the modeled unit price.
		recipeOld := repReachAppend(repSeekAppend(binary.AppendUvarint(nil, 1), sizes), reach)
		recipeNew := repReachAppend(repSeekAppend(binary.AppendUvarint(nil, 1), sizes), r)
		t.Logf("LR29POLICY %s selected=%d of=%d basePrice=%d deltaPrice=%d budget=%d weightedModelReach=%d weightedBudgetedReach=%d recipeOld=%d recipeNew=%d", name, len(selected), len(cells), base, charged, budget, old/weight, candidate/weight, len(recipeOld), len(recipeNew))
	}
}
