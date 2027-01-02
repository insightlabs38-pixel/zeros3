package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

type source5552 struct{ a, b int64 }
type state5552 struct{ n, sum, lo, hi int64 }

func TestNativeLargeGroupSpill5552(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_ROAD5552"))
	if e != nil {
		t.Fatal(e)
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	count := 0
	var src []source5552
	for sc.Scan() {
		raw := sc.Bytes()
		if len(raw) == 0 || raw[0] == '#' {
			continue
		}
		if count%12 == 0 {
			v := bytes.Fields(raw)
			if len(v) != 2 {
				t.Fatal("source")
			}
			a, e := strconv.ParseInt(string(v[0]), 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			b, e := strconv.ParseInt(string(v[1]), 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			src = append(src, source5552{a, b})
		}
		count++
	}
	z.Close()
	f.Close()
	if sc.Err() != nil || count != 3083796 || len(src) != 256983 {
		t.Fatal("source counts", count, len(src), sc.Err())
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := &TypedSchema{}
	if e = schema.UnmarshalJSON([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"a","type":"int64"},{"name":"b","type":"int64"},{"name":"bucket","type":"int64"}],"key":["id"]}`)); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(schema, "actual full road incidence sample")
	if e != nil {
		t.Fatal(e)
	}
	for at := 0; at < len(src); at += 8192 {
		b := &TypedBatch{}
		for i := at; i < min(at+8192, len(src)); i++ {
			x := src[i]
			b.Raw = append(b.Raw, []byte(fmt.Sprintf(`{"op":"put","row":{"id":%d,"a":%d,"b":%d,"bucket":%d}}`, i, x.a, x.b, x.b/4096)))
		}
		q, e := s.TypedCommit(r.ID, b)
		if e != nil {
			t.Fatal(e)
		}
		r = q.Root
	}
	for _, field := range []string{"a", "b", "bucket"} {
		expected := map[int64]*state5552{}
		for _, x := range src {
			k := x.a
			if field == "b" {
				k = x.b
			} else if field == "bucket" {
				k = x.b / 4096
			}
			p := expected[k]
			if p == nil {
				p = &state5552{lo: x.a, hi: x.a}
				expected[k] = p
			}
			p.n++
			p.sum += x.b
			p.lo = min(p.lo, x.a)
			p.hi = max(p.hi, x.a)
		}
		for _, budget := range []int64{1 << 20, 4 << 20, 16 << 20} {
			req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 256 << 20, SQL: "select " + field + ",count(*),sum(b),min(a),max(a) from x group by " + field, From: map[string]SQLFrom{"x": {Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}}}
			qpObs5550Mu.Lock()
			qpObs5550 = nil
			qpObs5550Read = nil
			qpObs5550Mu.Unlock()
			seen := map[int64]bool{}
			at := time.Now()
			end, e := s.SQL(context.Background(), &req, func(*SQLHead) error { return nil }, func(raw []byte) error {
				var row []json.RawMessage
				if e := json.Unmarshal(raw, &row); e != nil {
					return e
				}
				var k int64
				if e := json.Unmarshal(row[0], &k); e != nil {
					return e
				}
				v := expected[k]
				if v == nil || seen[k] {
					return fmt.Errorf("key")
				}
				seen[k] = true
				want := []byte(fmt.Sprintf("[%d,%d,%q,%d,%d]", k, v.n, fmt.Sprint(v.sum), v.lo, v.hi))
				if !bytes.Equal(want, raw) {
					return fmt.Errorf("answer %s != %s", raw, want)
				}
				return nil
			})
			wall := time.Since(at).Nanoseconds()
			if e != nil || len(seen) != len(expected) || end.Rows != int64(len(expected)) {
				t.Fatal(field, budget, e, len(seen), len(expected))
			}
			var stats sqlStats
			if e = json.Unmarshal(end.Stats, &stats); e != nil {
				t.Fatal(e)
			}
			qpObs5550Mu.Lock()
			obs := slices.Clone(qpObs5550)
			reads := slices.Clone(qpObs5550Read)
			qpObs5550Mu.Unlock()
			var top, largest, readNS int64
			for _, v := range reads {
				readNS += v
			}
			for _, o := range obs {
				if o.Level == 0 {
					top += o.NS
					largest = max(largest, o.NS)
				}
				t.Logf("partition field%s budget%d level%d part%d rows%d bytes%d pages%d written%d ns%d", field, budget, o.Level, o.Part, o.Rows, o.Bytes, o.Pages, o.Written, o.NS)
			}
			t.Logf("query field%s budget%d groups%d totalNs%d readNs%d topMergeNs%d largestTopNs%d peak%d spilled%d parts%d", field, budget, len(seen), wall, readNS, top, largest, stats.Peak, stats.Spilled, len(obs))
		}
	}
}
