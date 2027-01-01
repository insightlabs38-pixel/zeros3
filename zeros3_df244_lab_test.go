//go:build df244lab

package main

// DF244 lab (go test -tags df236lab,df244lab -run TestDF244Lab/NAME -v; DF244_IN: the directory code/prep.py and code/hist.py filled):
// typed collections against opaque ones with a row as JSON under the same key, and a file of JSON lines per generation. Each arm
// is a store of its own; generations are applied in turn on one host. Workloads, each a dense load, then changes:
//
//	orders   DF236's: 50k rows, sparse updates of 20, two of 30%, appends of 1000, sparse updates
//	repo     DF236's: files of this repository in 60 real commits, with size, extension and lines as fields
//	hist-*   posts of StackExchange sites as their real revisions (titles, bodies, tags) made them
//	taxi     100k trips, then the sparse, dense and appending steps of orders on them
//	co2      held out: 56k rows of 79 fields, half of them null, the same steps
//
// Arms: typed, typed2 (A/A), typed-1 (no large values: a row over 1 KiB is one record), typed-256 (rows of at most 256 bytes), json, file.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type df244Work struct {
	schema string
	gens   [][]json.RawMessage // rows put
	proj   []string            // two small fields
}

func df244Lines(t *testing.T, name string) (out []json.RawMessage) {
	t.Helper()
	f := must2(os.Open(filepath.Join(os.Getenv("DF244_IN"), name)))
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		l, err := r.ReadBytes('\n')
		if len(l) > 1 {
			out = append(out, bytes.TrimSpace(l))
		}
		if err != nil {
			return out
		}
	}
}

// df244Steps makes generations of a loaded table: 10 of 20 scattered rows, one of 30%, 4 appends, 10 sparse again. mutate changes one row.
func df244Steps(rows []json.RawMessage, hold int, mutate func(r *rand.Rand, m map[string]json.RawMessage)) [][]json.RawMessage {
	r := rand.New(rand.NewPCG(244, 7))
	cur := rows[:len(rows)-hold]
	gens := [][]json.RawMessage{cur}
	change := func(ids []int) {
		var g []json.RawMessage
		for _, i := range ids {
			var m map[string]json.RawMessage
			json.Unmarshal(cur[i], &m)
			mutate(r, m)
			b, _ := json.Marshal(m)
			g = append(g, b)
		}
		gens = append(gens, g)
	}
	sparse := func() {
		for range 10 {
			change(r.Perm(len(cur))[:20])
		}
	}
	sparse()
	change(r.Perm(len(cur))[:len(cur)*3/10])
	for i := range 4 {
		gens = append(gens, rows[len(cur)+i*hold/4:len(cur)+(i+1)*hold/4])
	}
	sparse()
	return gens
}

