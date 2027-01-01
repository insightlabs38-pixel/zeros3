package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type aggregate5116 struct {
	Rows, Present, Null, Missing int64
	Min, Max                     uint64
}

func (a *aggregate5116) add(b aggregate5116) {
	if b.Present > 0 {
		if a.Present == 0 || b.Min < a.Min {
			a.Min = b.Min
		}
		if a.Present == 0 || b.Max > a.Max {
			a.Max = b.Max
		}
	}
	a.Rows += b.Rows
	a.Present += b.Present
	a.Null += b.Null
	a.Missing += b.Missing
}
func (a *aggregate5116) value(v TypedValue) {
	b := aggregate5116{Rows: 1}
	switch v.State {
	case TypedPresent:
		b.Present = 1
		b.Min = v.Uint()
		b.Max = b.Min
	case TypedNull:
		b.Null = 1
	case TypedMissing:
		b.Missing = 1
	default:
		panic("unexpected numeric field state")
	}
	a.add(b)
}

func TestTypedNativeRangeSummary5116(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "metric", Type: TypedType{Kind: TypedUint64}, Since: 1, Nullable: true, Optional: true}, {ID: 4, Name: "source", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "actual immutable min max")
	must(e)
	key := func(fam, id int) []TypedValue { return []TypedValue{TypedUint(uint64(fam)), TypedUint(uint64(id))} }
	var counts [2]int
	var metrics [2][]uint64
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5116"), path))
		must(e)
		z, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(z)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		b := TypedBatch{Expect: head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for sc.Scan() {
			raw := bytes.Clone(sc.Bytes())
			var event struct {
				V     uint64 `json:"v"`
				Value string `json:"value"`
			}
			must(json.Unmarshal(raw, &event))
			if fam == 0 {
				must(json.Unmarshal([]byte(event.Value), &event))
			}
			i := counts[fam]
			metrics[fam] = append(metrics[fam], event.V)
			set := []TypedCell{{ID: 4, TypedValue: TypedBytes(raw)}}
			switch {
			case i%17 == 0:
			case i%13 == 0:
				set = append(set, TypedCell{ID: 3, TypedValue: TypedValue{State: TypedNull}})
			default:
				set = append(set, TypedCell{ID: 3, TypedValue: TypedUint(event.V)})
			}
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(fam, i), Set: set})
			counts[fam]++
			if len(b.Ops) == 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(z.Close())
		must(f.Close())
		flush()
	}
	if counts != [2]int{16000, 21559} {
		t.Fatal(counts)
	}
	original := head
	ctx := context.Background()
	for phase := 0; phase < 5; phase++ {
		name := "metric"
		if phase == 4 {
			name = "bytes"
		}
		if phase >= 1 && phase <= 3 {
			b := TypedBatch{Expect: head.Gen}
			n := 20
			if phase == 3 {
				n = 2048
			}
			for i := 0; i < n; i++ {
				fam := i % 2
				id := (i*773 + 23) % counts[fam]
				v := metrics[fam][(id+13)%counts[fam]]
				if phase == 2 && i%3 == 0 {
					b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: key(fam, id)})
					continue
				}
				b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(fam, id), Set: []TypedCell{{ID: 3, TypedValue: TypedUint(v)}, {ID: 4, TypedValue: TypedBytes([]byte("actual-value-derived update"))}}})
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
		}
		if phase == 4 {
			r, e := s.TypedCommit(head.ID, &TypedBatch{Expect: head.Gen, Evolve: []TypedChange{{Op: "rename", Name: "metric", To: "bytes"}}})
			must(e)
			head = r.Root
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		rng := rand.New(rand.NewSource(5116))
		qs := []TypedScan{{}, {Prefix: []TypedValue{TypedUint(0)}}, {Prefix: []TypedValue{TypedUint(1)}}}
		for i := 0; i < 40; i++ {
			fam := i % 2
			a := rng.Intn(counts[fam])
			b := min(counts[fam], a+1+rng.Intn(2048))
			qs = append(qs, TypedScan{From: key(fam, a), To: key(fam, b)})
		}
		for i := 0; i < 5; i++ {
			qs = append(qs, TypedScan{From: key(0, 14000+i*200), To: key(1, i*300)})
		}
		var expected []aggregate5116
		var a, b runtime.MemStats
		var logical int64
		runtime.GC()
		runtime.ReadMemStats(&a)
		st := time.Now()
		for _, q := range qs {
			q.Fields = []string{name}
			q.Limit = recScanMax
			q.MaxBytes = 1 << 30
			var x aggregate5116
			v, e := rd.Scan(q, func(row *TypedRow) error { x.value(row.Values[0]); return nil })
			must(e)
			if v.Next != "" {
				t.Fatal("scan incomplete")
			}
			logical += v.RowBytes + v.LargeBytes
			expected = append(expected, x)
		}
		runtime.ReadMemStats(&b)
		t.Logf("phase=%d stock queries=%d read=%d alloc=%d elapsed=%s", phase, len(qs), logical, b.TotalAlloc-a.TotalAlloc, time.Since(st))
		for cycle := 0; cycle < 2; cycle++ {
			var nodes, hits, decoded int64
			runtime.GC()
			runtime.ReadMemStats(&a)
			st = time.Now()
			for i, q := range qs {
				x, e := rd.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: name, From: q.From, To: q.To, Prefix: q.Prefix})
				must(e)
				got := aggregate5116{Rows: x.Rows, Present: x.Present, Null: x.Null, Missing: x.Missing, Min: x.Min.Uint(), Max: x.Max.Uint()}
				if got != expected[i] {
					t.Fatal(phase, cycle, i, got, expected[i])
				}
				nodes += x.NodesRead
				hits += x.MemoHits
				decoded += x.RowsDecoded
			}
			runtime.ReadMemStats(&b)
			t.Logf("phase=%d cycle=%d nodes=%d hits=%d decoded=%d alloc=%d elapsed=%s exact=true", phase, cycle, nodes, hits, decoded, b.TotalAlloc-a.TotalAlloc, time.Since(st))
		}
		must(rd.Close())
	}
	old, e := s.TypedOpen(original.ID, original.Gen)
	must(e)
	defer old.Close()
	expect := aggregate5116{}
	_, e = old.Scan(TypedScan{Fields: []string{"metric"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(r *TypedRow) error { expect.value(r.Values[0]); return nil })
	must(e)
	verify := func() {
		a, e := old.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: "metric"})
		must(e)
		got := aggregate5116{Rows: a.Rows, Present: a.Present, Null: a.Null, Missing: a.Missing, Min: a.Min.Uint(), Max: a.Max.Uint()}
		if got != expect {
			t.Error("old root summary", got, expect)
		}
	}
	verify()
	// Force cache rotations with unrelated keys. The exact old retained cut
	// must recompute, not return a stale result or be rejected.
	for i := 0; i < 2*typedSummaryMemoEntries+50; i++ {
		var sum [32]byte
		binary.LittleEndian.PutUint64(sum[:], uint64(i))
		s.vols.typedSummaries.put(typedSummaryKey{id: "isolated-test-key", ref: volRef{sum: sum, n: 1}, field: 3}, TypedRangeSummary{})
	}
	verify()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Go(verify)
	}
	wg.Wait()
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = old.SummarizeRange(c, TypedRangeSummaryRequest{Field: "metric"}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}

