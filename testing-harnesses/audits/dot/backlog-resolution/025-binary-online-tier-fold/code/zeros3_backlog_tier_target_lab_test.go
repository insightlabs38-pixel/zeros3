//go:build backloglab

package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogBinaryTierTargets(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"a", "b"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	for i := range 20000 {
		var body [192]byte
		binary.LittleEndian.PutUint64(body[:], uint64(i))
		for j := 8; j < len(body); j++ {
			body[j] = byte(i*37 + j*19)
		}
		key := fmt.Sprintf("k/%08d", i)
		if _, e = backlogLabPut(s, "a", key, body[:], "application/octet-stream"); e != nil {
			t.Fatal(e)
		}
		if i%4 == 0 {
			if _, e = backlogLabPut(s, "b", key, body[:], "application/octet-stream"); e != nil {
				t.Fatal(e)
			}
			body[8] ^= 31
			if _, e = backlogLabPut(s, "a", key, body[:], "application/octet-stream"); e != nil {
				t.Fatal(e)
			}
		}
	}
	// Use the native resolver with ordinary current/history rules. Sharing across the two
	// buckets exercises the hot-wins fold and requested-tier masks.
	pol, e := loadTierPolicy(s.root)
	if e != nil {
		t.Fatal(e)
	}
	pol.rules = append(pol.rules, tierPolicyRule{Scope: "current", Bucket: "a", Prefix: "k/", Tier: "cold"}, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: "k/", Tier: "hot"})
	rs := pol.resolver()
	walk := func(typed bool) map[[32]byte]chunkWant {
		runtime.GC()
		var pre, post runtime.MemStats
		runtime.ReadMemStats(&pre)
		start := time.Now()
		var rr reachabilityResult
		var e error
		var old, own *tierTargets
		var out map[[32]byte]chunkWant
		if typed {
			own = &tierTargets{}
			rr, e = s.reachabilityScanOpts(reachOpts{digestObs: own.digestObserver(rs)})
			out = own.binWant
		} else {
			old = &tierTargets{want: map[string]chunkWant{}}
			rr, e = s.reachabilityScan(false, old.observer(rs))
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&post)
		if e != nil || !rr.OK() {
			t.Fatalf("scan: %v", e)
		}
		if typed {
			for sum, w := range out {
				if v, ok := own.of(sum); !ok || v != w {
					t.Fatal("native lookup differs")
				}
			}
		}
		if !typed {
			out = make(map[[32]byte]chunkWant, len(old.want))
			for hx, w := range old.want {
				sum, e := decodeHexSHA256(hx)
				if e != nil {
					t.Fatal(e)
				}
				out[sum] = w
			}
		}
		t.Logf("typed=%v elapsed=%v allocated=%d mallocs=%d roots=%d+%d digests=%d targets=%d", typed, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, rr.CurrentRootCount, rr.HistoricalRootCount, rr.tbl.len(), len(out))
		return out
	}
	for i := range 3 {
		var a, b map[[32]byte]chunkWant
		if i%2 == 0 {
			a, b = walk(false), walk(true)
		} else {
			b, a = walk(true), walk(false)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatal("target fold differs")
		}
	}
}
