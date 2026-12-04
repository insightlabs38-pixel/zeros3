//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func ma8Manifest(n int, empty bool) manifestV1 {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256", ManifestUUID: "zero-s3-ma8", ETag: "abc", CreatedAt: time.Unix(12345, 321).UTC(), Metadata: []metadataKV{{Key: "a", Value: "one"}, {Key: "z", Value: "two"}}}
	if n != 0 || empty {
		m.Chunks = make([]chunkRef, n)
	}
	for i := range m.Chunks {
		sha := df18Digest(i)
		sz := int64(4096 + i%97)
		m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(sha[:]), Length: sz}
		m.TotalLength += sz
	}
	return m
}

func TestMA8ServedAgainstCanonical(t *testing.T) {
	for _, n := range []int{0, 1, 19, 1024, 16384} {
		for _, empty := range []bool{false, true} {
			m := ma8Manifest(n, empty)
			for _, enc := range []func() ([]byte, error){func() ([]byte, error) { return encodeBinaryManifest(m) }, func() ([]byte, error) { return json.Marshal(m) }} {
				data, err := enc()
				if err != nil {
					t.Fatal(err)
				}
				sha := sha256.Sum256(data)
				var parsed manifestV1
				if err := unmarshalManifest(data, &parsed); err != nil {
					t.Fatal(err)
				}
				want, err := newServedManifest(parsed, sha)
				if err != nil {
					t.Fatal(err)
				}
				got, err := parseServedManifest(data, m.ManifestUUID, sha)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("served representation mismatch: %d refs, %v", n, err)
				}
				for off := int64(-1); off < m.TotalLength+2; off += 8093 {
					if got.locate(off) != want.locate(off) {
						t.Fatal("lookup mismatch")
					}
				}
			}
		}
	}
}

var ma8Served *servedManifest

func BenchmarkMA8Parse(b *testing.B) {
	for _, n := range []int{16, 1024, 16384} {
		m := ma8Manifest(n, true)
		for _, bin := range []bool{false, true} {
			var data []byte
			var err error
			if bin {
				data, err = encodeBinaryManifest(m)
			} else {
				data, err = json.Marshal(m)
			}
			if err != nil {
				b.Fatal(err)
			}
			sha := sha256.Sum256(data)
			b.Run(fmt.Sprintf("%d/binary-%t", n, bin), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(data)))
				b.ResetTimer()
				for range b.N {
					s, err := parseServedManifest(data, m.ManifestUUID, sha)
					if err != nil || s.chunkCount() != n {
						b.Fatal(err)
					}
					ma8Served = s
				}
			})
		}
	}
}

func BenchmarkMA8Clock(b *testing.B) {
	for _, reused := range []bool{false, true} {
		b.Run(fmt.Sprintf("reuse-%t", reused), func(b *testing.B) {
			var sh clockShard[int]
			sh.init(128)
			var keys [4096][32]byte
			for i := range keys {
				keys[i] = df18Digest(i)
			}
			sh.mu.Lock()
			for i := 0; i < 128; i++ {
				sh.insertLocked(keys[i], i, 1, 0)
			}
			sh.mu.Unlock()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				sh.mu.Lock()
				if reused {
					for _, e := range sh.ring[:3] {
						sh.getLocked(e.key)
					}
				}
				_, stored, _, _ := sh.insertLocked(keys[(i+128)&4095], i, 1, 0)
				if !stored {
					b.Fatal("cache refused fixture entry")
				}
				sh.mu.Unlock()
			}
		})
	}
}
