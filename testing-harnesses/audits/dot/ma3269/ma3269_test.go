package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const ma3269A = 16 * remotePageBytes
const ma3269B = 24 * remotePageBytes
const ma3269Good = 32 * remotePageBytes

type ma3269Host struct {
	backend         *df98Origin
	fourth          chan struct{}
	ready4          chan int
	once            sync.Once
	fail            [2]atomic.Int64
	active, healthy atomic.Int64
}

func (h *ma3269Host) release() { h.once.Do(func() { close(h.fourth) }) }
func (h *ma3269Host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var off, end int64
	if _, e := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &off, &end); e != nil {
		http.Error(w, "bad range", 400)
		return
	}
	switch off {
	case ma3269A, ma3269B:
		i := 0
		if off == ma3269B {
			i = 1
		}
		h.active.Add(1)
		defer h.active.Add(-1)
		if h.fail[i].Add(1) == 4 {
			select {
			case h.ready4 <- i:
			case <-r.Context().Done():
				return
			}
			select {
			case <-h.fourth:
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	case ma3269Good:
		h.healthy.Add(1)
	}
	h.backend.ServeHTTP(w, r)
}
func ma3269Setup(t *testing.T) (*remoteStore, *ma3269Host) {
	t.Helper()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF98HEDGE0000001")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF98HedgeSecretKeyForZeroS3Tests01234567")
	old, first := remoteHedge, remoteHedgeFirst
	remoteHedge, remoteHedgeFirst = true, 20*time.Millisecond
	backend := &df98Origin{data: bytes.Repeat([]byte("good"), 1<<20), hold: map[int64]chan struct{}{}, seen: make(chan int64, 64)}
	h := &ma3269Host{backend: backend, fourth: make(chan struct{}), ready4: make(chan int, 2)}
	web := httptest.NewServer(h)
	r := newRemoteStore(remoteConfig{StoreID: "ma3269", Endpoint: web.URL, Bucket: "b", Region: "us-east-1"})
	t.Cleanup(func() {
		h.release()
		backend.release(0)
		r.close()
		web.Close()
		remoteHedge, remoteHedgeFirst = old, first
	})
	return r, h
}
func TestMA3269IdleBackoffHoldsAlternateSlots(t *testing.T) {
	for _, pressure := range []bool{false, true} {
		t.Run(fmt.Sprint(pressure), func(t *testing.T) {
			r, h := ma3269Setup(t)
			defer func() { ma3269Denied = nil }()
			var denial = make(chan [4]int64, 1)
			ma3269Denied = func(off, held int64) {
				if off == ma3269Good {
					select {
					case denial <- [4]int64{held, h.active.Load(), h.fail[0].Load(), h.fail[1].Load()}:
					default:
					}
				}
			}
			size := int64(len(h.backend.data))
			h.backend.holdAt(0)
			defer h.backend.release(0)
			r.prefetch(df98Key, size, [][2]int64{{0, 2 << 20}})
			select {
			case at := <-h.backend.seen:
				if at != 0 {
					t.Fatal("wrong owner range", at)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("held owner didn't arrive")
			}
			launch := func(off int64) <-chan error {
				done := make(chan error, 1)
				go func() {
					b := make([]byte, 4096)
					e := r.readAt(df98Key, size, b, off, true)
					if e == nil && !bytes.Equal(b, h.backend.data[off:off+int64(len(b))]) {
						e = fmt.Errorf("wrong body at %d", off)
					}
					done <- e
				}()
				return done
			}
			outcome := func(done <-chan error) {
				select {
				case e := <-done:
					mustOK(t, e)
				case <-time.After(5 * time.Second):
					t.Fatal("demand stuck")
				}
			}
			if !pressure {
				outcome(launch(ma3269Good))
				if h.healthy.Load() != 1 {
					t.Fatal("healthy page not eligible in control")
				}
				h.backend.release(0)
				r.fills.settle()
				df88Quiet(t, r)
				t.Log("MA3269 exact control eligible healthy upstream=1")
				return
			}
			a, b := launch(ma3269A), launch(ma3269B)
			for range 2 {
				select {
				case <-h.ready4:
				case <-time.After(5 * time.Second):
					t.Fatal("contender retries never synchronized")
				}
			}
			if r.hedging.Load() != 2 {
				t.Fatal("expected both alternate slots held")
			}
			h.release()
			for deadline := time.Now().Add(2 * time.Second); h.active.Load() != 0; time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("failed attempt handlers did not drain")
				}
			}
			c := launch(ma3269Good)
			var sample [4]int64
			select {
			case sample = <-denial:
			case <-time.After(5 * time.Second):
				t.Fatal("healthy reader wasn't denied while waiting")
			}
			if sample != [4]int64{2, 0, 4, 4} || h.healthy.Load() != 0 {
				t.Fatalf("not an idle-backoff decision: %+v origin=%d", sample, h.healthy.Load())
			}
			h.backend.release(0)
			outcome(a)
			outcome(b)
			outcome(c)
			r.fills.settle()
			df88Quiet(t, r)
			t.Logf("MA3269 exact denial logical_slots=%d active_alternate_http=%d failed_attempts=%d/%d healthy_upstream=%d", sample[0], sample[1], sample[2], sample[3], h.healthy.Load())
		})
	}
}