func df244Load(t *testing.T, name string) (w df244Work) {
	t.Helper()
	schema := func(n string) string {
		return string(must2(os.ReadFile(filepath.Join(os.Getenv("DF244_IN"), n+".schema.json"))))
	}
	switch name {
	case "orders":
		w.schema = `{"fields":[{"name":"id","type":"int64"},{"name":"customer","type":"text"},{"name":"status","type":"text"},{"name":"total_cents","type":"int64"},{"name":"items","type":"int32"},{"name":"updated","type":"timestamp"},{"name":"note","type":"text"}],"key":["id"]}`
		for _, g := range df236OrderGens() {
			var rows []json.RawMessage
			for _, v := range g.puts {
				rows = append(rows, v)
			}
			w.gens = append(w.gens, rows)
		}
		w.proj = []string{"status", "total_cents"}
	case "repo":
		w.schema = `{"fields":[{"name":"path","type":"text"},{"name":"ext","type":"text"},{"name":"size","type":"int64"},{"name":"lines","type":"int64"},{"name":"body","type":"binary"}],"key":["path"]}`
		for _, g := range df236RepoGens(t, 60) {
			var rows []json.RawMessage
			for k, v := range g.puts {
				rows = append(rows, must2(json.Marshal(map[string]any{"path": k, "ext": filepath.Ext(k), "size": len(v), "lines": bytes.Count(v, []byte{'\n'}), "body": v})))
			}
			if len(rows) > 0 {
				w.gens = append(w.gens, rows)
			}
		}
		w.proj = []string{"ext", "size"}
	case "hist-beer", "hist-cg":
		w.schema = `{"fields":[{"name":"id","type":"int64"},{"name":"created","type":"timestamp"},{"name":"edited","type":"timestamp"},{"name":"revisions","type":"int32"},{"name":"editor","type":"int64","optional":true},{"name":"title","type":"text","optional":true},
			{"name":"tags","type":"text","optional":true},{"name":"comment","type":"text","optional":true},{"name":"body","type":"text","optional":true}],"key":["id"]}`
		for _, l := range df244Lines(t, name+".jsonl") {
			var g []json.RawMessage
			mustOK(t, json.Unmarshal(l, &g))
			w.gens = append(w.gens, g)
		}
		w.proj = []string{"title", "revisions"}
	case "taxi":
		w.schema = schema(name)
		w.gens = df244Steps(df244Lines(t, "taxi.jsonl")[:104000], 4000, func(r *rand.Rand, m map[string]json.RawMessage) {
			m["tip_amount"] = fmt.Appendf(nil, "%.2f", float64(r.IntN(3000))/100)
			m["payment_type"] = fmt.Append(nil, 1+r.IntN(4))
		})
		w.proj = []string{"total_amount", "PULocationID"}
	case "co2":
		w.schema = schema(name)
		w.gens = df244Steps(df244Lines(t, "co2.jsonl"), 4000, func(r *rand.Rand, m map[string]json.RawMessage) {
			m["co2"] = fmt.Appendf(nil, "%.3f", r.Float64()*1000)
		})
		w.proj = []string{"population", "co2"}
	}
	return w
}

func TestDF244Lab(t *testing.T) {
	for _, name := range []string{"orders", "repo", "hist-beer", "hist-cg", "taxi", "co2"} {
		t.Run(name, func(t *testing.T) { df244Lab(t, name) })
	}
}

func df244Med(d []int64) int64 {
	d = slices.Clone(d)
	slices.Sort(d)
	return d[len(d)/2]
}

