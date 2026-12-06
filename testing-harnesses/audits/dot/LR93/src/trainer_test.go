package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type model193 struct {
	name   string
	cover  func([][]byte, int) []byte
	choose func([]compactCandidate, func([32]byte) ([]byte, error), int) *packDict
}

var models193 = []model193{
	{"base", coverbase193, selectbase193}, {"compact", covercompact193, selectcompact193},
	{"middle", covermiddle193, selectmiddle193},
	{"sparse", coversparse193, selectsparse193}, {"offset2", coveroffset2193, selectoffset2193},
	{"offset4", coveroffset4193, selectoffset4193}, {"hashed2", coverhashed2193, selecthashed2193},
	{"hashed4", coverhashed4193, selecthashed4193},
}

type data193 struct {
	name        string
	train, test [][]byte
	budget      int
}

func corpora193(t *testing.T) []data193 {
	t.Helper()
	root := os.Getenv("LR93_CORPUS")
	rnd := rand.New(rand.NewSource(193))
	get := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(root, name+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	batch := func(names []string, n, k int) ([][]byte, [][]byte) {
		var train, test [][]byte
		for _, name := range names {
			b := get(name)
			cut := len(b) * 3 / 5
			for i := range n {
				l, r := 0, cut
				if i%3 == 2 {
					l, r = cut, len(b)
				}
				off := l + rnd.Intn(r-l-k+1)
				if i%3 == 2 {
					test = append(test, b[off:off+k])
				} else {
					train = append(train, b[off:off+k])
				}
			}
		}
		return train, test
	}
	var out []data193
	add := func(name string, names []string, n, k, budget int) {
		a, b := batch(names, n, k)
		out = append(out, data193{name, a, b, budget})
	}
	add("dev-logs", []string{"Apache", "HDFS", "Hadoop", "Linux"}, 12, 16<<10, 48<<10)
	add("held-logs", []string{"OpenSSH", "OpenStack"}, 21, 24<<10, 96<<10)
	add("held-binary", []string{"gofmt", "go-exec", "git-elf", "held-sqlite"}, 24, 28<<10, 96<<10)
	add("images", []string{"benchRGB.png-pixels", "benchNRGBA-opaque.png-pixels"}, 9, 8<<10, 32<<10)
	return out
}
func TestLR93Exact(t *testing.T) {
	var all []data193
	for _, lane := range []string{"runs", "three-heavy", "noise", "uneven"} {
		rnd := rand.New(rand.NewSource(93))
		all = append(all, data193{name: lane, budget: 35 << 10})
		for i := range 256 {
			var b []byte
			switch lane {
			case "runs":
				b = bytes.Repeat([]byte{byte(i % 3)}, 1025+i%7)
			case "three-heavy":
				for k := range 3 {
					b = append(b, bytes.Repeat([]byte{byte(k)}, 270)...)
				}
			case "noise":
				b = make([]byte, 831)
				rnd.Read(b)
			case "uneven":
				b = make([]byte, 13+i%43)
				rnd.Read(b)
			}
			all[len(all)-1].train = append(all[len(all)-1].train, b)
		}
	}
	for _, d := range append(corpora193(t), all...) {
		caps := []int{d.budget}
		sizes := []int{len(d.train)}
		if len(d.train) == 256 {
			caps = []int{1023, 1024, 32 << 10, 32<<10 + 1, 35 << 10}
			sizes = []int{0, 1, 4, 254, 255, 256}
		}
		for _, n := range sizes {
			for _, cap := range caps {
				want := coverbase193(d.train[:n], cap)
				if !bytes.Equal(coverPackDict(d.train[:n], cap), want) {
					t.Fatalf("selected exact trainer differs %s n=%d budget=%d", d.name, n, cap)
				}
				got := covercompact193(d.train[:n], cap)
				if !bytes.Equal(got, want) {
					t.Fatalf("compact differs %s n=%d budget=%d", d.name, n, cap)
				}
				if !bytes.Equal(covermiddle193(d.train[:n], cap), want) {
					t.Fatalf("middle differs %s n=%d budget=%d", d.name, n, cap)
				}
				if os.Getenv("LR93_SPARSE") == "1" {
					got = coversparse193(d.train[:n], cap)
					if !bytes.Equal(got, want) {
						t.Fatalf("sparse differs %s n=%d budget=%d", d.name, n, cap)
					}
				}
			}
		}
	}
}
func TestLR93Train(t *testing.T) {
	n := 3
	if os.Getenv("LR93_ONCE") != "" {
		n = 1
	}
	for _, d := range corpora193(t) {
		for rep := 0; rep < n; rep++ {
			for k := range models193 {
				i := (k + rep) % len(models193)
				if rep%2 != 0 {
					i = len(models193) - 1 - i
				}
				m := models193[i]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				x := m.cover(d.train, d.budget)
				ns := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("LR93TRAIN %s %d %s %d %d %d %d %x\n", d.name, rep, m.name, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(x), sha256.Sum256(x))
			}
		}
	}
}
