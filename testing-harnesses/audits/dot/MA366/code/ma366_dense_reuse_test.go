package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"testing"
	"time"
)

func TestMA366DenseManifestRepeatImport(t *testing.T) {
	defer func() { ma366Mode = 0 }()
	body := genRandomBytes(366, 4096)
	hash := sha256.Sum256(body)
	for _, rows := range []int{16384, 65536} {
		m := tbManifestOf(t, "00000000-0000-7000-8000-000000000366", [][]byte{body})
		tb := &testBundle{magic: bundleMagic, version: bundleFormatVersion, manifests: []*tbManifest{m},
			chunks: []tbChunk{{sha: hash, logical: uint32(len(body)), stored: body, codec: bundleCodecRaw}}}
		tb.editManifest(t, 0, func(mm *manifestV1) {
			row := mm.Chunks[0]
			mm.TotalLength = int64(len(body)) * int64(rows)
			mm.Chunks = make([]chunkRef, rows)
			for i := range mm.Chunks {
				mm.Chunks[i] = row
			}
		})
		mhash := sha256.Sum256(m.data)
		desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "00000000-0000-7000-8000-000000000367", CreatedAt: time.Unix(7, 0).UTC(), SourceBucket: "src",
			Entries: []snapshotEntryV1{{Key: "repeated", ManifestUUID: m.uuid, ManifestSHA256: hex.EncodeToString(mhash[:]), Size: int64(len(body)) * int64(rows)}}}
		frame, e := encodeSnapshotDescriptor(desc)
		if e != nil {
			t.Fatal(e)
		}
		tb.frameOverride = frame
		wire := tb.bytes(t)
		dst := t.TempDir()
		s, e := OpenStore(dst)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.importBundle(bytes.NewReader(wire)); e != nil {
			t.Fatal(e)
		}
		tree := bundleTreeHash(t, dst)
		for n, mode := range []int{0, 3, 2, 3, 0, 2, 2, 0, 3} {
			ma366Mode = mode
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			at := time.Now()
			res, e := s.importBundle(bytes.NewReader(wire))
			wall := time.Since(at)
			runtime.ReadMemStats(&after)
			if e != nil || !res.SnapshotReused || res.ChunksReused != 1 || res.ManifestsReused != 1 {
				t.Fatal(mode, e, res)
			}
			if bundleTreeHash(t, dst) != tree {
				t.Fatal("unexpected durable change")
			}
			t.Logf("rows %d manifest_bytes %d round %d mode %d elapsed_us %d allocated_B %d", rows, len(m.data), n, mode, wall.Microseconds(), after.TotalAlloc-before.TotalAlloc)
		}
		ma366Mode = 0
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
