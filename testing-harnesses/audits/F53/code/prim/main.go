// f53prim: per-byte cost of the primitives on ZeroS3's byte paths, on this host, warm buffers.
// Kernels copied from the pinned engine (protDouble, protMulAdd) are marked; the others are stdlib.
// Usage: GODEBUG=cpu.sha=off ./f53prim -size 1048576 -reps 5   (feature masks model older CPUs on this host)
package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"flag"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"runtime"
	"sort"
	"time"
)

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// engine: protDouble (zeros3.go 16j)
func protDouble(acc []byte) {
	n := len(acc) &^ 7
	for i := 0; i < n; i += 8 {
		v := binary.LittleEndian.Uint64(acc[i:])
		binary.LittleEndian.PutUint64(acc[i:], v<<1&0xfefefefefefefefe^v>>7&0x0101010101010101*0x1d)
	}
	for i := n; i < len(acc); i++ {
		acc[i] = acc[i]<<1 ^ acc[i]>>7*0x1d
	}
}

var gexp [510]byte
var glog [256]int

func init() {
	x := 1
	for i := range 255 {
		gexp[i], gexp[i+255] = byte(x), byte(x)
		glog[x] = i
		if x <<= 1; x&0x100 != 0 {
			x ^= 0x11d
		}
	}
}

// engine: protMulAdd default branch
func protMulAdd(dst, src []byte, c byte) {
	var t [256]byte
	for x := 1; x < 256; x++ {
		t[x] = gexp[glog[c]+glog[x]]
	}
	dst = dst[:len(src)]
	for i, v := range src {
		dst[i] ^= t[v]
	}
}

type res struct {
	Kernel string  `json:"kernel"`
	Size   int     `json:"size"`
	MBps   float64 `json:"mb_per_s"` // median of reps, 10^6 bytes of input per second
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
}

func bench(name string, size, reps int, f func()) res {
	// calibrate iterations to ~100 ms
	it := 1
	for {
		t := time.Now()
		for range it {
			f()
		}
		if time.Since(t) > 20*time.Millisecond {
			break
		}
		it *= 2
	}
	it *= 5
	var v []float64
	for range reps {
		t := time.Now()
		for range it {
			f()
		}
		v = append(v, float64(size)*float64(it)/time.Since(t).Seconds()/1e6)
	}
	sort.Float64s(v)
	return res{name, size, v[len(v)/2], v[0], v[len(v)-1]}
}

func main() {
	size := flag.Int("size", 1<<20, "buffer bytes")
	reps := flag.Int("reps", 5, "repetitions")
	flag.Parse()
	r := rand.New(rand.NewPCG(1, 2))
	a, b, c := make([]byte, *size), make([]byte, *size), make([]byte, *size)
	for i := range a {
		a[i], b[i] = byte(r.Uint32()), byte(r.Uint32())
	}
	copy(c, a)
	key := make([]byte, 16)
	blk, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(blk)
	var nonce [12]byte
	tag := make([]byte, 0, 16)
	slice := 16 << 10
	sink := 0
	out := []res{
		bench("sha256", *size, *reps, func() { s := sha256.Sum256(a); sink += int(s[0]) }),
		bench("sha256-16KiB-slices", *size, *reps, func() {
			for o := 0; o < len(a); o += slice {
				s := sha256.Sum256(a[o:min(o+slice, len(a))])
				sink += int(s[0])
			}
		}),
		bench("md5", *size, *reps, func() { s := md5.Sum(a); sink += int(s[0]) }),
		bench("gmac-tag(aes-gcm AAD)", *size, *reps, func() { t := gcm.Seal(tag[:0], nonce[:], nil, a); sink += int(t[0]) }),
		bench("crc32c", *size, *reps, func() { sink += int(crc32.Checksum(a, castagnoli)) }),
		bench("crc32-ieee", *size, *reps, func() { sink += int(crc32.ChecksumIEEE(a)) }),
		bench("subtle.XORBytes", *size, *reps, func() { subtle.XORBytes(b, b, a) }),
		bench("copy", *size, *reps, func() { copy(b, a) }),
		bench("bytes.Equal", *size, *reps, func() {
			if bytes.Equal(a, c) {
				sink++
			}
		}),
		bench("engine protDouble", *size, *reps, func() { protDouble(b) }),
		bench("engine protMulAdd(c=0x8e)", *size, *reps, func() { protMulAdd(b, a, 0x8e) }),
	}
	_ = sink
	enc := json.NewEncoder(os.Stdout)
	for _, o := range out {
		enc.Encode(struct {
			res
			Godebug string `json:"godebug"`
			Go      string `json:"go"`
		}{o, os.Getenv("GODEBUG"), runtime.Version()})
	}
}
