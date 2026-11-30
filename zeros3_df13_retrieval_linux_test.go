//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	trimSelf := lane == "pairs-trim" || lane == "economic-trim" || lane == "economic-residual"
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
			post := index[mark.term]
			if trimSelf && len(post) == 1 && post[0] == v {
				continue
			}
			terms = append(terms, df13QueryTerm{post, weight})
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
		if lane != "economic-residual" || len(r.list) == 0 {
			return df13Cover(r, terms, budget, diversify)
		}
		cs := df13Cover(r, terms, budget, false)
		first := r.list[0]
		residual := df13Residual(t.Context(), terms, first, 8192-r.postings, 2<<20-r.probes, eligible)
		if len(residual.list) != 0 {
			second := residual.list[0]
			if second.score >= max(1024, first.score/10) {
				cs.multi = [][]int32{{first.id, second.id}}
				if !slices.Contains(cs.singles, second.id) {
					if len(cs.singles) < budget {
						cs.singles = append(cs.singles, second.id)
					} else {
						cs.singles[len(cs.singles)-1] = second.id
					}
				}
			}
		}
		df0Log(t, "DF13_RESIDUAL_PLAN", map[string]any{"family": family, "target": target.obj.key,
			"postings": residual.postings, "probes": residual.probes, "certified": residual.certified})
		return cs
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

// Search the uncovered terms again. The second search can nominate a base
// outside any fixed whole-target shortlist. Its certificate is for the
// best continuation of the first choice, not the best simultaneous pair.
func df13Residual(ctx context.Context, terms []df13QueryTerm, first df13Ranked, postingCap, probeCap int, eligible func(int32) bool) df13Search {
	remaining := slices.Clone(terms)
	for _, i := range first.matched {
		remaining[i].weight = 0
	}
	return df13Threshold(ctx, remaining, 1, postingCap, probeCap, func(id int32) bool {
		return id != first.id && eligible(id)
	})
}

func TestDF13ResidualCoverage(t *testing.T) {
	unrelated := func(int32) bool { return true }
	common := make([]int32, 12)
	for i := range common {
		common[i] = int32(i)
	}
	terms := []df13QueryTerm{{common, 95000}, {[]int32{12}, 18000}}
	initial := df13Threshold(t.Context(), terms, 8, 256, 1024, unrelated)
	if !initial.certified || len(initial.list) != 8 || initial.list[0].score != 95000 {
		t.Fatalf("unexpected initial ranking: %+v", initial)
	}
	if got := df13Cover(initial, terms, 2, true); len(got.multi) != 0 {
		t.Fatalf("the whole-target shortlist should have no complement: %+v", got)
	}
	residual := df13Residual(t.Context(), terms, initial.list[0], 256-initial.postings, 1024-initial.probes, unrelated)
	if !residual.certified || len(residual.list) != 1 || residual.list[0].id != 12 || residual.list[0].score != 18000 {
		t.Fatalf("residual failed to recover the planted complement: %+v", residual)
	}
	df0Log(t, "DF13_RESIDUAL", map[string]any{"first": initial.list[0].id, "second": residual.list[0].id,
		"initial_coverage": initial.list[0].score, "total_coverage": initial.list[0].score + residual.list[0].score,
		"postings": initial.postings + residual.postings, "probes": initial.probes + residual.probes})
}

func FuzzDF13Threshold(f *testing.F) {
	f.Add([]byte{1, 7, 12, 6, 23}, uint8(4), uint8(17))
	f.Add([]byte{255, 255, 255, 255, 255}, uint8(7), uint8(36))
	f.Fuzz(func(t *testing.T, data []byte, requested, capHint uint8) {
		if len(data) > 96 {
			return
		}
		k := 1 + int(requested%8)
		terms := make([]df13QueryTerm, 1+(len(data)+3)/4)
		const documents = int32(24)
		for i, b := range data {
			q := &terms[i/4]
			q.weight += int64(b >> 4)
			q.post = append(q.post, int32(b)%documents)
		}
		for i := range terms {
			slices.Sort(terms[i].post)
			terms[i].post = slices.Compact(terms[i].post)
		}
		allowed := func(id int32) bool { return id%7 != 0 }
		res := df13Threshold(t.Context(), terms, k, int(capHint), 4096, allowed)
		if res.postings > int(capHint) || res.probes > 4096 {
			t.Fatalf("unbounded query: %+v", res)
		}
		if !res.certified {
			return
		}
		var oracle []df13Ranked
		for id := range documents {
			if !allowed(id) {
				continue
			}
			var score int64
			for _, q := range terms {
				if slices.Contains(q.post, id) {
					score += q.weight
				}
			}
			if score > 0 {
				oracle = append(oracle, df13Ranked{id: id, score: score})
			}
		}
		slices.SortFunc(oracle, func(a, b df13Ranked) int {
			return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.id, b.id))
		})
		oracle = oracle[:min(k, len(oracle))]
		if !slices.EqualFunc(oracle, res.list, func(a, b df13Ranked) bool { return a.id == b.id && a.score == b.score }) {
			t.Fatalf("certified result does not match exhaustive oracle: got %+v, want %+v", res.list, oracle)
		}
	})
}

