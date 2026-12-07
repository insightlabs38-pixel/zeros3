package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestMA340MaterializeParity(t *testing.T) {
	for _, n := range []int{0, 1, 32, 512, 16384, 65536} {
		orig := ma338Manifest(n)
		wire, e := encodeBinaryManifest(orig)
		if e != nil {
			t.Fatal(e)
		}
		var reach reachManifest
		meta, e := ma340Materialize(wire, &reach)
		if e != nil || len(reach.sums) != 32*n || len(reach.ends) != n || meta.TotalLength != orig.TotalLength || meta.Chunks != nil {
			t.Fatal(n, e)
		}
		var end int64
		for i, row := range orig.Chunks {
			end += row.Length
			if reach.ends[i] != end || hex.EncodeToString(reach.sums[i*32:i*32+32]) != row.SHA256 {
				t.Fatal(n, i)
			}
		}
		if n == 0 {
			continue
		}
		bad := bytes.Clone(wire)
		tail := len(bad) - sha256.Size
		binary.LittleEndian.PutUint32(bad[tail-4:], 0) // bad final row; recompute its row checksum
		h := manifestChunkListID(bad[tail-n*manifestBinChunk : tail])
		copy(bad[tail:], h[:])
		_, _, want := decodeBinaryManifestRows(bad, false)
		badReach := reachManifest{}
		_, e = ma340Materialize(bad, &badReach)
		if e == nil || want == nil || e.Error() != want.Error() || badReach.sums != nil || badReach.ends != nil {
			t.Fatal(n, e, want)
		}
	}
}

var ma340Sink reachManifest

func BenchmarkMA340Materialize(b *testing.B) {
	for _, n := range []int{1, 32, 512, 16384, 65536} {
		orig := ma338Manifest(n)
		wire, e := encodeBinaryManifest(orig)
		if e != nil {
			b.Fatal(e)
		}
		invalid := bytes.Clone(wire)
		tail := len(invalid) - sha256.Size
		binary.LittleEndian.PutUint32(invalid[tail-4:], 0)
		h := manifestChunkListID(invalid[tail-n*manifestBinChunk : tail])
		copy(invalid[tail:], h[:])
		for _, mode := range []string{"valid", "invalid-tail"} {
			raw := wire
			if mode != "valid" {
				raw = invalid
			}
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					ma340Sink = reachManifest{}
					_, e := ma340Materialize(raw, &ma340Sink)
					if (e == nil) != (mode == "valid") {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
