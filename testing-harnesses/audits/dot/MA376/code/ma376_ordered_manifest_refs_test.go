package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA376NativeOrderedRefs(t *testing.T) {
	defer func() { ma376Stock = false }()
	ch := genRandomBytes(376, 4096)
	h := sha256.Sum256(ch)
	bb := &testBundle{magic: bundleMagic, version: bundleFormatVersion,
		chunks: []tbChunk{{sha: h, logical: uint32(len(ch)), stored: ch, codec: bundleCodecRaw}}}
	desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "00000000-0000-7000-8000-000000000376", CreatedAt: time.Unix(376, 0).UTC(), SourceBucket: "b"}
	n := 8192
	if testing.Short() {
		n = 4096
	}
	for i := range n {
		id := fmt.Sprintf("00000000-0000-7000-8000-%012x", i+1)
		m := tbManifestOf(t, id, [][]byte{ch})
		bb.manifests = append(bb.manifests, m)
		sum := sha256.Sum256(m.data)
		desc.Entries = append(desc.Entries, snapshotEntryV1{Key: fmt.Sprintf("part/%08d", i), ManifestUUID: id, ManifestSHA256: hex.EncodeToString(sum[:]), Size: int64(len(ch))})
	}
	for _, shape := range []string{"ascending", "descending", "mixed", "nearly-sorted"} {
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		switch shape {
		case "descending":
			slices.Reverse(order)
		case "mixed":
			rand.New(rand.NewSource(376)).Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
		case "nearly-sorted":
			order[n-2], order[n-1] = order[n-1], order[n-2]
		}
		fit := desc
		fit.Entries = append([]snapshotEntryV1(nil), desc.Entries...)
		for i, j := range order {
			fit.Entries[i].ManifestUUID = desc.Entries[j].ManifestUUID
			fit.Entries[i].ManifestSHA256 = desc.Entries[j].ManifestSHA256
		}
		var e error
		bb.frameOverride, e = encodeSnapshotDescriptor(fit)
		if e != nil {
			t.Fatal(e)
		}
		wire := bb.bytes(t)
		var want BundleStats
		for round, stock := range []bool{true, false, false, true, true, false} {
			ma376Stock = stock
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			got, e := readBundle(bytes.NewReader(wire), bundleSink{})
			us := time.Since(start).Microseconds()
			runtime.ReadMemStats(&b)
			if round == 0 {
				want = got
			}
			if e != nil || got != want || got.Manifests != n {
				t.Fatal(shape, stock, e, got, want)
			}
			t.Logf("MA376 %s stock %t round %d rows %d elapsed_us %d allocated_B %d", shape, stock, round, n, us, b.TotalAlloc-a.TotalAlloc)
		}
	}
	broken := append([]snapshotEntryV1(nil), desc.Entries...)
	broken[1].ManifestUUID = broken[0].ManifestUUID
	ma376Stock = true
	_, stockErr := bundleManifestRefs(snapshotDescriptorV1{Entries: broken})
	ma376Stock = false
	_, newErr := bundleManifestRefs(snapshotDescriptorV1{Entries: broken})
	if stockErr == nil || newErr == nil || stockErr.Error() != newErr.Error() {
		t.Fatal(stockErr, newErr)
	}
}
