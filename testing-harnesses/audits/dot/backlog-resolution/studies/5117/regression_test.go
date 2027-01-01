package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// This operation genuinely depends on the entire 64-row source cut and its
// moving input. It does not hash previous derived output keys, which would
// make the calculation recursive. Its commit is recorded with the parent.
func proposal5117(rd *RecordsReader) ([]byte, error) {
	h := sha256.New()
	for i := 0; i < 64; i++ {
		k := fmt.Sprintf("source/%03d", i)
		v, ok, e := rd.Get(k)
		if e != nil {
			return nil, e
		}
		if !ok {
			return nil, fmt.Errorf("source missing %s", k)
		}
		h.Write(binary.AppendUvarint(nil, uint64(len(v))))
		h.Write(v)
	}
	v, ok, e := rd.Get("moving")
	if e != nil {
		return nil, e
	}
	if !ok {
		return nil, fmt.Errorf("moving input missing")
	}
	h.Write(v)
	return h.Sum(nil), nil
}
func TestRecordHeadTransformNative5117(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5117"), "fixtures/pypi4979/events.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	var content [][]byte
	for len(content) < 64 && sc.Scan() {
		content = append(content, bytes.Clone(sc.Bytes()))
	}
	if e = sc.Err(); e != nil || len(content) != 64 {
		t.Fatal(e, len(content))
	}
	z.Close()
	f.Close()
	for _, slow := range []bool{false, true} {
		for _, reserve := range []bool{false, true} {
			t.Run(fmt.Sprintf("reserve=%v/slow=%v", reserve, slow), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				root, e := s.RecordsCreate("actual source cut and moving input")
				must(e)
				b := RecordBatch{Expect: root.Gen}
				for i, v := range content {
					b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("source/%03d", i), Value: v})
				}
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: "moving", Value: []byte("start")})
				_, e = s.RecordsCommit(root.ID, &b)
				must(e)
				var writes atomic.Int64
				var stop atomic.Bool
				errs := make(chan error, 512)
				ready := make(chan struct{})
				var writer sync.WaitGroup
				writer.Add(1)
				go func() {
					defer writer.Done()
					close(ready)
					for i := 0; i < 2048 && !stop.Load(); i++ {
						if _, e := s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "moving", Value: append(bytes.Clone(content[i%len(content)]), binary.AppendUvarint(nil, uint64(i))...)}}}); e != nil {
							errs <- e
							return
						}
						writes.Add(1)
					}
				}()
				<-ready
				type receipt struct {
					client        int
					id            string
					gen, parent   uint64
					hash          []byte
					elapsed, wait time.Duration
					conflict      bool
				}
				var receipts [4][]receipt
				var wg sync.WaitGroup
				start := time.Now()
				for client := 0; client < 4; client++ {
					wg.Add(1)
					go func(client int) {
						defer wg.Done()
						for i := 0; i < 30; i++ {
							t0 := time.Now()
							p := receipt{client: client, id: fmt.Sprintf("derived/%d/%d", client, i)}
							do := func() error {
								makeBatch := func(rd *RecordsReader) (*RecordBatch, error) {
									if reserve {
										p.wait = time.Since(t0)
									}
									p.parent = rd.root.Gen
									var e error
									p.hash, e = proposal5117(rd)
									if e != nil {
										return nil, e
									}
									if slow {
										time.Sleep(time.Millisecond)
									}
									return &RecordBatch{Expect: p.parent, Ops: []RecordOp{{Op: "put", Key: p.id, Value: p.hash}}}, nil
								}
								var x *RecordBatchResult
								var e error
								if reserve {
									x, e = s.RecordsTransform(context.Background(), root.ID, makeBatch)
								} else {
									rd, e2 := s.RecordsOpen(root.ID, 0)
									if e2 != nil {
										return e2
									}
									defer rd.Close()
									b, e2 := makeBatch(rd)
									if e2 != nil {
										return e2
									}
									x, e = s.RecordsCommit(root.ID, b)
								}
								if e != nil {
									return e
								}
								if !x.Committed {
									return fmt.Errorf("unexpected no-op")
								}
								p.gen = x.Root.Gen
								return nil
							}
							e := do()
							p.elapsed = time.Since(t0)
							if errors.Is(e, errRecordsConflict) && !reserve {
								p.conflict = true
							} else if e != nil {
								errs <- e
								return
							}
							receipts[client] = append(receipts[client], p)
						}
					}(client)
				}
				wg.Wait()
				stop.Store(true)
				writer.Wait()
				elapsed := time.Since(start)
				close(errs)
				for e := range errs {
					must(e)
				}
				total, conflicts := 0, 0
				var successes [4]int
				var waits, latencies []time.Duration
				for c, rs := range receipts {
					if len(rs) != 30 {
						t.Fatal("lost attempts", c, len(rs))
					}
					for _, p := range rs {
						latencies = append(latencies, p.elapsed)
						waits = append(waits, p.wait)
						if p.conflict {
							conflicts++
							continue
						}
						total++
						successes[c]++
						if p.gen != p.parent+1 {
							t.Fatal("not exact parent", p)
						}
						old, e := s.RecordsOpen(root.ID, p.parent)
						must(e)
						h, e := proposal5117(old)
						must(e)
						must(old.Close())
						if !bytes.Equal(h, p.hash) {
							t.Fatal("wrong source-cut result")
						}
						r, e := s.RecordsOpen(root.ID, p.gen)
						must(e)
						v, ok, e := r.Get(p.id)
						must(e)
						must(r.Close())
						if !ok || !bytes.Equal(v, h) {
							t.Fatal("published result differs")
						}
					}
				}
				if reserve && total != 120 {
					t.Fatal("reserved attempts did not all commit", total)
				}
				sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
				sort.Slice(waits, func(i, j int) bool { return waits[i] < waits[j] })
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v)
				}
				t.Logf("reserved=%v slow=%v successful=%d conflicts=%d per_client=%v writer_commits=%d wall=%s p50=%s p95=%s reservation_wait_p95=%s exact=true", reserve, slow, total, conflicts, successes, writes.Load(), elapsed, latencies[60], latencies[114], waits[114])
			})
		}
	}
}

