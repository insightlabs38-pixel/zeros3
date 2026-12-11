package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1363ManifestScratch(t *testing.T) {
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
					got := make([]time.Time, 0, len(page.contents))
					h := &packHandles{fds: &s.fds}
					var scratch [4096]byte
					direct := 0
					for _, obj := range page.contents {
						var tm time.Time
						var e error
						if mode == 0 {
							tm, e = s.manifestCreatedAt(obj.entry, h)
						} else {
							var ok bool
							var dst []byte
							if mode == 2 {
								dst = scratch[:]
							}
							tm, ok, e = ma1363Time(s, obj.entry, h, dst)
							if ok {
								direct++
							}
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
					t.Logf("MA1363 lane=%s packs=%d pair=%d mode=%d rows=%d wall=%d alloc=%d opens=%d held=%d direct=%d", lane.name, beforePacks, pair, mode, len(page.contents), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.fds.opens.Load()-opens, maxHeld, direct)
				}
			}
		})
	}
}

// Test-only bounded raw manifest reader. Any nonmatching form or
// unsuccessful read uses the existing verification and fallback.
func ma1363Time(s *Store, obj *objectEntry, h *packHandles, dst []byte) (time.Time, bool, error) {
	if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {
		return sm.man.CreatedAt, false, nil
	}
	h.close()
	st := s.packSnap()
	loc, ok := st.lookup(obj.manifestSHA256)
	if ok && loc.tier == tierHot && loc.codec == packCodecRaw && !s.chunkRetired(obj.manifestSHA256) {
		e := st.locEntry(obj.manifestSHA256, loc)
		head := e.recHdr()
		n := int(head) + int(loc.stored)
		if n <= 4096 {
			if dst == nil {
				dst = make([]byte, n)
			}
			f, err := h.open(st, loc.pack)
			if err == nil {
				buf := dst[:n]
				if _, err = f.ReadAt(buf, int64(loc.off)-head); err == nil && packRecordHeaderOK(buf, e) {
					payload := buf[head:]
					if sha256.Sum256(payload) == obj.manifestSHA256 && isBinaryManifest(payload) {
						m, _, err := decodeBinaryManifestCore(payload, false, false)
						if err == nil {
							h.close()
							return m.CreatedAt, true, nil
						}
					}
				}
			}
		}
	}
	h.close()
	tm, e := s.manifestCreatedAt(obj, h)
	return tm, false, e
}
