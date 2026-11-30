//go:build linux

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

type df13Term struct {
	a, b uint64
	gap  int // zero is a single landmark
}

type df13Mark struct {
	term df13Term
	off  int
}

type df13QueryTerm struct {
	post   []int32
	weight int64
}

type df13Ranked struct {
	id      int32
	score   int64
	matched []int
}

type df13Search struct {
	list                     []df13Ranked
	postings, probes, owners int
	unseen                   int64
	certified                bool
}

// Use fixed-density local positions. An occurrence can move without a change
// to its local signature. The second arm indexes adjacent pairs with an exact
// gap, so a common landmark only creates matches for common local context.
func df13Marks(data []byte, paired bool) []df13Mark {
	ends := df12ByteEnds(data, 128)
	var marks []df13Mark
	var prev uint64
	last := -1
	seen := make(map[df13Term]bool)
	for _, off := range ends[:len(ends)-1] {
		if off+32 > len(data) {
			break
		}
		digest := sha256.Sum256(data[off : off+32])
		h := binary.LittleEndian.Uint64(digest[:8])
		if !paired {
			key := df13Term{a: h}
			if !seen[key] {
				marks = append(marks, df13Mark{key, off})
				seen[key] = true
			}
		} else if gap := off - last; last >= 0 && gap <= 2048 {
			key := df13Term{a: prev, b: h, gap: gap}
			if !seen[key] {
				marks = append(marks, df13Mark{key, last})
				seen[key] = true
			}
		}
		prev, last = h, off
	}
	return marks
}

// Complete a document's weighted score once when its first posting is seen.
// An unseen document can hold only terms not completely visited. The sum of
// their nonnegative weights is a valid bound. Strict inequality protects
// stable top-k ties. A budget stop leaves the output explicitly approximate.
func df13Threshold(ctx context.Context, terms []df13QueryTerm, limit, postingCap, probeCap int, eligible func(int32) bool) df13Search {
	order := make([]int, 0, len(terms))
	var r df13Search
	for i, term := range terms {
		if len(term.post) != 0 && term.weight > 0 {
			order = append(order, i)
			r.unseen += term.weight
		}
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(len(terms[a].post), len(terms[b].post)), cmp.Compare(terms[b].weight, terms[a].weight), cmp.Compare(a, b))
	})
	tracked := make(map[int32]bool)
	for _, i := range order {
		term := terms[i]
		if len(term.post) > postingCap-r.postings {
			continue
		}
		for _, id := range term.post {
			if r.postings%256 == 0 && ctx.Err() != nil {
				return r
			}
			r.postings++
			if tracked[id] || !eligible(id) {
				continue
			}
			if len(order) > probeCap-r.probes {
				return r
			}
			tracked[id] = true
			r.owners++
			c := df13Ranked{id: id}
			for _, j := range order {
				r.probes++
				if _, ok := slices.BinarySearch(terms[j].post, id); ok {
					c.score += terms[j].weight
					c.matched = append(c.matched, j)
				}
			}
			r.list = append(r.list, c)
			slices.SortFunc(r.list, func(a, b df13Ranked) int {
				return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.id, b.id))
			})
			r.list = r.list[:min(limit, len(r.list))]
		}
		r.unseen -= term.weight
		if len(r.list) == limit && r.list[limit-1].score > r.unseen {
			r.certified = true
			return r
		}
	}
	r.certified = r.unseen == 0
	return r
}

