package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sort"
	"sync"
	"testing"
)

type size282 struct{ requests, records int }

func TestMA282NativeSegmentCohortSizes(t *testing.T) {
	for _, size := range []int{64, 4096, 65536} {
		for _, w := range []int{1, 8, 32, 128} {
			for repeat := range 2 {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				const count = 512
				bodies := make([][]byte, count)
				digests := make([][32]byte, count)
				for i := range bodies {
					d := make([]byte, size)
					if repeat == 0 {
						copy(d, fmt.Sprintf("shape:%08d;", i))
					} else {
						copy(d, fmt.Sprintf("repeat:%08d;", i%8))
					}
					for j := 32; j < size; j++ {
						d[j] = byte(j + j/89)
					}
					bodies[i], digests[i] = d, sha256.Sum256(d)
				}
				var mu sync.Mutex
				var loads []size282
				auditSegCohort282 = func(n, r int) { mu.Lock(); loads = append(loads, size282{n, r}); mu.Unlock() }
				var wg sync.WaitGroup
				fail := make(chan error, w)
				start := make(chan struct{})
				for k := range w {
					wg.Add(1)
					go func(k int) {
						defer wg.Done()
						<-start
						for i := k; i < count; i += w {
							b := bodies[i]
							g, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
							if e != nil || g.seg == nil || g.objSHA256 != digests[i] {
								fail <- fmt.Errorf("digest/seg %d: %v", i, e)
								return
							}
							if _, e = s.commitIngested("b", fmt.Sprintf("c-%d", i), g, "application/octet-stream", nil, putCondition{}); e != nil {
								fail <- e
								return
							}
						}
					}(k)
				}
				close(start)
				wg.Wait()
				close(fail)
				for e := range fail {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				auditSegCohort282 = nil
				seen, large, work, largeWork := 0, 0, 0, 0
				out := make([]int, 0, len(loads))
				for _, o := range loads {
					seen += o.requests
					work += o.records
					if o.records > 64 {
						large++
						largeWork += o.records
					}
					out = append(out, o.records)
				}
				sort.Ints(out)
				if seen != count || len(out) == 0 {
					t.Fatal("unexpected groups", seen, len(out))
				}
				fmt.Printf("MA282 %d %d %d %d %d %d %d %d %d\n", size, w, repeat, len(out), out[len(out)/2], out[len(out)*95/100], out[len(out)-1], large, largeWork)
				fmt.Printf("TOTAL282 %d %d %d %d\n", size, w, repeat, work)
			}
		}
	}
}
