package main

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestDF75SharedOpenAgainstLiveWriter is the F27 probe (R/O live shared open):
// shared opens every 20 ms for ZEROS3_DF75_PROBE seconds against 1 or 8
// writers of 3 KB PUTs, split and txn. Measurement only (env-gated).
func TestDF75SharedOpenAgainstLiveWriter(t *testing.T) {
	secs := df19EnvInt("ZEROS3_DF75_PROBE", 0)
	if secs == 0 {
		t.Skip("set ZEROS3_DF75_PROBE=seconds")
	}
	for _, txn := range []bool{false, true} {
		for _, writers := range []int{1, 8} {
			t.Run(fmt.Sprintf("txn=%v/w=%d", txn, writers), func(t *testing.T) {
				useProductionLayout(t)
				setSmallObjectPolicyForTest(t, true)
				df56Writer(t, txn)
				s, dir := p1cOpen(t)
				var stop atomic.Bool
				var puts atomic.Int64
				done := make(chan struct{}, writers)
				for w := range writers {
					go func() {
						defer func() { done <- struct{}{} }()
						for i := 0; !stop.Load(); i++ {
							if _, err := s.PutObject("b", fmt.Sprintf("w%d/%06d", w, i), p1cBody(i, 3000), "", nil); err != nil {
								t.Error(err)
								return
							}
							puts.Add(1)
						}
					}()
				}
				ok, degraded, other := 0, 0, 0
				var lat []time.Duration
				deadline := time.Now().Add(time.Duration(secs) * time.Second)
				for time.Now().Before(deadline) {
					t0 := time.Now()
					ro, err := OpenStoreShared(dir)
					lat = append(lat, time.Since(t0))
					switch {
					case err == nil:
						ok++
						ro.Close()
					case strings.Contains(err.Error(), "degraded read-only view"):
						degraded++
					default:
						other++
						t.Logf("other: %v", err)
					}
					time.Sleep(20 * time.Millisecond)
				}
				stop.Store(true)
				for range writers {
					<-done
				}
				p50, p99 := df75Pct(lat, 50), df75Pct(lat, 99)
				fmt.Fprintf(os.Stderr, "DF75RO txn=%v writers=%d puts=%d opens=%d ok=%d degraded=%d other=%d open_p50_ms=%.2f open_p99_ms=%.2f\n",
					txn, writers, puts.Load(), ok+degraded+other, ok, degraded, other, p50, p99)
			})
		}
	}
}

func df75Pct(d []time.Duration, p int) float64 {
	if len(d) == 0 {
		return 0
	}
	c := append([]time.Duration(nil), d...)
	for i := range c { // insertion sort: a few hundred samples
		for k := i; k > 0 && c[k] < c[k-1]; k-- {
			c[k], c[k-1] = c[k-1], c[k]
		}
	}
	return float64(c[min(len(c)-1, len(c)*p/100)].Microseconds()) / 1000
}
