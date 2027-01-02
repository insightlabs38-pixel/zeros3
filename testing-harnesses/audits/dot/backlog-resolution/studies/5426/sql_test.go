package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

var memoHits5426, memoMisses5426 atomic.Int64

func TestNativeDictionaryTableSQL5426(t *testing.T) {
	root := os.Getenv("ZS_ROOT5422")
	raw, e := os.ReadFile(filepath.Join(root, "studies/5426/out/manifest.json"))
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
		b, e := os.ReadFile("/tmp/zs-dict5426-table/" + p.Name)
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
	if _, e = w.SyncDir("/tmp/zs-dict5426-table", "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	r, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	ctx := context.Background()
	for _, p := range profiles {
		if os.Getenv("ZS_RACE5426") != "" && p.Name != "dict.parquet" {
			continue
		}
		schema := json.RawMessage(`{"type":"struct","schema-id":0,"fields":[{"id":1,"name":"project","required":false,"type":"string"},{"id":2,"name":"filename","required":false,"type":"string"},{"id":3,"name":"v","required":false,"type":"long"}]}`)
		table, e := s.TableChange(ctx, TableChange{Create: true, Schema: schema, Add: []TableAdd{{From: ComposeSource{Tree: r.Tree, Generation: r.Gen, Path: p.Name}}}})
		if e != nil {
			t.Fatal("native table create", p.Name, e)
		}
		for _, q := range p.Tests {
			if os.Getenv("ZS_RACE5426") != "" && (q.Field != "project" || q.Threshold != nil) {
				continue
			}
			sql := fmt.Sprintf("select %s,count(*),count(v),sum(v) from t", q.Field)
			if q.Threshold != nil {
				sql += fmt.Sprintf(" where v >= %d", *q.Threshold)
			}
			sql += " group by " + q.Field + " order by " + q.Field
			for _, budget := range []int64{4 << 20, 8 << 20} {
				if os.Getenv("ZS_RACE5426") != "" && budget != 4<<20 {
					continue
				}
				got := grouping5422{m: map[key5422]*agg5422{}}
				beforeH, beforeM := memoHits5426.Load(), memoMisses5426.Load()
				start := time.Now()
				end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: sql, From: map[string]SQLFrom{"t": {Table: table.Table}}, Memory: budget}, func(*SQLHead) error { return nil }, func(b []byte) error {
					var a []any
					d := json.NewDecoder(bytes.NewReader(b))
					d.UseNumber()
					if e := d.Decode(&a); e != nil {
						return e
					}
					if len(a) != 4 {
						return fmt.Errorf("row arity")
					}
					k := key5422{}
					if a[0] != nil {
						v, ok := a[0].(string)
						if !ok {
							return fmt.Errorf("key type")
						}
						k = key5422{true, v}
					}
					g := &agg5422{}
					vals := []*int64{&g.rows, &g.n, &g.sum}
					for i, p := range vals {
						if a[i+1] == nil {
							if i != 2 {
								return fmt.Errorf("null count")
							}
							continue
						}
						v, ok := new(big.Rat).SetString(fmt.Sprint(a[i+1]))
						if !ok || !v.IsInt() || !v.Num().IsInt64() {
							return fmt.Errorf("numeric type")
						}
						*p = v.Num().Int64()
					}
					if _, ok := got.m[k]; ok {
						return fmt.Errorf("duplicate group")
					}
					got.m[k] = g
					return nil
				})
				elapsed := time.Since(start)
				if e != nil {
					t.Fatal("actual SQL", p.Name, q.Field, budget, e)
				}
				dg, n := got.digest()
				if dg != q.SHA256 || n != q.Rows || len(got.m) != q.Groups || end.Rows != int64(q.Groups) {
					t.Fatal("actual SQL exact", p.Name, q.Field, budget, dg, q.SHA256, n, q.Rows)
				}
				t.Logf("public table%s field%s filtered%t budget%d rows%d groups%d hits%d misses%d elapsedNs%d", p.Name, q.Field, q.Threshold != nil, budget, n, len(got.m), memoHits5426.Load()-beforeH, memoMisses5426.Load()-beforeM, elapsed.Nanoseconds())
			}
		}
		// DISTINCT remains stock (no memo), independent deterministic SQL result.
		distinctDigest := sha256.New()
		distinctRows := 0
		_, e = s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select project,count(distinct v) from t group by project order by project", From: map[string]SQLFrom{"t": {Table: table.Table}}}, func(*SQLHead) error { return nil }, func(b []byte) error {
			if !json.Valid(b) {
				return fmt.Errorf("distinct result")
			}
			distinctDigest.Write([]byte(fmt.Sprintf("%d:", len(b))))
			distinctDigest.Write(b)
			distinctRows++
			return nil
		})
		if e != nil {
			t.Fatal("distinct control", e)
		}
		t.Logf("distinct table%s rows%d digest%x", p.Name, distinctRows, distinctDigest.Sum(nil))
	}
}
