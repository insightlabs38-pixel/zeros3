package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Prior exact native algorithm, unchanged except work receipt.
func degreeWalk5483(x *AdjReader, in bool, vertex uint64, labels []uint32) (n, steps int64, err error) {
	defer x.s.beginRead()()
	for _, r := range x.runs {
		c := x.cursor(r, b2i(in))
		for i := 0; i == 0 || i < len(labels); i++ {
			label := uint32(0)
			if labels != nil {
				if len(labels) == 0 {
					return 0, 0, nil
				}
				label = labels[i]
			}
			for c.seek(adjEnt{a: vertex, label: label}, false); c.ok && c.a == vertex && (labels == nil || c.label == label); {
				if c.p.ops == nil {
					n += int64(c.left) + 1
					c.list(c.li + 1)
					continue
				}
				switch c.op() {
				case adjAdded:
					n++
				case adjGone:
					n--
				}
				steps++
				c.next()
			}
			if c.err != nil {
				return 0, steps, c.err
			}
		}
	}
	return n, steps, nil
}

type edge5483 struct {
	A, B   int64
	Label  string
	Weight int
}

func wire5483(e edge5483) []byte {
	b, _ := json.Marshal(map[string]any{"s": e.A, "d": e.B, "l": e.Label, "w": e.Weight})
	return b
}
func TestNativeDegreeBatch5514(t *testing.T) {
	ctx := context.Background()
	f, e := os.Open(os.Getenv("ZS_EPINIONS5483"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var all []edge5483
	deg := map[int64]int{}
	sc := bufio.NewScanner(gz)
	for sc.Scan() {
		line := strings.Fields(sc.Text())
		if len(line) == 0 || strings.HasPrefix(line[0], "#") {
			continue
		}
		if len(line) != 2 {
			t.Fatal(line)
		}
		a, e := strconv.ParseInt(line[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		b, e := strconv.ParseInt(line[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, edge5483{a, b, fmt.Sprint((a + b) % 3), 1})
		deg[a]++
		deg[b]++
	}
	if sc.Err() != nil || len(all) != 508837 || len(deg) != 75879 {
		t.Fatal(len(all), len(deg), sc.Err())
	}
	var hubs []int64
	for k := range deg {
		hubs = append(hubs, k)
	}
	slices.SortFunc(hubs, func(a, b int64) int {
		if deg[a] != deg[b] {
			return deg[b] - deg[a]
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	hubs = hubs[:12]
	// Complete incident edge set for actual 12 hubs and additional untouched actual controls.
	selected := map[int64]bool{}
	for _, v := range hubs {
		selected[v] = true
	}
	var edges []edge5483
	for i, e := range all {
		if selected[e.A] || selected[e.B] || i%73 == 0 {
			edges = append(edges, e)
		}
	}
	if len(edges) < 12000 {
		t.Fatal("fixture", len(edges))
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	root, e := s.RecordsCreate("native-degree5483")
	if e != nil {
		t.Fatal(e)
	}
	model := map[string]edge5483{}
	put := func(m map[string]edge5483, ops []RecordOp) {
		t.Helper()
		for start := 0; start < len(ops); start += 256 {
			stop := min(start+256, len(ops))
			if _, e := s.RecordsCommit(root.ID, &RecordBatch{Ops: ops[start:stop]}); e != nil {
				t.Fatal(e)
			}
		}
	}
	var ops []RecordOp
	var hold []int
	for i, x := range edges {
		if i%5 == 0 {
			hold = append(hold, i)
			continue
		}
		k := fmt.Sprintf("e%08d", i)
		model[k] = x
		ops = append(ops, RecordOp{Op: "put", Key: k, Value: wire5483(x)})
	}
	put(model, ops)
	def := AdjacencyDef{Source: root.ID, From: IndexField{Path: "s", Type: "int"}, To: IndexField{Path: "d", Type: "int"}, Label: &IndexField{Path: "l", Type: "text"}, Include: []IndexField{{Path: "w", Type: "int"}}}
	res, e := s.AdjCreate(def, AdjRefreshOptions{})
	if e != nil {
		t.Fatal(e)
	}
	id := res.ID
	_ = res.Root.Gen
	// Precompute independent degree truth without repeated entire edge scans.
	check := func(name string, x *AdjReader, m map[string]edge5483) {
		t.Helper()
		defer x.Close()
		type vkey struct {
			V int64
			L string
		}
		truth := [2]map[vkey]int64{make(map[vkey]int64), make(map[vkey]int64)}
		verts := map[int64]bool{}
		for _, e := range m {
			verts[e.A] = true
			verts[e.B] = true
			for i, v := range []int64{e.A, e.B} {
				truth[i][vkey{v, "*"}]++
				truth[i][vkey{v, e.Label}]++
			}
		}
		var vs []int64
		for v := range verts {
			vs = append(vs, v)
		}
		slices.Sort(vs)
		sample := append([]int64{}, hubs...)
		for i := 0; i < len(vs); i += max(1, len(vs)/512) {
			sample = append(sample, vs[i])
		}
		sample = append(sample, 999999999)
		slices.Sort(sample)
		sample = slices.Compact(sample)
		var vertices []uint64
		byID := map[uint64]int64{}
		for _, v := range sample {
			n, ok, e := x.Vertex(IndexInt64(v))
			if e != nil {
				t.Fatal(e)
			}
			if ok {
				vertices = append(vertices, n)
				byID[n] = v
			}
		}
		slices.Sort(vertices)
		for _, vs := range [][]uint64{nil, {}, {^uint64(0)}, {vertices[0]}} {
			for _, ls := range [][]uint32{nil, {}, {0}} {
				q, e := x.Degrees(false, vs, ls)
				if e != nil || len(q) != len(vs) {
					t.Fatal("single/empty", e)
				}
				if len(vs) == 1 {
					n, e := x.Degree(false, vs[0], ls)
					if e != nil || n != q[0] {
						t.Fatal("single", e, n, q)
					}
				}
			}
		}
		if len(vertices) < 128 {
			t.Fatal("small sample", len(vertices))
		}
		cold := func() {
			c := &s.vols.adj
			c.mu.Lock()
			c.m = nil
			c.lru.Init()
			c.bytes = 0
			c.mu.Unlock()
		}
		r := rand.New(rand.NewPCG(5508, 1))
		shuffle := slices.Clone(vertices)
		r.Shuffle(len(shuffle), func(i, j int) { shuffle[i], shuffle[j] = shuffle[j], shuffle[i] })
		repeated := append(slices.Clone(shuffle[:64]), shuffle[:64]...)
		repeated = append(repeated, ^uint64(0), ^uint64(0))
		shapes := []struct {
			name string
			vs   []uint64
		}{{"small", vertices[:16]}, {"dense", vertices}, {"shuffled", shuffle}, {"repeated", repeated}}
		for dir := range 2 {
			for _, shape := range shapes {
				for li, ls := range [][]string{nil, {"0"}, {"1", "2"}, {"2", "1", "2"}, {}} {
					var labels []uint32
					if ls != nil {
						labels = []uint32{}
						var vals []IndexValue
						for _, l := range ls {
							vals = append(vals, IndexText(l))
						}
						labels = x.Labels(vals)
						if len(ls) == 0 {
							labels = []uint32{}
						}
						if li == 3 {
							one := x.Labels([]IndexValue{IndexText("2")})
							two := x.Labels([]IndexValue{IndexText("1")})
							if len(one) != 1 || len(two) != 1 {
								t.Fatal("label numbers")
							}
							labels = []uint32{one[0], two[0], one[0]}
						}
					}
					want := make([]int64, len(shape.vs))
					for i, n := range shape.vs {
						v, ok := byID[n]
						if !ok {
							continue
						}
						if ls == nil {
							want[i] = truth[dir][vkey{v, "*"}]
						} else {
							for _, l := range ls {
								want[i] += truth[dir][vkey{v, l}]
							}
						}
					}
					for rep := 0; rep < 1; rep++ {
						for pass := 0; pass < 2; pass++ {
							variant := (rep + pass) % 2
							cold()
							var m0, m1 runtime.MemStats
							runtime.ReadMemStats(&m0)
							p0, b0 := x.Pages.Load(), x.Bytes.Load()
							st := time.Now()
							var got []int64
							var seeks int64
							var e error
							if variant == 0 {
								got = make([]int64, len(shape.vs))
								for i, v := range shape.vs {
									got[i], e = x.Degree(dir == 1, v, labels)
									if e != nil {
										t.Fatal(e)
									}
								}
								if labels == nil {
									seeks = int64(len(shape.vs) * len(x.runs))
								} else {
									seeks = int64(len(shape.vs) * len(x.runs) * len(labels))
								}
							} else {
								got, seeks, e = degreeBatch5508(x, dir == 1, shape.vs, labels)
							}
							elapsed := time.Since(st)
							runtime.ReadMemStats(&m1)
							if e != nil || !slices.Equal(got, want) {
								t.Fatal(name, dir, shape.name, li, variant, e, got, want)
							}
							t.Logf("phase%s dir%d shape%s labels%d rep%d variant%d requests%d seeks%d pages%d bytes%d ns%d alloc%d", name, dir, shape.name, li, rep, variant, len(shape.vs), seeks, x.Pages.Load()-p0, x.Bytes.Load()-b0, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
						}
					}
				}
			}
		}

	}
	oldShare, oldBytes := adjFoldShare, adjFoldBytes
	defer func() { adjFoldShare, adjFoldBytes = oldShare, oldBytes }()
	adjFoldShare, adjFoldBytes = 1, 0
	keys := make([]string, 0, len(model))
	for k := range model {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for epoch, n := range []int{32, 2000} {
		var changes []RecordOp
		off := 0
		if epoch == 1 {
			off = 32
		}
		for _, i := range hold[off : off+n] {
			k := fmt.Sprintf("e%08d", i)
			x := edges[i]
			model[k] = x
			changes = append(changes, RecordOp{Op: "put", Key: k, Value: wire5483(x)})
		}
		for i := 0; i < n; i++ {
			k := keys[off+i]
			delete(model, k)
			changes = append(changes, RecordOp{Op: "delete", Key: k})
		}
		put(model, changes)
		head, e := s.RecordsRootAt(root.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		x, e := s.AdjFor(ctx, id, head, 65536)
		if e != nil || x.bridged == nil {
			t.Fatal("bridge", e)
		}
		check(fmt.Sprintf("bridge%d", n), x, model)
		res, e := s.AdjRefresh(id, AdjRefreshOptions{})
		if e != nil || len(res.State.Runs) == 0 {
			t.Fatal("persisted", res, e)
		}
		x, e = s.AdjOpen(id, 0)
		if e != nil {
			t.Fatal(e)
		}
		check(fmt.Sprintf("persisted%d", n), x, model)
		if _, e = s.AdjVerify(ctx, id, 0); e != nil {
			t.Fatal(e)
		}
	}
	beforeRuns, beforeStep, beforeStepBytes := adjRunsMax, adjStepEdges, adjStepBytes
	defer func() { adjRunsMax, adjStepEdges, adjStepBytes = beforeRuns, beforeStep, beforeStepBytes }()
	adjRunsMax, adjStepEdges, adjStepBytes = 0, 256, 16<<10
	folds := 0
	for i := 0; i < 256; i++ {
		r, er := s.AdjRefresh(id, AdjRefreshOptions{Steps: 1})
		if er != nil && !errors.Is(er, errAdjPaused) {
			t.Fatal(er)
		}
		if r.State.Fold != nil && r.State.Complete {
			folds++
			if folds <= 3 || folds%13 == 0 {
				x, e := s.AdjOpen(id, 0)
				if e != nil {
					t.Fatal(e)
				}
				check("fold", x, model)
			}
		}
		if er == nil {
			if r.State.Fold != nil || len(r.State.Runs) != 0 {
				t.Fatal("fold incomplete")
			}
			break
		}
		if i == 255 {
			t.Fatal("fold bound")
		}
	}
	if folds == 0 {
		t.Fatal("no actual partial fold")
	}
	if _, e = s.AdjVerify(ctx, id, 0); e != nil {
		t.Fatal(e)
	}
	x, e := s.AdjOpen(id, 0)
	if e != nil {
		t.Fatal(e)
	}
	check("folded", x, model)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	x, e = s.AdjOpen(id, 0)
	if e != nil {
		t.Fatal(e)
	}
	check("reopen", x, model)
	t.Logf("actual partial folds%d", folds)

}

func degreeBatch5508(x *AdjReader, in bool, vertices []uint64, labels []uint32) ([]int64, int64, error) {
	out, e := x.Degrees(in, vertices, labels)
	return out, -1, e
}
