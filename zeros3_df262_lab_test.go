//go:build df262lab

package main

// Lab of DF262: graphs as they were published, in a store; searches by several ways. ZEROS3_DF262_LAB names a directory with prepared lines (code/prep.py).
import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type df262Lab struct {
	s     *Store
	dir   string
	Graph map[string]TraverseGraph
}

func df262LabOpen(t *testing.T) *df262Lab {
	l := &df262Lab{dir: os.Getenv("ZEROS3_DF262_LAB"), Graph: map[string]TraverseGraph{}}
	if l.dir == "" {
		t.Skip("ZEROS3_DF262_LAB names no directory")
	}
	var err error
	l.s, err = OpenStore(filepath.Join(l.dir, cmp.Or(os.Getenv("ZEROS3_DF262_STORE"), "store")))
	mustOK(t, err)
	t.Cleanup(func() { l.s.Close() })
	if b, err := os.ReadFile(filepath.Join(l.dir, cmp.Or(os.Getenv("ZEROS3_DF262_STORE"), "store")+".json")); err == nil {
		mustOK(t, json.Unmarshal(b, &l.Graph))
	}
	return l
}

// Lines of NAME.edges are src dst w [airline]; NAME.pairs are src dst.
func TestDF262LabLoad(t *testing.T) {
	l := df262LabOpen(t)
	for _, name := range strings.Split(os.Getenv("ZEROS3_DF262_GRAPHS"), ",") {
		start := time.Now()
		x := df244Schema(t, `{"fields":[{"name":"src","type":"int32"},{"name":"dst","type":"int32"},{"name":"n","type":"int32"},{"name":"w","type":"int32"},{"name":"kind","type":"text"}],"key":["src","dst","n"]}`)
		root := must2(l.s.TypedCreate(x, ""))
		f := must2(os.Open(filepath.Join(l.dir, name+".edges")))
		in := bufio.NewScanner(f)
		b := &TypedBatch{}
		rows := 0
		for in.Scan() {
			var src, dst, w int64
			var kind string
			fmt.Sscan(in.Text(), &src, &dst, &w, &kind)
			n := rows
			if b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(src), TypedInt(dst), TypedInt(int64(n))},
				Set: []TypedCell{{x.Fields[x.names["w"]].ID, TypedInt(w)}, {x.Fields[x.names["kind"]].ID, TypedBytes(kind)}}}); len(b.Ops) == 100000 {
				must2(l.s.TypedCommit(root.ID, b))
				b = &TypedBatch{}
			}
			rows++
		}
		must2(l.s.TypedCommit(root.ID, b))
		loaded := time.Since(start)
		ix := must2(l.s.IndexCreate(IndexDef{Source: root.ID, Fields: []IndexField{{Path: "dst"}}, Include: []IndexField{{Path: "w"}}}, IndexRefreshOptions{}))
		r := must2(l.s.RecordsRootAt(root.ID, 0))
		l.Graph[name] = TraverseGraph{Edges: RelFrom{Kind: "records", ID: root.ID}, Source: []string{"src"}, Target: []string{"dst"}, Label: "kind"}
		fmt.Printf("%s: %d edges in %.1f s, key and value bytes %d, index %s in %.1f s\n", name, rows, loaded.Seconds(), r.KeyBytes+r.ValueBytes, ix.ID, time.Since(start).Seconds()-loaded.Seconds())
	}
	b, _ := json.Marshal(l.Graph)
	mustOK(t, os.WriteFile(filepath.Join(l.dir, cmp.Or(os.Getenv("ZEROS3_DF262_STORE"), "store")+".json"), b, 0o644))
}

type df262Run struct {
	ms    []float64
	edges int64
	seen  int64
	loads int64
	bytes int64
	alloc uint64
	mem   int64
}

func (r *df262Run) String() string {
	slices.Sort(r.ms)
	n := len(r.ms)
	return fmt.Sprintf("p50 %8.2f ms  p95 %8.2f  max %8.2f | edges %9d  seen %8d  nodes read %6d, %7.1f MB  allocated %7.1f MB  tables %6.1f MB", r.ms[n/2], r.ms[n*95/100], r.ms[n-1],
		r.edges/int64(n), r.seen/int64(n), r.loads/int64(n), float64(r.bytes)/float64(n)/1e6, float64(r.alloc)/float64(n)/1e6, float64(r.mem)/1e6)
}

