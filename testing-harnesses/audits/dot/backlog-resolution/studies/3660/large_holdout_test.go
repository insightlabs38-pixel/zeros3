package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func TestBacklogNativeRepeatedPairRandom3660(t *testing.T) {
	rng := rand.New(rand.NewSource(3660))
	geo, _ := (VolumeGeometry{Block: 4096, Fanout: 16}).geo()
	for n := 0; n < 4096; n++ {
		store := map[volRef][]byte{}
		makeNode := func(x *volNode) volRef {
			b := x.encode()
			r := volRef{sum: sha256.Sum256(b), n: uint32(len(b)), level: uint8(x.level)}
			store[r] = b
			return r
		}
		leaves := make([]volChild, 4)
		for i := range leaves {
			var rows []volRow
			for pos := uint64(0); pos < geo.span(0); {
				take := min(uint64(1+rng.Intn(4)), geo.span(0)-pos)
				kind := uint8(rng.Intn(3))
				if kind != volHole {
					x := volRow{start: pos, n: take, kind: kind}
					if kind == volData {
						x.log = geo.blockLog
						x.clen = uint32(take << x.log)
						x.sum[0] = byte(i + 1)
						x.sum[1] = byte(rng.Intn(4))
					}
					rows = volAppendRow(rows, x)
				}
				pos += take
			}
			if len(rows) == 0 {
				continue
			}
			node := &volNode{geo: geo, level: 0, leaf: true, rows: rows}
			d, z := node.counts()
			leaves[i] = volChild{makeNode(node), d, z}
		}
		makeRoot := func() volRef {
			n := &volNode{geo: geo, level: 1}
			for slot := 0; slot < geo.fan(); slot++ {
				c := leaves[rng.Intn(len(leaves))]
				if c.ref.n != 0 {
					n.kids = append(n.kids, volKid{slot: slot, volChild: c})
				}
			}
			if len(n.kids) == 0 {
				return volRef{}
			}
			return makeNode(n)
		}
		a, b := makeRoot(), makeRoot()
		read := func(ref volRef) (*volNode, error) {
			p, ok := store[ref]
			if !ok || sha256.Sum256(p) != ref.sum || len(p) != int(ref.n) {
				return nil, fmt.Errorf("map")
			}
			return parseVolNode(p, geo, int(ref.level))
		}
		var flatten func(volRef, uint64) []volRow
		flatten = func(ref volRef, base uint64) []volRow {
			if ref.n == 0 {
				return nil
			}
			n, e := read(ref)
			if e != nil {
				t.Fatal(e)
			}
			var out []volRow
			if n.leaf {
				for _, x := range n.rows {
					x.start += base
					out = volAppendRow(out, x)
				}
			} else {
				span := geo.span(n.level - 1)
				for _, k := range n.kids {
					for _, x := range flatten(k.ref, base+uint64(k.slot)*span) {
						out = volAppendRow(out, x)
					}
				}
			}
			return out
		}
		var want []volPairRange
		volRowsDiffer(flatten(a, 0), flatten(b, 0), 0, geo.span(1), func(lo, hi uint64) { want = volAppendPairRange(want, volPairRange{lo, hi}) })
		got, _, e := volPairDiff(geo, a, b, 1, read, 1<<14)
		if e != nil || !reflect.DeepEqual(want, got) {
			t.Fatalf("paired stock diff %d want=%v got=%v error=%v", n, want, got, e)
		}
	}
}
