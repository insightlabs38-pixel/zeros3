package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestLR85Foreground(t *testing.T) {
	mode := os.Getenv("ZS_LR85_POLICY")
	shape := os.Getenv("ZS_LR85_SHAPE")
	corpus := os.Getenv("ZS_LR85_ASSET")
	if mode == "" || shape == "" || corpus == "" {
		t.Skip("set policy, shape, and asset")
	}
	stageLR85Mode = mode
	t.Cleanup(func() { stageLR85Mode = "" })
	asset, err := os.ReadFile(corpus)
	if err != nil || len(asset) < 1<<20 {
		t.Fatal("asset", err, len(asset))
	}
	fixture := stagedFixture139{n: 64 << 10, shape: "authentic", asset: asset}
	const n = 896
	batch, ids := fixture.batch(n)
	srv, signer := newTestServerAndSigner(t)
	store := srv.store
	if mode != "off" && mode != "alone" {
		store.backgroundYield = "adaptive"
	}
	fill := func(path string, payload []byte) {
		t.Helper()
		req, raw, query := mustAuthTestRequest(http.MethodPut, path, payload)
		signTestRequest(t, req, signer, raw, query, payload, time.Now(), nil)
		rr := httptest.NewRecorder()
		srv.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatal(path, rr.Code, rr.Body.String())
		}
	}
	fill("/foreground", nil)
	small := asset[:512<<10]
	fill("/foreground/k", small)
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stageLR85Mark()
		srv.ServeHTTP(w, r)
	}))
	defer httpSrv.Close()
	client := httpSrv.Client()
	const target = "/foreground/k"
	type latency struct {
		arrival time.Time
		elapsed time.Duration
		err     error
	}
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	get := func(arrival time.Time) latency {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, httpSrv.URL+target, nil)
		if e != nil {
			return latency{err: e}
		}
		req.Header.Set("Range", "bytes=65536-69631")
		signTestRequest(t, req, signer, target, "", nil, time.Now(), &signOpts{extraSignedHeaders: []string{"range"}})
		resp, e := client.Do(req)
		if e != nil {
			return latency{err: e}
		}
		data, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil || resp.StatusCode != 206 || !bytes.Equal(data, small[65536:69632]) {
			return latency{err: fmt.Errorf("foreground exactness status %d bytes %d err %v", resp.StatusCode, len(data), e)}
		}
		return latency{arrival, time.Since(arrival), nil}
	}
	if warm := get(time.Now()); warm.err != nil {
		t.Fatal(warm.err)
	}
	type staged struct {
		finish          time.Time
		err             error
		windows, checks int
		yield           time.Duration
		path            string
	}
	stageDone := make(chan staged, 1)
	arrivals := make(chan time.Time, 768)
	results := make(chan latency, 768)
	var clients sync.WaitGroup
	for range 4 {
		clients.Add(1)
		go func() {
			defer clients.Done()
			for at := range arrivals {
				results <- get(at)
			}
		}()
	}
	stageLR85ForegroundAt.Store(0)
	start := time.Now()
	go func() {
		defer close(arrivals)
		if mode == "alone" || shape == "idle" {
			return
		}
		count, step := 320, 750*time.Microsecond
		if shape == "sparse" {
			count, step = 90, 4*time.Millisecond
		}
		for i := 0; i < count; i++ {
			gap := time.Duration(i) * step
			if shape == "burst" {
				gap = time.Duration(i/40)*22*time.Millisecond + time.Duration(i%40)*160*time.Microsecond
			}
			at := start.Add(gap)
			if d := time.Until(at); d > 0 {
				time.Sleep(d)
			}
			arrivals <- at
		}
	}()
	go func() { clients.Wait(); close(results) }()
	if mode == "fgonly" {
		var fg, first []int64
		for r := range results {
			if r.err != nil {
				t.Fatal(r.err)
			}
			fg = append(fg, r.elapsed.Microseconds())
			if r.arrival.Sub(start) < 100*time.Millisecond {
				first = append(first, r.elapsed.Microseconds())
			}
		}
		sort.Slice(fg, func(i, j int) bool { return fg[i] < fg[j] })
		fmt.Printf("LR85\t%s\t%s\t0\t0\t0\t0\t%d\t%d\t%d\t%d\t%d\t-\n",
			mode, shape, len(fg), len(fg), pct85(fg, 50), pct85(fg, 95), pct85(fg, 99))
		sort.Slice(first, func(i, j int) bool { return first[i] < first[j] })
		fmt.Printf("COMMON85\t%s\t%s\t%d\t%d\t%d\t%d\n", mode, shape, len(first), pct85(first, 50), pct85(first, 95), pct85(first, 99))

		return
	}
	b := open139(t)
	go func() {
		comp := newPackCompressor()
		charge, carry := int64(0), int64(0)
		x := staged{}
		read := func(sum [32]byte) ([]byte, error) {
			i, ok := ids[sum]
			if !ok {
				return nil, fmt.Errorf("missing stage part")
			}
			data := fixture.row(i)
			if sha256.Sum256(data) != sum {
				return nil, fmt.Errorf("wrong stage part")
			}
			return data, nil
		}
		pause := func(size int64) error {
			x.windows++
			carry += size
			charge += size
			if carry < 256<<10 {
				return nil
			}
			carry = 0
			x.checks++
			clock := time.Now()
			err := store.yieldBackground(ctx)
			x.yield += time.Since(clock)
			return err
		}
		workers := 2
		if mode == "worker1" {
			workers = 1
		}
		x.err = store.stageRecordsParallel(b, batch, read, func(_ compactCandidate, e error) error { return e }, comp, workers, pause)
		if x.err == nil && charge != int64(n*fixture.n) {
			x.err = fmt.Errorf("stage logical charge %d", charge)
		}
		if x.err == nil {
			var entries []packEntry
			x.path, entries, x.err = b.Finish()
			if x.err == nil && len(entries) != n {
				x.err = fmt.Errorf("stage record count %d", len(entries))
			}
		}
		x.finish = time.Now()
		stageDone <- x
	}()
	x := <-stageDone
	if x.err != nil {
		t.Fatal(x.err)
	}
	var overlap, first []int64
	normal := 0
	for r := range results {
		if r.err != nil {
			t.Fatal(r.err)
		}
		normal++
		if r.arrival.Sub(start) < 100*time.Millisecond {
			first = append(first, r.elapsed.Microseconds())
		}
		if r.arrival.Before(x.finish) {
			overlap = append(overlap, r.elapsed.Microseconds())
		}
	}
	ord := 0
	pack, _, err := verifyPackFileWhile(x.path, func(row packEntry, raw, _ []byte) bool {
		if ord >= len(batch) || row.sha != batch[ord].sum || sha256.Sum256(raw) != row.sha {
			t.Fatal("output changed", ord)
		}
		ord++
		return true
	})
	if err != nil || ord != n {
		t.Fatal("verified", ord, err)
	}
	sort.Slice(overlap, func(i, j int) bool { return overlap[i] < overlap[j] })
	fmt.Printf("LR85\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n",
		mode, shape, x.finish.Sub(start).Microseconds(), x.windows, x.checks, x.yield.Microseconds(),
		normal, len(overlap), pct85(overlap, 50), pct85(overlap, 95), pct85(overlap, 99), pack.id)
	sort.Slice(first, func(i, j int) bool { return first[i] < first[j] })
	fmt.Printf("COMMON85\t%s\t%s\t%d\t%d\t%d\t%d\n", mode, shape, len(first), pct85(first, 50), pct85(first, 95), pct85(first, 99))
}

func pct85(ordered []int64, p int) int64 {
	if len(ordered) == 0 {
		return 0
	}
	return ordered[(len(ordered)*p+99)/100-1]
}
