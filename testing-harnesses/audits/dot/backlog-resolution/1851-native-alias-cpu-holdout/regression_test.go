package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeAliasCPU1851(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{1024, 4096, 16384} {
		for _, mode := range []string{"alias", "distinct", "late"} {
			if mode != "distinct" && n != 4096 {
				continue
			}
			t.Run(fmt.Sprintf("%d/%s", n, mode), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				ok(e)
				defer s.Close()
				s.writeSnapCatalogs = true
				ok(s.CreateBucket("fixture"))
				ok(s.CreateBucket("basis"))
				for i := range 16 {
					_, e = s.PutObject("basis", fmt.Sprintf("src/%02d", i), src[i*65536:(i+1)*65536], "", nil)
					ok(e)
				}
				fill := func(phase int) {
					var changes []TransactionChange
					for i := range n {
						key := fmt.Sprintf("key/%06d", i)
						if mode == "alias" || mode == "late" && i >= n/2 {
							changes = append(changes, TransactionChange{Copy: fmt.Sprintf("s3://basis/src/%02d", i%8+phase*8), To: "s3://fixture/" + key})
						} else {
							off := (i%8 + phase*8) * 65536
							_, e = s.PutObject("fixture", key, src[off:off+65536], "", nil)
							ok(e)
						}
					}
					if len(changes) > 0 {
						_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
						ok(e)
					}
				}
				fill(0)
				series := newUUIDv7()
				a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "alias", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
				ok(e)
				fill(1)
				b, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
				ok(e)
				c, e := s.snapCatalogAt(a.Members[0].ID)
				ok(e)
				if c == nil {
					t.Fatal("expected native catalog")
				}
				c, e = s.snapCatalogAt(b.Members[0].ID)
				ok(e)
				if c == nil {
					t.Fatal("expected native catalog")
				}
				var want *CaptureDiff
				for trial := range 12 {
					for arm := range 2 {
						stock := (trial+arm)%2 == 0
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						var c0, c1 syscall.Rusage
						ok(syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
						st := time.Now()
						var got *CaptureDiff
						if stock {
							got, e = s.stockCaptureDiff1813(series, a.Generation, fmt.Sprint(b.Generation), 17)
						} else {
							got, e = s.CaptureDiff(series, a.Generation, fmt.Sprint(b.Generation), 17)
						}
						ns := time.Since(st).Nanoseconds()
						ok(syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
						cpu := c1.Utime.Nano() + c1.Stime.Nano() - c0.Utime.Nano() - c0.Stime.Nano()
						runtime.ReadMemStats(&y)
						ok(e)
						if want == nil {
							want = got
						} else if !reflect.DeepEqual(want, got) {
							t.Fatal("exact full native diff mismatch")
						}
						if len(got.Members) != 1 || got.Members[0].Changed != int64(n) {
							t.Fatal("actual change geometry", got)
						}
						t.Logf("n=%d mode=%s stock=%v trial=%d ns=%d cpu=%d alloc=%d needs=%d", n, mode, stock, trial, ns, cpu, y.TotalAlloc-x.TotalAlloc, got.Needs)
					}
				}
				v, e := s.Verify(true)
				ok(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			})
		}
	}
}
