package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type aggregate5104 struct {
	Rows, Present, Null, Missing int64
	Min, Max                     uint64
}

func (a *aggregate5104) add(b aggregate5104) {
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
func (a *aggregate5104) value(v TypedValue) {
	b := aggregate5104{Rows: 1}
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

type aggregateKey5104 struct {
	Schema [32]byte
	Ref    volRef
	Field  uint32
}
type aggregateMemo5104 struct {
	m                           map[aggregateKey5104]aggregate5104
	nodes, reused, decoded, raw int64
}

// All cached entries are confined to one collection and bind the current
// schema identity and field ID. A change in schema starts a fresh namespace.
func (c *aggregateMemo5104) rangeOf(r *TypedReader, sel *typedSel, field uint32, ref volRef, lower, upper, lo, hi string) (out aggregate5104, err error) {
	if ref.n == 0 || lo >= hi || upper <= lo || lower >= hi {
		return out, nil
	}
	whole := lo <= lower && upper <= hi
	k := aggregateKey5104{r.Schema().Hash(), ref, field}
	if whole {
		if a, ok := c.m[k]; ok {
			c.reused++
			return a, nil
		}
	}
	n, e := r.rd.s.mapNode(recMap, ref)
	if e != nil {
		return out, e
	}
	c.nodes++
	c.raw += int64(ref.n)
	if ref.level == 0 {
		var row TypedRow
		for i, key := range n.keys {
			if key < lo || key >= hi || !strings.HasPrefix(key, typedPartRow) {
				continue
			}
			if e = sel.row(key, n.vals[i], &row); e != nil {
				return out, e
			}
			c.decoded++
			out.value(row.Values[0])
		}
	} else {
		for i, x := range n.kids {
			next := upper
			if i+1 < len(n.keys) {
				next = n.keys[i+1]
			}
			a, e := c.rangeOf(r, sel, field, x, n.keys[i], next, lo, hi)
			if e != nil {
				return out, e
			}
			out.add(a)
		}
	}
	if whole {
		c.m[k] = out
	}
	return out, nil
}
func TestTypedImmutableMinMaxReference5104(t *testing.T) {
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
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5104"), path))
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
	memo := aggregateMemo5104{m: map[aggregateKey5104]aggregate5104{}}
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
		sel, e := rd.pick([]string{name}, false)
		must(e)
		rng := rand.New(rand.NewSource(5104))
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
		var expected []aggregate5104
		var a, b runtime.MemStats
		var logical int64
		runtime.GC()
		runtime.ReadMemStats(&a)
		st := time.Now()
		for _, q := range qs {
			q.Fields = []string{name}
			q.Limit = recScanMax
			q.MaxBytes = 1 << 30
			var x aggregate5104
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
			memo.nodes, memo.reused, memo.decoded, memo.raw = 0, 0, 0, 0
			runtime.GC()
			runtime.ReadMemStats(&a)
			st = time.Now()
			for i, q := range qs {
				lo, hi, e := rd.bounds(&q)
				must(e)
				x, e := memo.rangeOf(rd, sel, 3, rd.Root().tree, "", "\xff", lo, hi)
				must(e)
				if x != expected[i] {
					t.Fatal(phase, cycle, i, x, expected[i])
				}
			}
			runtime.ReadMemStats(&b)
			t.Logf("phase=%d cycle=%d nodes=%d reused=%d decoded=%d raw=%d memo=%d alloc=%d elapsed=%s exact=true", phase, cycle, memo.nodes, memo.reused, memo.decoded, memo.raw, len(memo.m), b.TotalAlloc-a.TotalAlloc, time.Since(st))
		}
		must(rd.Close())
	}
	old, e := s.TypedOpen(original.ID, original.Gen)
	must(e)
	defer old.Close()
	sel, e := old.pick([]string{"metric"}, false)
	must(e)
	expect := aggregate5104{}
	_, e = old.Scan(TypedScan{Fields: []string{"metric"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(r *TypedRow) error { expect.value(r.Values[0]); return nil })
	must(e)
	a, e := memo.rangeOf(old, sel, 3, old.Root().tree, "", "\xff", typedPartRow, "\x11")
	must(e)
	if a != expect {
		t.Fatal("old root after rename", a, expect)
	}
}
