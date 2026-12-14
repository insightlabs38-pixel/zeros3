package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
)

var ma3227Held int64

type ma3227Header struct {
	key, id   string
	initiated time.Time
}

func ma3227New(s *Store, bucket string, budget int, snapshotHook func()) (ma3224Arena, bool) {
	if budget < 0 || budget > 4<<20 {
		return ma3224Arena{}, false
	}
	const rowSize = int(unsafe.Sizeof(ma3224Row{}))
	size := 0
	headers := make([]ma3227Header, 0, min(128, budget/rowSize))
	ok := func() bool {
		s.mu.Lock()
		lockStart := time.Now()
		defer func() { ma3227Held = time.Since(lockStart).Nanoseconds(); s.mu.Unlock() }()
		if s.buckets[bucket] == nil {
			return false
		}
		for _, u := range s.uploads {
			if u.bucket != bucket {
				continue
			}
			for _, n := range []int{len(u.key), len(u.uploadID), rowSize} {
				if n > budget-size {
					return false
				}
				size += n
			}
			headers = append(headers, ma3227Header{u.key, u.uploadID, u.createdAt})
		}
		return true
	}()
	if !ok {
		return ma3224Arena{}, false
	}
	if snapshotHook != nil {
		snapshotHook()
	}
	slices.SortFunc(headers, func(a, b ma3227Header) int { return cmp.Or(cmp.Compare(a.key, b.key), cmp.Compare(a.id, b.id)) })
	var keys strings.Builder
	keys.Grow(size - len(headers)*rowSize)
	rows := make([]ma3224Row, len(headers))
	for i, h := range headers {
		a := keys.Len()
		keys.WriteString(h.key)
		k := keys.Len()
		keys.WriteString(h.id)
		rows[i] = ma3224Row{uint32(a), uint32(k), uint32(keys.Len()), h.initiated}
	}
	return ma3224Arena{keys.String(), rows, size}, true
}
func TestMA3227CapturedSnapshot(t *testing.T) {
	for label, s := range ma3224Fixtures(t) {
		t.Run(label, func(t *testing.T) {
			a, ok := ma3227New(s, "b", 4<<20, nil)
			if !ok {
				t.Fatal("family rejected")
			}
			for _, key := range []string{"", "a", "same/猫<&", "src/", "zzzz"} {
				for _, id := range []string{"", "custom-0", "zz"} {
					for _, n := range []int{1, 8, 32, 1000} {
						ma3224Exact(t, s, a, key, id, n)
					}
				}
			}
			if _, ok := ma3227New(s, "b", a.charged-1, nil); ok {
				t.Fatal("budget bypass")
			}
			target := &multipartUpload{bucket: "b", key: "!new", uploadID: "new"}
			captured, ok := ma3227New(s, "b", 4<<20, func() {
				s.mu.Lock()
				defer s.mu.Unlock()
				s.uploads[target.uploadID] = target
			})
			if !ok || a.keys != captured.keys || !slices.Equal(a.rows, captured.rows) {
				t.Fatal("post-capture mutation changed returned snapshot")
			}
			later, ok := ma3227New(s, "b", 4<<20, nil)
			got, _, _, _ := later.page("", "", 1)
			if !ok || len(got) != 1 || got[0].Key != target.key {
				t.Fatal("fresh capture missed new row")
			}
			t.Logf("MA3227 exact pages=60 snapshot mutation rejected label=%s", label)
		})
	}
}
func ma3227Scale(s *Store, tenants int) *Store {
	out := &Store{buckets: map[string]*bucketEntry{"b": {}}, uploads: make(map[string]*multipartUpload, len(s.uploads)*tenants)}
	for i := 0; i < tenants; i++ {
		p := fmt.Sprintf("tenant-%02d/", i)
		for _, u := range s.uploads {
			id := p + u.uploadID
			out.uploads[id] = &multipartUpload{bucket: "b", key: p + u.key, uploadID: id, createdAt: u.createdAt}
		}
	}
	return out
}
func BenchmarkMA3227Capture(b *testing.B) {
	for label, origin := range ma3224Fixtures(b) {
		for _, scale := range []int{1, 6} {
			s := ma3227Scale(origin, scale)
			for _, split := range []bool{false, true} {
				b.Run(fmt.Sprintf("%s/%d/%v", label, scale, split), func(b *testing.B) {
					b.ReportAllocs()
					held := int64(0)
					for j := 0; j < b.N; j++ {
						var a ma3224Arena
						var ok bool
						if split {
							a, ok = ma3227New(s, "b", 4<<20, nil)
						} else {
							a, ok = ma3224New(s, "b", 4<<20)
						}
						if !ok {
							b.Fatal("capture rejected", len(s.uploads), scale)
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
