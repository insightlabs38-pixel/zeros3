package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"
)

var ma3830Mode int

type ma3860Transport struct {
	base  http.RoundTripper
	slots chan struct{}
	delay time.Duration
}
type ma3860Body struct {
	io.ReadCloser
	once    sync.Once
	release func()
}

func (b *ma3860Body) Read(p []byte) (int, error) {
	n, e := b.ReadCloser.Read(p)
	if e != nil {
		b.once.Do(b.release)
	}
	return n, e
}
func (b *ma3860Body) Close() error { e := b.ReadCloser.Close(); b.once.Do(b.release); return e }
func (t *ma3860Transport) CloseIdleConnections() {
	if x, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		x.CloseIdleConnections()
	}
}
func (t *ma3860Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	select {
	case t.slots <- struct{}{}:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	release := func() { <-t.slots }
	timer := time.NewTimer(t.delay)
	select {
	case <-timer.C:
	case <-r.Context().Done():
		timer.Stop()
		release()
		return nil, r.Context().Err()
	}
	res, e := t.base.RoundTrip(r)
	if e != nil {
		release()
		return res, e
	}
	res.Body = &ma3860Body{ReadCloser: res.Body, release: release}
	return res, nil
}
func TestMA3860TailOverlap(t *testing.T) {
	oldRD, oldHedge, oldA := remoteReadahead, remoteHedge, remoteAdaptive
	oldMem := remoteCacheBytes
	remoteReadahead, remoteHedge, remoteAdaptive = false, false, false
	remoteCacheBytes = 2 << 20
	defer func() {
		remoteReadahead, remoteHedge, remoteAdaptive = oldRD, oldHedge, oldA
		remoteCacheBytes = oldMem
		ma3830Mode = 0
	}()
	page := remotePageBytes
	sz := int64(5 << 20)
	big := [2]int64{0, 2 << 20}
	far := [2]int64{3 << 20, (3 << 20) + page}
	little := [2]int64{4 << 20, (4 << 20) + 2*page}
	plan := [][2]int64{big, far, little}
	for _, parallel := range []int{1, 4} {
		for _, correct := range []bool{false, true} {
			rounds := 7
			if testRace {
				rounds = 2
			}
			for j := range rounds {
				for a := range 3 {
					mode := (a + j) % 3
					t.Run(fmt.Sprintf("slots%d-correct%t-round%d-arm%d", parallel, correct, j, mode), func(t *testing.T) {
						ma3830Mode = mode
						r, o := df88RemoteStore(t, int(sz), "")
						base := r.http.Transport
						if base == nil {
							base = http.DefaultTransport
						}
						throttle := &ma3860Transport{base: base, slots: make(chan struct{}, parallel), delay: 10 * time.Millisecond}
						r.http.Transport = throttle
						r.prefetch(df88Key, sz, slices.Clone(plan))
						time.Sleep(2 * time.Millisecond)
						begin := time.Now()
						demand := func(x [2]int64) {
							got := make([]byte, x[1]-x[0])
							mustOK(t, r.readAt(df88Key, sz, got, x[0], true))
							if !bytes.Equal(got, o.data[x[0]:x[1]]) {
								t.Fatal("exact demand changed")
							}
						}
						if correct {
							demand(little)
							demand(far)
						} else {
							demand([2]int64{0, page})
						}
						ns := time.Since(begin).Nanoseconds()
						r.fills.settle()
						bytes, gets := r.stats.GetBytes.Load(), o.gets.Load()
						wb, wg := int64(49152), int64(2)
						if !correct {
							wb, wg = 16384, 1
							switch mode {
							case 1:
								wb, wg = 65536, 3
							case 2:
								wb, wg = 32768, 2
							}
						}
						if bytes != wb || gets != wg {
							t.Fatalf("drained wire %d/%d want %d/%d", bytes, gets, wb, wg)
						}
						r.close()
						df88Quiet(t, r)
						if len(throttle.slots) != 0 {
							t.Fatal("origin slots leaked")
						}
						t.Logf("MA3860 price slots=%d correct=%t round=%d arm=%d ns=%d bytes=%d gets=%d", parallel, correct, j, mode, ns, bytes, gets)
					})
				}
			}
		}
	}
	t.Log("MA3860 exact: all demanded bytes and drained origin accounting")
}
