package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogManRep344(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 9<<20 {
		t.Fatal(e)
	}
	for _, size := range []int{1024, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const n = 1024
			bodies := make([][]byte, n)
			wanted := map[[32]byte][]byte{}
			for i := range bodies {
				off := (1 << 20) + i*size
				bodies[i] = bytes.Clone(raw[off : off+size])
				body := bodies[i]
				ent, e := seal199Put(s, "b", fmt.Sprintf("k/%04d", i), body, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
				_, p, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || sha256.Sum256(p) != ent.manifestSHA256 {
					t.Fatal("exact native manifest", e)
				}
				wanted[ent.manifestSHA256] = p
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			p0, r0, b0 := s.packTotals()
			rr, e := s.reachabilityScan(false, nil)
			if e != nil || !rr.OK() {
				t.Fatal("native complete mark", e)
			}
			live := rr.liveSet()
			st := s.packSnap()
			data := map[[32]byte][]byte{}
			var batch []compactCandidate
			byPack := map[string]int{}
			var rawLogical, storedManifestCost int64
			for sum, loc := range st.primaries() {
				if st.packs[loc.pack].open || !live.hasManifest(*sum) {
					continue
				}
				want, ok := wanted[*sum]
				if !ok {
					t.Fatal("unexpected live manifest digest")
				}
				p, e := st.readPacked(*sum, loc)
				if e != nil || !bytes.Equal(p, want) {
					t.Fatal("exact original pack manifest", e)
				}
				data[*sum] = p
				batch = append(batch, compactCandidate{sum: *sum, size: int64(len(p))})
				byPack[st.packs[loc.pack].id]++
				rawLogical += int64(len(p))
				storedManifestCost += int64(loc.stored) + st.packs[loc.pack].recordBytes()
			}
			if len(batch) != n {
				t.Fatal("fixture expected all actual inline manifests", len(batch), n)
			}
			worst := 0
			for _, n := range byPack {
				worst = max(worst, n)
			}
			read := func(k [32]byte) ([]byte, error) {
				p, ok := data[k]
				if !ok {
					return nil, fmt.Errorf("unknown exact source")
				}
				return p, nil
			}
			p, entries, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
			if e != nil {
				t.Fatal(e)
			}
			dup, e := s.publishPack(tierHot, p, entries)
			if e != nil {
				t.Fatal("verified replica pack", e)
			}
			st = s.packSnap()
			paired := 0
			for sum, want := range data {
				seen := map[string]bool{}
				for _, loc := range st.appendLocs(nil, sum) {
					if seen[st.packs[loc.pack].id] {
						continue
					}
					p, e := st.readPacked(sum, loc)
					if e != nil || !bytes.Equal(p, want) {
						t.Fatal("exact both native copies", e)
					}
					seen[st.packs[loc.pack].id] = true
				}
				if len(seen) >= 2 {
					paired++
				}
			}
			if paired != n {
				t.Fatal("replicated directory diversity", paired, n)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep with extra copies", e, v.Issues)
			}
			// Current collector is deliberately not a multi-copy manifest policy:
			// observe whether ordinary archive placement sheds redundant records.
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			_, _, b2 := s.packTotals()
			st = s.packSnap()
			remain := 0
			for k := range data {
				var ids = map[string]bool{}
				for _, loc := range st.appendLocs(nil, k) {
					ids[st.packs[loc.pack].id] = true
				}
				if len(ids) >= 2 {
					remain++
				}
			}
			for i, body := range bodies {
				ent, m, e := s.headServed("b", fmt.Sprintf("k/%04d", i))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, body) {
					t.Fatal("native exact original", i, e)
				}
			}
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep after ordinary cleanup", e, v.Issues)
			}
			t.Logf("object_bytes=%d roots=%d native_packs=%d native_records=%d initial_pack_bytes=%d actual_manifest_logical=%d original_manifest_stored_plus_index=%d source_manifest_packs=%d largest_single_pack_manifest_roots=%d actual_replica_pack_bytes=%d verified_two_distinct_packs=%d after_ordinary_cleanup_pack_bytes=%d remaining_two_copy_manifests=%d", size, n, p0, r0, b0, rawLogical, storedManifestCost, len(byPack), worst, dup.size, paired, b2, remain)
		})
	}
}
