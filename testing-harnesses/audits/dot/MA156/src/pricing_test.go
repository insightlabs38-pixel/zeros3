package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type trialReceipt156 struct {
	best       int
	cands      []*packDict
	nets       []int64
	probeCount int
	blockCount int64
}
type fixture156 struct {
	name   string
	list   []compactCandidate
	source map[[32]byte][]byte
	dev    bool
}

func fixtureList156(t *testing.T) []fixture156 {
	root := os.Getenv("MA156_CORPUS")
	r := rand.New(rand.NewSource(156006))
	get := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(root, name+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	tests := []struct {
		name  string
		files []string
		sizes []int
		count int
		dev   bool
	}{
		{"dev-short-logs", []string{"Apache", "HDFS", "Hadoop"}, []int{13 << 10, 19 << 10}, 30, true},
		{"held-service-logs", []string{"OpenSSH", "OpenStack"}, []int{10 << 10, 16 << 10, 29 << 10}, 44, false},
		{"held-large-logs", []string{"OpenSSH", "OpenStack"}, []int{33 << 10, 92 << 10, 144 << 10}, 24, false},
		{"dev-exe", []string{"git-elf", "gofmt"}, []int{17 << 10, 27 << 10, 49 << 10}, 32, true},
		{"held-mixed", []string{"go-exec", "held-sqlite", "openssl-elf", "benchNRGBA-opaque.png-pixels"}, []int{12 << 10, 33 << 10, 77 << 10}, 48, false},
		{"held-raw-shift", []string{"OpenSSH", "Hadoop", "held-sqlite"}, []int{8 << 10, 16 << 10, 103 << 10}, 40, false},
		{"held-database-pages", []string{"dev-sqlite", "held-sqlite"}, []int{4096, 20480, 32768, 65536}, 35, false},
		{"held-pixels-and-log", []string{"benchRGB.png-pixels", "benchNRGBA-opaque.png-pixels", "OpenStack"}, []int{8192, 28672, 46080}, 36, false},
		{"held-logs-size-walk", []string{"Linux", "Apache", "Hadoop"}, []int{16384, 28672, 45056, 65536}, 30, false},
		{"held-elf-tail-shift", []string{"openssl-elf", "go-exec", "git-elf"}, []int{10240, 18432, 73728}, 37, false},
		{"held-short-noise", []string{"held-sqlite"}, []int{12288, 23552}, 25, false},
	}
	var out []fixture156
	extra := os.Getenv("MA156_HOLDOUT") != ""
	for ti, c := range tests {
		if extra && ti < 6 {
			continue
		}
		if !extra && ti >= 6 {
			continue
		}
		x := fixture156{name: c.name, source: make(map[[32]byte][]byte), dev: c.dev}
		var material [][]byte
		for _, f := range c.files {
			material = append(material, get(f))
		}
		for i := range c.count {
			b := material[i%len(material)]
			n := c.sizes[i%len(c.sizes)]
			var off int
			if extra {
				level := (i*3 + i/len(material)) % 4
				cut := min(len(b)-n, len(b)*(2+level)/8)
				off = cut + r.Intn(len(b)-cut-n+1)
			} else {
				off = r.Intn(len(b) - n + 1)
			}
			z := b[off : off+n]
			if (c.name == "held-raw-shift" || c.name == "held-elf-tail-shift") && i%3 == 0 || c.name == "held-short-noise" {
				z = slices.Clone(z)
				j := 3 * len(z) / 8
				if c.name == "held-short-noise" {
					j = 0
				}
				r.Read(z[j:])
			}
			sum := sha256.Sum256(z)
			if _, ok := x.source[sum]; ok {
				continue
			}
			x.source[sum] = z
			x.list = append(x.list, compactCandidate{sum: sum, size: int64(len(z))})
		}
		out = append(out, x)
	}
	return out
}
func priceActual156(x fixture156, d *packDict, sample []int, first bool) int64 {
	c := newPackCompressor()
	c.native, c.blockLog, c.blk = true, nativeBlockLog, d
	var total int64
	for _, i := range sample {
		b := x.source[x.list[i].sum]
		if first {
			b = b[:min(len(b), 1<<nativeBlockLog)]
		}
		z, _ := c.encode(b)
		total += int64(len(z))
	}
	return total
}
func overhead156(d *packDict) int64 {
	if d == nil {
		return 0
	}
	return int64(2*len(d.stream) + len(nativeDictCopyMagic) + 2*packRecordBytes)
}
func seq156(list []compactCandidate) []int {
	x := make([]int, len(list))
	for i := range x {
		x[i] = i
	}
	return x
}
func sample156(list []compactCandidate, k int) []int {
	x := make([]int, min(k, len(list)))
	for i := range x {
		x[i] = (2*i + 1) * len(list) / (2 * len(x))
	}
	return x
}
func price157(x fixture156, d *packDict, samples []int, first bool) int64 {
	if !first {
		var nom, den int64
		for _, c := range x.list {
			nom += c.size
		}
		for _, i := range samples {
			den += x.list[i].size
		}
		if den > 0 {
			return (priceActual156(x, d, samples, false) * nom / den) + overhead156(d)
		}
	}
	return priceActual156(x, d, samples, first)*int64(len(x.list))/int64(len(samples)) + overhead156(d)
}
func artifact156(t *testing.T, s *Store, x fixture156, d *packDict) int64 {
	t.Helper()
	c := newPackCompressor()
	c.native, c.blockLog, c.blk = true, nativeBlockLog, d
	b, e := s.newPackBuilder(tierCold, c, len(x.list))
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	if d != nil {
		b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
	}
	for _, q := range x.list {
		b.Add(q.sum, x.source[q.sum])
	}
	if d != nil {
		b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	f, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = verifyPackFile(path); e != nil {
		t.Fatal(e)
	}
	return f.Size()
}
func TestMA156Pricing(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, x := range fixtureList156(t) {
		t.Run(x.name, func(t *testing.T) {
			read := func(k [32]byte) ([]byte, error) { return x.source[k], nil }
			cur := selectNativeDict(x.list, read, nativeDictMaxBytes)
			control := instrument156(x.list, read, nativeDictMaxBytes, false)
			if len(control.cands) > 0 && !reflect.DeepEqual(cur, control.cands[control.best]) {
				t.Fatal("instrumentation changed baseline")
			}
			if len(control.cands) == 0 {
				return
			}
			q := instrument156(x.list, read, nativeDictMaxBytes, true)
			ex := make([]int64, len(q.cands))
			first := slices.Clone(ex)
			full := slices.Clone(ex)
			strat := slices.Clone(ex)
			selected := func(v []int64) int {
				best := 0
				for i := 1; i < len(v); i++ {
					if q.cands[i] != nil && v[i] < v[best] {
						best = i
					}
				}
				return best
			}
			seq, samples := seq156(x.list), sample156(x.list, 10)
			for i, d := range q.cands {
				if i != 0 && d == nil {
					continue
				}
				begin := time.Now()
				ex[i] = priceActual156(x, d, seq, false) + overhead156(d)
				tNS := time.Since(begin).Nanoseconds()
				begin = time.Now()
				first[i] = price157(x, d, samples, true)
				fNS := time.Since(begin).Nanoseconds()
				begin = time.Now()
				full[i] = priceActual156(x, d, samples, false)*int64(len(seq))/int64(len(samples)) + overhead156(d)
				rNS := time.Since(begin).Nanoseconds()
				begin = time.Now()
				strat[i] = price157(x, d, samples, false)
				sNS := time.Since(begin).Nanoseconds()
				n, l := 0, 0
				if d != nil {
					n, l = len(d.data), len(d.stream)
				}
				fmt.Printf("MA156CAND %s %t %d %d %d %d %d %d %d %d %d %d %d %d\n", x.name, x.dev, i, n, l, q.nets[i], ex[i], first[i], full[i], strat[i], tNS, fNS, rNS, sNS)
			}
			bas := 0
			for i, d := range q.cands {
				if cur != nil && d != nil && cur.sha == d.sha && bytes.Equal(cur.stream, d.stream) {
					bas = i
					break
				}
			}
			if cur != nil && bas == 0 {
				t.Fatal("default winner missing in expanded sizes")
			}
			oracle, a, b, c := selected(ex), selected(first), selected(full), selected(strat)
			r1, r2 := artifact156(t, s, x, q.cands[bas]), artifact156(t, s, x, q.cands[oracle])
			if r1-r2 != ex[bas]-ex[oracle] {
				t.Fatal("price arithmetic vs actual artifact mismatch")
			}
			fmt.Printf("MA156FINAL %s %t %d %d %d %d %d %d %d %d %d %d %d %d\n", x.name, x.dev, len(seq), q.probeCount, bas, q.best, oracle, a, b, c, ex[bas]-ex[oracle], ex[q.best]-ex[oracle], ex[a]-ex[oracle], ex[b]-ex[oracle])
		})
	}
}
