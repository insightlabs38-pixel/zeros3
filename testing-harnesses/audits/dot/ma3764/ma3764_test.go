package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ma3764On bool
var ma3764Hits atomic.Int64

func ma3764Read(t *testing.T) int64 {
	b, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, l := range strings.Split(string(b), "\n") {
		if x, ok := strings.CutPrefix(l, "rchar:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
			mustOK(t, e)
			return n
		}
	}
	t.Fatal("rchar unavailable")
	return 0
}

func TestMA3764Open(t *testing.T) {
	defer func() { ma3764On = false }()
	base := os.Getenv("MA3764_ROOT")
	size, rounds := "large", 5
	if os.Getenv("MA3764_RACE") == "1" {
		size, rounds = "small", 1
	}
	seed := filepath.Join(base, "ma3716", "tmp", "seed-"+size, "archive")
	if _, e := os.Stat(seed); e != nil {
		seed = filepath.Join(base, "ma3688", "tmp", "seed-"+size, "archive")
	}
	d := t.TempDir()
	if _, e := os.Stat(seed); e == nil {
		copyTreeT(t, seed, d)
	} else {
		useProductionLayout(t)
		s, e := OpenStore(d)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("b"))
		keys, width := 192, 32
		if size == "large" {
			keys, width = 512, 64
		}
		for i := 0; i < keys; i++ {
			for j := 0; j <= width; j++ {
				_, e := s.PutObject("b", fmt.Sprintf("archives/%04d", i), []byte(fmt.Sprintf("real-version-%d", j)), "text/plain", nil)
				mustOK(t, e)
			}
		}
		s.ns.wg.Wait()
		mustOK(t, s.nsPublishNow(1))
		s.ns.wg.Wait()
		mustOK(t, s.Close())
	}
	p := filepath.Join(d, "journal", "namespace-v4.zck")
	checkpoint, e := os.ReadFile(p)
	mustOK(t, e)
	journal := sha256.Sum256(journalBytes(t, d))
	proof := sha256.Sum256(checkpoint)
	t.Logf("MA3764 fixture bytes=%d sha=%x journal=%x", len(checkpoint), proof, journal)
	var oracle *HistoryPruneResult
	keep := 1
	for _, cap := range []string{"0", "16"} {
		t.Run("cap-"+cap, func(t *testing.T) {
			t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", cap)
			for r := 0; r < rounds; r++ {
				arms := []int{0, 1, 2}
				if r%2 != 0 {
					arms = []int{2, 1, 0}
				}
				for _, a := range arms {
					ma3764On = a == 1
					runtime.GC()
					ma3764Hits.Store(0)
					logical := ma3764Read(t)
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					s, e := OpenStore(d)
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					read := ma3764Read(t) - logical
					mustOK(t, e)
					if s.ns.gen == nil {
						t.Fatal("chosen archive was not adopted")
					}
					used := ma3764Hits.Load()
					expect := int64(0)
					if a == 1 && cap == "0" {
						expect = 1
					}
					if used != expect {
						t.Fatalf("unexpected verification route used=%d want=%d", used, expect)
					}
					got, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "archives/0000", KeepLast: &keep})
					mustOK(t, e)
					mustOK(t, s.Close())
					if oracle == nil {
						oracle = &got
					}
					if got.HistoricalSelected < 15 || !reflect.DeepEqual(*oracle, got) || sha256.Sum256(journalBytes(t, d)) != journal {
						t.Fatal("reopened scope or journal differs")
					}
					now, e := os.ReadFile(p)
					mustOK(t, e)
					if !bytes.Equal(now, checkpoint) {
						t.Fatal("checkpoint replaced during read-only reopen")
					}
					t.Logf("MA3764 price cache=%s r=%d arm=%d ns=%d alloc=%d read=%d fused=%d", cap, r, a, elapsed, after.TotalAlloc-before.TotalAlloc, read, used)
				}
			}
		})
	}
	t.Log("MA3764 exact: actual checkpoint adopted, suffix scope exact, no journal or checkpoint changes")
}
