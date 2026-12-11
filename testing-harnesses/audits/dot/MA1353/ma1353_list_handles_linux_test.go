package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma1353Time(s *Store, obj *objectEntry, h *packHandles) (time.Time, error) {
	if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {
		return sm.man.CreatedAt, nil
	}
	m, e := s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)
	if e != nil {
		h.close()
		return time.Time{}, e
	}
	// Keep only the most recent ordinary successful descriptor.
	// Older references are released before advancing to the next row.
	if len(h.held) > 1 {
		d := h.held[len(h.held)-1]
		for _, old := range h.held[:len(h.held)-1] {
			h.fds.put(old)
		}
		h.held[0] = d
		clear(h.held[1:])
		h.held = h.held[:1]
	}
	return m.CreatedAt, nil
}

func TestMA1353ListManifestHandles(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name        string
		groups, per int
	}{{"clustered", 2, 768}, {"interleaved", 12, 128}} {
		t.Run(lane.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for g := range lane.groups {
				for i := range lane.per {
					id := g*lane.per + i
					if lane.name == "interleaved" {
						id = i*lane.groups + g
					}
					key := fmt.Sprintf("file-%06d", id)
					_, e = s.PutObject("b", key, b4Body(id, 1024), "text/plain", nil)
					mustOK(t, e)
				}
				s.sealSegments()
			}
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			page, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			if len(page.contents) != 1000 {
				t.Fatal("listing did not hit the expected page width")
			}
			beforePacks := len(s.packSnap().packs)
			var want []time.Time
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					s.purgeReadCaches()
					s.fds.purge()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					opens := s.fds.opens.Load()
					var maxHeld int
					got := make([]time.Time, 0, len(page.contents))
					h := &packHandles{fds: &s.fds}
					for _, obj := range page.contents {
						var tm time.Time
						var e error
						if mode == 0 {
							tm, e = s.manifestCreatedAt(obj.entry, h)
						} else {
							tm, e = ma1353Time(s, obj.entry, h)
						}
						if e != nil {
							h.close()
							t.Fatal(e)
						}
						maxHeld = max(maxHeld, len(h.held))
						got = append(got, tm)
					}
					h.close()
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					if mode == 0 && pair == 0 {
						want = got
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatal("verified creation times changed")
					}
					if maxHeld > 1 {
						t.Fatal("retained more than one descriptor")
					}
					t.Logf("MA1353 lane=%s packs=%d pair=%d mode=%d rows=%d wall=%d alloc=%d opens=%d held=%d", lane.name, beforePacks, pair, mode, len(page.contents), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.fds.opens.Load()-opens, maxHeld)
				}
			}
		})
	}
}