func df244Lab(t *testing.T, name string) {
	w := df244Load(t, name)
	schema := df244Schema(t, w.schema)
	type arm struct {
		name, dir, id string
		s             *Store
		times         []time.Duration
		grew          []int64
	}
	var arms []*arm
	var logical int64
	for _, n := range []string{"typed", "typed2", "typed-1", "typed-256", "json", "file"} {
		a := &arm{name: n, dir: t.TempDir()}
		a.s = b4OpenMaint(t, a.dir)
		switch {
		case n == "file":
			mustOK(t, a.s.CreateBucket("b"))
		case n == "json":
			a.id = must2(a.s.RecordsCreate("")).ID
		default:
			a.id = must2(a.s.TypedCreate(schema, "")).ID
		}
		arms = append(arms, a)
	}
	with := func(a *arm, fn func()) {
		inline, least := typedRowInline, typedLargeMin
		switch a.name {
		case "typed-1":
			typedRowInline = 1 << 30
		case "typed-256":
			typedRowInline, typedLargeMin = 256, 64
		}
		fn()
		typedRowInline, typedLargeMin = inline, least
	}
	keyOf := func(row json.RawMessage) string {
		o := must2(schema.op(slices.Concat([]byte(`{"op":"put","row":`), row, []byte{'}'})))
		return string(must2(schema.Tuple(o.Key)))
	}
	current := map[string]json.RawMessage{}
	var keys []string
	for g, rows := range w.gens {
		tuples := make([]string, len(rows))
		for i, r := range rows {
			tuples[i] = keyOf(r)
			if _, ok := current[tuples[i]]; !ok {
				keys = append(keys, tuples[i])
			}
			current[tuples[i]] = r
			logical += int64(len(r))
		}
		slices.Sort(keys)
		for _, a := range arms {
			before := df236DiskBytes(a.dir)
			t0 := time.Now()
			with(a, func() {
				switch a.name {
				case "file":
					var b bytes.Buffer
					for _, k := range keys {
						b.Write(current[k])
						b.WriteByte('\n')
					}
					must2(a.s.PutObject("b", fmt.Sprintf("gen/%04d", g), b.Bytes(), "application/json", nil))
				case "json":
					for i := 0; i < len(rows); i += 50000 {
						var b RecordBatch
						for j := i; j < min(len(rows), i+50000); j++ {
							b.Ops = append(b.Ops, RecordOp{Op: "put", Key: tuples[j], Value: rows[j]})
						}
						must2(a.s.RecordsCommit(a.id, &b))
					}
				default:
					for i := 0; i < len(rows); i += 50000 {
						var b TypedBatch
						for _, r := range rows[i:min(len(rows), i+50000)] {
							b.Raw = append(b.Raw, slices.Concat([]byte(`{"op":"put","row":`), r, []byte{'}'}))
						}
						must2(a.s.TypedCommit(a.id, &b))
					}
				}
			})
			a.times = append(a.times, time.Since(t0))
			a.grew = append(a.grew, df236DiskBytes(a.dir)-before)
		}
	}
	t.Logf("== %s: %d generations, %d rows at the end, %d bytes of JSON put; projection %v", name, len(w.gens), len(keys), logical, w.proj)
	t.Logf("%-10s %11s %11s %8s %9s %10s | %8s %8s %8s | %9s %9s %10s", "arm", "disk", "disk-last", "load", "rest-med", "grew-med", "get-p50", "get-p95", "pget-p50", "scan-all", "proj-all", "proj-bytes")
	med := func(d []time.Duration, q float64) time.Duration {
		d = slices.Clone(d)
		slices.Sort(d)
		return d[int(q*float64(len(d)-1))]
	}
	r := rand.New(rand.NewPCG(1, 1))
	pick := make([]int, 2000)
	for i := range pick {
		pick[i] = r.IntN(len(keys))
	}
	type reads struct {
		gets, pgets []time.Duration
		scan, proj  []time.Duration
		bytes       int64
	}
	got := map[string]*reads{}
	for range 3 { // interleaved
		for _, a := range arms {
			x := got[a.name]
			if x == nil {
				x = &reads{}
				got[a.name] = x
			}
			switch a.name {
			case "file":
				t0 := time.Now()
				b := df233Get(t, a.s, "b", fmt.Sprintf("gen/%04d", len(w.gens)-1))
				x.bytes = int64(len(b))
				n := 0
				for l := range bytes.Lines(b) {
					var m map[string]json.RawMessage
					mustOK(t, json.Unmarshal(l, &m))
					n += len(m[w.proj[0]])
				}
				x.proj = append(x.proj, time.Since(t0))
			case "json":
				rd := must2(a.s.RecordsOpen(a.id, 0))
				for _, i := range pick {
					t0 := time.Now()
					v, _, err := rd.Get(keys[i])
					mustOK(t, err)
					var m map[string]any
					mustOK(t, json.Unmarshal(v, &m))
					x.gets = append(x.gets, time.Since(t0))
				}
				x.pgets = x.gets
				for pass := range 2 {
					t0, n := time.Now(), 0
					x.bytes = 0
					for after := ""; ; {
						next, err := rd.Scan(RecordsScan{After: after, Values: true}, func(rec Record) error {
							n++
							x.bytes += int64(len(rec.Value))
							if pass == 0 {
								var m map[string]any
								return json.Unmarshal(rec.Value, &m)
							}
							var m map[string]json.RawMessage
							return json.Unmarshal(rec.Value, &m)
						})
						mustOK(t, err)
						if after = next; next == "" {
							break
						}
					}
					if n != len(keys) {
						t.Fatalf("%s: %d rows", a.name, n)
					}
					if d := time.Since(t0); pass == 0 {
						x.scan = append(x.scan, d)
					} else {
						x.proj = append(x.proj, d)
					}
				}
				rd.Close()
			default:
				with(a, func() {
					rd := must2(a.s.TypedOpen(a.id, 0))
					defer rd.Close()
					for _, i := range pick {
						key := must2(schema.readTuple([]byte(keys[i]), nil))
						t0 := time.Now()
						_, ok, err := rd.Get(key, nil, false)
						x.gets = append(x.gets, time.Since(t0))
						t0 = time.Now()
						_, ok2, err2 := rd.Get(key, w.proj, false)
						x.pgets = append(x.pgets, time.Since(t0))
						if err != nil || err2 != nil || !ok || !ok2 {
							t.Fatal(err, err2, ok)
						}
					}
					for pass := range 2 {
						q := TypedScan{MaxBytes: 1 << 40}
						if pass == 1 {
							q.Fields = w.proj
						}
						t0, n := time.Now(), 0
						x.bytes = 0
						for {
							st := must2(rd.Scan(q, func(*TypedRow) error { n++; return nil }))
							x.bytes += st.RowBytes + st.LargeBytes
							if q.After = st.Next; q.After == "" {
								break
							}
						}
						if n != len(keys) {
							t.Fatalf("%s: %d rows", a.name, n)
						}
						if d := time.Since(t0); pass == 0 {
							x.scan = append(x.scan, d)
						} else {
							x.proj = append(x.proj, d)
						}
					}
				})
			}
		}
	}
	for _, a := range arms {
		disk := df236DiskBytes(a.dir)
		with(a, func() {
			if a.name == "file" {
				for g := range len(w.gens) - 1 {
					mustOK(t, a.s.DeleteObject("b", fmt.Sprintf("gen/%04d", g)))
				}
			} else {
				must2(a.s.RecordsRetain(a.id, 1))
			}
		})
		for range 3 {
			must2(a.s.maintainOnline(t.Context(), b4Opts()))
		}
		mustOK(t, a.s.Close())
		x := got[a.name]
		z := func(d []time.Duration, q float64) string {
			if len(d) == 0 {
				return "-"
			}
			return med(d, q).Round(100 * time.Nanosecond).String()
		}
		t.Logf("%-10s %11d %11d %8s %9s %10d | %8s %8s %8s | %9s %9s %10d", a.name, disk, df236DiskBytes(a.dir), a.times[0].Round(time.Millisecond), med(a.times[1:], .5).Round(10*time.Microsecond),
			df244Med(a.grew[1:]), z(x.gets, .5), z(x.gets, .95), z(x.pgets, .5), med(append([]time.Duration{0}, x.scan...), 1).Round(time.Millisecond), med(x.proj, .5).Round(time.Millisecond), x.bytes)
	}
}

