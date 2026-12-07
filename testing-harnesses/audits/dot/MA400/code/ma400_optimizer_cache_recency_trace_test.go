package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
)

func TestMA400CacheRecencyTrace(t *testing.T) {
	defer func() { ma400Recency = nil }()
	for _, wide := range []bool{false, true} {
		lab := df24Lab(t)
		if wide {
			for family := range 12 {
				v := b5Text(uint64(400+family), 100<<10)
				key := fmt.Sprintf("family%03d", family)
				for rev := range 3 {
					lab.put(key, v)
					v = b5Mutate(v, uint64(4000+family*3+rev), 12)
				}
			}
			lab.reclaim()
		}
		for i, phase := range []string{"cold", "warm", "edited", "warm-edit"} {
			if phase == "edited" {
				lab.put("doc", b5Mutate(b5Text(241, 300<<10), 4006, 12))
				lab.reclaim()
			}
			var mu sync.Mutex
			byPath := map[string]int{}
			reads, touches := map[byte]int{}, map[byte]int{}
			total, repeat := 0, 0
			ma400Recency = func(name string, kind byte, touch bool) {
				mu.Lock()
				defer mu.Unlock()
				total++
				if byPath[name] > 0 {
					repeat++
				}
				byPath[name]++
				if touch {
					touches[kind]++
				} else {
					reads[kind]++
				}
			}
			result := df24Optimize(t, lab, OptimizePolicy{})
			ma400Recency = nil
			if i > 0 && phase != "edited" && result.Reuse.OptionHits == 0 {
				t.Fatal("fixture never warmed")
			}
			for _, k := range slices.Sorted(maps.Keys(reads)) {
				t.Logf("MA400 by_kind wide %t phase %s kind %c reads %d touches %d", wide, phase, k, reads[k], touches[k])
			}
			t.Logf("MA400 wide %t phase %s recency_calls %d unique %d repeats %d options %d written %d", wide, phase, total, len(byPath), repeat, result.Reuse.OptionHits, result.Reuse.Written)
		}
	}
}
