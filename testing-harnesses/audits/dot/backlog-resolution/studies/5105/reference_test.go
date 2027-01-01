package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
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
func proposal5105(rd *RecordsReader) ([]byte, error) {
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
func TestRecordHeadReservationReference5105(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5105"), "fixtures/pypi4979/events.jsonl.gz"))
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
							do := func() (err error) {
								if reserve {
									unlock := s.recLock(root.ID)
									p.wait = time.Since(t0)
									defer unlock()
									defer s.beginOp()()
								}
								rd, e := s.RecordsOpen(root.ID, 0)
								if e != nil {
									return e
								}
								defer rd.Close()
								p.parent = rd.root.Gen
								p.hash, e = proposal5105(rd)
								if e != nil {
									return e
								}
								if slow {
									time.Sleep(time.Millisecond)
								}
								b := &RecordBatch{Expect: p.parent, Ops: []RecordOp{{Op: "put", Key: p.id, Value: p.hash}}}
								var x *RecordBatchResult
								if reserve {
									if e = b.check(); e != nil {
										return e
									}
									if e = rd.root.plain(false); e != nil {
										return e
									}
									x, e = s.recApply(rd, b, nil)
								} else {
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
						h, e := proposal5105(old)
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
