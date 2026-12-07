package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

type ma401Receipt struct {
	graph, records [32]byte
	counts         [5]int64
	status         []OptimizeChange
}

func ma401Native(t *testing.T, newer, bridge bool) ([]ma401Receipt, [][2]int) {
	t.Helper()
	lab := df32Lab(t)
	var out []ma401Receipt
	var cost [][2]int
	old := rgBridgeFirst
	t.Cleanup(func() { rgBridgeFirst = old })
	rgBridgeFirst = bridge
	for _, order := range []string{"oldest", "newest", "oldest"} {
		pol := df24NoCache(OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: order}})
		g := df24Graph(t, lab.s, pol)
		g.markSurvivors()
		g.partition()
		e, _ := g.solve(g.pol.Algorithm, g.pol.ReadWeight)
		rep := OptimizeReport{}
		for _, nd := range g.nodes {
			rep.Changes = append(rep.Changes, OptimizeChange{SHA: fmt.Sprintf("%x", nd.sha)})
		}
		visits := ma401TraceVisits
		rounds := ma401TraceRounds
		var err error
		if newer {
			err = g.apply(context.Background(), e, &rep)
		} else {
			err = g.ma401RefApply(context.Background(), e, &rep)
		}
		if err != nil {
			t.Fatal(err)
		}
		cost = append(cost, [2]int{ma401TraceRounds - rounds, ma401TraceVisits - visits})
		files, err := lab.s.authFiles()
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		for _, f := range files {
			r, err := lab.s.authLoad(f)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&b, "%x %v\n", f, r)
		}
		lab.verifyOK(order)
		lab.exact(order)
		out = append(out, ma401Receipt{df24Sig(g), sha256.Sum256(b.Bytes()), [5]int64{int64(rep.Applied), int64(rep.Failed), int64(rep.Bridges), int64(rep.Retired), rep.Written}, rep.Changes})
		g.close()
	}
	return out, cost
}
func TestMA401NativeApplySame(t *testing.T) {
	for _, bridge := range []bool{false, true} {
		a, x := ma401Native(t, false, bridge)
		b, y := ma401Native(t, true, bridge)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("native apply changed: bridge=%v: old=%+v; new=%+v", bridge, a, b)
		}
		t.Logf("MA401 native bridge %t phase order oldest/newest/oldest: rounds/visits original %v compact %v; applied/failed/bridges/retired/written %v %v %v", bridge, x, y, a[0].counts, a[1].counts, a[2].counts)
	}
}
