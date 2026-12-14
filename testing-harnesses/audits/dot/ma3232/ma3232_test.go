package main

import (
	"fmt"
	"slices"
	"testing"
)

func ma3232Mixed(s *Store) *Store {
	r := ma3227Scale(s, 1)
	r.buckets["other"] = &bucketEntry{}
	outside := ma3227Scale(s, 8)
	for _, u := range outside.uploads {
		id := "else/" + u.uploadID
		r.uploads[id] = &multipartUpload{bucket: "other", key: "else/" + u.key, uploadID: id, createdAt: u.createdAt}
	}
	return r
}
func TestMA3232ExactHint(t *testing.T) {
	for label, s := range ma3224Fixtures(t) {
		for _, mixed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", label, mixed), func(t *testing.T) {
				q := ma3227Scale(s, 6)
				if mixed {
					q = ma3232Mixed(s)
				}
				a, ok := ma3227New(q, "b", 4<<20, nil)
				if !ok {
					t.Fatal("uncached base")
				}
				b, ok := ma3232New(q, "b", 4<<20, nil)
				if !ok || a.keys != b.keys || a.charged != b.charged || !slices.Equal(a.rows, b.rows) {
					t.Fatal("roster changed byte identity")
				}
				if _, ok := ma3232New(q, "b", a.charged-1, nil); ok {
					t.Fatal("hint overrode budget")
				}
				for _, key := range []string{"", "tenant-00/a", "tenant-03/src", "zz"} {
					for _, n := range []int{1, 32, 1000} {
						ma3224Exact(t, q, b, key, "", n)
					}
				}
				t.Logf("MA3232 exact rows=%d total=%d", len(a.rows), len(q.uploads))
			})
		}
	}
}
func BenchmarkMA3232HeaderCapacity(b *testing.B) {
	for label, s := range ma3224Fixtures(b) {
		for _, mixed := range []bool{false, true} {
			q := ma3227Scale(s, 6)
			if mixed {
				q = ma3232Mixed(s)
			}
			for _, hint := range []bool{false, true} {
				b.Run(fmt.Sprintf("%s/%v/%v", label, mixed, hint), func(b *testing.B) {
					b.ReportAllocs()
					held := int64(0)
					for i := 0; i < b.N; i++ {
						f := ma3227New
						if hint {
							f = ma3232New
						}
						a, ok := f(q, "b", 4<<20, nil)
						if !ok {
							b.Fatal("hint path rejected")
						}
						held += ma3227Held
						ma3224Sink = len(a.rows)
					}
					b.ReportMetric(float64(held)/float64(b.N), "lock-ns/op")
				})
			}
		}
	}
}
