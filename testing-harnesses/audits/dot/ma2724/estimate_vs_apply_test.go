package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestMA2724RepackEstimateVersusPhysical(t *testing.T) {
	for _, lane := range []string{"compressed-logical-target", "three-tiers", "surviving-duplicate", "raw-control"} {
		t.Run(lane, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			t.Cleanup(func() { s.Close() })
			refs := map[string]bool{}
			payload := map[[32]byte][]byte{}
			var duplicate []byte
			count := 8
			if lane == "three-tiers" {
				count = 3
			}
			if lane == "surviving-duplicate" {
				count = 1
			}
			if lane == "raw-control" {
				count = 4
			}
			for i := 0; i < count; i++ {
				level := tierHot
				if lane == "three-tiers" {
					level = tier(i)
				}
				var comp *packCompressor
				if lane == "compressed-logical-target" {
					comp = newPackCompressor()
				}
				b, e := s.newPackBuilder(level, comp, 4)
				mustOK(t, e)
				for j := 0; j < 4; j++ {
					body := genRandomBytes(int64(272400+i*4+j), 4096+(i%3)*128+j)
					if lane == "compressed-logical-target" {
						body = bytes.Repeat([]byte{byte(i + 17), byte(j + 2), 0x66, 0x01}, 8<<10)
					}
					d := sha256.Sum256(body)
					b.Add(d, body)
					if j == 0 {
						refs[hex.EncodeToString(d[:])] = true
						payload[d] = body
						if lane == "surviving-duplicate" {
							duplicate = body
						}
					}
				}
				path, en, e := b.Finish()
				if e != nil {
					t.Fatal(e)
				}
				_, e = s.publishPackExact(level, path, en, &b.sum)
				mustOK(t, e)
			}
			if len(duplicate) != 0 {
				// A healthy loose fallback is not itself a repack source.
				mustOK(t, s.casRepairPublish(sha256.Sum256(duplicate), duplicate))
			}
			rr := reachabilityResult{ReferencedChunks: refs, JournalOK: true}
			opt := repackOptions{TargetBytes: 64 << 10, MaxLivePercent: 50, DryRun: true}
			if lane == "compressed-logical-target" {
				opt.Compress = true
			}
			before := hashDirs(t, s.root, "packs")
			a, e := s.repack(&rr, opt)
			mustOK(t, e)
			if hashDirs(t, s.root, "packs") != before {
				t.Fatal("estimate changed physical bytes")
			}
			opt.DryRun = false
			b, e := s.repack(&rr, opt)
			mustOK(t, e)
			if a.PacksSelected != count || b.PacksSelected != count {
				t.Fatal("wrong selected cohort", a.PacksSelected, b.PacksSelected, count)
			}
			dir := s.root
			mustOK(t, s.Close())
			r, e := OpenStore(dir)
			mustOK(t, e)
			defer r.Close()
			for d, w := range payload {
				p, e := r.casRead(d)
				if e != nil || !bytes.Equal(w, p) {
					t.Fatal("survivor changed", d, e)
				}
			}
			t.Logf("MA2724 %s %s", lane, fmt.Sprintf("selected=%d predicted_packs=%d actual_packs=%d predicted_records=%d actual_records=%d predicted_written=%d actual_written=%d survivors=%d", a.PacksSelected, a.PacksWritten, b.PacksWritten, a.RecordsCopied, b.RecordsCopied, a.BytesWritten, b.BytesWritten, len(payload)))
		})
	}
}
