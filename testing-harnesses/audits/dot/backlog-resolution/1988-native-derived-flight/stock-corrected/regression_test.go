package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeDerivedFlight1988(t *testing.T) {
	root := "/tmp/zs-resume/studies/1988/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256 string
		Bytes        int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	const workers = 12
	stock := os.Getenv("ZS_DOT_DERIVED_EXPECT") == "stock"
	expected := int64(1)
	if stock {
		expected = workers
	}
	waitMisses := func(t *testing.T, c *repReadCache, calls *atomic.Int64) {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for (!stock && c.misses.Load() < workers) || (stock && calls.Load() < workers) {
			if time.Now().After(deadline) {
				t.Fatal("workers didn't reach parse boundary")
			}
			runtime.Gosched()
		}
	}
	for _, x := range rows {
		t.Run(x.Name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, x.Name+".sst"))
			if e != nil || len(body) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != x.SHA256 {
				t.Fatal("actual SST source")
			}
			store := map[repSSID][]byte{}
			recipe, _, stat, e := repSSEncode(bytes.NewReader(body), int64(len(body)), repSSOptions{Form: repSSFormBlocks, Limits: repStructuredSSTLimits()}, func(_ string, id repSSID, p []byte) error {
				if sha256.Sum256(p) != id {
					return fmt.Errorf("component identity")
				}
				if _, yes := store[id]; !yes {
					store[id] = bytes.Clone(p)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			get := func(id repSSID) ([]byte, error) {
				p, yes := store[id]
				if !yes {
					return nil, fmt.Errorf("missing component")
				}
				return p, nil
			}
			var whole bytes.Buffer
			if e = repSSDecode(&whole, recipe, get, repStructuredSSTLimits()); e != nil || !bytes.Equal(whole.Bytes(), body) {
				t.Fatal("actual SST exact whole", e)
			}
			cache := newRepReadCache(96 << 20)
			id := sha256.Sum256(recipe)
			var calls atomic.Int64
			gate, goNow := make(chan struct{}), make(chan struct{})
			var wg sync.WaitGroup
			errc := make(chan error, workers)
			results := make([]*repSSIndexed, workers)
			runtime.GC()
			var m1, m2 runtime.MemStats
			runtime.ReadMemStats(&m1)
			start := time.Now()
			for i := range workers {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					<-goNow
					c := &repCall{ID: id, env: &repEnv{Cache: cache}}
					v, e := repDerivedOf(c, func() (*repSSIndexed, int64, error) {
						calls.Add(1)
						<-gate
						r, e := repSSParseRecipe(recipe, repStructuredSSTLimits())
						if e != nil {
							return nil, 0, e
						}
						z := repSSIndex(r)
						return z, z.retained(len(recipe)), nil
					})
					if e != nil {
						errc <- e
						return
					}
					results[j] = v
					off := int64(j) * int64(len(body)) / workers
					n := min(int64(4096), int64(len(body))-off)
					var w bytes.Buffer
					_, e = repSSdecodeIndexed(&w, v, func(_ int, id repSSID) ([]byte, error) { return get(id) }, off, n, repStructuredSSTLimits())
					if e != nil || !bytes.Equal(w.Bytes(), body[off:off+n]) {
						errc <- fmt.Errorf("concurrent exact SST range %d: %v", j, e)
					}
				}(i)
			}
			close(goNow)
			waitMisses(t, cache, &calls)
			close(gate)
			wg.Wait()
			close(errc)
			for e := range errc {
				t.Error(e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&m2)
			distinct := map[*repSSIndexed]bool{}
			for _, r := range results {
				distinct[r] = true
			}
			if calls.Load() != expected || len(distinct) != int(expected) {
				t.Fatal("flight count", calls.Load(), len(distinct), expected)
			}
			t.Logf("actual name=%s blocks=%d bytes=%d recipe=%d cacheCost=%d builds=%d distinct=%d elapsed=%s allocated=%d", x.Name, stat.Blocks, len(body), len(recipe), cache.cost, calls.Load(), len(distinct), elapsed, m2.TotalAlloc-m1.TotalAlloc)
		})
	}
	// Errors never populate the durable cache; a later valid parse can succeed. Oversize results can be
	// shared during one wave but are not retained after all requests complete.
	type thing struct{ n int }
	for _, mode := range []string{"error", "oversize"} {
		t.Run(mode, func(t *testing.T) {
			cache := newRepReadCache(1024)
			id := sha256.Sum256([]byte(mode))
			var calls atomic.Int64
			gate := make(chan struct{})
			goNow := make(chan struct{})
			var wg sync.WaitGroup
			var v [workers]*thing
			errc := make(chan error, workers)
			for i := range workers {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					<-goNow
					c := &repCall{ID: id, env: &repEnv{Cache: cache}}
					z, e := repDerivedOf(c, func() (*thing, int64, error) {
						calls.Add(1)
						<-gate
						if mode == "error" {
							return nil, 0, fmt.Errorf("pure metadata parse refusal")
						}
						return &thing{j}, 1024, nil
					})
					if mode == "error" && e == nil || mode == "oversize" && e != nil {
						errc <- fmt.Errorf("unexpected result %v", e)
					}
					v[j] = z
				}(i)
			}
			close(goNow)
			waitMisses(t, cache, &calls)
			close(gate)
			wg.Wait()
			close(errc)
			for e := range errc {
				t.Error(e)
			}
			if calls.Load() != expected {
				t.Fatal("wave count", calls.Load(), expected)
			}
			if cache.getDerived(id) != nil {
				t.Fatal("failed or oversize retained")
			}
			c := &repCall{ID: id, env: &repEnv{Cache: cache}}
			z, e := repDerivedOf(c, func() (*thing, int64, error) { calls.Add(1); return &thing{123}, 1, nil })
			if e != nil || z.n != 123 || calls.Load() != expected+1 {
				t.Fatal("fresh retry", z, e, calls.Load())
			}
		})
	}
	// Cancellation of an individual waiter doesn't kill the active leader.
	if !stock {
		cache := newRepReadCache(4096)
		id := sha256.Sum256([]byte("cancel"))
		gate, entered, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			_, _ = repDerivedOf(&repCall{ID: id, env: &repEnv{Cache: cache}}, func() (*thing, int64, error) { close(entered); <-gate; return &thing{7}, 1, nil })
		}()
		<-entered
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, e := repDerivedOf(&repCall{ID: id, env: &repEnv{Cache: cache, replayCtx: ctx}}, func() (*thing, int64, error) { return nil, 0, fmt.Errorf("waiter shouldn't build") })
		if !errors.Is(e, context.Canceled) {
			t.Fatal("waiter cancel", e)
		}
		close(gate)
		<-done
		v, e := repDerivedOf(&repCall{ID: id, env: &repEnv{Cache: cache}}, func() (*thing, int64, error) { return nil, 0, fmt.Errorf("leader wasn't cached") })
		if e != nil || v.n != 7 {
			t.Fatal("leader preserved", v, e)
		}
	}
}
