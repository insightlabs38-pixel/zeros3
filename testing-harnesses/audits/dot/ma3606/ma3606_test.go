package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3606SnapshotPricing(t *testing.T) {
	defer ma3590Detach.Store(false)
	defer ma3594Preflight.Store(0)
	defer ma3606DelayAlloc.Store(false)
	for _, n := range []int{512, 2048, 10000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			up := &multipartUpload{bucket: "b", key: "key", uploadID: "id", parts: map[int]*multipartPart{}, contentType: "test/bytes", metadata: map[string]string{"x": "y"}}
			s := &Store{uploads: map[string]*multipartUpload{"id": up}}
			var want []completedPart
			for i := 1; i <= n; i++ {
				etag := fmt.Sprintf("%032x", i)
				up.parts[i] = &multipartPart{partNumber: i, etag: etag, size: minMultipartPartSize}
				want = append(want, completedPart{PartNumber: i, ETag: `"` + etag + `"`})
			}
			for _, shape := range []string{"valid", "bad-first", "bad-eighth", "bad-thirtysecond", "bad-thirtythird", "missing-last", "undersize-before-bad"} {
				t.Run(shape, func(t *testing.T) {
					in := append([]completedPart(nil), want...)
					var old *multipartPart
					if shape == "bad-first" {
						in[0].ETag = "wrong"
					}
					if shape == "bad-eighth" {
						in[7].ETag = "wrong"
					}
					if shape == "bad-thirtysecond" {
						in[31].ETag = "wrong"
					}
					if shape == "bad-thirtythird" {
						in[32].ETag = "wrong"
					}
					if shape == "missing-last" {
						in[n-1].PartNumber = n + 1
					}
					if shape == "undersize-before-bad" {
						old = up.parts[1]
						v := *old
						v.size = 1
						up.parts[1] = &v
						defer func() { up.parts[1] = old }()
						in[n-1].ETag = "wrong"
					}
					ma3590Detach.Store(false)
					expected, ct, meta, e := s.ma3590CompletionSnapshot("b", "key", "id", in)
					expectedErr := fmt.Sprint(e)
					count, rounds := 64, 5
					if os.Getenv("MA3606_RACE") == "1" {
						count, rounds = 4, 1
					}
					for r := 0; r < rounds; r++ {
						seq := []int{0, 1, 2, 3, 4}
						if r%2 != 0 {
							seq = []int{4, 3, 2, 1, 0}
						}
						for _, m := range seq {
							ma3590Detach.Store(m >= 1 && m <= 3)
							ma3594Preflight.Store([]uint32{0, 32, 32, 32, 0}[m])
							ma3606DelayAlloc.Store(m >= 2 && m <= 3)
							ma3590LockNS.Store(0)
							var a, b runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&a)
							t0 := time.Now()
							var got []*multipartPart
							var typ string
							var rt map[string]string
							var er error
							for k := 0; k < count; k++ {
								got, typ, rt, er = s.ma3590CompletionSnapshot("b", "key", "id", in)
							}
							ns := time.Since(t0).Nanoseconds()
							runtime.ReadMemStats(&b)
							if fmt.Sprint(er) != expectedErr || typ != ct || !reflect.DeepEqual(got, expected) || !reflect.DeepEqual(rt, meta) {
								t.Fatal("completion snapshot/error precedence changed")
							}
							t.Logf("MA3606 price n=%d shape=%s r=%d mode=%d ns=%d lock=%d count=%d alloc=%d", n, shape, r, m, ns, ma3590LockNS.Load(), count, b.TotalAlloc-a.TotalAlloc)
						}
					}
				})
			}
		})
	}
	t.Log("MA3606 exact: current method pointer snapshots and request/error precedence")
}

func TestMA3606SignedDetachedShort(t *testing.T) {
	// Force the experiment's wide branch on a bounded, real signed
	// fixture; the actual crossover remains independently priced at 512.
	ma3594Preflight.Store(2)
	ma3606DelayAlloc.Store(true)
	ma3590Minimum.Store(1)
	ma3590Detach.Store(true)
	defer func() {
		ma3590Minimum.Store(0)
		ma3590Detach.Store(false)
		ma3594Preflight.Store(0)
		ma3606DelayAlloc.Store(false)
	}()
	t.Run("sign-surface", TestMultipart_HappyPath_TwoParts_GetHeadRangeCopy)
	t.Run("durable-replace", TestMultipart_Crash_G2_ReplacePartThenRestartThenComplete)
	t.Run("racing-replacement", TestMultipart_Concurrency_CompleteRacingUploadPartIsRaceFree)
	t.Log("MA3606 exact: detached signed complete, replacement and concurrency controls")
}
