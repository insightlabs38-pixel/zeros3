package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func ma3265Origin(t *testing.T, failures int64) (*remoteStore, *df98Origin, *atomic.Int64) {
	t.Helper()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF98HEDGE0000001")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF98HedgeSecretKeyForZeroS3Tests01234567")
	old, delay := remoteHedge, remoteHedgeFirst
	remoteHedge, remoteHedgeFirst = true, 20*time.Millisecond
	t.Cleanup(func() { remoteHedge, remoteHedgeFirst = old, delay })
	o := &df98Origin{data: bytes.Repeat([]byte("abcd"), 1<<20), hold: map[int64]chan struct{}{}, seen: make(chan int64, 64)}
	attempts := new(atomic.Int64)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var lo, hi int64
		if _, e := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &lo, &hi); e != nil {
			http.Error(w, "bad range", 400)
			return
		}
		if lo > 0 && attempts.Add(1) <= failures {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		o.ServeHTTP(w, r)
	}))
	s := newRemoteStore(remoteConfig{StoreID: "ma3265", Endpoint: web.URL, Bucket: "b", Region: "us-east-1"})
	t.Cleanup(func() { o.release(0); s.close(); web.Close() })
	return s, o, attempts
}
func TestMA3265HedgeRetryTradeoff(t *testing.T) {
	defer ma3265SingleAttempt.Store(false)
	for _, single := range []bool{false, true} {
		for _, recover := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/%v", single, recover), func(t *testing.T) {
				ma3265SingleAttempt.Store(single)
				failures := int64(remoteAttempts)
				if recover {
					failures = 1
				}
				r, o, attempts := ma3265Origin(t, failures)
				size := int64(len(o.data))
				o.holdAt(0)
				defer o.release(0)
				r.prefetch(df98Key, size, [][2]int64{{0, 2 << 20}})
				select {
				case x := <-o.seen:
					if x != 0 {
						t.Fatal("unexpected first origin GET", x)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("owner didn't start")
				}
				off := 16 * remotePageBytes
				response := make(chan error, 1)
				go func() {
					data := make([]byte, 4096)
					e := r.readAt(df98Key, size, data, off, true)
					if e == nil && !bytes.Equal(data, o.data[off:off+int64(len(data))]) {
						e = fmt.Errorf("wrong demand bytes")
					}
					response <- e
				}()
				df98WaitWaits(t, r, 1)
				win := recover && !single
				if win {
					select {
					case e := <-response:
						mustOK(t, e)
					case <-time.After(5 * time.Second):
						t.Fatal("retry should serve before owner")
					}
				} else {
					for due := time.Now().Add(5 * time.Second); r.stats.Failures.Load() == 0; time.Sleep(time.Millisecond) {
						if time.Now().After(due) {
							t.Fatal("failed hedge did not drain")
						}
					}
					select {
					case e := <-response:
						t.Fatalf("failed hedge escaped original fill: %v", e)
					default:
					}
				}
				expected := int64(remoteAttempts)
				if single {
					expected = 1
				} else if recover {
					expected = 2
				}
				if attempts.Load() != expected || r.stats.Hedges.Load() != 1 || r.stats.HedgeBytes.Load() != remotePageBytes {
					t.Fatal("unexpected hedge transport/accounting", attempts.Load(), r.stats.Hedges.Load(), r.stats.HedgeBytes.Load())
				}
				o.release(0)
				if !win {
					select {
					case e := <-response:
						mustOK(t, e)
					case <-time.After(5 * time.Second):
						t.Fatal("owner fallback did not return")
					}
				}
				r.fills.settle()
				df88Quiet(t, r)
				t.Logf("MA3265 exact hedge single=%v transient=%v before_owner=%v transport_attempts=%d hedge_byte_charge=%d", single, recover, win, attempts.Load(), r.stats.HedgeBytes.Load())
			})
		}
	}
}
func TestMA3265NormalDemandKeepsRetry(t *testing.T) {
	ma3265SingleAttempt.Store(true)
	defer ma3265SingleAttempt.Store(false)
	r, o, a := ma3265Origin(t, 1)
	at := remotePageBytes * 16
	got := make([]byte, 4096)
	mustOK(t, r.readAt(df98Key, int64(len(o.data)), got, at, false))
	if !bytes.Equal(got, o.data[at:at+int64(len(got))]) || a.Load() != 2 || r.stats.Hedges.Load() != 0 {
		t.Fatal("ordinary demand retry changed", a.Load())
	}
	t.Log("MA3265 exact ordinary retry=2")
}