func TestTypedHeadTransformNative5117(t *testing.T) {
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
	ctx := context.Background()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5117"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	var metrics []uint64
	for len(metrics) < 64 && sc.Scan() {
		var row struct {
			V uint64 `json:"v"`
		}
		must(json.Unmarshal(sc.Bytes(), &row))
		metrics = append(metrics, row.V)
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(metrics) != 64 {
		t.Fatal("source count")
	}
	h, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "metric", Type: TypedType{Kind: TypedUint64}, Since: 1}}}, "actual typed local transform")
	must(e)
	key := func(i uint64) []TypedValue { return []TypedValue{TypedUint(i)} }
	put := func(i, v uint64) TypedOp {
		return TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(v)}}}
	}
	b := TypedBatch{Expect: h.Gen}
	for i, v := range metrics {
		b.Ops = append(b.Ops, put(uint64(i), v))
	}
	b.Ops = append(b.Ops, put(64, 0))
	r, e := s.TypedCommit(h.ID, &b)
	must(e)
	h = r.Root
	sumOf := func(rd *TypedReader) (uint64, error) {
		var sum uint64
		st, e := rd.Scan(TypedScan{Fields: []string{"metric"}, To: key(65), Limit: 65}, func(row *TypedRow) error { sum += row.Values[0].Uint(); return nil })
		if e == nil && (st.Rows != 65 || st.Next != "") {
			return 0, fmt.Errorf("incomplete source cut")
		}
		return sum, e
	}
	type receipt struct{ gen, parent, id, sum uint64 }
	var receipts [4][]receipt
	var stop atomic.Bool
	var writers atomic.Int64
	errs := make(chan error, 512)
	var wg sync.WaitGroup
	ready := make(chan struct{})
	wg.Go(func() {
		close(ready)
		for i := uint64(1); i < 2048 && !stop.Load(); i++ {
			if _, e := s.TypedCommit(h.ID, &TypedBatch{Ops: []TypedOp{put(64, i)}}); e != nil {
				errs <- e
				return
			}
			writers.Add(1)
		}
	})
	<-ready
	var clients sync.WaitGroup
	for c := 0; c < 4; c++ {
		clients.Go(func() {
			for i := 0; i < 20; i++ {
				rr := receipt{id: uint64(1000 + c*100 + i)}
				x, e := s.TypedTransform(ctx, h.ID, func(rd *TypedReader) (*TypedBatch, error) {
					rr.parent = rd.Root().Gen
					var e error
					rr.sum, e = sumOf(rd)
					if e != nil {
						return nil, e
					}
					return &TypedBatch{Expect: rr.parent, Ops: []TypedOp{put(rr.id, rr.sum)}}, nil
				})
				if e != nil {
					errs <- e
					return
				}
				if !x.Committed {
					errs <- fmt.Errorf("unexpected no commit")
					return
				}
				rr.gen = x.Root.Gen
				receipts[c] = append(receipts[c], rr)
			}
		})
	}
	clients.Wait()
	stop.Store(true)
	wg.Wait()
	close(errs)
	for e := range errs {
		must(e)
	}
	for _, rs := range receipts {
		if len(rs) != 20 {
			t.Fatal("missing results")
		}
		for _, x := range rs {
			if x.gen != x.parent+1 {
				t.Fatal("wrong parent")
			}
			rd, e := s.TypedOpen(h.ID, x.parent)
			must(e)
			want, e := sumOf(rd)
			must(e)
			must(rd.Close())
			next, e := s.TypedOpen(h.ID, x.gen)
			must(e)
			row, ok, e := next.Get(key(x.id), []string{"metric"}, false)
			must(e)
			must(next.Close())
			if !ok || want != x.sum || row.Values[0].Uint() != want {
				t.Fatal("incorrect result", x, want)
			}
		}
	}
	t.Logf("typed 80 exact head-derived operations, writer commits=%d", writers.Load())
	before, e := s.RecordsRootAt(h.ID, 0)
	must(e)
	sentinel := errors.New("local callback failure")
	if _, e = s.TypedTransform(ctx, h.ID, func(*TypedReader) (*TypedBatch, error) { return nil, sentinel }); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	no, e := s.TypedTransform(ctx, h.ID, func(*TypedReader) (*TypedBatch, error) { return nil, nil })
	must(e)
	if no.Committed || no.Root.commit != before.commit {
		t.Fatal("nil batch")
	}
	cctx, cancel := context.WithCancel(ctx)
	if _, e = s.TypedTransform(cctx, h.ID, func(*TypedReader) (*TypedBatch, error) {
		cancel()
		return &TypedBatch{Ops: []TypedOp{put(9000, 1)}}, nil
	}); !errors.Is(e, context.Canceled) {
		t.Fatal("canceled callback", e)
	}
	if _, e = s.TypedTransform(ctx, h.ID, func(*TypedReader) (*TypedBatch, error) {
		return &TypedBatch{Expect: before.Gen - 1, Ops: []TypedOp{put(9000, 1)}}, nil
	}); !errors.Is(e, errRecordsConflict) {
		t.Fatal("stale batch", e)
	}
	if _, e = s.RecordsTransform(ctx, h.ID, func(*RecordsReader) (*RecordBatch, error) {
		t.Fatal("ordinary callback saw typed collection")
		return nil, nil
	}); !errors.Is(e, errRecordsTyped) {
		t.Fatal(e)
	}
	lock := s.recLock(h.ID)
	cctx, cancel = context.WithCancel(ctx)
	entered := make(chan struct{})
	finished := make(chan error, 1)
	var called atomic.Bool
	go func() {
		close(entered)
		_, e := s.TypedTransform(cctx, h.ID, func(*TypedReader) (*TypedBatch, error) { called.Store(true); return nil, nil })
		finished <- e
	}()
	<-entered
	cancel()
	if e = <-finished; !errors.Is(e, context.Canceled) || called.Load() {
		t.Fatal("wait cancellation", e, called.Load())
	}
	lock()
	after, e := s.RecordsRootAt(h.ID, 0)
	must(e)
	if after.commit != before.commit {
		t.Fatal("failed transforms advanced head")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