func df13PlanIndex(g *rgGraph, paired bool) ([][]df13Mark, map[df13Term][]int32, map[[32]byte]int, int) {
	marks := make([][]df13Mark, len(g.nodes))
	index := make(map[df13Term][]int32)
	shares := make(map[[32]byte]int)
	entries := 0
	for v, n := range g.nodes {
		if !n.live || n.obj == nil || n.sk == nil || n.size > 16<<20 {
			continue
		}
		raw, err := g.wc.load(authWinKey{n.sha, 0, -1}, func() ([]byte, error) {
			return g.s.manifestBytes(n.obj.man)
		})
		if err != nil {
			continue
		}
		fs := df13Marks(raw, paired)
		if len(fs) > 300000-entries {
			return nil, nil, nil, 0
		}
		marks[v] = fs
		entries += len(fs)
		seen := make(map[[32]byte]bool)
		for _, chunk := range n.obj.man.Chunks {
			if key, err := decodeHexSHA256(chunk.SHA256); err == nil && !seen[key] {
				shares[key]++
				seen[key] = true
			}
		}
		for _, mark := range fs {
			index[mark.term] = append(index[mark.term], int32(v))
		}
	}
	return marks, index, shares, entries
}

func df13Weights(g *rgGraph, v int32, marks []df13Mark, shares map[[32]byte]int) []int64 {
	out := make([]int64, len(marks))
	start, end := 0, int64(0)
	for _, chunk := range g.nodes[v].obj.man.Chunks {
		end += chunk.Length
		i := start
		for i < len(marks) && int64(marks[i].off) < end {
			i++
		}
		if i > start {
			digest, _ := decodeHexSHA256(chunk.SHA256)
			if id, ok := g.cid[digest]; ok && shares[digest] <= 1 {
				for j := start; j < i; j++ {
					out[j] = max(1, g.cphys[id]/int64(i-start))
				}
			}
		}
		start = i
	}
	return out
}

func df13Cover(r df13Search, terms []df13QueryTerm, limit int, diversify bool) rgCandSet {
	result := rgCandSet{multi: make([][]int32, 0)}
	for _, c := range r.list[:min(limit, len(r.list))] {
		result.singles = append(result.singles, c.id)
	}
	if !diversify || len(r.list) < 2 {
		return result
	}
	first := r.list[0]
	covered := make(map[int]bool, len(first.matched))
	for _, i := range first.matched {
		covered[i] = true
	}
	var best int64
	var other int32
	for _, c := range r.list[1:] {
		var marginal int64
		for _, i := range c.matched {
			if !covered[i] {
				marginal += terms[i].weight
			}
		}
		if marginal > best {
			best, other = marginal, c.id
		}
	}
	if best >= max(1024, first.score/10) {
		result.multi = append(result.multi, []int32{first.id, other})
		if !slices.Contains(result.singles, other) {
			result.singles[len(result.singles)-1] = other
		}
	}
	return result
}

func df13Hook(t *testing.T, family, lane string, paired, economic, diversify bool, budget int) func(*rgGraph, int32) rgCandSet {
	var graph *rgGraph
	var marks [][]df13Mark
	var index map[df13Term][]int32
	var shares map[[32]byte]int
	return func(g *rgGraph, v int32) rgCandSet {
		if graph != g {
			graph = g
			start := time.Now()
			var entries int
			marks, index, shares, entries = df13PlanIndex(g, paired)
			df0Log(t, "DF13_INDEX", map[string]any{"family": family, "lane": lane, "entries": entries, "keys": len(index),
				"build_ns": time.Since(start).Nanoseconds(), "payload_estimate": entries*32 + entries*4 + len(index)*56})
		}
		if marks == nil {
			return rgCandSet{}
		}
		fs := marks[v]
		var weights []int64
		if economic {
			weights = df13Weights(g, v, fs, shares)
		}
		terms := make([]df13QueryTerm, 0, len(fs))
		for i, mark := range fs {
			weight := int64(256)
			if economic {
				weight = weights[i]
			}
			terms = append(terms, df13QueryTerm{index[mark.term], weight})
		}
		start := time.Now()
		target := g.nodes[v]
		eligible := func(u int32) bool {
			n := g.nodes[u]
			return u != v && n.live && n.obj != nil && n.obj.bucket == target.obj.bucket && g.canonOrderOK(v, u)
		}
		r := df13Threshold(t.Context(), terms, max(budget, 8), 8192, 2<<20, eligible)
		df0Log(t, "DF13_SEARCH", map[string]any{"family": family, "lane": lane, "target": target.obj.key,
			"postings": r.postings, "probes": r.probes, "owners": r.owners, "certified": r.certified,
			"unseen_weight": r.unseen, "query_ns": time.Since(start).Nanoseconds()})
		return df13Cover(r, terms, budget, diversify)
	}
}

