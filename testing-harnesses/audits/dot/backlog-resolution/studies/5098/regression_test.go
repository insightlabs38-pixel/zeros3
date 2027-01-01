package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestTypedRangeCountNative5098(t *testing.T) {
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
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5098"), path))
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
	large := bytes.Join(samples[0][:64], []byte("\n"))
	updated, e := s.TypedCommit(head.ID, &TypedBatch{Expect: head.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedUint(0), TypedUint(0)}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(large)}}}}})
	must(e)
	head = updated.Root
	if head.Records <= head.Rows+1 {
		t.Fatal("actual large aux row missing", head.Records, head.Rows)
	}
	initial := head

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
		total, e := rd.CountRows(context.Background(), TypedRangeCount{})
		must(e)
		if total.Rows != int64(counts[0]+counts[1]) || total.NodesRead != 0 {
			t.Fatal("full row count", total, counts)
		}
		rng := rand.New(rand.NewSource(5098))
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
		for rep := 0; rep < 2; rep++ {
			runtime.GC()
			runtime.ReadMemStats(&ma)
			ts = time.Now()
			var nodes, hits int64
			for i, q := range qs {
				got, e := rd.CountRows(context.Background(), TypedRangeCount{From: q.From, To: q.To, Prefix: q.Prefix})
				must(e)
				if got.Rows != want[i] {
					t.Fatal("native rank count", phase, i, got.Rows, want[i])
				}
				nodes += got.NodesRead
				hits += got.CountHits
			}
			ms := float64(time.Since(ts).Microseconds()) / 1000
			runtime.ReadMemStats(&mb)
			t.Logf("phase=%d rep=%d generation=%d actual_rows=%d queries=%d nodes=%d count_hits=%d scan_row_bytes=%d scan_alloc=%d count_alloc=%d scan_ms=%.3f count_ms=%.3f exact=true", phase, rep, head.Gen, total.Rows, len(qs), nodes, hits, scanBytes, scanAlloc, mb.TotalAlloc-ma.TotalAlloc, scanMS, ms)
		}
		if phase == 3 {
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Go(func() {
					for j, q := range qs {
						got, e := rd.CountRows(context.Background(), TypedRangeCount{From: q.From, To: q.To, Prefix: q.Prefix})
						if e != nil || got.Rows != want[j] {
							t.Errorf("concurrent count %d %v %v", j, got, e)
						}
					}
				})
			}
			wg.Wait()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, e := rd.CountRows(ctx, TypedRangeCount{}); !errors.Is(e, context.Canceled) {
				t.Fatal("cancel", e)
			}
			s.vols.typedCounts.mu.Lock()
			s.vols.typedCounts.cur = nil
			s.vols.typedCounts.old = nil
			s.vols.typedCounts.mu.Unlock()
			for i, q := range qs {
				got, e := rd.CountRows(context.Background(), TypedRangeCount{From: q.From, To: q.To, Prefix: q.Prefix})
				must(e)
				if got.Rows != want[i] {
					t.Fatal("evicted count", i)
				}
			}
		}
		must(rd.Close())
	}
	oldReader, e := s.TypedOpen(initial.ID, initial.Gen)
	must(e)
	got, e := oldReader.CountRows(context.Background(), TypedRangeCount{Prefix: []TypedValue{TypedUint(0)}})
	must(e)
	if got.Rows != int64(baseCounts[0]) {
		t.Fatal("retained original count", got, baseCounts)
	}
	must(oldReader.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}

func TestTypedCountCache5098(t *testing.T) {
	var c typedCountMemo
	refs := make([]volRef, 2*typedCountMemoEntries+1)
	for i := range refs {
		sum := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		refs[i] = volRef{sum: sum, n: 100, level: 0}
		c.put(refs[i], int64(i))
	}
	if _, ok := c.get(refs[0]); ok {
		t.Fatal("old generation not evicted")
	}
	for _, i := range []int{typedCountMemoEntries, len(refs) - 1} {
		n, ok := c.get(refs[i])
		if !ok || n != int64(i) {
			t.Fatal("retained exact count", i, n, ok)
		}
	}
	r := refs[len(refs)-1]
	r.level = 1
	if _, ok := c.get(r); ok {
		t.Fatal("different level reused")
	}
	r = refs[len(refs)-1]
	r.n++
	if _, ok := c.get(r); ok {
		t.Fatal("different length reused")
	}
}
