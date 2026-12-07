package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func oldNormalize337(s string, n int64) ([32]byte, string, error) {
	sum, e := decodeHexSHA256(s)
	if e != nil {
		return sum, "", fmt.Errorf("invalid chunk digest: %w", e)
	}
	if n <= 0 || n > maxSyncChunkBytes {
		return sum, "", fmt.Errorf("invalid chunk length %d (want 1..%d)", n, maxSyncChunkBytes)
	}
	return sum, hex.EncodeToString(sum[:]), nil
}

func simpleNormalize337(s string, n int64) ([32]byte, string, error) {
	sum, e := decodeHexSHA256(s)
	if e != nil {
		return sum, "", fmt.Errorf("invalid chunk digest: %w", e)
	}
	if n <= 0 || n > maxSyncChunkBytes {
		return sum, "", fmt.Errorf("invalid chunk length %d (want 1..%d)", n, maxSyncChunkBytes)
	}
	return sum, strings.ToLower(s), nil
}

func TestMA337AllUppercasePositions(t *testing.T) {
	p := []byte(strings.Repeat("0a1b2c3d4e5f6789", 4))
	if !canonicalHexSpelling337(string(p)) {
		t.Fatal("all validated lowercase should match")
	}
	for i := range p {
		for a := 'A'; a <= 'F'; a++ {
			x := append([]byte(nil), p...)
			x[i] = byte(a)
			if canonicalHexSpelling337(string(x)) {
				t.Fatal(i, a)
			}
		}
	}
}

func TestMA337DigestParity(t *testing.T) {
	valid := strings.Repeat("ab036e4f", 8)
	cases := []string{"", valid[:63], valid + "a", "!ÿ" + valid[2:], strings.Repeat("x", 64), valid, strings.ToUpper(valid), strings.Repeat("0", 64), strings.Repeat("f", 64)}
	rng := rand.New(rand.NewSource(337))
	for i := 0; i < 192; i++ {
		body := make([]byte, 64)
		_, _ = rng.Read(body)
		x := sha256.Sum256(body)
		raw := []byte(hex.EncodeToString(x[:]))
		for j := range raw {
			if raw[j] >= 'a' && raw[j] <= 'f' && rng.Intn(2) == 0 {
				raw[j] -= 'a' - 'A'
			}
		}
		cases = append(cases, string(raw))
		j := rng.Intn(len(raw))
		raw[j] = 'z'
		cases = append(cases, string(raw))
	}
	for _, s := range cases {
		for _, n := range []int64{-1, 0, 1, 32, maxSyncChunkBytes, maxSyncChunkBytes + 1} {
			as, at, ae := oldNormalize337(s, n)
			bs, bt, be := normalizedSyncDigest(s, n)
			if as != bs || at != bt || fmt.Sprint(ae) != fmt.Sprint(be) {
				t.Fatal(s, n, ae, be)
			}
		}
	}
}

var ma337Digest string
var ma337Sum [32]byte

func BenchmarkMA337Digest(b *testing.B) {
	for _, mixed := range []bool{false, true} {
		rows := make([]string, 1024)
		for i := range rows {
			s := sha256.Sum256(fmt.Appendf(nil, "native descriptor MA337 %d", i))
			rows[i] = hex.EncodeToString(s[:])
			if mixed && i%16 == 0 {
				rows[i] = strings.ToUpper(rows[i])
			}
		}
		for _, arm := range []string{"stock", "simple-lower", "selected", "stock-repeat"} {
			b.Run(fmt.Sprintf("mixed=%t/%s", mixed, arm), func(b *testing.B) {
				b.ReportAllocs()
				fn := oldNormalize337
				if arm == "selected" {
					fn = normalizedSyncDigest
				} else if arm == "simple-lower" {
					fn = simpleNormalize337
				}
				for i := 0; i < b.N; i++ {
					var e error
					ma337Sum, ma337Digest, e = fn(rows[i%len(rows)], 32768)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