func TestDF13ThresholdOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(129322, 1307))
	for trial := range 800 {
		n := 1 + r.IntN(34)
		k := 1 + r.IntN(9)
		terms := make([]df13QueryTerm, 1+r.IntN(17))
		for i := range terms {
			terms[i].weight = int64(r.IntN(19))
			for id := range n {
				if r.IntN(4) <= 1 {
					terms[i].post = append(terms[i].post, int32(id))
				}
			}
		}
		eligible := func(id int32) bool { return id%8 != 3 }
		var oracle []df13Ranked
		for id := range int32(n) {
			if !eligible(id) {
				continue
			}
			var weight int64
			for _, term := range terms {
				if slices.Contains(term.post, id) {
					weight += term.weight
				}
			}
			if weight > 0 {
				oracle = append(oracle, df13Ranked{id: id, score: weight})
			}
		}
		slices.SortFunc(oracle, func(a, b df13Ranked) int {
			return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.id, b.id))
		})
		oracle = oracle[:min(len(oracle), k)]
		for _, cap := range []int{1, r.IntN(100), 1000} {
			got := df13Threshold(t.Context(), terms, k, cap, 20000, eligible)
			if got.postings > cap || !got.certified && cap == 1000 {
				t.Fatalf("trial %d invalid cert or budget: %+v", trial, got)
			}
			if got.certified && !slices.EqualFunc(oracle, got.list, func(a, b df13Ranked) bool {
				return a.id == b.id && a.score == b.score
			}) {
				t.Fatalf("trial %d false certificate: got %v, want %v", trial, got.list, oracle)
			}
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got := df13Threshold(ctx, []df13QueryTerm{{[]int32{0}, 1}}, 1, 1, 1, func(int32) bool { return true })
	if got.certified || got.postings > 0 {
		t.Fatalf("cancelled query scanned: %+v", got)
	}
}

func TestDF13Development(t *testing.T) {
	families := df13Generated()
	for _, family := range slices.Sorted(maps.Keys(families)) {
		if family == "chronology" {
			continue
		}
		t.Run(family, func(t *testing.T) {
			for _, cfg := range []struct {
				name                        string
				paired, economic, diversify bool
				budget                      int
			}{
				{"landmark", false, false, false, 4},
				{"pairs", true, false, false, 4},
				{"economic", false, true, false, 4},
				{"economic-diverse", false, true, true, 4},
				{"economic-two", false, true, true, 2},
				{"pairs-diverse-two", true, false, true, 2},
			} {
				t.Run(cfg.name, func(t *testing.T) {
					hook := df13Hook(t, family, cfg.name, cfg.paired, cfg.economic, cfg.diversify, cfg.budget)
					df13Native(t, family, cfg.name, families[family], hook)
				})
			}
		})
	}
}

func TestDF13ContextualSignature(t *testing.T) {
	r := rand.New(rand.NewPCG(14, 13))
	buf := make([]byte, 16000)
	for i := range buf {
		buf[i] = byte(r.Uint32())
	}
	shifted := slices.Concat(bytes.Repeat([]byte{59}, 587), buf, bytes.Repeat([]byte{95}, 1931))
	for _, paired := range []bool{false, true} {
		seen := make(map[df13Term]bool)
		for _, f := range df13Marks(shifted, paired) {
			seen[f.term] = true
		}
		source := df13Marks(buf, paired)
		var n int
		for _, mark := range source {
			if seen[mark.term] {
				n++
			}
		}
		if n < len(source)*8/10 {
			t.Fatalf("pair=%v shifted matching kept %d of %d", paired, n, len(source))
		}
	}
}

