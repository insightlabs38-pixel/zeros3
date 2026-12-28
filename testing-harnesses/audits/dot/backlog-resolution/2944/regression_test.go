package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type sstRestart2944 struct {
	rec                    *repSSRecipe
	stride                 int
	starts, before, groups []int64
}

func sstIndex2944(rec *repSSRecipe, k int) *sstRestart2944 {
	x := &sstRestart2944{rec: rec, stride: k}
	var p, r int64
	for i, b := range rec.Blocks {
		if i%k == 0 {
			x.starts = append(x.starts, p)
			x.before = append(x.before, r)
		}
		p += int64(b.CSize) + repSStrailerLen
		r += int64(b.Entries)
	}
	x.starts = append(x.starts, p)
	x.before = append(x.before, r)
	var g int64
	for i, n := range rec.Groups {
		if i%k == 0 {
			x.groups = append(x.groups, g)
		}
		g += int64(n)
	}
	x.groups = append(x.groups, g)
	return x
}
func (x *sstRestart2944) block(off int64) (int, int64, int64) {
	j := sort.Search(len(x.starts)-1, func(i int) bool { return x.starts[i+1] > off })
	if j == len(x.starts)-1 {
		return len(x.rec.Blocks), x.starts[j], x.before[j]
	}
	i := j * x.stride
	p, r := x.starts[j], x.before[j]
	for i < len(x.rec.Blocks) {
		b := x.rec.Blocks[i]
		n := int64(b.CSize) + repSStrailerLen
		if p+n > off {
			break
		}
		p += n
		r += int64(b.Entries)
		i++
	}
	return i, p, r
}
func (x *sstRestart2944) group(r int64) (int, int64) {
	j := sort.Search(len(x.groups)-1, func(i int) bool { return x.groups[i+1] > r })
	if j == len(x.groups)-1 {
		return len(x.rec.Groups), x.groups[j]
	}
	g := j * x.stride
	p := x.groups[j]
	for g < len(x.rec.Groups) {
		n := int64(x.rec.Groups[g])
		if p+n > r {
			break
		}
		p += n
		g++
	}
	return g, p
}
func TestBacklogSSTRestart2944(t *testing.T) {
	var manifest []struct {
		Name, SHA256 string
		Bytes        int
	}
	root := "/tmp/zs-resume/studies/1988/data"
	b, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	for _, v := range manifest {
		body, e := os.ReadFile(filepath.Join(root, v.Name+".sst"))
		if e != nil || len(body) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != v.SHA256 {
			t.Fatal("source", v, e)
		}
		for _, form := range []repSSForm{repSSFormBlocks, repSSFormUKV} {
			store := map[repSSID][]byte{}
			recipe, _, _, e := repSSEncode(bytes.NewReader(body), int64(len(body)), repSSOptions{Form: form, Limits: repStructuredSSTLimits()}, func(_ string, id repSSID, p []byte) error {
				if sha256.Sum256(p) != id {
					return fmt.Errorf("identity")
				}
				if _, ok := store[id]; !ok {
					store[id] = bytes.Clone(p)
				}
				return nil
			})
			if e != nil {
				t.Logf("%s form=%v declined: %v", v.Name, form, e)
				continue
			}
			rec, e := repSSParseRecipe(recipe, repStructuredSSTLimits())
			if e != nil {
				t.Fatal(e)
			}
			stock := repSSIndex(rec)
			get := func(i int, id repSSID) ([]byte, error) {
				b, ok := store[id]
				if !ok {
					return nil, fmt.Errorf("missing")
				}
				return b, nil
			}
			var full bytes.Buffer
			if _, e = repSSdecodeIndexed(&full, stock, get, 0, -1, repStructuredSSTLimits()); e != nil || !bytes.Equal(full.Bytes(), body) {
				t.Fatal("full replay", e)
			}
			for _, stride := range []int{8, 16, 32} {
				x := sstIndex2944(rec, stride)
				check := func(off int64) {
					i, p, r := x.block(off)
					want := sort.Search(len(rec.Blocks), func(i int) bool { return stock.starts[i+1] > off })
					if i != want || p != stock.starts[want] || r != stock.before[want] {
						t.Fatal("block", off, i, want, p, r)
					}
					if rec.Form != repSSFormBlocks && i < len(rec.Blocks) {
						g, acc := x.group(r)
						want := sort.Search(len(rec.Groups), func(i int) bool { return stock.groups[i+1] > r })
						if g != want || acc != stock.groups[want] {
							t.Fatal("group", r, g, want, acc)
						}
					}
				}
				for i := 0; i < len(rec.Blocks); i++ {
					check(stock.starts[i])
					check(stock.starts[i+1] - 1)
				}
				check(stock.starts[len(rec.Blocks)])
				var q uint64 = 123456789
				offsets := make([]int64, 40000)
				for i := range offsets {
					q = q*6364136223846793005 + 1
					offsets[i] = int64((q >> 16) % uint64(rec.Size))
				}
				for _, off := range offsets {
					check(off)
				}
				start := time.Now()
				sink := int64(0)
				for _, off := range offsets {
					i := sort.Search(len(rec.Blocks), func(i int) bool { return stock.starts[i+1] > off })
					sink += stock.starts[i] + stock.before[i]
				}
				base := time.Since(start)
				start = time.Now()
				sum := int64(0)
				for _, off := range offsets {
					_, p, r := x.block(off)
					sum += p + r
				}
				elapsed := time.Since(start)
				if sum != sink {
					t.Fatal("sum")
				}
				t.Logf("%s form=%v blocks=%d groups=%d stride=%d full-directory=%d restart-directory=%d stock-query-ns=%.1f sparse-query-ns=%.1f", v.Name, form, len(rec.Blocks), len(rec.Groups), stride, 8*(len(stock.starts)+len(stock.before)+len(stock.groups)), 8*(cap(x.starts)+cap(x.before)+cap(x.groups)), float64(base.Nanoseconds())/float64(len(offsets)), float64(elapsed.Nanoseconds())/float64(len(offsets)))
			}
		}
	}
}
