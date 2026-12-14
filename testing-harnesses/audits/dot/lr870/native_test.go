package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type arena struct {
	bytes   string
	offsets []uint32
	width   int
}

func index(keys []string, width int) *arena {
	var a arena
	a.width = width
	a.offsets = make([]uint32, 0, len(keys)+1)
	var b strings.Builder
	for i, k := range keys {
		a.offsets = append(a.offsets, uint32(b.Len()))
		p := 0
		if width > 0 {
			if i%width != 0 {
				base := keys[i-i%width]
				for p < 255 && p < len(base) && p < len(k) && base[p] == k[p] {
					p++
				}
			}
			b.WriteByte(byte(p))
		}
		b.WriteString(k[p:])
	}
	if b.Len() > int(^uint32(0)) {
		panic("test arena exceeds offset domain")
	}
	a.offsets = append(a.offsets, uint32(b.Len()))
	a.bytes = b.String()
	return &a
}
func (a *arena) compare(i int, key string) int {
	seg := a.bytes[a.offsets[i]:a.offsets[i+1]]
	if a.width == 0 {
		return strings.Compare(seg, key)
	}
	prefix := int(seg[0])
	j := i - i%a.width
	end := min(prefix, len(key))
	start := a.offsets[j] + 1
	if c := strings.Compare(a.bytes[start:start+uint32(end)], key[:end]); c != 0 {
		return c
	}
	if end < prefix {
		return 1
	}
	return strings.Compare(seg[1:], key[end:])
}
func (a *arena) find(q string) (int, bool) {
	n := len(a.offsets) - 1
	i := sort.Search(n, func(i int) bool { return a.compare(i, q) >= 0 })
	return i, i < n && a.compare(i, q) == 0
}
func names(t *testing.T, p string) []string {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	var keys []string
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		_, k, ok := strings.Cut(h.Name, "/")
		if ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return slices.Compact(keys)
}
func stock(keys []string) func(string) (int, bool) {
	return func(q string) (int, bool) { i := sort.SearchStrings(keys, q); return i, i < len(keys) && keys[i] == q }
}

var resultSink int

func TestLR870KeyArena(t *testing.T) {
	root := os.Getenv("LR870_FIXTURES")
	if root == "" {
		t.Fatal("verified archives required")
	}
	var corpora = map[string][]string{}
	for k, p := range map[string]string{"curl": "lr735/fixture/curl-8.24.0.tar.gz", "libarchive": "lr803/fixture/libarchive-3.8.9.tar.gz", "cmake": "lr735/fixture/cmake-4.3.6.tar.gz"} {
		corpora[k] = names(t, filepath.Join(root, p))
		if len(corpora[k]) < 500 {
			t.Fatal("archive lacks actual members", k)
		}
	}
	var opaque []string
	for i := 0; i < len(corpora["cmake"]); i++ {
		d := sha256.Sum256(fmt.Appendf(nil, "lr870#%d", i))
		opaque = append(opaque, string(d[:27]))
	}
	sort.Strings(opaque)
	corpora["opaque"] = opaque
	for _, label := range []string{"curl", "libarchive", "cmake", "opaque"} {
		keys := corpora[label]
		flat, anchor := index(keys, 0), index(keys, 8)
		base := stock(keys)
		arms := [4]func(string) (int, bool){base, flat.find, anchor.find, base}
		queries := make([]string, 0, 3*len(keys)+4)
		for _, k := range keys {
			queries = append(queries, k, k+"\x00", k[:len(k)/2])
		}
		queries = append(queries, "", "\x00", "\xff", strings.Repeat("x", 1024))
		rnd := rand.New(rand.NewPCG(81, 9423))
		rnd.Shuffle(len(queries), func(i, j int) { queries[i], queries[j] = queries[j], queries[i] })
		for _, q := range queries {
			j, w := base(q)
			for a := 1; a <= 2; a++ {
				if n, yes := arms[a](q); n != j || yes != w {
					t.Fatalf("%q rank mismatch %d %t vs %d %t", q, n, yes, j, w)
				}
			}
		}
		charge := 16 * len(keys)
		for _, k := range keys {
			charge += len(k)
		}
		t.Logf("LR870 exact dataset=%s keys=%d probes=%d stock_charge=%d flat=%d anchored=%d", label, len(keys), len(queries), charge, len(flat.bytes)+4*len(flat.offsets), len(anchor.bytes)+4*len(anchor.offsets))
		for r, order := range [6][4]int{{0, 1, 2, 3}, {1, 3, 0, 2}, {2, 0, 3, 1}, {3, 2, 1, 0}, {0, 3, 2, 1}, {2, 1, 3, 0}} {
			for _, a := range order {
				var total int
				start := time.Now()
				for i := 0; i < 32768; i++ {
					n, ok := arms[a](queries[(i+r*7919)%len(queries)])
					if ok {
						total += n + 1
					} else {
						total -= n + 1
					}
				}
				elapsed := time.Since(start)
				resultSink = total
				alloc := testing.AllocsPerRun(500, func() {
					j, ok := arms[a](queries[376%len(queries)])
					if ok {
						resultSink = j
					}
				})
				t.Logf("LR870_LANE family=%s round=%d arm=%d elapsed=%d ops=32768 sample_allocs=%.2f check=%d", label, r, a, elapsed.Nanoseconds(), alloc, total)
			}
		}
	}
}
