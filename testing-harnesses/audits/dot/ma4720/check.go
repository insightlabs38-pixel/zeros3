package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"maps"
	"runtime"
	"testing"
	"time"
)

func TestMA4720PersistedPrimaryMetadata(t *testing.T) {
	for _, extra := range []int{0, 1024} {
		t.Run(fmt.Sprint(extra), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("b"))
			const records = 65536
			b, e := s.newPackBuilder(tierCold, nil, records)
			must(e)
			var live []byte
			var refs []chunkRef
			buf := make([]byte, 128)
			for i := range records {
				binary.LittleEndian.PutUint64(buf, uint64(i+1))
				sum := sha256.Sum256(buf)
				b.addEncoded(sum, len(buf), buf, packCodecRaw)
				if i < 64 {
					live = append(live, buf...)
					refs = append(refs, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(buf))})
				}
			}
			file, entries, e := b.Finish()
			must(e)
			if len(entries) != records {
				t.Fatal("no wide physical pack")
			}
			if _, e = s.publishPack(tierCold, file, entries); e != nil {
				t.Fatal(e)
			}
			m := md5.Sum(live)
			man := buildManifestV1FromRefs(refs, int64(len(live)), sha256.Sum256(live), hex.EncodeToString(m[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "b", key: "refs", man: man})
			must(e)
			for i := range extra {
				if _, e = s.PutObject("b", fmt.Sprintf("roots/%d", i), []byte(fmt.Sprintf("small root %d", i)), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.Close()
			s = nil
			_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			must(e)
			oldResident := locResidentRecords
			locResidentRecords = 3000
			t.Cleanup(func() { locResidentRecords = oldResident })
			s, e = openStoreWith(root, true, true, false)
			must(e)
			s.locMergeWait()
			persisted := 0
			for _, ix := range s.packSnap().levels {
				if ix.run != nil {
					persisted++
				}
			}
			if persisted == 0 {
				t.Fatal("missing persisted locator level")
			}
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatalf("incomplete roots %+v", rr.Issues)
			}
			state := s.packSnap()
			old := func() map[string]bool {
				out := map[string]bool{}
				for _, u := range packUsagesForState(state, rr.liveSet()) {
					if u.LiveManifestRecords > 0 {
						out[u.ID] = true
					}
				}
				return out
			}
			direct := func() map[string]bool {
				out := map[string]bool{}
				for _, sum := range rr.manTbl.keys {
					loc, ok := state.lookup(sum)
					if !ok || state.isGone(uint32(loc.pack)) {
						continue
					}
					p := state.packs[loc.pack]
					if !p.open && loc.codec != packCodecDict && loc.codec != packCodecNativeDict {
						out[p.id] = true
					}
				}
				return out
			}
			batch := func() map[string]bool {
				out := map[string]bool{}
				matches := make([]*locRec, len(rr.manTbl.keys))
				state.bestMany(rr.manTbl.keys, matches)
				for _, r := range matches {
					if r == nil {
						continue
					}
					loc := r.loc()
					if state.isGone(uint32(loc.pack)) {
						continue
					}
					p := state.packs[loc.pack]
					if !p.open && loc.codec != packCodecDict && loc.codec != packCodecNativeDict {
						out[p.id] = true
					}
				}
				return out
			}
			want := old()
			if !maps.Equal(want, batch()) {
				t.Fatal("batch metadata set differs")
			}
			if len(want) == 0 || state.distinct() < records || !maps.Equal(want, direct()) {
				t.Fatal("invalid or different residency fixture")
			}
			arms := []func() map[string]bool{old, direct, batch, old}
			for round := range 5 {
				for i := range 4 {
					arm := (round + i) % 4
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					at := time.Now()
					for range 16 {
						if !maps.Equal(want, arms[arm]()) {
							t.Fatal("metadata residence changed")
						}
					}
					took := time.Since(at)
					runtime.ReadMemStats(&y)
					t.Logf("MA4720 roots=%d locators=%d persisted=%d pack_ids=%d round=%d arm=%d ns=%d allocated=%d", len(rr.manTbl.keys), state.distinct(), persisted, len(want), round, arm, took.Nanoseconds(), y.TotalAlloc-x.TotalAlloc)
				}
			}
		})
	}
}
