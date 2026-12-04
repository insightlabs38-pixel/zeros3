package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma1DecodeRef(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(s)
	if err != nil {
		return out, fmt.Errorf("invalid sha256 hex %q: %w", s, err)
	}
	if len(b) != 32 {
		return out, fmt.Errorf("invalid sha256 hex length %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func ma1PathRef(root string, sum [32]byte) string {
	h := hex.EncodeToString(sum[:])
	return filepath.Join(root, "chunks", h[:2], h[2:4], h)
}

func ma1Inputs() ([][32]byte, []string) {
	sums := make([][32]byte, 1024)
	digests := make([]string, len(sums))
	for i := range sums {
		sums[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
		digests[i] = hex.EncodeToString(sums[i][:])
	}
	return sums, digests
}

func TestMA1HelpersEquivalent(t *testing.T) {
	sums, digests := ma1Inputs()
	for _, root := range []string{"", ".", "relative", "..", "x/../y", "/", "/tmp/zs/store//", "odd\\root", "/tmp/スペース"} {
		s := &Store{root: root}
		for _, sum := range sums {
			if got, want := s.chunkPath(sum), ma1PathRef(root, sum); got != want {
				t.Fatalf("path: %q != %q", got, want)
			}
		}
	}
	rng := rand.New(rand.NewPCG(41, 53))
	compare := func(s string) {
		t.Helper()
		got, ge := decodeHexSHA256(s)
		want, we := ma1DecodeRef(s)
		if got != want || fmt.Sprint(ge) != fmt.Sprint(we) || fmt.Sprintf("%T", ge) != fmt.Sprintf("%T", we) {
			t.Fatalf("digest %q: (%x,%v) != (%x,%v)", s, got, ge, want, we)
		}
	}
	for _, s := range digests {
		compare(s)
		compare(strings.ToUpper(s))
	}
	for _, n := range []int{0, 1, 2, 31, 32, 62, 63, 64, 65, 66, 128} {
		s := []byte(strings.Repeat("a", n))
		compare(string(s))
		for i := range s {
			s[i] = 255
			compare(string(s))
			s[i] = 'a'
		}
	}
	for i := 0; i < 4096; i++ {
		s := []byte(digests[i%len(digests)])
		for j := 0; j < int(i%4); j++ {
			s[rng.IntN(len(s))] = byte(rng.Uint32())
		}
		compare(string(s))
	}
}

var ma1String string
var ma1Digest [32]byte
var ma1N int64

func BenchmarkMA1Path(b *testing.B) {
	s := &Store{root: "/workspace/bench/object-store"}
	sums, _ := ma1Inputs()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ma1String = s.chunkPath(sums[i&1023])
		i++
	}
}
func BenchmarkMA1Decode(b *testing.B) {
	_, digests := ma1Inputs()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ma1Digest, _ = decodeHexSHA256(digests[i&1023])
		i++
	}
}
func BenchmarkMA1CAS(b *testing.B) {
	for _, mode := range []string{"loose-hit", "same-shard-miss"} {
		b.Run(mode, func(b *testing.B) {
			sums, _ := ma1Inputs()
			s := &Store{root: b.TempDir()}
			for _, sum := range sums {
				p := ma1PathRef(s.root, sum)
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					b.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("test"), 0600); err != nil {
					b.Fatal(err)
				}
			}
			if mode == "same-shard-miss" {
				for i := range sums {
					sums[i][31] ^= 128
				}
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				n, err := s.casStat(sums[i&1023])
				if mode == "loose-hit" && (err != nil || n != 4) || mode == "same-shard-miss" && !os.IsNotExist(err) {
					b.Fatalf("%d %v", n, err)
				}
				ma1N = n
				i++
			}
		})
	}
}

var ma1Manifest []byte

func BenchmarkMA1Manifest(b *testing.B) {
	_, digests := ma1Inputs()
	for _, n := range []int{1, 64, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion,
				HashAlgorithm: "sha256", ManifestUUID: "ma1", TotalLength: int64(n) * cdcTargetChunkSize, ObjectSHA256: digests[0], Chunks: make([]chunkRef, n)}
			for i := range m.Chunks {
				m.Chunks[i] = chunkRef{SHA256: digests[i], Length: cdcTargetChunkSize}
			}
			b.ReportAllocs()
			for b.Loop() {
				a, e := encodeBinaryManifest(m)
				if e != nil {
					b.Fatal(e)
				}
				ma1Manifest = a
			}
		})
	}
}
