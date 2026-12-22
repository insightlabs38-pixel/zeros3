//go:build backloglab

package main

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func backlogBucketMap(n int) *Store {
	s := new(Store)
	s.buckets = make(map[string]*bucketEntry, n)
	now := time.Unix(1680000000, 0)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("bucket-%06d", i)
		s.buckets[name] = &bucketEntry{name: name, createdAt: now}
	}
	return s
}

func BenchmarkBacklogBucketList(b *testing.B) {
	for _, n := range []int{8, 128, 4096, 16384} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := backlogBucketMap(n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if len(s.ListBuckets()) != n {
					b.Fatal("size")
				}
			}
		})
	}
}

func BenchmarkBacklogBucketHeadWithList(b *testing.B) {
	for _, n := range []int{128, 4096, 16384} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := backlogBucketMap(n)
			var count atomic.Uint64
			stop, started := make(chan struct{}), make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
					}
					if len(s.ListBuckets()) != n {
						panic("size")
					}
					if count.Add(1) == 1 {
						close(started)
					}
				}
			}()
			<-started
			samples := make([]int64, b.N)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				time.Sleep(100 * time.Microsecond)
				t := time.Now()
				if e := s.HeadBucket("bucket-000000"); e != nil {
					b.Fatal(e)
				}
				samples[i] = time.Since(t).Nanoseconds()
			}
			b.StopTimer()
			close(stop)
			wg.Wait()
			sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
			b.ReportMetric(float64(samples[(len(samples)-1)*95/100]), "p95-ns")
			b.ReportMetric(float64(samples[(len(samples)-1)*99/100]), "p99-ns")
			b.ReportMetric(float64(count.Load()), "lists")
		})
	}
}
