package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeDictionaryGroupDirect5426(t *testing.T) {
	root := os.Getenv("ZS_ROOT5422")
	raw, e := os.ReadFile(filepath.Join(root, "studies/5422/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var profiles []struct {
		Name   string
		Bytes  int
		SHA256 string
		Tests  []struct {
			Field     string
			Threshold *int64
			Groups    int
			Rows      int64
			SHA256    string
		}
	}
	if e = json.Unmarshal(raw, &profiles); e != nil {
		t.Fatal(e)
	}
	for _, p := range profiles {
		b, e := os.ReadFile("/tmp/zs-dict5422/" + p.Name)
		if e != nil || len(b) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.SHA256 {
			t.Fatal("producer", p.Name, e)
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir("/tmp/zs-dict5422", "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	r, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	ctx := context.Background()
	for _, p := range profiles {
		for _, q := range p.Tests {
			for _, batch := range []int{128, 1024} {
				for _, budget := range []int64{2 << 20, 8 << 20} {
					if os.Getenv("ZS_RACE5426") != "" && (p.Name != "dict.parquet" || q.Field != "project" || batch != 128 || budget != 2<<20) {
						continue
					}
					for _, enabled := range []bool{os.Getenv("ZS_CANDIDATE5426") != ""} {
						rel, e := s.RelationOpen(RelFrom{Kind: "tree", ID: r.Tree, Generation: r.Gen, Path: p.Name})
						if e != nil {
							t.Fatal(e)
						}
						opt := RelScanOptions{Columns: []string{q.Field, "v"}, Batch: batch, Workers: 1, Facts: "none"}
						if q.Threshold != nil {
							x := RelOf("ge", RelName("v"), RelLit(fmt.Sprint(*q.Threshold)))
							opt.Where = &x
						}
						scan, e := rel.Scan(opt)
						if e != nil {
							t.Fatal(e)
						}
						fi, vi := -1, -1
						for i, f := range scan.Fields() {
							if f.Name == q.Field {
								fi = i
							}
							if f.Name == "v" {
								vi = i
							}
						}
						if fi < 0 || vi < 0 {
							t.Fatal("scan columns")
						}
						m, e := bagMemory(ctx, budget, t.TempDir(), 1<<30)
						if e != nil {
							t.Fatal(e)
						}

						exec := &sqlExec{s: s, ctx: ctx, m: m}
						flow := &sqlFlow{rel: scan, st: &BagStats{Op: "scan"}}
						in := exec.toBag(flow)
						g, e := bagGroupBy(m, in, []int{fi}, []bagAggSpec{{op: "count", field: -1, name: "rows"}, {op: "count", field: vi, name: "n"}, {op: "sum", field: vi, name: "total"}}, true)
						if e != nil {
							t.Fatal(e)
						}
						got := grouping5422{m: map[key5422]*agg5422{}}
						start := time.Now()
						for {
							b, e := g.next()
							if e != nil {
								t.Fatal("native group", p.Name, q.Field, budget, enabled, e)
							}
							if b == nil {
								break
							}
							for i := range b.rows() {
								j := b.at(i)
								k := key5422{}
								if v := b.cols[0].get(g.fs[0].class, j); v.State == TypedPresent {
									k = key5422{true, string(v.B)}
								}
								a := &agg5422{}
								v := b.cols[1].get(g.fs[1].class, j)
								a.rows = v.Int()
								v = b.cols[2].get(g.fs[2].class, j)
								a.n = v.Int()
								v = b.cols[3].get(g.fs[3].class, j)
								if v.State == TypedPresent {
									a.sum = v.Int()
								}
								if _, exists := got.m[k]; exists {
									t.Fatal("duplicate native group")
								}
								got.m[k] = a
							}
						}
						elapsed := time.Since(start)
						g.close()
						rel.Close()
						dg, n := got.digest()
						if dg != q.SHA256 || n != q.Rows || len(got.m) != q.Groups {
							t.Fatal("native grouped exact", p.Name, q.Field, batch, budget, enabled, dg, q.SHA256, n, q.Rows, len(got.m), q.Groups)
						}
						t.Logf("file%s field%s filtered%t batch%d budget%d enabled%t rows%d groups%d keyHits%d keyMisses%d physical%d written%d read%d peak%d elapsedNs%d", p.Name, q.Field, q.Threshold != nil, batch, budget, enabled, n, len(got.m), m.memoHits5426, m.memoMisses5426, m.end, m.written, m.read, m.peak, elapsed.Nanoseconds())
						m.close()
						if m.used != 0 {
							t.Fatal("accounted memory after close", m.used)
						}
					}
				}
			}
		}
	}
}
