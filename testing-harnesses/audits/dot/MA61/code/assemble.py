"""Reuse exact solver edges at the callsite and retain local option ordinals."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index("func (e *rgEval) arborescence("),s.index("func b2f(")
z=s[a:b]
def one(x,y):
    global z
    assert z.count(x)==1,(z.count(x),x)
    z=z.replace(x,y,1)
one('''	type edge struct {
		from, to int // from = n: root
		w        float64
		v        int32
		o        int32
	}
	var edges []edge''','''	var edges []rgEdge
	var edgeOpt []int32
	add := func(from, to int, w float64, opt int32) {
		edges, edgeOpt = append(edges, rgEdge{from, to, w}), append(edgeOpt, opt)
	}''')
for f in ("n","j"):
    old=f"edges = append(edges, edge{{{f}, i, price(v, opt), v, int32(o)}})"
    expect=2 if f=="n" else 1
    assert z.count(old)==expect
    z=z.replace(old,f"add({f}, i, price(v, opt), int32(o))")
one('''	es := make([]rgEdge, len(edges))
	for k, ed := range edges {
		es[k] = rgEdge{ed.from, ed.to, ed.w}
	}
	chosen := rgEdmonds(n+1, n, es)''','''	chosen := rgEdmonds(n+1, n, edges)''')
one('''	sel := map[int32]int32{}
	for _, k := range chosen {
		sel[edges[k].v] = edges[k].o
	}
	order := slices.Clone(part)
	for round := 0; round < authHardDepth+2; round++ {
		for _, v := range order {
			o, ok := sel[v]
			if !ok || e.sel[v] == o {''','''	sel := make([]int32, n)
	for i := range sel { sel[i] = -1 }
	for _, k := range chosen {
		sel[edges[k].to] = edgeOpt[k]
	}
	for round := 0; round < authHardDepth+2; round++ {
		for i, v := range part {
			o := sel[i]
			if o < 0 || e.sel[v] == o {''')
dst.write_text(s[:a]+z+s[b:])
