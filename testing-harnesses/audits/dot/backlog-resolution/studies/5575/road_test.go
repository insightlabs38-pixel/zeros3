package main

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func buildRoad5568(t *testing.T, s *Store, path string, offset uint64) (*RecordsRoot, []uint64, int64) {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var ids []uint64
	var edges [][2]uint64
	at := map[uint64]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var typ string
		var a, b uint64
		n, _ := fmt.Sscan(sc.Text(), &typ, &a, &b)
		if typ == "v" && n == 2 {
			v := offset + uint64(len(ids))
			ids = append(ids, v)
			at[a] = v
		} else if typ == "e" && n == 3 {
			u, ok := at[a]
			v, ok2 := at[b]
			if !ok || !ok2 {
				t.Fatal("source order")
			}
			edges = append(edges, [2]uint64{u, v})
		} else {
			t.Fatal("source")
		}
	}
	if sc.Err() != nil || len(ids) != 4096 {
		t.Fatal("road source", sc.Err())
	}
	r, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "road", Undirected: true, Unique: true}}}, "real road mapping")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for _, i := range ids {
		v := i
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	res, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	b = &GraphBatch{Expect: r.Gen}
	for _, p := range edges {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "road", From: GraphID(p[0]), To: GraphID(p[1])}})
	}
	res, e = s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	return res.Root, ids, int64(len(edges))
}
