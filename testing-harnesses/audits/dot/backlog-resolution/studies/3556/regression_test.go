package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

func TestBacklogNativeNixClosure3556(t *testing.T) {
	var r struct {
		Root, Source, Left, Right string
		Closure                   []string
		Edges                     int
		Objects                   []struct {
			Raw  string `json:"raw_narinfo"`
			Wire int64  `json:"wire_bytes"`
			Nar  int64  `json:"nar_bytes"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3555/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	var entries []NixNarInfo
	var wire, nar int64
	index := map[string]int{}
	for _, x := range r.Objects {
		n, e := ParseNixNarInfo([]byte(x.Raw))
		if e != nil {
			t.Fatal(e)
		}
		index[n.StorePath] = len(entries)
		entries = append(entries, n)
		wire += x.Wire
		nar += x.Nar
	}
	out, e := PlanNixNarClosure(r.Root, entries)
	if e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(out.Objects, r.Closure) || len(out.Edges) != r.Edges || out.WireBytes != wire || out.NARBytes != nar || out.UniqueWireBytes != wire || out.UniqueNARBytes != nar {
		t.Fatal("actual official closure differs", out)
	}
	for _, edge := range out.Edges {
		from := entries[index[edge.From]]
		if !slices.Contains(from.References, filepath.Base(edge.To)) {
			t.Fatal("actual declared edge", edge)
		}
	}
	rev := slices.Clone(entries)
	slices.Reverse(rev)
	again, e := PlanNixNarClosure(r.Root, rev)
	if e != nil || !slices.Equal(again.Objects, out.Objects) || !slices.Equal(again.Edges, out.Edges) {
		t.Fatal("input-order dependence", e, again)
	}
	// Explicit synthetic graphs test traversal invariants, not Nix store
	// registration validity: no assumption of DAG, and no hidden partial closure.
	missing := slices.DeleteFunc(slices.Clone(entries), func(n NixNarInfo) bool { return n.StorePath == r.Source })
	if z, e := PlanNixNarClosure(r.Root, missing); e == nil || len(z.Objects) != 0 {
		t.Fatal("missing reference closure", z, e)
	}
	if z, e := PlanNixNarClosure(r.Root, append(slices.Clone(entries), entries[0])); e == nil || len(z.Objects) != 0 {
		t.Fatal("duplicate transport selection", z, e)
	}
	cyc := slices.Clone(entries)
	i := index[r.Left]
	cyc[i].References = append(slices.Clone(cyc[i].References), filepath.Base(r.Root))
	i = index[r.Source]
	cyc[i].References = []string{filepath.Base(r.Source)}
	c, e := PlanNixNarClosure(r.Root, cyc)
	if e != nil || len(c.Objects) != 4 || len(c.Edges) != 6 {
		t.Fatal("synthetic cycle/self edge", c, e)
	}
	alias := entries[index[r.Source]]
	alias.StorePath = filepath.Join(filepath.Dir(alias.StorePath), filepath.Base(alias.StorePath)[:32]+"-synthetic-alias")
	more := append(slices.Clone(entries), alias)
	i = index[r.Root]
	more[i].References = append(slices.Clone(more[i].References), filepath.Base(alias.StorePath))
	q, e := PlanNixNarClosure(r.Root, more)
	if e != nil || len(q.Objects) != 5 || q.WireBytes != wire+alias.FileSize || q.NARBytes != nar+alias.NarSize || q.UniqueWireBytes != wire || q.UniqueNARBytes != nar {
		t.Fatal("conditional identity accounting", q, e)
	}
	more[len(more)-1].FileSize++
	if z, e := PlanNixNarClosure(r.Root, more); e == nil || len(z.Objects) != 0 {
		t.Fatal("same hash different size", z, e)
	}
	over := slices.Clone(entries)
	over[index[r.Root]].FileSize = math.MaxInt64
	if z, e := PlanNixNarClosure(r.Root, over); e == nil || len(z.Objects) != 0 {
		t.Fatal("size overflow", z, e)
	}
	t.Logf("actual Nix closure objects=%d edges=%d wire=%d NAR=%d; synthetic cycle/self/missing/alias/overflow controls exact", len(out.Objects), len(out.Edges), wire, nar)
	testNixClosureWide3606(t)
}

func testNixClosureWide3606(t *testing.T) {
	var rows []struct {
		Codec, Root string
		Edges       int
		Wire, Nar   int64
		Objects     []struct {
			Store, Raw string
			Refs       []string
			Wire, Nar  int64
			WireSHA    string `json:"wire_sha"`
			NarSHA     string `json:"nar_sha"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3606/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		var entries []NixNarInfo
		var objects []string
		var edges []NixNarEdge
		for _, o := range x.Objects {
			n, e := ParseNixNarInfo([]byte(o.Raw))
			if e != nil || n.StorePath != o.Store || n.FileSize != o.Wire || n.NarSize != o.Nar || fmt.Sprintf("%x", n.FileHash) != o.WireSHA || fmt.Sprintf("%x", n.NarHash) != o.NarSHA {
				t.Fatal("actual typed wide object", o.Store, e)
			}
			entries = append(entries, n)
			objects = append(objects, o.Store)
			for _, r := range o.Refs {
				edges = append(edges, NixNarEdge{From: o.Store, To: r})
			}
		}
		sort.Strings(objects)
		sort.Slice(edges, func(i, j int) bool {
			if edges[i].From != edges[j].From {
				return edges[i].From < edges[j].From
			}
			return edges[i].To < edges[j].To
		})
		q, e := PlanNixNarClosure(x.Root, entries)
		if e != nil || len(q.Objects) != 42 || len(q.Edges) != 80 || !slices.Equal(q.Objects, objects) || !slices.Equal(q.Edges, edges) || q.WireBytes != x.Wire || q.NARBytes != x.Nar || q.UniqueWireBytes != x.Wire || q.UniqueNARBytes != x.Nar {
			t.Fatal("actual wide official closure", x.Codec, q, e)
		}
		slices.Reverse(entries)
		z, e := PlanNixNarClosure(x.Root, entries)
		if e != nil || !slices.Equal(z.Objects, objects) || !slices.Equal(z.Edges, edges) {
			t.Fatal("wide order dependence", e)
		}
		t.Logf("actual wide codec=%s objects=%d edges=%d wire=%d NAR=%d", x.Codec, len(q.Objects), len(q.Edges), q.WireBytes, q.NARBytes)
	}
}