func TestTypedSummaryScalarControls5116(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "d", Type: TypedType{Kind: TypedDecimal, Precision: 18, Scale: 4}, Since: 1, Nullable: true, Optional: true}, {ID: 3, Name: "f", Type: TypedType{Kind: TypedFloat64}, Since: 1, Nullable: true, Optional: true}, {ID: 4, Name: "text", Type: TypedType{Kind: TypedText}, Since: 1, Nullable: true, Optional: true}}}
	r, e := s.TypedCreate(schema, "exact scalar summary controls")
	must(e)
	var ops []TypedOp
	for i, v := range []float64{math.Inf(-1), math.Copysign(0, -1), 0, math.Inf(1), math.NaN(), 7, 8} {
		x := TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}}
		if i < 5 {
			x.Set = []TypedCell{{ID: 2, TypedValue: TypedInt(int64(i-2) * 991)}, {ID: 3, TypedValue: TypedFloat(v)}, {ID: 4, TypedValue: TypedBytes([]byte(strings.Repeat(string(rune('a'+i)), 8192)))}}
		} else if i == 5 {
			x.Set = []TypedCell{{ID: 2, TypedValue: TypedValue{State: TypedNull}}, {ID: 3, TypedValue: TypedValue{State: TypedNull}}, {ID: 4, TypedValue: TypedValue{State: TypedNull}}}
		}
		ops = append(ops, x)
	}
	rr, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	must(e)
	rd, e := s.TypedOpen(r.ID, rr.Root.Gen)
	must(e)
	defer rd.Close()
	ctx := context.Background()
	for _, name := range []string{"d", "f", "text"} {
		f, _ := rd.Schema().Field(name)
		for cycle := 0; cycle < 2; cycle++ {
			a, e := rd.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: name})
			must(e)
			q := RecordsQuery{Version: tqVersion, From: RecordsAt{r.ID, rr.Root.Gen, ""}, Aggregate: []QueryAggregate{{Op: "count", Field: name}, {Op: "min", Field: name}, {Op: "max", Field: name}}}
			v, e := s.RecordsQuery(ctx, &q, nil)
			must(e)
			if a.Rows != 7 || a.Present != 5 || a.Null != 1 || a.Missing != 1 || string(v.Aggregates[0]) != "5" || string(v.Aggregates[1]) != string(f.Type.appendJSON(nil, &a.Min)) || string(v.Aggregates[2]) != string(f.Type.appendJSON(nil, &a.Max)) {
				t.Fatal(name, a, v)
			}
			if name == "text" && a.MemoHits != 0 {
				t.Fatal("variable retained")
			}
		}
	}
	a, e := rd.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: "f", From: []TypedValue{TypedUint(1)}, To: []TypedValue{TypedUint(3)}})
	must(e)
	if a.Present != 2 || !math.Signbit(a.Min.F) || math.Signbit(a.Max.F) {
		t.Fatal("zero ordering", a)
	}
	a, e = rd.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: "d", Prefix: []TypedValue{TypedUint(6)}})
	must(e)
	if a.Present != 0 || a.Missing != 1 || a.Min.State != TypedNull || a.Max.State != TypedNull {
		t.Fatal("empty present set", a)
	}
	if _, e = rd.SummarizeRange(ctx, TypedRangeSummaryRequest{Field: "unknown"}); e == nil {
		t.Fatal("unknown field")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
