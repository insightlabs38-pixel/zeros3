package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"testing"
	"time"
)

type event5550 struct {
	ID, Filename, Project string
	V, T                  int64
}
type summary5550 struct {
	n        int64
	sum      big.Int
	lo, hi   int64
	distinct map[int64]bool
}

func TestNativeSpillGroup5550(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5550"))
	if e != nil {
		t.Fatal(e)
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	var src []event5550
	for sc.Scan() {
		var x event5550
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		src = append(src, x)
	}
	z.Close()
	f.Close()
	if sc.Err() != nil || len(src) != 21559 {
		t.Fatal("source", len(src))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := &TypedSchema{}
	if e = schema.UnmarshalJSON([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"file","type":"text"},{"name":"sha","type":"text"},{"name":"project","type":"text"},{"name":"v","type":"int64"},{"name":"t","type":"int64"}],"key":["id"]}`)); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(schema, "actual PyPI")
	if e != nil {
		t.Fatal(e)
	}
	for at := 0; at < len(src); at += 256 {
		b := &TypedBatch{}
		for i := at; i < min(at+256, len(src)); i++ {
			x := src[i]
			m := map[string]any{"id": i, "file": x.Filename, "sha": x.ID, "project": x.Project, "v": x.V, "t": x.T}
			raw, e := json.Marshal(map[string]any{"op": "put", "row": m})
			if e != nil {
				t.Fatal(e)
			}
			b.Raw = append(b.Raw, raw)
		}
		res, e := s.TypedCommit(r.ID, b)
		if e != nil {
			t.Fatal(e)
		}
		r = res.Root
	}
	for _, field := range []string{"file", "sha", "project"} {
		expected := map[string]*summary5550{}
		for _, x := range src {
			k := x.Filename
			if field == "sha" {
				k = x.ID
			} else if field == "project" {
				k = x.Project
			}
			a := expected[k]
			if a == nil {
				a = &summary5550{lo: x.T, hi: x.T, distinct: map[int64]bool{}}
				expected[k] = a
			}
			a.n++
			a.sum.Add(&a.sum, big.NewInt(x.V))
			a.lo = min(a.lo, x.T)
			a.hi = max(a.hi, x.T)
			a.distinct[x.V] = true
		}
		for _, budget := range []int64{1 << 20, 4 << 20, 16 << 20} {
			distinct := field == "project"
			extra := ""
			if distinct {
				extra = ",count(distinct v)"
			}
			req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 128 << 20, SQL: "select " + field + ",count(*),sum(v),min(t),max(t)" + extra + " from x group by " + field, From: map[string]SQLFrom{"x": {Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}}}
			qpObs5550Mu.Lock()
			qpObs5550 = nil
			qpObs5550Read = nil
			qpObs5550Mu.Unlock()
			got := map[string]bool{}
			at := time.Now()
			end, e := s.SQL(context.Background(), &req, func(*SQLHead) error { return nil }, func(raw []byte) error {
				var v []json.RawMessage
				if e := json.Unmarshal(raw, &v); e != nil {
					return e
				}
				var k string
				if e := json.Unmarshal(v[0], &k); e != nil {
					return e
				}
				a := expected[k]
				if a == nil || got[k] {
					return fmt.Errorf("group key")
				}
				got[k] = true
				want := []any{k, a.n, a.sum.String(), a.lo, a.hi}
				if distinct {
					want = append(want, len(a.distinct))
				}
				b, e := json.Marshal(want)
				if e != nil || !bytes.Equal(b, raw) {
					return fmt.Errorf("group answer %s != %s", raw, b)
				}
				return nil
			})
			total := time.Since(at).Nanoseconds()
			if e != nil || len(got) != len(expected) || end.Rows != int64(len(expected)) {
				t.Fatal("query", field, budget, e, len(got), len(expected))
			}
			var stats sqlStats
			if e = json.Unmarshal(end.Stats, &stats); e != nil {
				t.Fatal(e)
			}
			qpObs5550Mu.Lock()
			obs := slices.Clone(qpObs5550)
			reads := slices.Clone(qpObs5550Read)
			qpObs5550Mu.Unlock()
			var sum, maxPart, readNS int64
			for _, x := range reads {
				readNS += x
			}
			for _, o := range obs {
				if o.Level == 0 {
					sum += o.NS
					maxPart = max(maxPart, o.NS)
				}
				t.Logf("partition field%s budget%d level%d part%d rows%d bytes%d pages%d written%d ns%d", field, budget, o.Level, o.Part, o.Rows, o.Bytes, o.Pages, o.Written, o.NS)
			}
			t.Logf("query field%s budget%d groups%d totalNs%d readNs%d topMergeNs%d largestTopNs%d peak%d spilled%d parts%d", field, budget, len(got), total, readNS, sum, maxPart, stats.Peak, stats.Spilled, len(obs))
		}
	}
}
