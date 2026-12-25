package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ow378Append(s *Store, k string, off int64, p []byte, id string) (*objectEntry, error) {
	defer s.beginOp()()
	return s.appendObject(appendRequest{bucket: "b", key: k, off: off, size: int64(len(p)), id: id}, bytes.NewReader(p))
}
func ow378Put(s *Store, k string, p []byte) (*objectEntry, error) {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		return nil, e
	}
	return s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
}
func TestBacklogObjectWait378(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const streams, followers, rounds, piece = 16, 2, 12, 1024
	for _, native := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		key := func(w int) string { return fmt.Sprintf("stream/%03d", w) }
		for w := range streams {
			at := w * (rounds + 1) * piece
			if _, e = ow378Append(s, key(w), 0, src[at:at+piece], fmt.Sprintf("init/%d", w)); e != nil {
				t.Fatal(e)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		var wg sync.WaitGroup
		errs := make(chan error, streams*(followers+1))
		stamps := make([]atomic.Int64, streams*rounds)
		seen := make([]time.Duration, streams*rounds*followers)
		start := time.Now()
		for w := range streams {
			for f := range followers {
				wg.Add(1)
				go func(w, f int) {
					defer wg.Done()
					for i := range rounds {
						off := int64((i + 1) * piece)
						var got []byte
						var e error
						if native {
							var b bytes.Buffer
							r, err := s.ReadObjectRangeWait(ctx, "b", key(w), off, piece, &b)
							e = err
							if e == nil && (r.Size < off+piece || r.ManifestUUID == "" || r.Sequence == 0) {
								e = errors.New("bad manifest receipt")
							}
							got = b.Bytes()
						} else {
							for {
								done := s.beginRead()
								obj, err := s.lookupObject("b", key(w))
								if err != nil {
									done()
									e = err
									break
								}
								if obj.size >= off+piece {
									sm, err := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
									if err == nil {
										got, err = s.readServedRange(sm, off, off+piece)
									}
									done()
									e = err
									break
								}
								done()
								timer := time.NewTimer(5 * time.Millisecond)
								select {
								case <-ctx.Done():
									timer.Stop()
									e = ctx.Err()
								case <-timer.C:
								}
								if e != nil {
									break
								}
							}
						}
						p := w*(rounds+1)*piece + (i+1)*piece
						if e != nil || !bytes.Equal(got, src[p:p+piece]) {
							errs <- fmt.Errorf("range %d/%d: %w", w, i, e)
							return
						}
						seen[(w*followers+f)*rounds+i] = time.Since(start)
					}
				}(w, f)
			}
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := range rounds {
					time.Sleep(time.Duration(8+(w+i)%5) * time.Millisecond)
					p := w*(rounds+1)*piece + (i+1)*piece
					_, e := ow378Append(s, key(w), int64((i+1)*piece), src[p:p+piece], fmt.Sprintf("%d/%d", w, i))
					if e != nil {
						errs <- e
						return
					}
					stamps[w*rounds+i].Store(int64(time.Since(start)))
				}
			}(w)
		}
		wg.Wait()
		cancel()
		close(errs)
		for e := range errs {
			t.Fatal(e)
		}
		for w := range streams {
			for f := range followers {
				for i := range rounds {
					v := stamps[w*rounds+i].Load()
					if v == 0 {
						t.Fatal("missing ack")
					}
					k := (w*followers+f)*rounds + i
					seen[k] -= time.Duration(v)
				}
			}
		}
		slices.Sort(seen)
		t.Logf("native=%v exact_ranges=%d ack_relative_p50=%s p95=%s min=%s max=%s", native, len(seen), seen[len(seen)/2], seen[len(seen)*95/100], seen[0], seen[len(seen)-1])
		s.mu.Lock()
		if len(s.objectWaits) != 0 {
			s.mu.Unlock()
			t.Fatal("registry leaked")
		}
		s.mu.Unlock()
		check, e := s.Verify(true)
		if e != nil || !check.OK() {
			t.Fatal(e, check.Issues)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
func ow378Wait(t *testing.T, s *Store, k string, n int) *objectWaiters {
	t.Helper()
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		s.mu.Lock()
		w := s.objectWaits["b"][nsKey("b", k)]
		count := 0
		if w != nil {
			count = w.n
		}
		s.mu.Unlock()
		if count == n {
			return w
		}
		runtime.Gosched()
	}
	t.Fatal("registration count", n)
	return nil
}

type ow378Result struct {
	b []byte
	r ObjectWaitReceipt
	e error
}

func ow378Start(s *Store, ctx context.Context, k string, off, n int64) <-chan ow378Result {
	c := make(chan ow378Result, 1)
	go func() {
		var b bytes.Buffer
		r, e := s.ReadObjectRangeWait(ctx, "b", k, off, n, &b)
		c <- ow378Result{b.Bytes(), r, e}
	}()
	return c
}
func ow378Get(t *testing.T, c <-chan ow378Result) ow378Result {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(10 * time.Second):
		t.Fatal("stuck waiter")
		return ow378Result{}
	}
}
func TestBacklogObjectWait378Lifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = ow378Append(s, "a", 0, []byte("abc"), "a0"); e != nil {
		t.Fatal(e)
	}
	if _, e = ow378Append(s, "b", 0, []byte("xyz"), "b0"); e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	r, e := s.ReadObjectRangeWait(ctx, "b", "a", 0, 3, &buf)
	if e != nil || buf.String() != "abc" || r.Size != 3 {
		t.Fatal(e, r)
	}
	cc, stop := context.WithCancel(ctx)
	c := ow378Start(s, cc, "a", 3, 3)
	signal := ow378Wait(t, s, "a", 1)
	if e = s.ops.wait(ctx, time.Second); e != nil {
		t.Fatal("idle maintenance epoch", e)
	}
	if _, e = ow378Append(s, "b", 3, []byte("123"), "b1"); e != nil {
		t.Fatal(e)
	}
	select {
	case <-signal.ready:
		t.Fatal("unrelated key woke")
	default:
	}
	// Native duplicate append receipt is not a new namespace publication.
	if _, e = ow378Append(s, "a", 0, []byte("abc"), "a0"); e != nil {
		t.Fatal(e)
	}
	select {
	case <-signal.ready:
		t.Fatal("idempotent native replay woke")
	default:
	}
	stop()
	if v := ow378Get(t, c); !errors.Is(v.e, context.Canceled) {
		t.Fatal(v.e)
	}
	ow378Wait(t, s, "a", 0)
	for range 100 {
		cc, stop = context.WithCancel(ctx)
		c = ow378Start(s, cc, "a", 3, 3)
		ow378Wait(t, s, "a", 1)
		stop()
		if v := ow378Get(t, c); !errors.Is(v.e, context.Canceled) {
			t.Fatal(v.e)
		}
		ow378Wait(t, s, "a", 0)
	}
	c = ow378Start(s, ctx, "a", 3, 3)
	ow378Wait(t, s, "a", 1)
	if _, e = ow378Put(s, "a", []byte("other!")); e != nil {
		t.Fatal(e)
	}
	if v := ow378Get(t, c); v.e != nil || string(v.b) != "er!" || v.r.Size != 6 {
		t.Fatal("current-name overwrite", v)
	}
	c = ow378Start(s, ctx, "a", 6, 1)
	ow378Wait(t, s, "a", 1)
	if e = s.DeleteObject("b", "a"); e != nil {
		t.Fatal(e)
	}
	if v := ow378Get(t, c); !errors.Is(v.e, errNoSuchKey) {
		t.Fatal("delete", v.e)
	}
	ow378Wait(t, s, "a", 0)
	c = ow378Start(s, ctx, "b", 6, 1)
	ow378Wait(t, s, "b", 1)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if v := ow378Get(t, c); !errors.Is(v.e, errStoreClosed) {
		t.Fatal("close", v.e)
	}
}
