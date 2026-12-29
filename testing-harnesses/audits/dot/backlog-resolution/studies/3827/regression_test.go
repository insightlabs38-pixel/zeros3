package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestBacklogNativeMumblingCombined3827(t *testing.T) {
	type fixture struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	var fixtures []fixture
	b, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixtures); e != nil {
		t.Fatal(e)
	}
	if len(fixtures) != 33 {
		t.Fatal("actual fixture count")
	}
	ctx := context.Background()
	type item struct {
		b *MumblingBitmap
		v []int
	}
	var all []item
	for _, x := range fixtures {
		dir := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		wire, e := os.ReadFile(filepath.Join(dir, "official.bin"))
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(filepath.Join(dir, "positions.bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != x.Ref || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Positions {
			t.Fatal("actual source")
		}
		q, e := OpenMumblingBitmap(ctx, wire)
		if e != nil {
			t.Fatal(e)
		}
		v := make([]int, 0, x.Cardinality)
		for j := 0; j < len(raw); j += 4 {
			v = append(v, int(binary.LittleEndian.Uint32(raw[j:])))
		}
		if len(v) != q.Cardinality() {
			t.Fatal("actual cardinality")
		}
		all = append(all, item{q, v})
		for j := range wire {
			wire[j] ^= 0xff
		}
	}
	merge := func(a, b []int, op MumblingCombineOp) []int {
		v := make([]int, 0)
		i, j := 0, 0
		for i < len(a) || j < len(b) {
			if i < len(a) && (j == len(b) || a[i] < b[j]) {
				if op == MumblingUnion || op == MumblingDifference || op == MumblingSymmetricDifference {
					v = append(v, a[i])
				}
				i++
				continue
			}
			if j < len(b) && (i == len(a) || b[j] < a[i]) {
				if op == MumblingUnion || op == MumblingSymmetricDifference {
					v = append(v, b[j])
				}
				j++
				continue
			}
			if op == MumblingUnion || op == MumblingIntersect {
				v = append(v, a[i])
			}
			i++
			j++
		}
		return v
	}
	pairs := map[[2]int]bool{}
	for i := range all {
		pairs[[2]int{i, i}] = true
		pairs[[2]int{i, (i + 1) % len(all)}] = true
		pairs[[2]int{(i + 1) % len(all), i}] = true
	}
	rnd := rand.New(rand.NewSource(3827))
	for i := 0; i < 80; i++ {
		pairs[[2]int{rnd.Intn(len(all)), rnd.Intn(len(all))}] = true
	}
	queries, positions := 0, 0
	for pair := range pairs {
		a, b := all[pair[0]], all[pair[1]]
		for op := MumblingIntersect; op <= MumblingSymmetricDifference; op++ {
			want := merge(a.v, b.v, op)
			for _, r := range [][2]int{{0, mumblingPositionLimit}, {0, 256}, {32760, 65791}, {mumblingPositionLimit - 257, mumblingPositionLimit}} {
				expected := want[sort.SearchInts(want, r[0]):sort.SearchInts(want, r[1])]
				n, e := a.b.CombinedCardinality(ctx, b.b, op, r[0], r[1])
				if e != nil || n != len(expected) {
					t.Fatal("exact count", pair, op, r, n, len(expected), e)
				}
				got := make([]int, 0, n)
				e = a.b.VisitCombined(ctx, b.b, op, r[0], r[1], func(i int) error { got = append(got, i); return nil })
				if e != nil || !reflect.DeepEqual(got, expected) {
					t.Fatal("exact positions", pair, op, r, len(got), len(expected), e)
				}
				queries++
				positions += len(got)
			}
		}
	}
	a := all[0].b
	if _, e = a.CombinedCardinality(ctx, a, MumblingCombineOp(255), 0, 10); e == nil {
		t.Fatal("invalid op")
	}
	if _, e = a.CombinedCardinality(ctx, a, MumblingUnion, 10, 1); e == nil {
		t.Fatal("invalid range")
	}
	if _, e = a.CombinedCardinality(ctx, nil, MumblingUnion, 0, 1); e == nil {
		t.Fatal("nil operand")
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = a.CombinedCardinality(c, a, MumblingUnion, 0, 1); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
	stop := errors.New("stop")
	if e = a.VisitCombined(ctx, a, MumblingUnion, 0, mumblingPositionLimit, func(int) error { return stop }); !errors.Is(e, stop) {
		t.Fatal("callback refusal", e)
	}
	t.Logf("actual %d official fixtures %d independent pairs exact %d range/operation panels %d visited positions", len(all), len(pairs), queries, positions)
}
