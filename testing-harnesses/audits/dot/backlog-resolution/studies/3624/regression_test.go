package main

import (
	"crypto/sha256"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func stockDigestPlace3624(t *digestTable, sum [32]byte) (int, bool) {
	if 2*(len(t.keys)+1) > len(t.slots) {
		t.grow()
	}
	for h := t.hash(&sum) & t.mask; ; h = (h + 1) & t.mask {
		p := t.slots[h]
		if p == 0 {
			t.keys = append(t.keys, sum)
			if t.lens != nil {
				t.lens = append(t.lens, 0)
			}
			t.slots[h] = uint32(len(t.keys))
			return len(t.keys) - 1, true
		}
		if t.keys[p-1] == sum {
			return int(p - 1), false
		}
	}
}

func TestBacklogNativeDigestGrowth3624(t *testing.T) {
	var corpus [][32]byte
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	seen := map[[32]byte]bool{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(corpus) >= 3072 {
			return filepath.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		h := sha256.Sum256(b)
		if !seen[h] {
			seen[h] = true
			corpus = append(corpus, h)
		}
		return nil
	})
	if err != nil || len(corpus) < 3072 {
		t.Fatal(err, len(corpus))
	}
	// A true boundary case, including a repeated digest with changed length.
	for _, n := range []int{8, 16, 128, 1024} {
		stock, got := newDigestTable(n), newDigestTable(n)
		for i, h := range corpus[:n] {
			j, f := stockDigestPlace3624(stock, h)
			if j != i || !f {
				t.Fatal("stock fresh")
			}
			stock.lens[j] = int64(i)
			got.put(h, int64(i))
		}
		if len(stock.slots) != 2*n || len(got.slots) != 2*n {
			t.Fatal("initial slots")
		}
		var a, b, c, d runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		j, f := stockDigestPlace3624(stock, corpus[n/2])
		if f || j != n/2 {
			t.Fatal("stock duplicate")
		}
		stock.clash = stock.lens[j] != 123456
		stock.lens[j] = 123456
		runtime.ReadMemStats(&b)
		oldTime := time.Since(start)
		runtime.ReadMemStats(&c)
		start = time.Now()
		got.put(corpus[n/2], 123456)
		runtime.ReadMemStats(&d)
		newTime := time.Since(start)
		if !reflect.DeepEqual(stock.keys, got.keys) || !reflect.DeepEqual(stock.lens, got.lens) || stock.clash != got.clash || len(stock.slots) != 4*n || len(got.slots) != 2*n {
			t.Fatal("duplicate boundary contents or capacity", n)
		}
		t.Logf("boundary=%d duplicate expands stock slots=%d candidate=%d allocated=%d/%d elapsed=%s/%s", n, len(stock.slots), len(got.slots), b.TotalAlloc-a.TotalAlloc, d.TotalAlloc-c.TotalAlloc, oldTime, newTime)
		i, f := got.add(corpus[n], 987)
		if !f || i != n || len(got.slots) != 4*n || got.lens[i] != 987 {
			t.Fatal("fresh growth", n)
		}
	}
	// Independent stock oracle preserves first-seen order, add/put semantics,
	// latest length and clash state across actual unique and repeated inputs.
	for _, hint := range []int{0, 8, 32, 1024, 3072} {
		stock, got := newDigestTable(hint), newDigestTable(hint)
		rng := rand.New(rand.NewSource(int64(hint) + 77))
		for k := 0; k < 20000; k++ {
			idx := rng.Intn(len(corpus))
			if k < 2048 {
				idx = k
			}
			h := corpus[idx]
			length := int64(rng.Intn(1 << 16))
			j, f := stockDigestPlace3624(stock, h)
			if k%2 == 0 {
				if !f && stock.lens[j] != length {
					stock.clash = true
				}
				stock.lens[j] = length
				got.put(h, length)
				if got.find(h) != j {
					t.Fatal("put index")
				}
			} else {
				if f {
					stock.lens[j] = length
				}
				i, g := got.add(h, length)
				if i != j || g != f {
					t.Fatal("add result")
				}
			}
			if stock.clash != got.clash || stock.lens[j] != got.lens[j] || stock.len() != got.len() {
				t.Fatal("mapping", hint, k)
			}
		}
		if !reflect.DeepEqual(stock.keys, got.keys) || !reflect.DeepEqual(stock.lens, got.lens) {
			t.Fatal("ordered mapping")
		}
		for _, h := range corpus {
			if stock.find(h) != got.find(h) {
				t.Fatal("lookup")
			}
		}
	}
	// Shared index with no length slice remains unchanged on duplicates at half.
	t0, ok := indexDigests(corpus[:128])
	if !ok || t0.lens != nil {
		t.Fatal("index")
	}
	if i, f := t0.place(corpus[127]); i != 127 || f || len(t0.slots) != 256 || t0.lens != nil {
		t.Fatal("indexed duplicate")
	}
}
