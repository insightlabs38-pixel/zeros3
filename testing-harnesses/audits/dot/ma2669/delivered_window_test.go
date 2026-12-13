package main

import (
	"fmt"
	"testing"
)

func TestMA2669RestoreDeliveryWindowFollowsLaunchBoundary(t *testing.T) {
	if (*restoreDeliveryWindow)(nil).contains("head") {
		t.Fatal("point restore inherited state")
	}
	for _, width := range []int{1, 2, 8, 64} {
		w := newRestoreDeliveryWindow(width)
		const turns = 240
		last := map[string]int{}
		for k := 0; k < turns; k++ {
			w.begin(k)
			// That entry launched only once k-width completed. Its negotiation
			// can need the later generations and none of the earlier ones.
			for j := 0; j < turns; j++ {
				d := fmt.Sprintf("d:%d", j)
				previous, seen := last[d]
				expect := seen && previous > k-width
				if w.contains(d) != expect {
					t.Fatalf("width=%d k=%d digest=%s got=%v want=%v", width, k, d, w.contains(d), expect)
				}
			}
			for j := 0; j < 4; j++ {
				d := fmt.Sprintf("d:%d", (k*17+j*13)%turns)
				if w.contains(d) {
					continue
				}
				w.add(d)
				w.add(d)
				last[d] = k
			}
			if len(w.have) > width*4 {
				t.Fatal("retention exceeded live plan width")
			}
		}
	}
}

var ma2669DeliverySink int

func BenchmarkMA2669DeliveredDigestRetention(b *testing.B) {
	const objects, digests, width = 4096, 32, 8
	keys := make([][]string, objects)
	for k := range keys {
		for j := 0; j < digests; j++ {
			keys[k] = append(keys[k], fmt.Sprintf("%064x", k*digests+j))
		}
	}
	b.Run("old_all", func(b *testing.B) {
		b.ReportAllocs()
		b.ReportMetric(objects*digests, "peak-digests")
		for i := 0; i < b.N; i++ {
			d := map[string]bool{}
			for _, keys := range keys {
				for _, sha := range keys {
					if !d[sha] {
						d[sha] = true
					}
				}
			}
			ma2669DeliverySink = len(d)
		}
	})
	b.Run("window", func(b *testing.B) {
		b.ReportAllocs()
		b.ReportMetric(width*digests, "peak-digests")
		for i := 0; i < b.N; i++ {
			d := newRestoreDeliveryWindow(width)
			for k, keys := range keys {
				d.begin(k)
				for _, sha := range keys {
					if !d.contains(sha) {
						d.add(sha)
					}
				}
			}
			ma2669DeliverySink = len(d.have)
		}
	})
}
