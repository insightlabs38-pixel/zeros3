package main

// DF217: Zarr arrays as generations of a file tree (section 16zz3).

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// df217Samples are contents a chunk may hold: random, small integers, runs, a ramp, zeros.
func df217Samples(rng *rand.Rand) [][]byte {
	var out [][]byte
	r := make([]byte, 70000)
	for i := range r {
		r[i] = byte(rng.IntN(256))
	}
	out = append(out, r)
	small := make([]byte, 2*90000)
	for i := 0; i < len(small); i += 2 {
		binary.LittleEndian.PutUint16(small[i:], uint16(1000+rng.IntN(300)))
	}
	out = append(out, small)
	runs := make([]byte, 300000)
	for i := 0; i < len(runs); {
		n := 1 + rng.IntN(400)
		b := byte(rng.IntN(4))
		for k := 0; k < n && i < len(runs); k++ {
			runs[i] = b
			i++
		}
	}
	out = append(out, runs)
	ramp := make([]byte, 4*40000)
	for i := 0; i < len(ramp); i += 4 {
		binary.LittleEndian.PutUint32(ramp[i:], uint32(i/4))
	}
	out = append(out, ramp, make([]byte, 200000), []byte{}, []byte{7}, bytes.Repeat([]byte("ab"), 40))
	return out
}

// TestDF217Zstd: frames that the writer makes decode to what went in, with and without checksums.
func TestDF217Zstd(t *testing.T) {
	rng := rand.New(rand.NewPCG(217, 1))
	dir := os.Getenv("DF217_ZSTD_OUT") // lab: frames for libzstd to decode
	for i, p := range df217Samples(rng) {
		for _, sum := range []bool{false, true} {
			f := arrayZstd(p, sum)
			got, err := arrayUnzstd(f, int64(len(p)))
			if err != nil || !bytes.Equal(got, p) {
				t.Fatalf("sample %d, checksum %v: %v", i, sum, err)
			}
			if got, err := arrayUnzstd(f, -1); err != nil || !bytes.Equal(got, p) {
				t.Fatalf("sample %d without a size: %v", i, err)
			}
			if sum && len(p) > 0 {
				bad := bytes.Clone(f)
				bad[len(bad)-1] ^= 1
				if _, err := arrayUnzstd(bad, int64(len(p))); err == nil {
					t.Fatalf("sample %d: a wrong checksum passed", i)
				}
			}
			if dir != "" {
				os.WriteFile(dir+"/"+string(rune('a'+i))+map[bool]string{true: "s", false: ""}[sum]+".zst", f, 0o644)
				os.WriteFile(dir+"/"+string(rune('a'+i))+".raw", p, 0o644)
			}
			t.Logf("sample %d: %d -> %d", i, len(p), len(f))
		}
	}
}

func TestDF217ZstdSize(t *testing.T) {
	p, err := os.ReadFile(os.Getenv("DF217_CHUNK"))
	if err != nil {
		t.Skip("lab only")
	}
	t.Logf("%d -> %d", len(p), len(arrayZstd(p, false)))
}

func TestDF217ZstdFrame(t *testing.T) {
	p, err := os.ReadFile(os.Getenv("DF217_CHUNKS"))
	if err != nil {
		t.Skip("lab only")
	}
	total, n := 0, 0
	var sizes []int
	for i := 0; i+131072 <= len(p); i += 131072 {
		f := arrayZstd(p[i:i+131072], n%2 == 1)
		if got, err := arrayUnzstd(f, 131072); err != nil || !bytes.Equal(got, p[i:i+131072]) {
			t.Fatalf("chunk %d: %v", n, err)
		}
		os.WriteFile(fmt.Sprintf("%s.%d.zst", os.Getenv("DF217_CHUNKS"), n), f, 0o644)
		s := len(f)
		sizes = append(sizes, s)
		total += s
		n++
	}
	os.WriteFile(os.Getenv("DF217_CHUNKS")+".mine", []byte(fmt.Sprint(sizes)), 0o644)
	t0 := time.Now()
	for i := 0; i+131072 <= len(p); i += 131072 {
		arrayZstd(p[i:i+131072], false)
	}
	t.Logf("%d chunks -> %d, %.1f MB/s", n, total, float64(len(p))/time.Since(t0).Seconds()/1e6)
}
