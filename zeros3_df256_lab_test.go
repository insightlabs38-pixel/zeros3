//go:build df256lab

package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF256_DATA has taxi/ and tpch/ (code/gen.py). go test -tags df256lab -run TestDF256Lab -v
func df256LabTree(t *testing.T) (*Store, string) {
	// DF256_STORE has them as a tree: zeros3 tree import -store DIR DATA
	s, err := OpenStore(os.Getenv("DF256_STORE"))
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	return s, os.Getenv("DF256_TREE")
}

type df256Way struct {
	name string
	run  func() (rows, sum int64)
}

func df256Drain(t *testing.T, rel *Relation, o RelScanOptions) (rows, sum int64) {
	op, err := rel.Scan(o)
	mustOK(t, err)
	defer op.Close()
	for {
		b, err := op.Next(context.Background())
		mustOK(t, err)
		if b == nil {
			return rows, sum
		}
		rows += int64(b.Rows())
		for i, f := range op.Fields() {
			c := &b.Cols[i]
			if relForm(f.Type) == 'i' {
				for _, r := range b.Places() {
					if c.At(r) {
						sum += c.I[r]
					}
				}
			}
		}
	}
}

// what is measured: wall time, allocation, and the peak of the heap, sampled.
func df256Time(t *testing.T, n int, ways []df256Way) {
	type m struct {
		d     []time.Duration
		alloc uint64
		peak  uint64
		rows  int64
		sum   int64
	}
	out := make([]m, len(ways))
	for range n {
		for i, w := range ways {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			out[i].rows, out[i].sum = w.run()
			out[i].d = append(out[i].d, time.Since(at))
			runtime.ReadMemStats(&b)
			out[i].alloc = b.TotalAlloc - a.TotalAlloc
		}
	}
	for i, w := range ways { // apart: sampling stops the world
		runtime.GC()
		var a runtime.MemStats
		runtime.ReadMemStats(&a)
		old := debug.SetGCPercent(10)
		stop, done := make(chan bool), make(chan uint64)
		go func() {
			var x runtime.MemStats
			top := uint64(0)
			for {
				select {
				case <-stop:
					done <- top
					return
				case <-time.After(500 * time.Microsecond):
					runtime.ReadMemStats(&x)
					top = max(top, x.HeapAlloc)
				}
			}
		}()
		w.run()
		close(stop)
		out[i].peak = max(<-done, a.HeapAlloc) - a.HeapAlloc
		debug.SetGCPercent(old)
	}
	for i, w := range ways {
		slices.Sort(out[i].d)
		med := out[i].d[len(out[i].d)/2]
		fmt.Printf("  %-34s %9.2f ms  (%.2f-%.2f)  %7.1f M rows/s  alloc %8.2f MB  peak %7.2f MB  rows %d sum %d\n", w.name, float64(med.Microseconds())/1e3, float64(out[i].d[0].Microseconds())/1e3,
			float64(out[i].d[len(out[i].d)-1].Microseconds())/1e3, float64(out[i].rows)/med.Seconds()/1e6, float64(out[i].alloc)/1e6, float64(out[i].peak)/1e6, out[i].rows, out[i].sum)
	}
}

