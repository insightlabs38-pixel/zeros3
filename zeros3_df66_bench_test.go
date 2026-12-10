// DF66 manifest representation and serialization: codec cost map.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// df66Manifest builds a manifest as commitIngested does: n chunks of about
// 64 KiB, kv metadata pairs with key/value lengths kl/vl.
func df66Manifest(n, kv, kl, vl int) manifestV1 {
	rng := rand.New(rand.NewPCG(66, uint64(n*1000+kv)))
	refs := make([]chunkRef, n)
	var total int64
	for i := range refs {
		var d [32]byte
		for j := range d {
			d[j] = byte(rng.Uint32())
		}
		l := int64(2048 + rng.IntN(cdcMaxChunkSize-2048))
		if n == 1 {
			l = 1000
		}
		refs[i] = chunkRef{SHA256: hex.EncodeToString(d[:]), Length: l}
		total += l
	}
	md := map[string]string{}
	for i := range kv {
		md[fmt.Sprintf("x-amz-meta-%0*d", max(kl-11, 1), i)] = strings.Repeat(string(rune('a'+i%26)), vl)
	}
	var sum [32]byte
	m := buildManifestV1FromRefs(refs, total, sum, strings.Repeat("e", 32), "application/octet-stream", md)
	m.CreatedAt = time.Unix(1765000000, 123456789).UTC()
	return m
}

var df66Shapes = []struct {
	name          string
	n, kv, kl, vl int
}{
	{"tiny", 1, 0, 0, 0},
	{"meta", 1, 16, 40, 200},
	{"multi16", 16, 2, 20, 20},
	{"large16k", 16384, 0, 0, 0},
}

func BenchmarkDF66Codec(b *testing.B) {
	for _, sh := range df66Shapes {
		m := df66Manifest(sh.n, sh.kv, sh.kl, sh.vl)
		bin, err := encodeBinaryManifest(m)
		if err != nil {
			b.Fatal(err)
		}
		js, _ := json.Marshal(m)
		run := func(op string, f func() error) {
			b.Run(sh.name+"/"+op, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					if err := f(); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
		run("encode", func() error { _, err := encodeBinaryManifest(m); return err })
		run("decode-refs", func() error { _, err := decodeBinaryManifest(bin); return err })
		run("decode-rows", func() error { _, _, err := decodeBinaryManifestRows(bin, false); return err })
		run("created-at", func() error { _, _, err := decodeBinaryManifestCore(bin, false, false); return err })
		run("served-bin", func() error { _, err := parseServedManifest(bin, m.ManifestUUID, [32]byte{}); return err })
		run("served-json", func() error { _, err := parseServedManifest(js, m.ManifestUUID, [32]byte{}); return err })
		b.Run(sh.name+"/size", func(b *testing.B) {
			for range b.N {
			}
			b.ReportMetric(float64(len(bin)), "bin-B")
			b.ReportMetric(float64(len(js)), "json-B")
		})
	}
}

// TestDF66ChunkListID: the chunk-list identity is SHA-256 of the tag and the
// rows, whichever path (stack buffer or streaming hasher) computes it.
func TestDF66ChunkListID(t *testing.T) {
	rng := rand.New(rand.NewPCG(66, 1))
	for _, n := range []int{0, 1, 2, 31, 32, 33, 64, 1000} {
		rows := make([]byte, n*manifestBinChunk)
		for i := range rows {
			rows[i] = byte(rng.Uint32())
		}
		want := sha256.Sum256(append([]byte("zeros3/chunk-list/v1\x00"), rows...))
		if got := manifestChunkListID(rows); got != want {
			t.Fatalf("%d rows: chunk-list identity changed", n)
		}
		if n <= 32 && testing.AllocsPerRun(10, func() { manifestChunkListID(rows) }) != 0 {
			t.Fatalf("%d rows: small chunk-list identity allocates", n)
		}
	}
}
