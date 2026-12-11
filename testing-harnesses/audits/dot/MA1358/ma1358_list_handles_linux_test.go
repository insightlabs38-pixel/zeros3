package main

import (
	"cmp"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma1358Time(s *Store, obj *objectEntry, h *packHandles) (time.Time, error) {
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

func TestMA1358ListChurnControls(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name        string
		groups, per int
	}{{"clustered", 2, 768}, {"interleaved", 72, 22}, {"fd-saturated", 72, 22}, {"fd-limited-clustered", 72, 22}, {"front-scatter", 72, 22}} {
		t.Run(lane.name, func(t *testing.T) {
			if lane.name == "fd-saturated" || lane.name == "fd-limited-clustered" || lane.name == "front-scatter" {
				t.Setenv("ZEROS3_PACK_FDS", "16")
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for g := range lane.groups {
				for i := range lane.per {
					id := g*lane.per + i
					if lane.name == "interleaved" || lane.name == "fd-saturated" {
						id = i*lane.groups + g
					} else if lane.name == "front-scatter" {
						if i == 0 {
							id = g
						} else {
							id = lane.groups + g*(lane.per-1) + i - 1
						}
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
				for slot := range 3 {
					mode := (pair + slot) % 3
					s.purgeReadCaches()
					s.fds.purge()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					opens := s.fds.opens.Load()
					var maxHeld int
					got := make([]time.Time, len(page.contents))
					type key struct {
						index int
						pack  int32
						off   uint64
					}
					var order []key
					grouped := false
					if mode != 0 {
						slots := packFDLimit()
						st := s.packSnap()
						if slots >= 4 && slots <= 32 && len(st.packs) > slots && len(page.contents) >= 256 {
							window := min(len(page.contents), 2*slots)
							crowded := func(at int) bool {
								var first [65]int32
								n := 0
								for _, obj := range page.contents[at : at+window] {
									pos, ok := st.lookup(obj.entry.manifestSHA256)
									if !ok || slices.Contains(first[:n], pos.pack) {
										continue
									}
									first[n] = pos.pack
									n++
									if n > slots {
										return true
									}
								}
								return false
							}
							grouped = crowded(0)
							if grouped && mode == 2 {
								grouped = crowded((len(page.contents) - window) / 2)
							}

						}
					}

					if grouped {
						order = make([]key, len(page.contents))
						for i, obj := range page.contents {
							pos, ok := s.packLookup(obj.entry.manifestSHA256)
							order[i] = key{index: i, pack: -1}
							if ok {
								order[i].pack = pos.pack
								order[i].off = pos.off
							}
						}
						slices.SortFunc(order, func(a, b key) int {
							return cmp.Or(cmp.Compare(a.pack, b.pack), cmp.Compare(a.off, b.off), cmp.Compare(a.index, b.index))
						})
					}
					h := &packHandles{fds: &s.fds}
					for i := range page.contents {
						pos := i
						if grouped {
							pos = order[i].index
						}
						obj := page.contents[pos]
						var tm time.Time
						var e error
						if !grouped {
							tm, e = s.manifestCreatedAt(obj.entry, h)
						} else {
							tm, e = ma1358Time(s, obj.entry, h)
						}
						if e != nil {
							h.close()
							t.Fatal(e)
						}
						maxHeld = max(maxHeld, len(h.held))
						got[pos] = tm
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
					if grouped != (mode != 0 && lane.name == "fd-saturated" || mode == 1 && lane.name == "front-scatter") {
						t.Fatal("unexpected locality gate", lane.name, mode, grouped)
					}
					if maxHeld > 1 {
						t.Fatal("retained more than one descriptor")
					}
					t.Logf("MA1358 lane=%s packs=%d pair=%d mode=%d rows=%d wall=%d alloc=%d opens=%d held=%d grouped=%t", lane.name, beforePacks, pair, mode, len(page.contents), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.fds.opens.Load()-opens, maxHeld, grouped)
				}
			}
		})
	}
}
