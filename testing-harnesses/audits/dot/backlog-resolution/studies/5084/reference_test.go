package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type countEnt5084 struct {
	n     uint32
	level uint8
	count int64
}
type countCache5084 struct {
	s                    *Store
	memo                 map[[32]byte]countEnt5084
	built, reused, nodes int
	raw                  int64
}

func (c *countCache5084) build(ref volRef) (int64, error) {
	if ref.n == 0 {
		return 0, nil
	}
	if x, ok := c.memo[ref.sum]; ok {
		if x.n != ref.n || x.level != ref.level {
			return 0, errRecordsNode
		}
		c.reused++
		return x.count, nil
	}
	n, e := c.s.mapNode(recMap, ref)
	if e != nil {
		return 0, e
	}
	c.built++
	c.raw += int64(ref.n)
	var count int64
	if ref.level == 0 {
		for _, k := range n.keys {
			if strings.HasPrefix(k, typedPartRow) {
				count++
			}
		}
	} else {
		for _, x := range n.kids {
			n, e := c.build(x)
			if e != nil {
				return 0, e
			}
			count += n
		}
	}
	c.memo[ref.sum] = countEnt5084{ref.n, ref.level, count}
	return count, nil
}
func (c *countCache5084) rank(ref volRef, bound string) (int64, error) {
	if ref.n == 0 {
		return 0, nil
	}
	n, e := c.s.mapNode(recMap, ref)
	if e != nil {
		return 0, e
	}
	c.nodes++
	c.raw += int64(ref.n)
	if ref.level == 0 {
		end := sort.SearchStrings(n.keys, min(bound, "\x11"))
		start := sort.SearchStrings(n.keys, typedPartRow)
		return int64(max(0, end-start)), nil
	}
	var count int64
	for i, key := range n.keys {
		if bound <= key {
			break
		}
		child := n.kids[i]
		if i+1 < len(n.keys) && bound >= n.keys[i+1] {
			x, ok := c.memo[child.sum]
			if !ok || x.n != child.n || x.level != child.level {
				return 0, errRecordsNode
			}
			count += x.count
			continue
		}
		n, e := c.rank(child, bound)
		if e != nil {
			return 0, e
		}
		count += n
		break
	}
	return count, nil
}
func TestTypedOrderStatisticsReference5084(t *testing.T) {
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
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "actual two source families")
	must(e)
	var counts [2]int
	var samples [2][][]byte
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5084"), path))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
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
			i := counts[fam]
			if i < 4096 {
				samples[fam] = append(samples[fam], raw)
			}
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(fam)), TypedUint(uint64(i))}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(raw)}}})
			counts[fam]++
			if len(b.Ops) >= 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
		flush()
	}
	if counts != [2]int{16000, 21559} {
		t.Fatal(counts)
	}
	baseCounts := counts
	c := countCache5084{s: s, memo: map[[32]byte]countEnt5084{}}
	for phase := 0; phase < 4; phase++ {
		if phase != 0 {
			b := TypedBatch{Expect: head.Gen}
			if phase == 1 {
				for i := 0; i < 20; i++ {
					fam := i % 2
					id := i * 773 % baseCounts[fam]
					v := append(bytes.Clone(samples[fam][i]), ' ')
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: []TypedValue{TypedUint(uint64(fam)), TypedUint(uint64(id))}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
				}
			}
			if phase == 2 {
				for i := 0; i < 12; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedUint(0), TypedUint(uint64(i * 1000))}})
				}
				for i := 0; i < 16; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "insert", Key: []TypedValue{TypedUint(1), TypedUint(uint64(baseCounts[1] + i))}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(samples[1][i])}}})
				}
				counts[0] -= 12
				counts[1] += 16
			}
			if phase == 3 {
				k := 500
				for i := 0; i < 2048; i++ {
					if k%1000 == 0 && k/1000 < 12 {
						k++
					}
					v := append(bytes.Clone(samples[0][i]), ' ')
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: []TypedValue{TypedUint(0), TypedUint(uint64(k))}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
					k++
				}
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		c.built, c.reused, c.raw = 0, 0, 0
		start := time.Now()
		total, e := c.build(rd.rd.root.tree)
		must(e)
		buildMS := float64(time.Since(start).Microseconds()) / 1000
		if total != int64(counts[0]+counts[1]) {
			t.Fatal("typed-row count excludes auxiliary records", total, counts)
		}
		entries := 0
		for _, x := range c.memo {
			entries += 32 + 4 + 1 + len(binary.AppendUvarint(nil, uint64(x.count)))
		}
		rng := rand.New(rand.NewSource(5084))
		qs := []TypedScan{{Fields: []string{"id"}}, {Fields: []string{"id"}, Prefix: []TypedValue{TypedUint(0)}}, {Fields: []string{"id"}, Prefix: []TypedValue{TypedUint(1)}, Reverse: true}}
		for i := 0; i < 64; i++ {
			fam := i % 2
			a := rng.Intn(baseCounts[fam])
			z := min(baseCounts[fam]+16, a+1+rng.Intn(2048))
			qs = append(qs, TypedScan{Fields: []string{"id"}, From: []TypedValue{TypedUint(uint64(fam)), TypedUint(uint64(a))}, To: []TypedValue{TypedUint(uint64(fam)), TypedUint(uint64(z))}, Reverse: i%3 == 0})
		}
		for i := 0; i < 8; i++ {
			qs = append(qs, TypedScan{Fields: []string{"id"}, From: []TypedValue{TypedUint(0), TypedUint(uint64(14000 + i*100))}, To: []TypedValue{TypedUint(1), TypedUint(uint64(i * 300))}})
		}
		var want []int64
		var scanBytes int64
		var ma, mb runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&ma)
		ts := time.Now()
		for _, q := range qs {
			q.Limit = recScanMax
			q.MaxBytes = 1 << 30
			st, e := rd.Scan(q, func(*TypedRow) error { return nil })
			must(e)
			if st.Next != "" {
				t.Fatal("unexpected truncation")
			}
			want = append(want, int64(st.Rows))
			scanBytes += st.RowBytes
		}
		scanMS := float64(time.Since(ts).Microseconds()) / 1000
		runtime.ReadMemStats(&mb)
		scanAlloc := mb.TotalAlloc - ma.TotalAlloc
		buildRaw := c.raw
		c.nodes, c.raw = 0, 0
		runtime.GC()
		runtime.ReadMemStats(&ma)
		ts = time.Now()
		for i, q := range qs {
			lo, hi, e := rd.bounds(&q)
			must(e)
			a, e := c.rank(rd.rd.root.tree, lo)
			must(e)
			z, e := c.rank(rd.rd.root.tree, hi)
			must(e)
			if z-a != want[i] {
				t.Fatal("rank count", phase, i, z-a, want[i])
			}
		}
		rankMS := float64(time.Since(ts).Microseconds()) / 1000
		runtime.ReadMemStats(&mb)
		t.Logf("phase=%d generation=%d exact_rows=%d newly_built_nodes=%d reused_subtrees=%d build_raw_node_bytes=%d build_ms=%.3f cache_entries=%d cache_raw_estimate=%d queries=%d rank_nodes=%d rank_raw_node_bytes=%d native_scan_row_bytes=%d scan_alloc=%d rank_alloc=%d scan_ms=%.3f rank_ms=%.3f exact=true", phase, head.Gen, total, c.built, c.reused, buildRaw, buildMS, len(c.memo), entries, len(qs), c.nodes, c.raw, scanBytes, scanAlloc, mb.TotalAlloc-ma.TotalAlloc, scanMS, rankMS)
		must(rd.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
