//go:build df218lab

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/url"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// TestDF218LabFeeds: what a version that changes 20 of 20 000 files costs a feed, and its publication (DF214's scale case, in process).
func TestDF218LabFeeds(t *testing.T) {
	ctx := context.Background()
	if x := os.Getenv("DF218_MANIFEST"); x != "" {
		defer func(a int) { dsManifestFiles = a }(dsManifestFiles)
		fmt.Sscan(x, &dsManifestFiles)
	}
	r := rand.New(rand.NewPCG(1, 2))
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("lake"))
	mustOK(t, s.CreateBucket("tables"))
	n := 20000
	now := map[string][]byte{}
	for i := range n {
		now[fmt.Sprintf("day=%04d/f%d.parquet", i/100, i)] = df214File(r, 20, df214Long("id", int64(i), int64(i+20)))
	}
	df218Set(t, s, "lake", "x/", map[string][]byte{}, now)
	c := df214Take(t, s, "", "lake", "x/")
	series := c.Series
	t0 := time.Now()
	p0, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: "s3://tables/x"})
	mustOK(t, err)
	out := json.NewEncoder(os.Stdout)
	out.Encode(map[string]any{"what": "first publication", "manifest_files": dsManifestFiles, "ms": float64(time.Since(t0).Microseconds()) / 1000, "metadata_bytes": p0.MetaBytes, "written": p0.Written})
	for v := range 9 {
		was := now
		now = maps.Clone(now)
		keys := slices.Sorted(maps.Keys(now))
		kind := []string{"add", "replace", "delete"}[v%3]
		for k := range 20 {
			switch kind {
			case "add":
				now[fmt.Sprintf("day=%04d/new%d-%d.parquet", r.IntN(n/100), v, k)] = df214File(r, 20, df214Long("id", 0, 9))
			case "replace":
				now[keys[r.IntN(len(keys))]] = df214File(r, 20, df214Long("id", 0, 9))
			default:
				delete(now, keys[r.IntN(len(keys))])
			}
		}
		df218Set(t, s, "lake", "x/", was, now)
		c = df214Take(t, s, series, "lake", "x/")
		q := DatasetQuery{Series: series, Generation: c.Generation, Since: fmt.Sprint(c.Generation - 1)}
		modes := []bool{false, true, false, true}
		if os.Getenv("DF218_FAST") != "" {
			modes = []bool{false, false, false, false, false, false}
		} else if os.Getenv("DF218_MANIFEST") != "" {
			modes = nil
		}
		for _, slow := range modes {
			dsFeedSlow = slow
			var b bytes.Buffer
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			t0 := time.Now()
			mustOK(t, s.DatasetChanges(ctx, q, &b, nil))
			el := time.Since(t0)
			runtime.ReadMemStats(&m1)
			out.Encode(map[string]any{"what": kind + ": feed", "slow": slow, "ms": float64(el.Microseconds()) / 1000, "alloc_mb": float64(m1.TotalAlloc-m0.TotalAlloc) / 1e6, "bytes": b.Len()})
		}
		dsFeedSlow = false
		t0 := time.Now()
		p, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: "s3://tables/x"})
		mustOK(t, err)
		out.Encode(map[string]any{"what": kind + ": publication", "manifest_files": dsManifestFiles, "ms": float64(time.Since(t0).Microseconds()) / 1000, "metadata_bytes": p.MetaBytes, "written": p.Written})
	}
}

// TestDF218LabStream: one stream of a plan of a corpus in a stopped store (DF218_STORE, DF218_TREE, DF218_PLAN as a query).
func TestDF218LabStream(t *testing.T) {
	s, err := openStoreWith(os.Getenv("DF218_STORE"), true, true, true)
	mustOK(t, err)
	defer s.Close()
	q, _ := url.ParseQuery(os.Getenv("DF218_PLAN"))
	plan := CorpusPlan{Split: q.Get("split"), Shuffle: q.Get("shuffle"), Seed: q.Get("seed")}
	for range 2 {
		t0 := time.Now()
		var n countWriter
		mustOK(t, s.CorpusStream(context.Background(), CorpusQuery{Tree: os.Getenv("DF218_TREE"), Plan: plan, Count: -1}, &n, nil))
		t.Logf("%s: %d bytes in %v", plan.Shuffle, n.n, time.Since(t0))
	}
}

type countWriter struct{ n int64 }

func (c *countWriter) Write(p []byte) (int, error) { c.n += int64(len(p)); return len(p), nil }