// The random collections of TestDF244Model, schema changes included, by the independent Python codec: every generation's rows decoded, coded
// again and compared with the scan.
func TestDF244External(t *testing.T) {
	n := 0
	df244Model1 = func(t *testing.T, s *Store, id string, export []byte, gens []uint64) {
		dir := t.TempDir()
		args := []string{"-I", "testing-harnesses/deep-frontier/DF244/code/ztr.py", "check", filepath.Join(dir, "x")}
		mustOK(t, os.WriteFile(args[3], export, 0o644))
		for _, g := range gens {
			rd := must2(s.TypedOpen(id, g))
			sel := must2(rd.pick(nil, false))
			var b []byte
			must2(rd.Scan(TypedScan{}, func(r *TypedRow) error { b = append(sel.rowJSON(b, r), '\n'); return nil }))
			rd.Close()
			p := filepath.Join(dir, fmt.Sprint(g))
			mustOK(t, os.WriteFile(p, b, 0o644))
			args = append(args, fmt.Sprintf("%d=%s", g, p))
		}
		out, err := exec.Command("python3", args...).CombinedOutput()
		if err != nil || strings.Count(string(out), "equal to the scan") != len(gens) {
			t.Fatalf("%v %s", err, out)
		}
		n += len(gens)
	}
	defer func() { df244Model1 = nil }()
	TestDF244Model(t)
	t.Logf("%d generations equal to the independent codec", n)
}

// BenchmarkDF244Load is the load of 100k trips, alone, for profiles.
func BenchmarkDF244Load(b *testing.B) {
	t := &testing.T{}
	rows := df244Lines(t, "taxi.jsonl")[:50000]
	schema := df244Schema(b, string(must2(os.ReadFile(filepath.Join(os.Getenv("DF244_IN"), "taxi.schema.json")))))
	var raw []json.RawMessage
	for _, r := range rows {
		raw = append(raw, slices.Concat([]byte(`{"op":"put","row":`), r, []byte{'}'}))
	}
	for b.Loop() {
		s := must2(OpenStore(b.TempDir()))
		must2(s.TypedCommit(must2(s.TypedCreate(schema, "")).ID, &TypedBatch{Raw: raw}))
		s.Close()
	}
}
