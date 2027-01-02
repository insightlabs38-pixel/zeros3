package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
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
func TestNativeColdPointMembership5499(t *testing.T) {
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
		type ask struct {
			in     bool
			v      uint64
			labels []uint32
			want   int64
		}
		var asks []ask
		for dir := range 2 {
			for _, v := range sample {
				n, ok, e := x.Vertex(IndexInt64(v))
				if e != nil {
					t.Fatal(e)
				}
				if !ok {
					if truth[dir][vkey{v, "*"}] != 0 {
						t.Fatal("missing vertex")
					}
					continue
				}
				for _, ls := range [][]string{nil, {"0"}, {"1", "2"}} {
					var labels []IndexValue
					want := truth[dir][vkey{v, "*"}]
					if ls != nil {
						labels = []IndexValue{}
						want = 0
						for _, l := range ls {
							labels = append(labels, IndexText(l))
							want += truth[dir][vkey{v, l}]
						}
					}
					asks = append(asks, ask{dir == 1, n, x.Labels(labels), want})
				}
			}
		}
		cold := func() {
			c := &s.vols.adj
			c.mu.Lock()
			c.m = nil
			c.lru.Init()
			c.bytes = 0
			c.mu.Unlock()
		}
		cold()
		p0, b0 := x.Pages.Load(), x.Bytes.Load()
		at := time.Now()
		mask, charge, encoded, e := membership5492(x)
		if e != nil {
			t.Fatal(e)
		}
		prep := time.Since(at)
		prepP, prepB := x.Pages.Load()-p0, x.Bytes.Load()-b0
		for dir := range 2 {
			for _, present := range []bool{false, true} {
				var chosen []ask
				for _, q := range asks {
					if b2i(q.in) != dir || q.labels != nil {
						continue
					}
					if (mask[dir][q.v] != 0) != present {
						continue
					}
					chosen = append(chosen, q)
				}
				// Evenly spaced across sorted actual query cohort, not cherry-picked for savings.
				stride := max(1, len(chosen)/64)
				var sample []ask
				for i := 0; i < len(chosen) && len(sample) < 64; i += stride {
					sample = append(sample, chosen[i])
				}
				var ordinaryP, ordinaryB, filteredP, filteredB, skipped int64
				for i, q := range sample {
					for _, fast := range []bool{i%2 == 0, i%2 != 0} {
						cold()
						p0, b0 = x.Pages.Load(), x.Bytes.Load()
						if fast {
							got, skip, e := maskedDegree5492(x, q.in, q.v, q.labels, mask)
							if e != nil || got != q.want {
								t.Fatal(name, q, got, e)
							}
							skipped += skip
						} else {
							got, e := x.Degree(q.in, q.v, q.labels)
							if e != nil || got != q.want {
								t.Fatal(name, q, got, e)
							}
						}
						p, b := x.Pages.Load()-p0, x.Bytes.Load()-b0
						if fast {
							filteredP += p
							filteredB += b
						} else {
							ordinaryP += p
							ordinaryB += b
						}
					}
				}
				t.Logf("phase%s dir%d present%v sample%d prepPages%d prepBytes%d prepNs%d maskCharge%d encoded%d ordinaryPages%d ordinaryBytes%d filteredPages%d filteredBytes%d skipped%d", name, dir, present, len(sample), prepP, prepB, prep.Nanoseconds(), charge, encoded, ordinaryP, ordinaryB, filteredP, filteredB, skipped)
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
}
func membership5492(x *AdjReader) (m [2]map[uint64]uint64, charge, encoded int64, err error) {
	defer x.s.beginRead()()
	if len(x.runs) > 64 {
		return m, 0, 0, fmt.Errorf("run limit")
	}
	for dir := range 2 {
		m[dir] = map[uint64]uint64{}
		for i, r := range x.runs {
			if r.n == 0 && r.mem[0] == nil {
				continue
			}
			c := x.cursor(r, dir)
			for c.seek(adjEnt{}, false); c.ok; {
				v := c.a
				if _, ok := m[dir][v]; !ok {
					if charge > 2<<20-48 {
						return m, charge, 0, fmt.Errorf("reference memory cap")
					}
					charge += 48
				}
				m[dir][v] |= uint64(1) << i
				c.list(c.li + 1)
			}
			if c.err != nil {
				return m, charge, 0, c.err
			}
		}
		var vs []uint64
		for v := range m[dir] {
			vs = append(vs, v)
		}
		slices.Sort(vs)
		var buf []byte
		var prev uint64
		for _, v := range vs {
			buf = binary.AppendUvarint(buf, v-prev)
			buf = binary.AppendUvarint(buf, m[dir][v])
			prev = v
		}
		encoded += int64(len(buf))
	}
	return m, charge, encoded, nil
}
func maskedDegree5492(x *AdjReader, in bool, vertex uint64, labels []uint32, m [2]map[uint64]uint64) (n, skipped int64, err error) {
	defer x.s.beginRead()()
	for i, r := range x.runs {
		if (r.n != 0 || r.mem[0] != nil) && m[b2i(in)][vertex]&(uint64(1)<<i) == 0 {
			skipped++
			continue
		}
		c := x.cursor(r, b2i(in))
		for j := 0; j == 0 || j < len(labels); j++ {
			label := uint32(0)
			if labels != nil {
				if len(labels) == 0 {
					return 0, skipped, nil
				}
				label = labels[j]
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
				c.next()
			}
			if c.err != nil {
				return 0, skipped, c.err
			}
		}
	}
	return n, skipped, nil
}