func (r *df262Run) time(t *testing.T, s *Store, fn func() (*TraverseEnd, error)) *TraverseEnd {
	t.Helper()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	n, m := s.vols.loads.Load(), s.vols.loaded.Load()
	at := time.Now()
	end, err := fn()
	r.ms = append(r.ms, float64(time.Since(at).Microseconds())/1000)
	mustOK(t, err)
	runtime.ReadMemStats(&b)
	r.loads += int64(s.vols.loads.Load() - n)
	r.bytes += int64(s.vols.loaded.Load() - m)
	r.alloc += b.TotalAlloc - a.TotalAlloc
	r.edges, r.seen, r.mem = r.edges+end.Stats.Edges, r.seen+end.Stats.Seen, max(r.mem, end.Stats.Memory)
	return end
}

func df262LabPairs(t *testing.T, l *df262Lab, name string) (out [][2]string) {
	b, err := os.ReadFile(filepath.Join(l.dir, name+".pairs"))
	mustOK(t, err)
	for line := range strings.Lines(string(b)) {
		f := strings.Fields(line)
		out = append(out, [2]string{f[0], f[1]})
	}
	return out
}

// Paths between the same ends from one end and from both, interleaved; what they found goes to NAME.WAY.found for the judge.
func TestDF262LabPaths(t *testing.T) {
	l := df262LabOpen(t)
	for _, name := range strings.Split(os.Getenv("ZEROS3_DF262_GRAPHS"), ",") {
		g := l.Graph[name]
		pairs := df262LabPairs(t, l, name)
		for _, weight := range []bool{false, true} {
			runs := map[string]*df262Run{}
			found := map[string]*strings.Builder{}
			ways := []string{"one", "both", "one again"}
			for _, w := range ways {
				runs[w], found[w] = &df262Run{}, &strings.Builder{}
			}
			r := rand.New(rand.NewPCG(1, 2))
			for _, p := range pairs {
				for _, i := range r.Perm(len(ways)) {
					w := ways[i]
					q := &TraverseRequest{Graph: g, Find: "path", From: []json.RawMessage{json.RawMessage(p[0])}, To: []json.RawMessage{json.RawMessage(p[1])}, Way: strings.Fields(w)[0], Memory: 1 << 30}
					if weight {
						e := RelName("w")
						q.Weight = &e
					}
					row := "none"
					runs[w].time(t, l.s, func() (*TraverseEnd, error) {
						return l.s.Traverse(t.Context(), q, nil, func(b []byte) error { row = string(b); return nil })
					})
					fmt.Fprintf(found[w], "%s %s %s\n", p[0], p[1], row)
				}
			}
			kind := "edges"
			if weight {
				kind = "cost"
			}
			for _, w := range ways {
				if found[w].String() != found["one"].String() {
					t.Errorf("%s by %s: %s finds another path", name, kind, w)
				}
				fmt.Printf("%-9s %-5s %-9s %s\n", name, kind, w, runs[w])
			}
			mustOK(t, os.WriteFile(filepath.Join(l.dir, name+"."+kind+".found"), []byte(found["one"].String()), 0o644))
		}
	}
}

// df262Sweep reads the edges of a front by going through all of them and asking a bitmap, as a dense front would have it.
type df262Sweep struct{ *trvRecords }

type df262SweepSide struct {
	g   *trvRecords
	in  bool
	all TraverseReader
}

func (x df262Sweep) Edges(in bool, fields []int, labels []TypedValue) (TraverseReader, error) {
	all, err := x.trvRecords.Edges(in, fields, labels)
	return &df262SweepSide{x.trvRecords, in, all}, err
}

