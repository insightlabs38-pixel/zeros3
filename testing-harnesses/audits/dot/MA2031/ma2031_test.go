package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestMA2031PassiveLinkRateDuringBusyPeriods(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "changing-shared-link", 8, 0)
	var sh ma2031Shaper
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == http.MethodGet && q.Header.Get("Range") != "" {
			time.Sleep(25 * time.Millisecond)
			w = &ma2031Writer{w, &sh}
		}
		df38Forward(w, q, r.url)
	}))
	defer proxy.Close()
	df38Repoint(t, dir, proxy.URL)
	closeRemoteStore(dir)
	rs, e := remoteStoreFor(dir)
	if e != nil {
		t.Fatal(e)
	}
	items, e := imageRemoteInventory(dir)
	if e != nil {
		t.Fatal(e)
	}
	var size int64
	var key string
	for _, k := range slices.Sorted(maps.Keys(items)) {
		if items[k].entry.Size > size {
			size = items[k].entry.Size
			key = k
		}
	}
	if size < 640<<10 {
		t.Fatal("need ordinary remote body")
	}
	var ref bytes.Buffer
	if e = rs.stream(context.Background(), key, size, func() io.Writer { ref.Reset(); return &ref }); e != nil {
		t.Fatal(e)
	}
	if sha256.Sum256(ref.Bytes()) != items[key].entry.SHA256 {
		t.Fatal("source digest")
	}
	sh.rate.Store(40 << 20)
	warm := make([]byte, 512<<10)
	if e = rs.readAt(key, size, warm, 0, false); e != nil || !bytes.Equal(warm, ref.Bytes()[:len(warm)]) {
		t.Fatal("warm exact range")
	}
	df80Idle(t, rs)
	var wg sync.WaitGroup
	done := make(chan struct{})
	errs := make(chan error, 4)
	for worker := range 4 {
		wg.Go(func() {
			u := make([]byte, 512<<10)
			off := int64((worker * 27791) % len(u))
			for {
				select {
				case <-done:
					return
				default:
				}
				if e := rs.readAt(key, size, u, off, false); e != nil || !bytes.Equal(u, ref.Bytes()[off:off+int64(len(u))]) {
					errs <- fmt.Errorf("exact signed range %d %v", worker, e)
					return
				}
			}
		})
	}
	for _, rate := range []int64{40, 8, 40} {
		sh.rate.Store(rate << 20)
		prev := sh.sent.Load()
		begin := time.Now()
		for sample := range 6 {
			time.Sleep(250 * time.Millisecond)
			now := time.Now()
			sent := sh.sent.Load()
			rs.link.mu.Lock()
			stock, epoch, updates, inflight := rs.link.bw, rs.link.ma2031Rate, rs.link.ma2031Updates, rs.link.inflight
			rs.link.mu.Unlock()
			t.Logf("MA2031 row ceiling_mib_s=%d sample=%d wire_mib_s=%.2f stock_mib_s=%.2f epoch_mib_s=%.2f updates=%d inflight=%d",
				rate, sample, float64(sent-prev)/1048576/now.Sub(begin).Seconds(), stock/1048576, epoch/1048576, updates, inflight)
			prev, begin = sent, now
		}
	}
	close(done)
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
}