func TestDF256Lab(t *testing.T) {
	s, id := df256LabTree(t)
	open := func(p string) *Relation {
		r, err := s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: p})
		mustOK(t, err)
		t.Cleanup(func() { r.Close() })
		return r
	}
	taxi, line := open("taxi/yellow_tripdata_2024-01.parquet"), open("tpch/lineitem.parquet")
	where := func(x string) *RelExpr { e, err := RelOfText(x); mustOK(t, err); return &e }
	part := os.Getenv("DF256_PART")
	if x := os.Getenv("DF256_WAY"); x != "" {
		relGroupRows = map[string]int64{"pages": 0, "groups": 1 << 40}[x]
	}
	show := func(name string, n int, ways []df256Way) {
		if part == "" || strings.Contains(name, part) {
			fmt.Println(name)
			df256Time(t, n, ways)
		}
	}
	scan := func(name string, r *Relation, o RelScanOptions) df256Way {
		return df256Way{name, func() (int64, int64) { return df256Drain(t, r, o) }}
	}
	some := []string{"tpep_pickup_datetime", "PULocationID", "DOLocationID", "trip_distance", "fare_amount", "store_and_fwd_flag"}
	var all []string
	for _, f := range taxi.Fields() {
		all = append(all, f.Name)
	}
	var ways []df256Way
	for _, b := range []int{1, 16, 128, 1024, 1024, 8192, 65536} {
		ways = append(ways, scan(fmt.Sprintf("batches of %d", b), taxi, RelScanOptions{Columns: some, Batch: b}))
	}
	// The other architecture: whole column chunks (pqDecodeFlat, as selections and deletes read them).
	flat := func(r *Relation, cols []string) func() (int64, int64) {
		return func() (rows, sum int64) {
			f, err := r.tree.Open(r.files[0].path)
			mustOK(t, err)
			file, err := repPQOpen(f, f.Info.Size, repStructuredParquetLimits())
			mustOK(t, err)
			for g := range file.RowGroups {
				var keep []*pqFlat
				for i := range file.RowGroups[g].Chunks {
					c := &file.RowGroups[g].Chunks[i]
					if slices.Contains(cols, file.Columns[c.Col].Path[0]) {
						x, err := pqDecodeFlat(f, file, c)
						mustOK(t, err)
						keep = append(keep, x)
					}
				}
				rows += int64(keep[0].rows)
			}
			return rows, 0
		}
	}
	ways = append(ways, df256Way{"whole chunks (pqDecodeFlat)", flat(taxi, some)})
	show("batch: 6 columns of 2.96M trips", 3, ways)
	show("columns: trips", 3, []df256Way{scan("1 column", taxi, RelScanOptions{Columns: some[:1]}), scan("6", taxi, RelScanOptions{Columns: some}), scan("19", taxi, RelScanOptions{Columns: all}),
		scan("19, 2 workers", taxi, RelScanOptions{Columns: all, Workers: 2}), scan("19, 4 workers", taxi, RelScanOptions{Columns: all, Workers: 4})})
	lines := []string{"l_orderkey", "l_partkey", "l_quantity", "l_extendedprice", "l_discount", "l_shipdate", "l_shipmode", "l_comment"}
	show("lineitem: 8 columns of 1.2M rows", 3, []df256Way{scan("1 worker", line, RelScanOptions{Columns: lines}), scan("2 workers", line, RelScanOptions{Columns: lines, Workers: 2}), scan("4 workers", line, RelScanOptions{Columns: lines, Workers: 4}),
		{"whole chunks (pqDecodeFlat)", flat(line, lines)}})
	ways = nil
	for _, w := range []string{"trip_distance > 100000", "trip_distance > 50", "trip_distance > 10", "trip_distance > 2", "trip_distance >= 0"} {
		ways = append(ways, scan(w, taxi, RelScanOptions{Columns: all, Where: where(w)}))
		ways = append(ways, df256Way{w + ", all read first", func() (int64, int64) {
			op, err := taxi.Scan(RelScanOptions{Columns: all})
			mustOK(t, err)
			op, err = RelWhere(op, *where(w))
			mustOK(t, err)
			defer op.Close()
			rows := int64(0)
			for {
				b, err := op.Next(context.Background())
				mustOK(t, err)
				if b == nil {
					return rows, 0
				}
				rows += int64(b.Rows())
			}
		}})
	}
	show("selectivity: 19 columns", 3, ways)
	ways = nil
	for _, f := range []string{"none", "make", "", "statistics"} {
		ways = append(ways, scan("orders 300000 to 310000, facts "+map[string]string{"": "known"}[f]+f, line, RelScanOptions{Columns: lines, Where: where("l_orderkey between 300000 and 310000"), Facts: f}))
	}
	ways = append(ways, scan("one shipmode, comments: late", line, RelScanOptions{Columns: []string{"l_comment"}, Where: where("l_shipmode = 'MAIL' and l_quantity = 1")}))
	show("facts: row groups left out", 5, ways)
	q6 := "l_shipdate >= '1994-01-01' and l_shipdate < '1995-01-01' and l_discount between 0.05 and 0.07 and l_quantity < 24"
	q6run := func(w int) func() (int64, int64) {
		return func() (rows, sum int64) {
			op, err := line.Scan(RelScanOptions{Columns: []string{"l_extendedprice", "l_discount"}, Where: where(q6), Workers: w, project: []RelOut{{Name: "r", Expr: RelOf("mul", RelName("l_extendedprice"), RelName("l_discount"))}}})
			mustOK(t, err)
			defer op.Close()
			for {
				b, err := op.Next(context.Background())
				mustOK(t, err)
				if b == nil {
					return rows, sum
				}
				for _, r := range b.Places() {
					rows++
					sum += int64(b.Cols[0].num(relForm(op.Fields()[0].Type), r).lo)
				}
			}
		}
	}
	show("q6: revenue", 5, []df256Way{{"1 worker", q6run(1)}, {"again", q6run(1)}, {"4 workers", q6run(4)}})
	// The first rows, and an early end.
	if part == "" || strings.Contains("first batch", part) {
		for _, w := range []int{1, 4} {
			var first []time.Duration
			for range 60 {
				at := time.Now()
				op, err := taxi.Scan(RelScanOptions{Columns: all, Workers: w})
				mustOK(t, err)
				_, err = op.Next(context.Background())
				mustOK(t, err)
				first = append(first, time.Since(at))
				op.Close()
			}
			slices.Sort(first)
			fmt.Println("first batch of 19 columns, workers", w, "p50", first[30], "p95", first[57])
		}
	}
}

