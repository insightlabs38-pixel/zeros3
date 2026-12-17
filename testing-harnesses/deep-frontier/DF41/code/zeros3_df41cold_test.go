//go:build df41

package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// TestDF41ColdAttr prices each delta-coded content of DF41_OPT_STORE against its CDC form in
// DF41_CDC_STORE (the same contents, CDC only), both after the same maintenance chain: stored record
// bytes as the actual pack writer of their tier keeps them (hot DEFLATE or cold LZRC with a pack
// dictionary; dictionaries are pack-level and reported apart). One JSON line per delta to stdout.
func TestDF41ColdAttr(t *testing.T) {
	cdcRoot, optRoot := os.Getenv("DF41_CDC_STORE"), os.Getenv("DF41_OPT_STORE")
	if cdcRoot == "" {
		t.Skip()
	}
	cs, err := OpenStore(cdcRoot)
	mustOK(t, err)
	defer cs.Close()
	os_, err := OpenStore(optRoot)
	mustOK(t, err)
	defer os_.Close()
	mans := map[[32]byte]manifestV1{}
	keys := map[[32]byte]string{}
	refs := map[string]int{}
	mustOK(t, cs.eachLiveManifest(nil, func(lm liveMan) error {
		sha, _ := decodeHexSHA256(lm.man.ObjectSHA256)
		if _, ok := mans[sha]; !ok {
			mans[sha] = lm.man
			seen := map[string]bool{}
			for _, c := range lm.man.Chunks {
				if !seen[c.SHA256] {
					seen[c.SHA256] = true
					refs[c.SHA256]++
				}
			}
		}
		keys[sha] = lm.key
		return nil
	}))
	stored := func(s *Store, sum [32]byte) (int64, string) {
		if loc, ok := s.packLookup(sum); ok {
			return int64(loc.stored), loc.tier.String()
		}
		if n, err := s.casStat(sum); err == nil {
			return n, "loose"
		}
		return -1, "missing"
	}
	done := map[[32]byte]bool{}
	mustOK(t, os_.eachLiveManifest(nil, func(lm liveMan) error {
		sha, _ := decodeHexSHA256(lm.man.ObjectSHA256)
		if done[sha] {
			return nil
		}
		done[sha] = true
		rec, err := os_.authLoad(sha)
		if err != nil || rec == nil || rec.Form != authFormDelta {
			return err
		}
		var delta int64
		tiers := map[string]int{}
		seen := map[[32]byte]bool{}
		for _, p := range rec.Pieces {
			if seen[p.SHA] {
				continue
			}
			seen[p.SHA] = true
			n, tr := stored(os_, p.SHA)
			delta += n
			tiers[tr]++
		}
		man, ok := mans[sha]
		if !ok {
			return fmt.Errorf("content %x missing from the CDC store", sha[:6])
		}
		var cdc, shared int64
		cs2 := map[string]bool{}
		for _, c := range man.Chunks {
			if cs2[c.SHA256] {
				continue
			}
			cs2[c.SHA256] = true
			sum, _ := decodeHexSHA256(c.SHA256)
			n, tr := stored(cs, sum)
			cdc += n
			tiers["cdc:"+tr]++
			if refs[c.SHA256] > 1 {
				shared += n
			}
		}
		b, _ := json.Marshal(map[string]any{"key": lm.key, "sha": hex.EncodeToString(sha[:6]), "size": man.TotalLength, "depth": rec.Depth,
			"bases": len(rec.Bases), "cdc": cdc, "cdc_shared": shared, "delta": delta, "tiers": tiers})
		fmt.Println("DF41_COLD " + string(b))
		return nil
	}))
}
