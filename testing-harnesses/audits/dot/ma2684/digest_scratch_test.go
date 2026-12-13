package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func ma2684DigestInput(k int) (string, syncIdentity, [32]byte) {
	name := strings.Repeat("x", k)
	meta := []metadataKV{{Key: "class", Value: "fixture"}, {Key: "revision", Value: name}}
	payload := sha256.Sum256([]byte(name))
	return name, syncIdentity{sha: payload, known: true, size: int64(k), contentType: "application/octet-stream", metadata: meta}, payload
}
func TestMA2684ProjectionDigestScratchMatchesOld(t *testing.T) {
	for _, n := range []int{0, 12, 61, 120, 144, 150, 160, 166, 167, 192, 256, 1024, 4096, 32767} {
		k, i, s := ma2684DigestInput(n)
		seed := sha256.Sum256([]byte(fmt.Sprint(n)))
		a, e := ma2684OldprojectionIdentity(i)
		mustOK(t, e)
		b, e := projectionIdentity(i)
		mustOK(t, e)
		if a != b || ma2684OldprojectionEntryDigest(seed, k, s) != projectionEntryDigest(seed, k, s) {
			t.Fatalf("changed canonical digest at %d", n)
		}
	}
}

var ma2684Result [32]byte

func BenchmarkMA2684ProjectionDigest(b *testing.B) {
	for _, n := range []int{12, 48, 156, 180, 4096} {
		k, i, s := ma2684DigestInput(n)
		seed := [32]byte{1}
		for _, arm := range []struct {
			name     string
			identity func(syncIdentity) ([32]byte, error)
			entry    func([32]byte, string, [32]byte) [32]byte
		}{
			{"stock", ma2684OldprojectionIdentity, ma2684OldprojectionEntryDigest},
			{"scratch", projectionIdentity, projectionEntryDigest},
		} {
			b.Run(fmt.Sprintf("%d/%s", n, arm.name), func(b *testing.B) {
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					d, e := arm.identity(i)
					if e != nil {
						b.Fatal(e)
					}
					ma2684Result = arm.entry(seed, k, s)
					ma2684Result[0] ^= d[0]
				}
			})
		}
	}
}