// Typed records: batches beside the queries of section 16zz9 and a row at a time, on a collection in DF256_STORE made by code/real.py (DF256_RECORDS).
func TestDF256LabRecords(t *testing.T) {
	s, err := OpenStore(os.Getenv("DF256_STORE"))
	mustOK(t, err)
	defer s.Close()
	id := os.Getenv("DF256_RECORDS")
	rel := must2(s.RelationOpen(RelFrom{Kind: "records", ID: id}))
	defer rel.Close()
	cols := []string{"n", "v", "t", "d", "m", "f", "p"}
	for _, c := range []struct{ name, query, text string }{
		{"all rows, 7 fields", "", ""},
		{"m > 30 (a quarter)", `{"field":"m","op":"gt","value":"30.00"}`, "m > 30"},
		{"d > 20 (few)", `{"field":"d","op":"gt","value":20}`, "d > 20"},
		{"a range of keys", `{"and":[{"field":"n","op":"ge","value":20000},{"field":"n","op":"lt","value":21000}]}`, "n >= 20000 and n < 21000"},
	} {
		o := RelScanOptions{Columns: cols}
		var q QueryExpr
		if c.query != "" {
			o.Where = ptr(must2(RelOfText(c.text)))
			mustOK(t, exactJSON([]byte(c.query), &q))
		}
		query := func() (rows, sum int64) {
			x := &RecordsQuery{Version: tqVersion, From: RecordsAt{ID: id}, Select: cols, Index: "none"}
			if c.query != "" {
				x.Where = &q
			}
			_, err := s.RecordsQuery(context.Background(), x, func(_ *QueryResult, r *QueryRow) (bool, error) { rows++; sum += r.vals[0].Int(); return false, nil })
			mustOK(t, err)
			return rows, sum
		}
		scan := func(batch int) func() (int64, int64) {
			return func() (rows, sum int64) {
				y := o
				y.Batch = batch
				op := must2(rel.Scan(y))
				defer op.Close()
				for {
					b, err := op.Next(context.Background())
					mustOK(t, err)
					if b == nil {
						return rows, sum
					}
					for _, r := range b.Places() {
						rows++
						sum += b.Cols[0].I[r]
					}
				}
			}
		}
		fmt.Println(c.name)
		df256Time(t, 9, []df256Way{{"scan", scan(0)}, {"scan again", scan(0)}, {"scan, batches of 1", scan(1)}, {"RecordsQuery (16zz9)", query}})
	}
}
