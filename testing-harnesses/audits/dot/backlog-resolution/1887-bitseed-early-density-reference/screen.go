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
	"syscall"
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

// Both variants preserve the exact accepted/held cardinality-pricing hint;
// early negative uses monotone occupied bitmap count and exact floating threshold.
func price1887(base []byte, alignments, stride int, early bool) (hint, scanned, marked int) {
	slots := len(base) * alignments / stride
	if slots < 1<<20 {
		return slots, 0, 0
	}
	const buckets = 1 << 16
	const sample = 128
	estimate := func(n int) float64 { return -buckets * math.Log1p(-float64(n)/buckets) * sample }
	cutoff := buckets
	if early {
		lo, hi := 0, buckets
		for lo < hi {
			m := (lo + hi) / 2
			if estimate(m) > float64(slots)/4 {
				hi = m
			} else {
				lo = m + 1
			}
		}
		cutoff = lo
	}
	var seen [buckets / 64]uint64
	for start := 0; start+8 < len(base); start += stride {
		for shift := 0; shift < alignments; shift++ {
			scanned++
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
			mask := uint64(1) << (bit & 63)
			if early && seen[bit>>6]&mask == 0 {
				marked++
				if marked >= cutoff {
					return slots, scanned, marked
				}
			}
			seen[bit>>6] |= mask
		}
	}
	if !early {
		for _, v := range seen {
			marked += bits.OnesCount64(v)
		}
	}
	if marked == buckets {
		return slots, scanned, marked
	}
	e := estimate(marked)
	if e <= float64(slots)/4 {
		return min(slots, max(4096, int(math.Ceil(e*1.25)))), scanned, marked
	}
	return slots, scanned, marked
}
func cpu() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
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
		orig, _, _ := price1887(c.data, 8, 4, false)
		for rep := 0; rep < 12; rep++ {
			for j := 0; j < 2; j++ {
				mode := (rep + j) % 2
				start := time.Now()
				a := cpu()
				hint, n, m := price1887(c.data, 8, 4, mode == 1)
				dt := cpu() - a
				wall := time.Since(start)
				if hint != orig {
					panic("hint changed")
				}
				fmt.Printf("case=%s SHA=%x mode=%d rep=%d hint=%d scanned=%d marked=%d cpu_ns=%d wall_ns=%d\n", c.name, sha256.Sum256(c.data), mode, rep, hint, n, m, dt, wall.Nanoseconds())
			}
		}
	}
}
