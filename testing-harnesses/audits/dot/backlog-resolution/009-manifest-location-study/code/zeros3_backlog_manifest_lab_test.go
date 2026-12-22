//go:build backloglab

package main

import (
	"fmt"
	"testing"
)

func BenchmarkBacklogManifestCreated(b *testing.B) {
	for _, packed := range []bool{false, true} {
		b.Run(fmt.Sprint(packed), func(b *testing.B) {
			prev := smallObjectSegments
			smallObjectSegments = packed
			defer func() { smallObjectSegments = prev }()
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				b.Fatal(e)
			}
			objs := make([]*objectEntry, 64)
			for i := range objs {
				key := fmt.Sprintf("key-%02d", i)
				_, e = backlogLabPut(s, "b", key, []byte(fmt.Sprintf("source text %d", i)), "text/plain")
				if e != nil {
					b.Fatal(e)
				}
				objs[i], e = s.lookupObject("b", key)
				if e != nil {
					b.Fatal(e)
				}
				_, hit := s.packLookup(objs[i].manifestSHA256)
				if hit != packed {
					b.Fatalf("fixture packed %v, want %v", hit, packed)
				}
			}
			s.purgeReadCaches()
			h := new(packHandles)
			defer h.close()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tm, e := s.manifestCreatedAt(objs[i%len(objs)], h)
				if e != nil || tm.IsZero() {
					b.Fatalf("created time: %v", e)
				}
			}
		})
	}
}
