package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"testing"
	"time"
)

func TestLR109ThinProof(t *testing.T) {
	oldPack, oldSmall := directPackMinBytes, smallObjectSegments
	directPackMinBytes, smallObjectSegments = math.MaxInt64, false
	defer func() { directPackMinBytes, smallObjectSegments = oldPack, oldSmall }()
	for _, layout := range []string{"loose", "sealed-raw", "sealed-deflate", "sealed-blocked"} {
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			const bucket = "thin-proof"
			if e = s.CreateBucket(bucket); e != nil {
				t.Fatal(e)
			}
			const size = 768 << 10
			for i := range 16 {
				var d []byte
				seed := rand.New(rand.NewSource(109322 + int64(i)))
				if i%4 == 0 {
					d = make([]byte, size)
					seed.Read(d)
				} else {
					span := 12288 + i*17
					if layout == "sealed-blocked" {
						span = 2048 + i*17
					}
					x := make([]byte, span)
					seed.Read(x)
					d = bytes.Repeat(x, size/len(x)+1)[:size]
				}
				if _, e = s.PutObject(bucket, fmt.Sprintf("base-%03d", i), d, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			snap := func(k int64) string {
				ds, e := s.captureSnapshotEntries(bucket, "")
				if e != nil {
					t.Fatal(e)
				}
				id := newUUIDv7()
				if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(k, 0).UTC(), SourceBucket: bucket, Entries: ds}); e != nil {
					t.Fatal(e)
				}
				return id
			}
			base := snap(10811)
			if _, e = s.PutObject(bucket, "new", bytes.Repeat([]byte("one target edit"), 13011), "text/plain", nil); e != nil {
				t.Fatal(e)
			}
			target := snap(10812)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = nil
			if layout != "loose" {
				opt := compactOptions{TargetBytes: 2 << 20, MinBytes: 64 << 10, PackSmall: true, Compress: layout == "sealed-blocked" || layout == "sealed-deflate"}
				if opt.Compress {
					if layout == "sealed-blocked" {
						opt.BlockLog = 14
					}
					opt.Tier = tierWarm
				}
				if _, e = compactStore(dir, opt); e != nil {
					t.Fatal(e)
				}
			}
			s, e = OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			basePlan, e := s.planBundleSnapshot(base)
			if e != nil {
				t.Fatal(e)
			}
			var wire bytes.Buffer
			ex, e := s.exportDeltaMode(base, target, &wire, false, true)
			if e != nil {
				t.Fatal(e)
			}
			bins := make(map[byte]int)
			for _, c := range basePlan.plan {
				if p, ok := s.packLookup(c.sha); ok {
					bins[p.codec]++
				}
			}
			if layout == "sealed-blocked" && bins[2] == 0 {
				t.Fatal("blocked fixture did not produce blocked records", bins)
			}
			fmt.Printf("LR109SHAPE %s refs=%d logical=%d wire=%d loose=%d raw=%d compressed=%d blocked=%d\n", layout, len(basePlan.plan), basePlan.uniqueBytes, ex.BundleBytes, len(basePlan.plan)-bins[0]-bins[1]-bins[2], bins[0], bins[1], bins[2])
			good := basePlan.plan[0]
			bad := sha256.Sum256([]byte("not present in this fixture"))
			for mode := range 4 {
				h := &packHandles{}
				if mode == 1 || mode == 3 {
					h.data165 = &packDataScratch165{limit: cdcMaxChunkSize}
				}
				if got, want := proofRead109(s, mode, h, good.sha, good.length+1), s.checkBaseRef(good.sha, good.length+1); got == nil || report109Error(got) != report109Error(want) {
					t.Fatal(mode, got, want)
				}
				if got, want := proofRead109(s, mode, h, bad, 1333), s.checkBaseRef(bad, 1333); got == nil || report109Error(got) != report109Error(want) {
					t.Fatal(mode, got, want)
				}
				h.close()
			}
			for rep := range 6 {
				for off := range 4 {
					mode := (rep + off) % 4
					for _, kind := range []string{"proof", "verify-thin"} {
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						now := time.Now()
						h := &packHandles{}
						if mode == 1 || mode == 3 {
							h.data165 = &packDataScratch165{limit: cdcMaxChunkSize}
						}
						if kind == "proof" {
							for _, c := range basePlan.plan {
								if e = proofRead109(s, mode, h, c.sha, c.length); e != nil {
									t.Fatal(e)
								}
							}
						} else {
							st, e := readDeltaBundleWithBase(bytes.NewReader(wire.Bytes()), s.resolveDeltaBase, deltaSink{
								baseManifest: s.readBundleManifest,
								baseRef:      func(sum [32]byte, n uint32) error { return proofRead109(s, mode, h, sum, n) },
							})
							if e != nil || st.BaseReusedChunks != ex.BaseReusedChunks || st.TargetUniqueChunks != ex.TargetUniqueChunks {
								t.Fatal(e, st)
							}
						}
						h.close()
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&after)
						fmt.Printf("LR109PROOF %s %s %d %d %d %d %d\n", layout, kind, rep, mode, ns, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
					}
				}
			}
		})
	}
}
