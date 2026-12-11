package main

// DF74 end-to-end GET harness (env-gated): ranges inside objects of at least
// 8 KiB, so stores of small objects can be measured too. It uses only store
// APIs present in the DF74 baseline, so the same file builds into both arms.

import (
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"
)

// TestDF74Ranges opens ZEROS3_DF74_GET_STORE read-only and reads one random
// 4 KiB range from each object of at least 8 KiB, ZEROS3_DF74_GET_ROUNDS times
// (warm), reporting CPU, wall and latency percentiles per round.
func TestDF74Ranges(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF74_GET_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF74_GET_STORE")
	}
	s, err := openStoreWith(dir, false, true, false)
	mustOK(t, err)
	defer s.Close()
	ns, err := s.snapshotNamespace()
	mustOK(t, err)
	var keys []string
	sizes := map[string]int64{}
	for _, e := range ns {
		if e.entry.size >= 8<<10 {
			keys = append(keys, e.key)
			sizes[e.key] = e.entry.size
		}
	}
	slices.Sort(keys)
	for round := range df19EnvInt("ZEROS3_DF74_GET_ROUNDS", 3) {
		r := rand.New(rand.NewPCG(uint64(round), 74))
		var lat []time.Duration
		c0, w0 := df72CPU(), time.Now()
		for _, k := range keys {
			off := int64(r.IntN(int(sizes[k] - 4096)))
			t0 := time.Now()
			_, _, b, err := s.GetObjectRange("b", k, byteRange{start: off, end: off + 4095})
			mustOK(t, err)
			if len(b) != 4096 {
				t.Fatalf("range %d bytes", len(b))
			}
			lat = append(lat, time.Since(t0))
		}
		w, c := time.Since(w0), df72CPU()-c0
		p := df72Pct(lat)
		t.Logf(`{"objects":%d,"round":%d,"wall_ms":%.1f,"cpu_ms":%.1f,"p50_us":%.1f,"p99_us":%.1f}`, len(keys), round,
			float64(w.Microseconds())/1e3, float64(c.Microseconds())/1e3, float64(p[0].Nanoseconds())/1e3, float64(p[1].Nanoseconds())/1e3)
	}
}
