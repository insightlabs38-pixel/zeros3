package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func ma338Manifest(n int) manifestV1 {
	m := manifestV1{ManifestUUID: "ma338-canonical-source", ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256", CreatedAt: time.Unix(1800000000, 123000).UTC(), Chunks: make([]chunkRef, n)}
	for i := range m.Chunks {
		h := sha256.Sum256(fmt.Appendf(nil, "MA338 deterministic row %d", i))
		m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(h[:]), Length: int64(cdcMaxChunkSize) - int64(i%11)}
		m.TotalLength += m.Chunks[i].Length
	}
	return m
}

var ma338Rows []byte

func BenchmarkMA338DF48MarkRows(b *testing.B) {
	for _, n := range []int{128, 16384, 65536} {
		src := ma338Manifest(n)
		wire, e := encodeBinaryManifest(src)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for range b.N {
				got, rows, e := decodeBinaryManifestRows(wire, false)
				if e != nil || len(rows) != n*manifestBinChunk || len(got.Chunks) != 0 || got.TotalLength != src.TotalLength {
					b.Fatal(n, e)
				}
				ma338Rows = rows
			}
		})
	}
}
