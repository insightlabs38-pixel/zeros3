package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lr108Data(seed int64, n int) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b)
	return b
}

func TestMA171BundlePhases(t *testing.T) {
	for _, c := range []struct {
		name                 string
		keys, seeds, intSize int
	}{
		{"copy-rich", 128, 2, 3 << 20}, {"archive-copy", 384, 2, 8 << 20}, {"mixed", 96, 16, 768 << 10}, {"unique", 32, 32, 384 << 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			src, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer src.Close()
			if e = src.CreateBucket("bundle108"); e != nil {
				t.Fatal(e)
			}
			for i := range c.seeds {
				if _, e = src.PutObject("bundle108", fmt.Sprintf("seed-%03d", i), lr108Data(1808+int64(i), c.intSize), "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			for i := c.seeds; i < c.keys; i++ {
				r := CopyObjectRequest{SrcBucket: "bundle108", SrcKey: fmt.Sprintf("seed-%03d", i%c.seeds), DstBucket: "bundle108", DstKey: fmt.Sprintf("copy-%03d", i)}
				if _, _, e = src.CopyObject(r); e != nil {
					t.Fatal(e)
				}
			}
			snap := func(at int64) string {
				entries, e := src.captureSnapshotEntries("bundle108", "")
				if e != nil {
					t.Fatal(e)
				}
				id := newUUIDv7()
				e = src.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(at, 0).UTC(), SourceBucket: "bundle108", Entries: entries})
				if e != nil {
					t.Fatal(e)
				}
				return id
			}
			base := snap(1808170)
			if _, e = src.PutObject("bundle108", "new-edit", lr108Data(1808999, 280<<10), "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			target := snap(1808171)
			src.sealSegments()
			plan, e := src.planBundleSnapshot(target)
			if e != nil {
				t.Fatal(e)
			}
			if len(plan.d.Entries) != c.keys+1 {
				t.Fatal(len(plan.d.Entries), c.keys)
			}
			fmt.Printf("MA171SHAPE %s %d %d %d %d %d\n", c.name, len(plan.d.Entries), len(plan.refs), plan.occurrences, len(plan.plan), plan.uniqueBytes)
			var full, thin, old bytes.Buffer
			fs, e := src.exportBundle(target, &full, false)
			if e != nil {
				t.Fatal(e)
			}
			ts, e := src.exportDeltaMode(base, target, &thin, false, true)
			if e != nil {
				t.Fatal(e)
			}
			os, e := src.exportDeltaMode(base, target, &old, false, false)
			if e != nil {
				t.Fatal(e)
			}
			vf, e := readBundle(bytes.NewReader(full.Bytes()), bundleSink{})
			if e != nil || vf.UniqueChunks != fs.UniqueChunks {
				t.Fatal(e, vf.UniqueChunks, fs.UniqueChunks)
			}
			vt, e := readDeltaBundleWithBase(bytes.NewReader(thin.Bytes()), src.resolveDeltaBase, deltaSink{baseRef: src.checkBaseRef, baseManifest: src.readBundleManifest})
			if e != nil || vt.PayloadChunks != ts.PayloadChunks {
				t.Fatal(e, vt.PayloadChunks, ts.PayloadChunks)
			}
			vv, e := readDeltaBundleWithBase(bytes.NewReader(old.Bytes()), src.resolveDeltaBase, deltaSink{baseRef: src.checkBaseRef, baseManifest: src.readBundleManifest})
			if e != nil || vv.PayloadChunks != os.PayloadChunks {
				t.Fatal(e, vv.PayloadChunks, os.PayloadChunks)
			}
			fullSHA, thinSHA, oldSHA := sha256.Sum256(full.Bytes()), sha256.Sum256(thin.Bytes()), sha256.Sum256(old.Bytes())
			fmt.Printf("MA171WIRE %s %d %d %d %x %x %x\n", c.name, fs.BundleBytes, os.BundleBytes, ts.BundleBytes, fullSHA, oldSHA, thinSHA)
			phases := []struct {
				kind string
				op   func() error
			}{
				{"frame", func() error { _, _, e := src.readSnapshotFrame(target); return e }},
				{"plan", func() error { _, e := src.planBundleSnapshot(target); return e }},
				{"replay-manifests", func() error { return src.writeBundleManifestRecords(io.Discard, plan.refs) }},
				{"export-full", func() error {
					h := sha256.New()
					_, e := src.exportBundle(target, h, false)
					if e != nil {
						return e
					}
					if [32]byte(h.Sum(nil)) != fullSHA {
						return fmt.Errorf("changed full bytes")
					}
					return nil
				}},
				{"export-thin", func() error {
					h := sha256.New()
					_, e := src.exportDeltaMode(base, target, h, false, true)
					if e != nil {
						return e
					}
					if [32]byte(h.Sum(nil)) != thinSHA {
						return fmt.Errorf("changed thin bytes")
					}
					return nil
				}},
				{"verify-full", func() error { _, e := readBundle(bytes.NewReader(full.Bytes()), bundleSink{}); return e }},
				{"verify-thin", func() error {
					_, e := readDeltaBundleWithBase(bytes.NewReader(thin.Bytes()), src.resolveDeltaBase, deltaSink{baseRef: src.checkBaseRef, baseManifest: src.readBundleManifest})
					return e
				}},
			}
			for rep := range 4 {
				for modeOffset := range 4 {
					mode := (modeOffset + rep) % 4
					testBundleParse171, testBundleFold171 = mode&1 != 0, mode&2 != 0
					if got, e := src.planBundleSnapshot(target); e != nil || got.occurrences != plan.occurrences || !slices.Equal(plan.plan, got.plan) {
						t.Fatal("inventory changed", mode, e)
					}

					for j := range len(phases) {
						p := phases[(rep+j)%len(phases)]
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						now := time.Now()
						e = p.op()
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&m1)
						if e != nil {
							t.Fatal(e)
						}
						fmt.Printf("MA171PHASE %s %s %d %d %d %d %d\n", c.name, p.kind, rep, mode, ns, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
					}
				}
			}
			testBundleParse171, testBundleFold171 = false, false
		})
	}
}
