package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strconv"
	"testing"
	"time"
)

// DF77 harness (env-gated). A store built by TestDF69Build, checkpointed with
// `zeros3 namespace-checkpoint`, then given a journal suffix by TestDF77Suffix:
//
//	ZEROS3_DF77_STORE=dir ZEROS3_DF77_SUFFIX=n [ZEROS3_DF77_SEED=s] go test -run TestDF77Suffix
//
// The suffix overwrites existing keys (with history), deletes some, adds new
// ones and repeats a few, in random key order across the whole table.
func TestDF77Suffix(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF77_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF77_STORE")
	}
	n, _ := strconv.Atoi(os.Getenv("ZEROS3_DF77_SUFFIX"))
	seed, _ := strconv.ParseInt(os.Getenv("ZEROS3_DF77_SEED"), 10, 64)
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off") // keep the published checkpoint where it is
	s, err := OpenStore(dir)
	mustOK(t, err)
	var keys []string
	for after := ""; ; {
		page, err := s.ListObjectsV2("b", "", "", after, 1000)
		mustOK(t, err)
		for _, o := range page.contents {
			keys = append(keys, o.key)
		}
		if !page.truncated {
			break
		}
		after = keys[len(keys)-1]
	}
	r := rand.New(rand.NewSource(seed))
	body := make([]byte, 200)
	for i := range n {
		copy(body, fmt.Sprintf("s%d", i))
		switch x := r.Intn(10); {
		case x < 6 && len(keys) > 0: // overwrite (archives the previous version)
			mustOK2(s.PutObject("b", keys[r.Intn(len(keys))], body, "text/plain", nil))
		case x < 8 && len(keys) > 0: // delete
			k := keys[r.Intn(len(keys))]
			if err := s.DeleteObject("b", k); err != nil && err != errNoSuchKey {
				t.Fatal(err)
			}
		default: // new key
			k := fmt.Sprintf("dir%03d/new-%08d", r.Intn(97), i)
			mustOK2(s.PutObject("b", k, body, "text/plain", nil))
			keys = append(keys, k)
		}
	}
	mustOK(t, s.Close())
}

// TestDF77Open times read-only opens (checkpoint on/off) of ZEROS3_DF77_STORE,
// interleaved, and reports medians, allocations and the generation's page reads.
func TestDF77Open(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF77_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF77_STORE")
	}
	rounds, _ := strconv.Atoi(os.Getenv("ZEROS3_DF77_ROUNDS"))
	rounds = max(rounds, 5)
	times := map[bool][]time.Duration{}
	allocs := map[bool]uint64{}
	var reads int64
	var overlay int
	for range rounds {
		for _, ck := range []bool{true, false} {
			if m := os.Getenv("ZEROS3_DF77_MODE"); m != "" && m != strconv.FormatBool(ck) {
				continue
			}
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			t0 := time.Now()
			s, err := openStore(dir, false, ck)
			d := time.Since(t0)
			mustOK(t, err)
			runtime.ReadMemStats(&m1)
			times[ck] = append(times[ck], d)
			allocs[ck] = m1.Mallocs - m0.Mallocs
			if ck && s.ns.gen != nil {
				reads, overlay = s.ns.gen.reads.Load(), s.ns.overlayLen()
			}
			s.Close()
		}
	}
	for _, ck := range []bool{true, false} {
		ts := times[ck]
		if len(ts) == 0 {
			continue
		}
		sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
		t.Logf(`{"ckpt":%v,"median_ms":%.2f,"min_ms":%.2f,"allocs":%d}`, ck, ts[len(ts)/2].Seconds()*1e3, ts[0].Seconds()*1e3, allocs[ck])
	}
	t.Logf(`{"gen_page_reads":%d,"overlay_rows":%d}`, reads, overlay)
}

// BenchmarkDF77Find compares the page scan (find) with the materializing
// reference on the cached pages of ZEROS3_DF77_STORE's generation, for
// present keys and absent keys next to them, in random order.
func BenchmarkDF77Find(b *testing.B) {
	dir := os.Getenv("ZEROS3_DF77_STORE")
	if dir == "" {
		b.Skip()
	}
	s, err := openStore(dir, false, true)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	t := s.ns.obj
	var keys []string
	for it := t.iter(""); it.ok; it.next() {
		keys = append(keys, string(it.key))
	}
	r := rand.New(rand.NewSource(1))
	r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for _, mode := range []string{"hit", "miss"} {
		probe := keys
		if mode == "miss" {
			probe = make([]string, len(keys))
			for i, k := range keys {
				probe[i] = k[:len(k)-1] + "~"
			}
		}
		for _, impl := range []string{"find", "ref"} {
			b.Run(mode+"/"+impl, func(b *testing.B) {
				i := 0
				for b.Loop() {
					k := probe[i%len(probe)]
					i++
					pg, err := t.page(t.pageFor(k))
					if err != nil {
						b.Fatal(err)
					}
					p, _ := nsParsePage(pg)
					if impl == "find" {
						_, _, err = p.find(k)
					} else {
						_, _, err = df77FindRef(p, k)
					}
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
