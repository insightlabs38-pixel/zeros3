package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"time"
)

func gf2Word(raw []byte, bit int) uint64 {
	at, shift := bit/8, uint(bit%8)
	word := binary.LittleEndian.Uint64(raw[at:])
	if shift != 0 {
		word = word>>shift | uint64(raw[at+8])<<(64-shift)
	}
	return word
}

// Read all seed positions with a small, fixed sampled distinct sketch.
// Seed-based sampling, not position-based, retains duplicates with the same
// membership. Hash avalanching is for pricing only, never COPY authority.
func seedEstimate(base []byte, alignments, stride int) (estimate, marked, slots int) {
	const buckets = 1 << 16
	const sample = 128
	var seen [buckets / 64]uint64
	for start := 0; start+8 < len(base); start += stride {
		for shift := 0; shift < alignments; shift++ {
			slots++
			h := gf2Word(base, start*8+shift)
			h ^= h >> 30
			h *= 0xbf58476d1ce4e5b9
			h ^= h >> 27
			h *= 0x94d049bb133111eb
			h ^= h >> 31
			if h&(sample-1) != 0 {
				continue
			}
			bit := (h >> 7) & (buckets - 1)
			seen[bit>>6] |= 1 << (bit & 63)
		}
	}
	for _, v := range seen {
		marked += bits.OnesCount64(v)
	}
	if marked == buckets {
		return slots, marked, slots
	}
	estimate = int(math.Ceil(-buckets * math.Log1p(-float64(marked)/buckets) * sample))
	return estimate, marked, slots
}
func main() {
	must := func(e error) {
		if e != nil {
			panic(e)
		}
	}
	read := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	prior := read("/tmp/zs-base207/zeros3.go")
	corpus := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	a := read(filepath.Join(corpus, "curl-8.23.0.tar.gz"))
	makezip := func(data []byte, repeated bool) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for i := range 32 {
			f, e := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("part-%02d.go", i), Method: zip.Store})
			must(e)
			off := i * 65536
			if repeated {
				off = (i % 2) * 65536
			}
			_, e = f.Write(data[off : off+65536])
			must(e)
		}
		must(w.Close())
		return b.Bytes()
	}
	cases := []struct {
		name     string
		data     []byte
		expected int
	}{
		{"real-gzip", a, 8906384}, {"source-stored-zip", makezip(prior, false), 2390154}, {"repeated-stored-zip", makezip(prior, true), 212921}, {"mixed-real-repeated-tail", append(bytes.Clone(a[:1<<20]), bytes.Repeat(prior[:4096], 256)...), 2102177},
	}
	for _, c := range cases {
		for trial := 0; trial < 3; trial++ {
			start := time.Now()
			e, m, n := seedEstimate(c.data, 8, 4)
			elapsed := time.Since(start)
			hint := n
			if e < n/2 {
				hint = min(n, max(4096, e+e/4))
			}
			fmt.Printf("name=%s sha=%x trial=%d slots=%d occupied=%d estimate=%d knownDistinct=%d proposedHint=%d screenNs=%d\n", c.name, sha256.Sum256(c.data), trial, n, m, e, c.expected, hint, elapsed.Nanoseconds())
		}
	}
}