// Follow-up on a diagnosed workload. These results supplement the frozen
// comparison and do not participate in independent confirmation.
func TestDF13DiagnosedQuery(t *testing.T) {
	root := os.Getenv("ZEROS3_DF13_CONFIRM")
	if root == "" {
		t.Skip("set ZEROS3_DF13_CONFIRM to acquired fixture directory")
	}
	objects := df13ConfirmationObjects(t, root, "jq")
	for _, lane := range []string{"pairs-trim", "economic-trim", "economic-residual", "region-two-no-verify"} {
		t.Run(lane, func(t *testing.T) {
			var hook func(*rgGraph, int32) rgCandSet
			if lane != "region-two-no-verify" {
				hook = df13Hook(t, "jq-diagnosis", lane, lane == "pairs-trim", lane != "pairs-trim", true, 2)
			}
			df13Native(t, "jq-diagnosis", lane, objects, hook)
		})
	}
}

func TestDF13NativeSkew(t *testing.T) {
	random := rand.New(rand.NewPCG(134, 594))
	makeBytes := func(n int) []byte {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(random.Uint32())
		}
		return data
	}
	a, b := makeBytes(31<<10), makeBytes(34<<10)
	var keys []string
	var data [][]byte
	for i := range 20 {
		keys = append(keys, fmt.Sprintf("a/%02d", i), fmt.Sprintf("b/%02d", i))
		data = append(data, slices.Concat(makeBytes(2111+i), a, makeBytes(45<<10)),
			slices.Concat(makeBytes(1597+i), b, makeBytes(43<<10)))
	}
	keys = append(keys, "z-basis", "z-target")
	data = append(data, slices.Concat(makeBytes(22509), a, b, makeBytes(25981)),
		slices.Concat(makeBytes(9073), a, b, makeBytes(19373)))
	objects := df13Objects(keys, data...)
	for _, lane := range []string{"region", "region-index", "region-two", "pairs-trim", "economic-residual"} {
		t.Run(lane, func(t *testing.T) {
			var hook func(*rgGraph, int32) rgCandSet
			if lane == "pairs-trim" || lane == "economic-residual" {
				hook = df13Hook(t, "posting-skew", lane, lane == "pairs-trim", lane == "economic-residual", true, 2)
			}
			df13Native(t, "posting-skew", lane, objects, hook)
		})
	}
}

func TestDF13Cohort(t *testing.T) {
	root := os.Getenv("ZEROS3_DF13_COHORT")
	if root == "" {
		t.Skip("set ZEROS3_DF13_COHORT to acquired ripgrep fixture directory")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	collect := func(release string) map[string][]byte {
		file, err := os.Open(filepath.Join(root, "ripgrep-"+release+".tar"))
		mustOK(t, err)
		defer file.Close()
		tr := tar.NewReader(file)
		members := make(map[string][]byte)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			mustOK(t, err)
			_, path, found := strings.Cut(h.Name, "/")
			if !found || h.Typeflag != tar.TypeReg || !strings.HasSuffix(path, ".rs") || h.Size < 4096 || h.Size > 128<<10 {
				continue
			}
			members[path], err = io.ReadAll(tr)
			mustOK(t, err)
		}
		return members
	}
	a, b := collect("14.1.1"), collect("15.0.0")
	names := slices.Sorted(maps.Keys(a))
	names = slices.DeleteFunc(names, func(name string) bool { return b[name] == nil })
	if len(names) < 24 {
		t.Fatalf("registered cohort requires 24 paths, found %d", len(names))
	}
	names = names[:24]
	var keys []string
	var data [][]byte
	for _, p := range names {
		keys = append(keys, "old/"+p, "new/"+p)
		data = append(data, a[p], b[p])
		df0Log(t, "DF13_COHORT_INPUT", map[string]any{"path": p, "old_sha": fmt.Sprintf("%x", sha256.Sum256(a[p])),
			"new_sha": fmt.Sprintf("%x", sha256.Sum256(b[p])), "old_bytes": len(a[p]), "new_bytes": len(b[p])})
	}
	objects := df13Objects(keys, data...)
	lanes := []string{"region", "region-index", "region-two", "region-two-no-verify", "pairs-trim", "economic-residual"}
	if os.Getenv("ZEROS3_DF13_REVERSE") == "1" {
		slices.Reverse(lanes)
	}
	for _, lane := range lanes {
		t.Run(lane, func(t *testing.T) {
			var hook func(*rgGraph, int32) rgCandSet
			if lane == "pairs-trim" || lane == "economic-residual" {
				hook = df13Hook(t, "ripgrep", lane, lane == "pairs-trim", lane == "economic-residual", true, 2)
			}
			df13Native(t, "ripgrep", lane, objects, hook)
		})
	}
}
