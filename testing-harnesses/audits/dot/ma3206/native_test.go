package main

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

func FuzzMA3206AnchoredSnapshots(f *testing.F) {
	type shape struct {
		ix   *snapshotIndex
		keys []string
	}
	var shapes [2]shape
	for n, p := range []string{strings.Repeat("a", 260) + "雪/", strings.Repeat("λ", 269) + "//"} {
		keys := make([]string, 4096)
		for i := range keys {
			suffix := []string{"a", "é", "α", "雪", "😀", "z", "<", "?"}[i%8]
			keys[i] = fmt.Sprintf("%s%04d/%s", p, i, suffix)
		}
		sort.Strings(keys)
		entries := make([]snapshotEntryV1, len(keys))
		for i, k := range keys {
			entries[i].Key = k
		}
		got := &snapshotIndex{}
		if !got.packSessionKeys(entries) {
			f.Fatal("test did not construct the anchor arena", n)
		}
		shapes[n] = shape{got, keys}
		f.Add(uint8(n), keys[0])
		f.Add(uint8(n), keys[2817])
		f.Add(uint8(n), keys[len(keys)-1])
		f.Add(uint8(n), p)
		f.Add(uint8(n), p[:255])
		f.Add(uint8(n), p+"2817/zzzz")
		f.Add(uint8(n), p+"0000/\x00")
		f.Add(uint8(n), strings.Repeat("z", 550))
	}
	f.Fuzz(func(t *testing.T, shapeID uint8, k string) {
		if len(k) > 4096 {
			t.Skip()
		}
		x := shapes[int(shapeID)%len(shapes)]
		want := sort.SearchStrings(x.keys, k)
		hit := want < len(x.keys) && x.keys[want] == k
		idx, yes := x.ix.find(k)
		if idx != want || hit != yes {
			t.Fatalf("packed rank mismatch idx %d/%d found %v/%v", idx, want, yes, hit)
		}
	})
}