func (x *df262SweepSide) Read(ctx context.Context, from []uint32, emit func(*TraverseEdges) error) error {
	var bits trvBits
	for _, v := range from {
		bits.set(v)
	}
	k := x.all.(*trvKeyed)
	tree, part := x.g.edges.rd.root.tree, typedPartRow
	if x.in {
		tree, part = k.ix.rd.root.tree, idxBase
	}
	c := ftCursor{s: x.g.s, kind: recMap, root: tree}
	flush := func() error {
		if len(k.tup) == 0 {
			return nil
		}
		err := k.give(emit)
		k.tup, k.post, k.val, k.e.From = k.tup[:0], k.post[:0], k.val[:0], k.e.From[:0]
		return err
	}
	last, is, v := "", false, uint32(0)
	for c.seek(part); c.valid() && strings.HasPrefix(c.key(), part); c.next() {
		key := c.key()[1:]
		n := idxLen(key, 0)
		if key[:n] != last {
			last = key[:n]
			var err error
			if v, err = x.g.ids.add([]byte(last)); err != nil {
				return err
			}
			is = bits.has(v)
		}
		if !is {
			continue
		}
		k.e.From = append(k.e.From, v)
		if x.in {
			k.tup, k.post = append(k.tup, key[n+1:]), append(k.post, key[:n])
			raw, err := x.g.s.idxRowValue(c.val())
			if err != nil {
				return err
			}
			k.val = append(k.val, raw)
		} else {
			k.tup = append(k.tup, key)
		}
		if len(k.tup) >= RelBatchRows {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	return cmp.Or(c.err, flush())
}

// All vertices that are reached, level by level: a front as a sorted list with seeks, as a bitmap asked for every edge, and with all edges in memory.
func TestDF262LabFronts(t *testing.T) {
	l := df262LabOpen(t)
	for _, name := range strings.Split(os.Getenv("ZEROS3_DF262_GRAPHS"), ",") {
		starts := df262LabPairs(t, l, name)[:3]
		for _, p := range starts {
			for _, way := range []string{"list", "bitmap", "memory", "list"} {
				src := must2(l.s.TraverseOpen(l.Graph[name]))
				g := src.(*trvRecords)
				if way == "memory" {
					g.way = [2]string{"load", "load"}
				}
				if way == "bitmap" {
					src = df262Sweep{g}
				}
				r := &trvRun{ctx: t.Context(), src: src}
				step := must2(r.step(&TraverseStep{}, nil))
				id, err := trvParseID(src.VertexID(), json.RawMessage(p[0]))
				mustOK(t, err)
				x := r.reach(step, nil, []uint32{must2(src.Vertex(id))}, -1, false)
				loads, at := l.s.vols.loads.Load(), time.Now()
				line, n := "", 0
				for x.end == "" {
					was := time.Now()
					v, err := x.next()
					mustOK(t, err)
					if n += len(v); len(line) < 400 {
						line += fmt.Sprintf(" %d:%.1f", len(v), float64(time.Since(was).Microseconds())/1000)
					}
				}
				fmt.Printf("%s from %s, %-6s %8.1f ms, %7d vertices, %8d edges, %6d nodes read, %5.1f MB; front:ms%s\n", name, p[0], way, float64(time.Since(at).Microseconds())/1000, n, r.st.Edges, l.s.vols.loads.Load()-loads, float64(r.st.Memory)/1e6, line)
				src.Close()
			}
		}
	}
}

// Walks between two vertices: with what is known of the way to the end, and with the same walks made and thrown away.
func TestDF262LabWalks(t *testing.T) {
	l := df262LabOpen(t)
	for _, name := range strings.Split(os.Getenv("ZEROS3_DF262_GRAPHS"), ",") {
		for _, most := range []int{2, 3} {
			runs := map[string]*df262Run{"to": {}, "all, filtered": {}}
			rows := 0
			for _, p := range df262LabPairs(t, l, name)[:30] {
				had := ""
				for _, way := range []string{"to", "all, filtered"} {
					q := &TraverseRequest{Graph: l.Graph[name], Find: "walks", From: []json.RawMessage{json.RawMessage(p[0])}, Steps: []TraverseStep{{Max: &most}}, Unique: "vertex", Memory: 1 << 30}
					if strings.HasPrefix(way, "to") {
						q.To = []json.RawMessage{json.RawMessage(p[1])}
					}
					n, got := 0, ""
					end := "," + p[1] + `],"edges"`
					runs[way].time(t, l.s, func() (*TraverseEnd, error) {
						return l.s.Traverse(t.Context(), q, nil, func(b []byte) error {
							if q.To != nil || bytes.Contains(b, []byte(end)) {
								n++
								got = fmt.Sprintf("%x", sha256.Sum256(append([]byte(got), b...)))
							}
							return nil
						})
					})
					if way == "to" {
						had = got
						rows += n
					}
					if got != had {
						t.Errorf("%s %v: %s gives other walks", name, p, way)
					}
				}
			}
			for _, way := range []string{"to", "all, filtered"} {
				fmt.Printf("%-8s up to %d edges, %7d walks, %-20s %s\n", name, most, rows, way, runs[way])
			}
		}
	}
}
