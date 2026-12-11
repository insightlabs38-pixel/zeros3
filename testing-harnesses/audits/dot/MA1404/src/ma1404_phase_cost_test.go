package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestMA1404PhaseCost(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, case0 := range []struct {
		name     string
		n, bytes int
	}{
		{"short-text", 3200, 1024}, {"large-text", 192, 131072}, {"large-raw", 192, 131072},
	} {
		t.Run(case0.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, case0.n)
			for i := range want {
				k := fmt.Sprintf("k/%07d", i)
				if case0.name == "large-raw" {
					want[i] = b4Body(9600+i, case0.bytes)
				} else {
					want[i] = df72Text(9600+i, case0.bytes)
				}
				_, e = s.PutObject("b", k, want[i], "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer ma1404Measure.Store(false)
			for pair := range 3 {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				ma1404MarkNS.Store(0)
				ma1404StageNS.Store(0)
				ma1404VerifyNS.Store(0)
				ma1404VerifyCalls.Store(0)
				ma1404Measure.Store(true)
				t0 := time.Now()
				r, e := repackStore(dir, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
				dt := time.Since(t0)
				ma1404Measure.Store(false)
				mustOK(t, e)
				if r.PacksWritten == 0 {
					t.Fatal("no native rewrite")
				}
				st, e := OpenStore(dir)
				mustOK(t, e)
				v, e := st.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("verification")
				}
				for i := range want {
					if i%7 != 0 {
						continue
					}
					_, data, e := st.GetObject("b", fmt.Sprintf("k/%07d", i))
					mustOK(t, e)
					if !bytes.Equal(data, want[i]) {
						t.Fatal("visible object changed", i)
					}
				}
				mustOK(t, st.Close())
				t.Logf("MA1404 lane=%s pair=%d total=%d mark=%d stage=%d verify=%d verification_calls=%d pack_bytes=%d", case0.name, pair, dt.Nanoseconds(), ma1404MarkNS.Load(), ma1404StageNS.Load(), ma1404VerifyNS.Load(), ma1404VerifyCalls.Load(), r.BytesWritten)
			}
		})
	}
}
