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
	"testing"
	"time"
)

func ma3780Read(t *testing.T) int64 {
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

func TestMA3780Open(t *testing.T) {
	base := os.Getenv("MA3780_ROOT")
	size, rounds := "large", 2
	if testRace {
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
	t.Logf("MA3780 fixture bytes=%d sha=%x journal=%x", len(checkpoint), proof, journal)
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
					runtime.GC()
					logical := ma3780Read(t)
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					s, e := OpenStore(d)
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					read := ma3780Read(t) - logical
					mustOK(t, e)
					if s.ns.gen == nil {
						t.Fatal("chosen archive was not adopted")
					}
					pageLimit := s.ns.gen.cache.limit
					if (pageLimit == 0) != (cap == "0") {
						t.Fatal("native cache branch changed")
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
					t.Logf("MA3780 price cache=%s r=%d arm=%d ns=%d alloc=%d read=%d pageLimit=%d", cap, r, a, elapsed, after.TotalAlloc-before.TotalAlloc, read, pageLimit)
				}
			}
		})
	}
	t.Run("footer", func(t *testing.T) {
		v := bytes.Clone(checkpoint)
		v[len(v)-1] ^= 1
		p := filepath.Join(t.TempDir(), "bad-footer.zck")
		mustOK(t, os.WriteFile(p, v, 0600))
		f, e := os.Open(p)
		mustOK(t, e)
		defer f.Close()
		g, stock, e := openNSGen(f, nil)
		mustOK(t, e)
		want := stock()
		if err := g.verifyAndCheckUncached(); want == nil || err == nil || err.Error() != want.Error() {
			t.Fatal("full digest priority changed")
		}
	})
	t.Log("MA3780 exact: actual checkpoint adopted, suffix scope exact, no journal or checkpoint changes")
}
