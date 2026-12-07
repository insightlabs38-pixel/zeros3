package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

var keep269 []*servedManifest

func TestMA269RetainedBackingHeap(t *testing.T) {
	rows := make([]chunkRef, 16)
	for i := range rows {
		rows[i] = chunkRef{fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), 8}
	}
	for _, width := range []int{64 << 10, 256 << 10} {
		m := buildManifestV1FromRefs(rows, 128, [32]byte{}, "tag", "text/plain", map[string]string{"tail": strings.Repeat("a[]b", width/4)})
		m.ManifestUUID = "00000000-0000-7000-8000-000000000269"
		b, e := json.Marshal(m)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		for r := range 5 {
			for j := range 3 {
				arm := (r + j) % 3
				keep269 = nil
				sm269 = nil
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				a := make([]*servedManifest, 112)
				var capLane, charged int64
				for i := range a {
					if arm == 1 {
						a[i], e = parseServedManifest(b, m.ManifestUUID, h)
					} else {
						a[i], e = parse269(b, m.ManifestUUID, h, 0)
					}
					if e != nil || a[i].chunkCount() != 16 {
						t.Fatal(e)
					}
					capLane += int64(cap(a[i].sums) + 8*cap(a[i].ends))
					charged += a[i].cost
				}
				keep269 = a
				runtime.GC()
				runtime.ReadMemStats(&post)
				fmt.Printf("HEAP269 %d %d %d %d %d %d %d\n", width, r, arm, len(a), capLane, charged, int64(post.HeapAlloc)-int64(pre.HeapAlloc))
			}
		}
	}
	keep269 = nil
	runtime.GC()
}