// Input populations are indexed synthetic metadata. The skew model places the
// only colocated pair last, after distractors with the same single terms.
// No store allocation or real data signature rate is inferred from these rows.
func TestDF13Scale(t *testing.T) {
	for _, population := range []int{512, 2048, 8192, 32768} {
		for _, scenario := range []string{"rare", "skew", "common-only"} {
			target, best := int32(population), int32(population-1)
			const rare, common, second uint64 = 1, 2, 3
			terms := [][]int32{{}, {}, {}}
			owned := make([][]rsFeat, population+1)
			var lvls = make([]uint8, len(owned))
			add := func(id int32, value uint64) {
				owned[id] = append(owned[id], rsFeat{h: value, lvl: 7})
				if id != target {
					terms[value-1] = append(terms[value-1], id)
				}
			}
			for id := range int32(population + 1) {
				lvls[id] = 7
				switch scenario {
				case "rare":
					add(id, common)
					if id >= best {
						add(id, rare)
					}
				case "skew":
					if id >= best || id%2 == 0 {
						add(id, common)
					}
					if id >= best || id%2 == 1 {
						add(id, second)
					}
				case "common-only":
					add(id, common)
				}
			}
			start := time.Now()
			b7 := newRSIndex(rsDefaultParams(), owned, lvls)
			b7Build := time.Since(start)
			ok := func(id int32) bool { return id != target }
			q := make([]df13QueryTerm, 0, len(owned[target]))
			var b7Visits int
			for _, f := range owned[target] {
				weight := int64(1)
				if f.h == rare {
					weight = 8
				}
				q = append(q, df13QueryTerm{terms[f.h-1], weight})
				b7Visits += min(len(b7.postings(f.h)), b7.p.Rare+1)
			}
			start = time.Now()
			incumbent := b7.rank(target, 1<<20, ok, nil, nil)
			b7NS := time.Since(start).Nanoseconds()
			b7Found := slices.ContainsFunc(incumbent[:min(len(incumbent), 4)], func(c rsCand) bool { return c.u == best })
			start = time.Now()
			uni := df13Threshold(t.Context(), q, 1, 256, 8192, ok)
			uniNS := time.Since(start).Nanoseconds()
			pair := df13Search{}
			if scenario == "skew" {
				// Construct the joint contextual posting from the deliberately
				// planted metadata, independent of the two common lists.
				pair = df13Threshold(t.Context(), []df13QueryTerm{{[]int32{best}, 1}}, 1, 256, 8192, ok)
			}
			if scenario == "rare" && (!uni.certified || len(uni.list) != 1 || uni.list[0].id != best) {
				t.Fatalf("rare owner lost at %d: %+v", population, uni)
			}
			if scenario == "skew" && (b7Found || !pair.certified || pair.list[0].id != best) {
				t.Fatalf("skew model failed at %d: region %v, pair %+v", population, b7Found, pair)
			}
			if scenario == "common-only" && uni.certified {
				t.Fatalf("common cap falsely certified at %d", population)
			}
			linear := 0
			for _, term := range q {
				linear += len(term.post)
			}
			df0Log(t, "DF13_SCALE", map[string]any{"population": population, "scenario": scenario,
				"linear_postings": linear, "b7_incumbent_posting_visits": b7Visits, "b7_index_bytes": b7.Bytes(),
				"b7_build_ns": b7Build.Nanoseconds(), "b7_query_ns": b7NS, "b7_first_four_found_planted": b7Found,
				"threshold_postings": uni.postings, "threshold_probes": uni.probes, "threshold_bound": uni.unseen,
				"threshold_certified": uni.certified, "threshold_query_ns": uniNS, "contextual_postings": pair.postings,
				"contextual_certified": pair.certified})
		}
	}
}
