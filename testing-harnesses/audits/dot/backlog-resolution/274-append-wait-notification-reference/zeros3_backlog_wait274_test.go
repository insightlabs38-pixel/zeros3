package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Reference notifier outside the native store; only called after a successful
// append returns. No native route, namespace or publication changes.
type wait274Signal struct {
	mu   sync.Mutex
	next chan struct{}
}

func (s *wait274Signal) watch() <-chan struct{} { s.mu.Lock(); defer s.mu.Unlock(); return s.next }
func (s *wait274Signal) publish() {
	s.mu.Lock()
	close(s.next)
	s.next = make(chan struct{})
	s.mu.Unlock()
}
func TestBacklogWait274(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const rounds = 12
	const piece = 1024
	const followers = 2
	for _, streams := range []int{4, 16} {
		for _, mode := range []string{"poll5ms", "global", "key"} {
			t.Run(fmt.Sprintf("%d/%s", streams, mode), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				sig := make([]wait274Signal, streams+1)
				for i := range sig {
					sig[i].next = make(chan struct{})
				}
				key := func(w int) string { return fmt.Sprintf("stream/%03d", w) }
				// Establish each stream through the normal native append path, so lookup
				// never needs to treat unrelated storage errors as a not-yet-ready result.
				for w := 0; w < streams; w++ {
					p := w * (rounds + 1) * piece
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: key(w), off: 0, size: piece, id: fmt.Sprintf("init/%d", w)}, bytes.NewReader(raw[p:p+piece]))
					done()
					if e != nil || o.size != piece {
						t.Fatal("initial stream", w, e)
					}
				}
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				var reads, waits atomic.Int64
				stamps := make([]atomic.Int64, streams*rounds)
				start := time.Now()
				lats := make([]time.Duration, streams*rounds*followers)
				errs := make(chan error, streams*(followers+1))
				var wg sync.WaitGroup
				for w := 0; w < streams; w++ {
					for f := 0; f < followers; f++ {
						wg.Add(1)
						go func(w, f int) {
							defer wg.Done()
							for i := 0; i < rounds; i++ {
								goal := int64((i + 2) * piece)
								for {
									var ch <-chan struct{}
									if mode == "key" {
										ch = sig[w].watch()
									} else if mode == "global" {
										ch = sig[streams].watch()
									}
									// Subscribe before checking the native state: no gap between observing
									// an unready size and waiting for the next acknowledged publication.
									reads.Add(1)
									obj, e := s.lookupObject("b", key(w))
									if e != nil {
										errs <- e
										return
									}
									if obj.size >= goal {
										observed := time.Since(start)
										_, m, e := s.headServed("b", key(w))
										if e != nil {
											errs <- e
											return
										}
										b, e := s.readServedRange(m, goal-piece, goal)
										p := w*(rounds+1)*piece + (i+1)*piece
										if e != nil || !bytes.Equal(b, raw[p:p+piece]) {
											errs <- fmt.Errorf("exact range %d/%d: %v", w, i, e)
											return
										}
										lats[(w*followers+f)*rounds+i] = observed
										break
									}
									waits.Add(1)
									if mode == "poll5ms" {
										timer := time.NewTimer(5 * time.Millisecond)
										select {
										case <-ctx.Done():
											timer.Stop()
											errs <- ctx.Err()
											return
										case <-timer.C:
										}
									} else {
										select {
										case <-ctx.Done():
											errs <- ctx.Err()
											return
										case <-ch:
										}
									}
								}
							}
						}(w, f)
					}
					wg.Add(1)
					go func(w int) {
						defer wg.Done()
						for i := 0; i < rounds; i++ {
							// Stagger real valid appends; exactly the same paced writes in all modes.
							time.Sleep(time.Duration(8+(w+i)%5) * time.Millisecond)
							p := w*(rounds+1)*piece + (i+1)*piece
							done := s.beginOp()
							o, e := s.appendObject(appendRequest{bucket: "b", key: key(w), off: int64((i + 1) * piece), size: piece, id: fmt.Sprintf("%d/%d", w, i)}, bytes.NewReader(raw[p:p+piece]))
							done()
							if e != nil || o.size != int64((i+2)*piece) {
								errs <- fmt.Errorf("append %d/%d: %v", w, i, e)
								return
							}
							stamps[w*rounds+i].Store(int64(time.Since(start)))
							if mode == "key" {
								sig[w].publish()
							} else if mode == "global" {
								sig[streams].publish()
							}
						}
					}(w)
				}
				wg.Wait()
				close(errs)
				for e := range errs {
					t.Fatal(e)
				}
				for w := 0; w < streams; w++ {
					for f := 0; f < followers; f++ {
						for i := 0; i < rounds; i++ {
							at := stamps[w*rounds+i].Load()
							if at == 0 {
								t.Fatal("missing publication")
							}
							lats[(w*followers+f)*rounds+i] -= time.Duration(at)
						}
					}
				}
				slices.Sort(lats)
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
				t.Logf("streams=%d mode=%s verified_ranges=%d namespace_checks=%d waits=%d observation_relative_to_ack_p50=%s p95=%s (negative means visible before append returned)", streams, mode, len(lats), reads.Load(), waits.Load(), lats[len(lats)/2], lats[len(lats)*95/100])
			})
		}
	}
}
