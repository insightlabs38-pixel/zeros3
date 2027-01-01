//go:build df250lab

package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The lab (DF250 code/README): DF250_DATA is a prefix of files that code/prep.py wrote, DF250_DIM the dimension, DF250_STORE a directory that is kept.
// PREFIX.graph is the graph that code/walk built over the same rows. It stands in for a native index of vectors: in memory, exact distances.
func df250Floats(t *testing.T, f string) []float32 {
	b, err := os.ReadFile(f)
	mustOK(t, err)
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}

func df250Emit(v any) { b, _ := json.Marshal(v); fmt.Printf("%s\n", b) }

var df250Sel = func() (l []float64) {
	for _, x := range strings.Split(cmp.Or(os.Getenv("DF250_SEL"), "0.0001,0.001,0.01,0.03,0.1,0.3,1"), ",") {
		f, _ := strconv.ParseFloat(x, 64)
		l = append(l, f)
	}
	return l
}()

// On a tree that has a native index of vectors: how one is made (once for a store), and another answer to the same request, for comparison.
var (
	df250Make  func(t *testing.T, s *Store, source string, dim int)
	df250Other func(t *testing.T, s *Store, q *RecordsNearest) *NearestResult
)

func TestDF250Lab(t *testing.T) {
	name := os.Getenv("DF250_DATA")
	dim, _ := strconv.Atoi(os.Getenv("DF250_DIM"))
	vecs, qs := df250Floats(t, name+".f32"), df250Floats(t, name+".q.f32")
	n := len(vecs) / dim
	dir := os.Getenv("DF250_STORE")
	_, serr := os.Stat(dir + "/FORMAT.json")
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	f, err := os.Open(name + ".tsv")
	mustOK(t, err)
	cats, days, ids := make([]string, 0, n), make([]int, 0, n), make([]string, 0, n)
	for sc := bufio.NewScanner(f); sc.Scan(); {
		p := strings.Split(sc.Text(), "\t")
		d, _ := strconv.Atoi(p[2])
		ids, cats, days = append(ids, p[0]), append(cats, p[1]), append(days, d)
	}
	if serr != nil {
		x := &TypedSchema{}
		mustOK(t, x.UnmarshalJSON([]byte(`{"key":["id"],"fields":[{"name":"id","type":"text"},{"name":"cat","type":"text"},{"name":"day","type":"int32"},{"name":"vec","type":"binary"}]}`)))
		root, err := s.TypedCreate(x, "lab")
		mustOK(t, err)
		at := time.Now()
		for i := 0; i < n; i += 5000 {
			b := &TypedBatch{}
			for j := i; j < min(n, i+5000); j++ {
				raw := df250Raw(vecs[j*dim : (j+1)*dim])
				b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"insert","row":{"id":%q,"cat":%q,"day":%d,"vec":%q}}`, ids[j], cats[j], days[j], base64.StdEncoding.EncodeToString(raw))))
			}
			_, err := s.TypedCommit(root.ID, b)
			mustOK(t, err)
		}
		load := time.Since(at)
		at = time.Now()
		df247Index(t, s, root.ID, false, IndexField{Path: "cat"})
		df247Index(t, s, root.ID, false, IndexField{Path: "day"})
		df250Emit(map[string]any{"lab": "loaded", "rows": n, "dim": dim, "load_ms": load.Milliseconds(), "indexes_ms": time.Since(at).Milliseconds()})
	}
	var id string
	all, err := s.Records()
	mustOK(t, err)
	for _, x := range all {
		if r, err := s.RecordsRootAt(x, 0); err == nil && r.Note != "" && r.Schema > 0 || err == nil && r.Schema > 0 {
			id = x
		}
	}
	at := RecordsAt{ID: id}
	if df250Make != nil {
		df250Make(t, s, id, dim)
	} else {
		df250Load(t, name, ids, vecs, dim)
	}
	from, _ := strconv.Atoi(os.Getenv("DF250_FROM"))
	nq := 20
	if x, err := strconv.Atoi(os.Getenv("DF250_Q")); err == nil {
		nq = x
	}
	count := map[string]int{}
	centre := map[string][]float64{}
	for i, c := range cats {
		if centre[c] == nil {
			centre[c] = make([]float64, dim)
		}
		count[c]++
		for j, x := range vecs[i*dim : (i+1)*dim] {
			centre[c][j] += float64(x)
		}
	}
	names := make([]string, 0, len(count))
	for c := range count {
		names = append(names, c)
	}
	slices.Sort(names)
	sorted := slices.Sorted(slices.Values(days))
	r := rand.New(rand.NewPCG(7, 250))
	js := func(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
	only := strings.Split(os.Getenv("DF250_PART"), ",")
	part := func(x string) bool { return slices.Contains(only, x) }
	for _, sel := range df250Sel {
		for _, corr := range strings.Split(cmp.Or(os.Getenv("DF250_CORR"), "near,none,far"), ",") {
			if sel == 1 && corr != "none" || sel < 0.01 && corr == "far" {
				continue
			}
			type arm struct {
				us                      []int64
				hit, complete, k        int
				measured, walked, links int64
				judged, mallocs         int64
			}
			arms := map[string]*arm{}
			var matches int64
			for i := from; i < from+nq; i++ {
				v := qs[i*dim : (i+1)*dim]
				var w *QueryExpr
				if want := int(sel * float64(n)); corr == "none" && sel < 1 {
					a := r.IntN(n - want)
					w = &QueryExpr{And: []QueryExpr{{Field: "day", Op: "ge", Value: js(sorted[a])}, {Field: "day", Op: "lt", Value: js(max(sorted[a+want], sorted[a]+1))}}}
				} else if sel < 1 { // the categories whose middle is nearest, or farthest, until there are enough, then days
					o := slices.Clone(names)
					d := map[string]float64{}
					for _, c := range o {
						for j, x := range centre[c] {
							y := float64(v[j]) - x/float64(count[c])
							d[c] += y * y
						}
					}
					slices.SortFunc(o, func(a, b string) int {
						if (d[a] < d[b]) == (corr == "near") {
							return -1
						}
						return 1
					})
					var in []json.RawMessage
					has := map[string]bool{}
					have := 0
					for _, c := range o {
						if have < want {
							in, have, has[c] = append(in, js(c)), have+count[c], true
						}
					}
					var l []int
					for j, c := range cats {
						if has[c] {
							l = append(l, days[j])
						}
					}
					slices.Sort(l)
					w = &QueryExpr{And: []QueryExpr{{Field: "cat", Op: "in", Values: in}, {Field: "day", Op: "ge", Value: js(l[len(l)-want])}}}
				}
				var truth []json.RawMessage
				ask := s.RecordsNearest
				run := func(name string, q RecordsNearest) {
					a := arms[name]
					if a == nil {
						a = &arm{}
						arms[name] = a
					}
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					res, err := ask(t.Context(), &q)
					us := time.Since(at).Microseconds()
					runtime.ReadMemStats(&m1)
					mustOK(t, err)
					a.us = append(a.us, us)
					a.mallocs += int64(m1.TotalAlloc - m0.TotalAlloc)
					if truth == nil {
						truth, matches = res.Rows, matches+res.Stats.Matches
					}
					for _, x := range res.Rows {
						if slices.ContainsFunc(truth, func(y json.RawMessage) bool { return string(x) == string(y) }) {
							a.hit++
						}
					}
					a.k += len(truth)
					a.complete += b2i(res.Complete)
					a.measured, a.walked, a.links, a.judged = a.measured+res.Stats.Measured, a.walked+res.Stats.Walked, a.links+res.Stats.Links, a.judged+res.Stats.Judged
				}
				q := RecordsNearest{Version: 1, From: at, Near: "vec", Vector: df250JSON(v), Metric: "l2sq", K: 10, Where: w}
				run("exact", q)
				run("exact again", q)
				if part("serial") && w != nil {
					was := nearSplit
					nearSplit = math.MaxInt64
					run("exact, pass on one core", q)
					nearSplit = was
				}
				if part("scan") {
					x := q
					x.Index = "none"
					run("exact, by a scan", x)
				}
				q.Approximate = true
				if i%2 == 0 { // who comes second finds pages in memory
					run("approximate", q)
				}
				if df250Other != nil {
					ask = func(_ context.Context, q *RecordsNearest) (*NearestResult, error) { return df250Other(t, s, q), nil }
					run("the index's own search", q)
					ask = s.RecordsNearest
				}
				if i%2 == 1 {
					run("approximate", q)
				}
				if part("forced") {
					was, sparse := nearExact, nearSparse
					nearExact, nearSparse = 0, math.MaxInt64
					run("walk whatever the number", q)
					nearExact, nearSparse = was, sparse
				}
				if part("judge") && w != nil {
					was := nearSetRows
					nearSetRows = 0
					run("judged one by one", q)
					nearSetRows = was
				}
			}
			for _, name := range []string{"exact", "exact again", "exact, pass on one core", "exact, by a scan", "approximate", "walk whatever the number", "judged one by one", "the index's own search"} {
				if a := arms[name]; a != nil {
					slices.Sort(a.us)
					z := int64(len(a.us))
					df250Emit(map[string]any{"sel": sel, "corr": corr, "arm": name, "matches": matches / z, "p50_us": a.us[z/2], "p95_us": a.us[z*95/100], "recall": math.Round(1000*float64(a.hit)/float64(max(1, a.k))) / 1000,
						"complete": a.complete, "of": z, "measured": a.measured / z, "walked": a.walked / z, "links": a.links / z, "judged": a.judged / z, "alloc_kb": a.mallocs / z / 1024})
				}
			}
		}
	}
}

// df250Lab measures with the floats as they are in memory.
type df250Lab struct{ df250Graph }

func (g *df250Lab) measure(of []uint32, out []float64) (bool, error) {
	for i, n := range of {
		v := g.vec[n]
		var s [4]float64
		for j := 0; j+4 <= len(v); j += 4 {
			a, b := g.q.v[j:j+4], v[j:j+4]
			w, x, y, z := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2]), float64(a[3])-float64(b[3])
			s[0] += w * w
			s[1] += x * x
			s[2] += y * y
			s[3] += z * z
		}
		out[i] = s[0] + s[1] + (s[2] + s[3])
	}
	return true, nil
}

// df250Load makes the graph of code/walk a request's.
func df250Load(t *testing.T, name string, ids []string, vecs []float32, dim int) {
	g := &df250Lab{df250Graph{at: map[string]uint32{}}}
	raw, err := os.ReadFile(name + ".graph")
	mustOK(t, err)
	u := func() uint32 { x := binary.LittleEndian.Uint32(raw); raw = raw[4:]; return x }
	g.start = u()
	for i := range ids {
		to := make([]uint32, u())
		for j := range to {
			to[j] = u()
		}
		v := TypedBytes(ids[i])
		k := typedPartRow + string(TypedAppendOrder(nil, TypedType{Kind: TypedText}, &v))
		g.to, g.key, g.vec, g.at[k] = append(g.to, to), append(g.key, k), append(g.vec, vecs[i*dim:(i+1)*dim]), uint32(i)
	}
	nearGraphOf = func(r *nearRun, _ *tqField) (nearGraph, string, error) {
		x := *g
		x.q = nearVector{metric: r.q.Metric}
		err := json.Unmarshal(r.q.Vector, &x.q.v)
		return &x, "", err
	}
}
