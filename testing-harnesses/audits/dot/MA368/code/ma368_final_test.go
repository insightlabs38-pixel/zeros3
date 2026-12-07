package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA368ManifestScratch(t *testing.T) {
	bodies := make(map[string][]byte, 192)
	for i := 0; i < 192; i++ {
		bodies[fmt.Sprintf("small-%04d", i)] = b5Text(uint64(i+368), 8192)
	}
	src, snap := bundleFixture(t, bodies)
	path, _ := bundleExportT(t, src, snap, true)
	small, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	chunk := genRandomBytes(368, 4096)
	h := sha256.Sum256(chunk)
	big := &testBundle{magic: bundleMagic, version: bundleFormatVersion, chunks: []tbChunk{{sha: h, logical: uint32(len(chunk)), stored: chunk, codec: bundleCodecRaw}}}
	desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "00000000-0000-7000-8000-000000000369", CreatedAt: time.Unix(7, 0).UTC(), SourceBucket: "src"}
	for i := range 12 {
		uuid := fmt.Sprintf("00000000-0000-7000-8000-%012x", i+1)
		big.manifests = append(big.manifests, tbManifestOf(t, uuid, [][]byte{chunk}))
		big.editManifest(t, i, func(m *manifestV1) {
			r := m.Chunks[0]
			m.Chunks = make([]chunkRef, 3000)
			for j := range m.Chunks {
				m.Chunks[j] = r
			}
			m.TotalLength = int64(len(chunk)) * int64(len(m.Chunks))
		})
		hash := sha256.Sum256(big.manifests[i].data)
		desc.Entries = append(desc.Entries, snapshotEntryV1{Key: fmt.Sprintf("dense-%04d", i), ManifestUUID: uuid, ManifestSHA256: hex.EncodeToString(hash[:]), Size: int64(len(chunk)) * 3000})
	}
	big.frameOverride, e = encodeSnapshotDescriptor(desc)
	if e != nil {
		t.Fatal(e)
	}
	for _, sample := range []struct {
		name string
		wire []byte
	}{{"real-small", small}, {"dense", big.bytes(t)}} {
		want, err := readBundle(bytes.NewReader(sample.wire), bundleSink{})
		if err != nil {
			t.Fatal(sample.name, err)
		}
		for _, callback := range []bool{false, true} {
			for i := range 2 {
				lim := 512 << 10
				seen := 0
				sink := bundleSink{}
				if callback {
					known := make(map[string]string)
					sink.descriptor = func(d snapshotDescriptorV1, _ []byte) error {
						for _, e := range d.Entries {
							known[e.ManifestUUID] = e.ManifestSHA256
						}
						return nil
					}
					sink.manifest = func(id string, p []byte) error {
						got := sha256.Sum256(p)
						if hex.EncodeToString(got[:]) != known[id] {
							return fmt.Errorf("wrong callback bytes")
						}
						seen++
						return nil
					}
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				got, e := readBundle(bytes.NewReader(sample.wire), sink)
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if e != nil || got != want || callback && seen != want.Manifests {
					t.Fatal(sample.name, lim, e, got, seen, want)
				}
				t.Logf("shape %s callback %t round %d limit %d manifests %d elapsed_us %d allocated_B %d", sample.name, callback, i, lim, got.Manifests, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
