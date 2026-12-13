package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"
)

const ma2498Roots = 120000

func TestMA2498Build(t *testing.T) {
	path := os.Getenv("MA2498_STORE")
	if path == "" {
		t.Fatal("missing store path")
	}
	s, e := OpenStore(path)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	same := []byte("one stable small payload in the owner-sized native verification fixture")
	for i := range ma2498Roots {
		k := fmt.Sprintf("obj-%08d", i)
		d := same
		if i%5 == 0 {
			d = append([]byte("unique small content "), []byte(k)...)
		}
		_, e = s.PutObject("b", k, d, "application/octet-stream", nil)
		mustOK(t, e)
	}
	s.sealSegments()
	mustOK(t, s.Close())
	t.Logf("MA2498 setup roots=%d", ma2498Roots)
}
func TestMA2498Verify(t *testing.T) {
	mode, e := strconv.Atoi(os.Getenv("MA2498_MODE"))
	mustOK(t, e)
	if mode < 0 || mode > 2 {
		t.Fatal("unexpected arm")
	}
	ma2481OnlyWhole = mode == 2
	defer func() { ma2481OnlyWhole = false; ma2481Observe = nil }()
	s, e := OpenStore(os.Getenv("MA2498_STORE"))
	mustOK(t, e)
	defer s.Close()
	var count int
	ma2481Observe = func(r *reachabilityResult) { count = len(r.manifests) }
	start := time.Now()
	v, e := s.Verify(true)
	ns := time.Since(start).Nanoseconds()
	mustOK(t, e)
	if !v.OK() || v.CurrentRootCount != ma2498Roots {
		t.Fatalf("incorrect Verify report: ok=%t count=%d", v.OK(), v.CurrentRootCount)
	}
	if (mode == 2 && count != 0) || (mode < 2 && count != ma2498Roots) {
		t.Fatal("unexpected retained roster", mode, count)
	}
	w, e := json.Marshal(v)
	mustOK(t, e)
	var ru syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ru))
	t.Logf("MA2498 proof mode=%d kept=%d ns=%d HWM_KiB=%d report=%x", mode, count, ns, ru.Maxrss, sha256.Sum256(w))
}
