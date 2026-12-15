package main

import (
	"container/heap"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma3542Compare(a, b *multipartUpload) int {
	if a.createdAt.Before(b.createdAt) {
		return -1
	}
	if a.createdAt.After(b.createdAt) {
		return 1
	}
	return strings.Compare(a.uploadID, b.uploadID)
}

type ma3542Heap []*multipartUpload

func (h ma3542Heap) Len() int           { return len(h) }
func (h ma3542Heap) Less(i, j int) bool { return ma3542Compare(h[i], h[j]) > 0 }
func (h ma3542Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ma3542Heap) Push(x any)        { *h = append(*h, x.(*multipartUpload)) }
func (h *ma3542Heap) Pop() any {
	a := *h
	i := len(a) - 1
	v := a[i]
	a[i] = nil
	*h = a[:i]
	return v
}

func ma3542Pick(s *Store, rule *multipartExpiryRule, now time.Time, probe int) []*multipartUpload {
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -rule.Days)
	s.mu.Lock()
	defer s.mu.Unlock()
	h := make(ma3542Heap, 0, maxMultipartExpiryPerPass)
	seen := 0
	for _, up := range s.uploads {
		if up.bucket != rule.Bucket || !strings.HasPrefix(up.key, rule.Prefix) || !up.createdAt.Before(cutoff) {
			continue
		}
		seen++
		if len(h) < maxMultipartExpiryPerPass {
			heap.Push(&h, up)
		} else if ma3542Compare(up, h[0]) < 0 {
			h[0] = up
			heap.Fix(&h, 0)
		}
		if probe > 0 && seen >= probe {
			break
		}
	}
	return h
}

func TestMA3542ExpiryBacklogAgeTradeoff(t *testing.T) {
	rounds := 8
	if os.Getenv("MA3542_RACE") == "1" {
		rounds = 2
	}
	const n = 65536
	now := time.Unix(1760000000, 0).UTC().Truncate(24 * time.Hour)
	rule := &multipartExpiryRule{Bucket: "target", Prefix: "tmp/", Days: 2}
	cutoff := now.AddDate(0, 0, -2)
	order := [][3]int{{0, 1, 2}, {1, 2, 0}, {2, 1, 0}, {0, 2, 1}, {1, 0, 2}, {2, 0, 1}, {0, 1, 2}, {2, 1, 0}}
	for shape := 0; shape < 3; shape++ {
		s := &Store{uploads: make(map[string]*multipartUpload, n)}
		want := map[string]bool{}
		var ordered []*multipartUpload
		for i := range n {
			id := fmt.Sprintf("fixture-%06d", i)
			bucket, key := "target", "tmp/part"
			at, size := cutoff.Add(-time.Hour), 1<<10
			switch shape {
			case 1:
				if i%64 != 0 {
					bucket = "foreign"
				}
			case 2:
				if i >= 100 {
					at = cutoff
				}
			}
			if i%256 == 0 && at.Before(cutoff) {
				at = cutoff.Add(-45 * 24 * time.Hour)
				size = 256 << 10
			}
			up := &multipartUpload{uploadID: id, bucket: bucket, key: key, createdAt: at, parts: map[int]*multipartPart{1: {size: int64(size)}}}
			s.uploads[id] = up
			if bucket == "target" && at.Before(cutoff) {
				want[id] = true
				ordered = append(ordered, up)
			}
		}
		slices.SortFunc(ordered, ma3542Compare)
		expected := min(len(ordered), maxMultipartExpiryPerPass)
		fromOracle := map[string]bool{}
		for _, m := range ordered[:expected] {
			fromOracle[m.uploadID] = true
		}
		for r := 0; r < rounds; r++ {
			for _, mode := range order[r] {
				st := time.Now()
				var got []*multipartUpload
				switch mode {
				case 0:
					got = s.eligibleMultipartExpiry(rule, now, maxMultipartExpiryPerPass)
				case 1:
					got = ma3542Pick(s, rule, now, 512)
				case 2:
					got = ma3542Pick(s, rule, now, 0)
				}
				ns := time.Since(st).Nanoseconds()
				if len(got) != expected {
					t.Fatal("selection did not fill the cap when work existed")
				}
				var size int64
				overdue := 0
				seen := map[string]bool{}
				for _, u := range got {
					if !want[u.uploadID] || seen[u.uploadID] || mode == 2 && !fromOracle[u.uploadID] {
						t.Fatal("selection contains wrong or duplicate upload")
					}
					seen[u.uploadID] = true
					size += u.parts[1].size
					if u.createdAt.Before(cutoff.Add(-30 * 24 * time.Hour)) {
						overdue++
					}
				}
				t.Logf("MA3542 price shape=%d r=%d mode=%d ns=%d selected=%d overdue=%d logicalBytes=%d", shape, r, mode, ns, len(got), overdue, size)
			}
		}
	}
	t.Log("MA3542 exact: strict eligibility, no duplicates, cap and bounded oldest oracle")
}
