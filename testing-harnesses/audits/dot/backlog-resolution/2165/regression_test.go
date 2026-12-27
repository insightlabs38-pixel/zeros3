package main

import (
	"container/heap"
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"slices"
	"testing"
)

type capNode2165 struct {
	record  PoolPart
	members []PoolPart
	parent  *PoolPart
}
type partKey2165 struct {
	kind, id string
	gen      uint64
}
type ready2165 []int

func (h ready2165) Len() int           { return len(h) }
func (h ready2165) Less(i, j int) bool { return h[i] < h[j] }
func (h ready2165) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ready2165) Push(x any)        { *h = append(*h, x.(int)) }
func (h *ready2165) Pop() any          { a := *h; x := a[len(a)-1]; *h = a[:len(a)-1]; return x }
func orderedParts2165(caps []capNode2165, target PoolPart) ([]PoolPart, error) {
	var parts []PoolPart
	idx := map[partKey2165]int{}
	var edges [][2]int
	add := func(p PoolPart) (int, error) {
		if !p.valid() {
			return 0, fmt.Errorf("invalid part")
		}
		k := partKey2165{p.Kind, p.ID, p.Generation}
		if i, ok := idx[k]; ok {
			if parts[i] != p {
				return 0, fmt.Errorf("conflicting commitment for %s", p.String())
			}
			return i, nil
		}
		i := len(parts)
		idx[k] = i
		parts = append(parts, p)
		return i, nil
	}
	for _, c := range caps {
		ri, e := add(c.record)
		if e != nil {
			return nil, e
		}
		for _, p := range c.members {
			i, e := add(p)
			if e != nil {
				return nil, e
			}
			edges = append(edges, [2]int{i, ri})
		}
		if c.parent != nil {
			i, e := add(*c.parent)
			if e != nil {
				return nil, e
			}
			edges = append(edges, [2]int{i, ri})
		}
	}
	targetI, e := add(target)
	if e != nil {
		return nil, e
	}
	groups := map[[2]string][]int{}
	for i, p := range parts {
		k := [2]string{p.Kind, p.ID}
		groups[k] = append(groups[k], i)
	}
	for _, g := range groups {
		slices.SortFunc(g, func(i, j int) int {
			if parts[i].Generation < parts[j].Generation {
				return -1
			}
			if parts[i].Generation > parts[j].Generation {
				return 1
			}
			return 0
		})
		for j := 1; j < len(g); j++ {
			edges = append(edges, [2]int{g[j-1], g[j]})
		}
	}
	for i := range parts {
		if i != targetI {
			edges = append(edges, [2]int{i, targetI})
		}
	}
	degree := make([]int, len(parts))
	next := make([][]int, len(parts))
	seen := map[[2]int]bool{}
	for _, p := range edges {
		if !seen[p] {
			seen[p] = true
			degree[p[1]]++
			next[p[0]] = append(next[p[0]], p[1])
		}
	}
	var q ready2165
	for i, n := range degree {
		if n == 0 {
			q = append(q, i)
		}
	}
	heap.Init(&q)
	var out []PoolPart
	for len(q) > 0 {
		i := heap.Pop(&q).(int)
		out = append(out, parts[i])
		for _, j := range next[i] {
			degree[j]--
			if degree[j] == 0 {
				heap.Push(&q, j)
			}
		}
	}
	if len(out) != len(parts) || out[len(out)-1] != target {
		return nil, fmt.Errorf("cycle or incompatible typed generation order")
	}
	return out, nil
}
func experimentClosure2165(cfg syncClientConfig, series string, gen uint64) (PoolRoot, error) {
	var chain []capNode2165
	seen := map[string]bool{}
	var target PoolPart
	for {
		x, e := expRemoteAt(cfg, series, gen)
		if e != nil {
			return PoolRoot{}, e
		}
		if len(x.Capture.Missing) != 0 {
			return PoolRoot{}, fmt.Errorf("incomplete capture member")
		}
		name := fmt.Sprintf("%s@%d", x.Series, x.Generation)
		if seen[name] {
			return PoolRoot{}, fmt.Errorf("parent cycle")
		}
		seen[name] = true
		n := capNode2165{record: PoolPart{"tree", x.Series, x.Generation, x.Capture.Commitment}}
		for _, m := range x.Capture.Members {
			n.members = append(n.members, PoolPart{m.Kind, m.ID, m.Generation, m.Commitment})
		}
		if len(chain) == 0 {
			target = n.record
		} else {
			chain[len(chain)-1].parent = &n.record
		}
		chain = append(chain, n)
		if x.Parent == "" {
			break
		}
		series, gen, e = captureArg(x.Parent)
		if e != nil {
			return PoolRoot{}, e
		}
	}
	slices.Reverse(chain)
	parts, e := orderedParts2165(chain, target)
	if e != nil {
		return PoolRoot{}, e
	}
	about, e := poolAsk(cfg, PoolRequest{Op: "describe", Parts: parts})
	if e != nil {
		return PoolRoot{}, e
	}
	return PoolRoot{Name: fmt.Sprintf("experiment:%s@%d", target.ID, target.Generation), Parts: parts, Chunks: about.Chunks, Bytes: about.Bytes}, nil
}
func TestBacklogActualExperimentPoolClosurePlan2165(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cred := Credentials{AccessKeyID: "LOCAL2165", SecretAccessKey: "OwnedCapsuleDependencyPlan"}
	node := func() (*Store, syncClientConfig) {
		s, e := OpenStore(t.TempDir())
		must(e)
		srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
		t.Cleanup(func() { srv.Close(); s.Close() })
		return s, syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard, Workers: 2}
	}
	s, cfg := node()
	to, dst := node()
	ctx := context.Background()
	a, e := s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2146/plain", "", "")
	must(e)
	b, e := s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2146/sharded", "", "")
	must(e)
	makeCap := func(tree, parent string) *CaptureResult {
		req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "actual-ancestry", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "body", Role: "data"}}, Parent: parent}, Members: []CaptureMember{{Name: "body", Kind: "tree", ID: tree}}}
		x, e := s.CaptureTake(req, nil)
		must(e)
		return x
	}
	parent := makeCap(a.Tree, "")
	middle := makeCap(b.Tree, fmt.Sprintf("%s@%d", parent.Series, parent.Generation))
	child := makeCap(a.Tree, fmt.Sprintf("%s@%d", middle.Series, middle.Generation))
	r, e := experimentClosure2165(cfg, child.Series, child.Generation)
	must(e)
	if len(r.Parts) != 5 || r.Parts[len(r.Parts)-1].ID != child.Series {
		t.Fatal("shared member closure exact five parts", r.Parts)
	}
	t.Logf("actual transitive closure parts=%v bytes=%d chunks=%d", r.Parts, r.Bytes, r.Chunks)
	p := &poolClient{base: cfg, workers: 2}
	mv, e := p.bring(&r, make([]PoolPart, len(r.Parts)), cfg, dst)
	must(e)
	for _, c := range []*CaptureResult{parent, middle, child} {
		show, e := to.ExperimentShow(c.Series, c.Generation, true)
		must(e)
		for _, x := range show.Available {
			if !x.Ready {
				t.Fatal("actual full ancestor closure not ready", x)
			}
		}
	}
	v, e := to.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	check, e := experimentClosure2165(dst, child.Series, child.Generation)
	must(e)
	if !slices.Equal(check.Parts, r.Parts) {
		t.Fatal("destination exact ancestry manifest differs")
	}
	t.Logf("actual native transfer parent-first closure verified bytes=%d chunks=%d", mv.Bytes, mv.Chunks)
	// Order control: same real root ID with independent generation references,
	// a later parent member and an older child member. Synthetic graph only:
	// ensure younger member cannot be installed before its older generation.
	newer, _, _, e := poolRootAt(cfg, "tree:"+a.Tree)
	must(e)
	p1 := newer.Parts[0]
	p2 := p1
	p2.Generation++
	p2.Commitment = r.Parts[0].Commitment
	if p2.Commitment == p1.Commitment {
		p2.Commitment = r.Parts[1].Commitment
	}
	par := r.Parts[1]
	if par.ID != parent.Series {
		for _, part := range r.Parts {
			if part.ID == parent.Series {
				par = part
				break
			}
		}
	}
	end := r.Parts[len(r.Parts)-1]
	sorted, e := orderedParts2165([]capNode2165{{record: par, members: []PoolPart{p2}}, {record: end, members: []PoolPart{p1}, parent: &par}}, end)
	must(e)
	if slices.Index(sorted, p1) >= slices.Index(sorted, p2) || sorted[len(sorted)-1] != end {
		t.Fatal("older native generation must precede newer", sorted)
	}
	conflict := p1
	conflict.Commitment = p2.Commitment
	if conflict.Commitment == p1.Commitment {
		t.Fatal("conflict fixture")
	}
	if _, e := orderedParts2165([]capNode2165{{record: end, members: []PoolPart{p1, conflict}}}, end); e == nil {
		t.Fatal("commitment conflict accepted")
	}
	if _, e := orderedParts2165([]capNode2165{{record: par, parent: &end}, {record: end, parent: &par}}, end); e == nil {
		t.Fatal("parent cycle accepted")
	}
}
