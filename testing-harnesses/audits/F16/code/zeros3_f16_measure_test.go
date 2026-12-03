//go:build f16cost

package main

// TestF16Measure runs TestF16Cost's read workload on an existing engine store (for example one moved
// to the cold tier by code/cold_rebalance.sh). Env: F16_CORPUS, F16_FAMILY, F16_STORE, F16_OUT,
// F16_LANE, F16_LABEL.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestF16Measure(t *testing.T) {
	dir, out, lane := os.Getenv("F16_STORE"), os.Getenv("F16_OUT"), os.Getenv("F16_LANE")
	if dir == "" || out == "" || lane == "" {
		t.Skip("set F16_STORE, F16_OUT, F16_LANE")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	puts := f16Inputs(t)
	rec := map[string]any{"family": os.Getenv("F16_FAMILY"), "lane": lane, "label": os.Getenv("F16_LABEL"), "go": runtime.Version()}
	keys := map[string]bool{}
	sums := map[string][32]byte{}
	for _, p := range puts {
		keys[p.key] = true
		sums[p.key] = sha256.Sum256(p.bytes(t))
	}
	rec["objects"], rec["keys"] = len(puts), len(keys)
	_, _ = time.Now, slices.Sort[[]string]
	measure := func(stage string) {
		st := map[string]any{}
		runtime.GC()
		hb := f16Heap()
		t1 := time.Now()
		s := f16Open(t, dir, lane, false)
		st["open_s"] = time.Since(t1).Seconds()
		st["open_heap_delta"] = int64(f16Heap()) - int64(hb)
		var head, get, neg []time.Duration
		ks := make([]string, 0, len(keys))
		for k := range keys {
			ks = append(ks, k)
		}
		slices.Sort(ks)
		for _, k := range ks {
			ts := time.Now()
			if _, _, err := s.HeadObject("b", k); err != nil {
				t.Fatal(err)
			}
			head = append(head, time.Since(ts))
		}
		for i := 0; i < 2000 && i < len(ks)*4; i++ {
			k := fmt.Sprintf("%s.absent%d", ks[i%len(ks)], i)
			ts := time.Now()
			if _, _, err := s.HeadObject("b", k); err == nil {
				t.Fatal("absent key found")
			}
			neg = append(neg, time.Since(ts))
		}
		var getBytes int64
		for _, k := range ks {
			ts := time.Now()
			_, data, err := s.GetObject("b", k)
			if err != nil {
				t.Fatal(err)
			}
			get = append(get, time.Since(ts))
			if sha256.Sum256(data) != sums[k] {
				t.Fatalf("%s: content mismatch", k)
			}
			getBytes += int64(len(data))
		}
		t2 := time.Now()
		listed, after := 0, ""
		for {
			pg, err := s.ListObjectsV2("b", "", "", after, 1000)
			if err != nil {
				t.Fatal(err)
			}
			listed += len(pg.contents)
			if !pg.truncated {
				break
			}
			after = pg.lastConsumedKey
		}
		st["list_s"], st["listed"] = time.Since(t2).Seconds(), listed
		st["head_p50_us"], st["head_p99_us"] = f16Pct(head, 0.5), f16Pct(head, 0.99)
		st["neg_p50_us"], st["neg_p99_us"] = f16Pct(neg, 0.5), f16Pct(neg, 0.99)
		st["get_p50_us"], st["get_p99_us"], st["get_bytes"] = f16Pct(get, 0.5), f16Pct(get, 0.99), getBytes
		st["warm_heap"] = f16Heap()
		s.Close()
		rec[stage] = st
	}
	measure("read")
	j, _ := json.Marshal(rec)
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(j, '\n'))
	f.Close()
	t.Logf("%s", j)
	_ = fmt.Sprint
}
