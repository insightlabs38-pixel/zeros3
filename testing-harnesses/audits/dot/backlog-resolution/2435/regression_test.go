package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogDirectNativeRepairSlice2435(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("owner")
	}
	store, e := OpenStore(t.TempDir())
	must(e)
	defer store.Close()
	for _, records := range []int{128, 512} {
		for _, rooted := range []bool{false, true} {
			b, e := store.newPackBuilderAs(tierCold, nil, records, rooted)
			must(e)
			for i := range records {
				src := raw
				if i%2 != 0 {
					src = elf
				}
				n := 4096 << uint(i%6)
				at := (i * 117903) % (len(src) - n)
				p := src[at : at+n]
				b.Add(sha256.Sum256(p), p)
			}
			path, _, e := b.Finish()
			must(e)
			_, _, e = verifyPackFile(path)
			must(e)
			orig, e := os.ReadFile(path)
			must(e)
			en, sum, e := readPackLayout(bytes.NewReader(orig), int64(len(orig)))
			must(e)
			id := hex.EncodeToString(sum[:])
			dir := t.TempDir()
			places := &protPlaces{all: []protPlace{{dir: filepath.Join(dir, "local"), local: true}}}
			must(os.MkdirAll(places.all[0].dir, 0700))
			for i := range 6 {
				p := filepath.Join(dir, fmt.Sprint(i))
				must(os.MkdirAll(filepath.Join(p, "tmp"), 0700))
				places.all = append(places.all, protPlace{dir: p, group: fmt.Sprint(i)})
			}
			g := protGeom{k: 4, m: 2, slice: protDefaultSlice, size: int64(len(orig))}
			var st protEncodeStats
			must(protEncodePack(path, id, g, false, places, nil, nil, &st, map[int]bool{}))
			sets, e := scanProtSets(places)
			must(e)
			if len(sets[id]) != 1 {
				t.Fatal("actual protection")
			}
			// Full first healthy aligned slice needs no scratch; partial first request still does.
			r, e := openProtSet(sets[id][0], places, path)
			must(e)
			f, e := os.Open(path)
			must(e)
			v := &protFixView{f: f, r: r, good: map[[2]int]bool{}, fix: map[[2]int][]byte{}}
			p := make([]byte, g.slice)
			n, e := v.ReadAt(p, 0)
			must(e)
			if n != len(p) || !bytes.Equal(p, orig[:len(p)]) || v.buf != nil {
				t.Fatal("full new slice fast path")
			}
			v2 := &protFixView{f: f, r: r, good: map[[2]int]bool{}, fix: map[[2]int][]byte{}}
			n, e = v2.ReadAt(p[:7], 1)
			must(e)
			if n != 7 || !bytes.Equal(p[:7], orig[1:8]) || v2.buf == nil {
				t.Fatal("partial original proof")
			}
			must(f.Close())
			r.close()
			lanes := []string{"one", "eight", "header", "index", "footer"}
			if records > 128 {
				lanes = []string{"one", "eight"}
			}
			for _, lane := range lanes {
				damaged := bytes.Clone(orig)
				var offsets []int64
				switch lane {
				case "one":
					offsets = []int64{int64(en[25].off) + 731}
				case "eight":
					for i := range 8 {
						offsets = append(offsets, int64(en[11+i*11].off)+37)
					}
				case "header":
					offsets = []int64{1}
				case "index":
					offsets = []int64{int64(len(orig) - packFooterSize - 16)}
				case "footer":
					offsets = []int64{int64(len(orig) - 1)}
				}
				for _, off := range offsets {
					damaged[off] ^= 1
				}
				var n0 int
				var bytes0 int64
				for rep := range 3 {
					for j := range 2 {
						arm := (rep + j) % 2
						scratch := filepath.Join(dir, fmt.Sprintf("scratch-%s-%d-%d", lane, rep, arm))
						must(os.WriteFile(scratch, damaged, 0600))
						r, e := openProtSet(sets[id][0], places, scratch)
						must(e)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						lock := func() (func(), error) { return func() {}, nil }
						var n int
						var wr int64
						if arm == 0 {
							n, wr, e = stockProtMendInPlace2435(r, scratch, lock)
						} else {
							n, wr, e = protMendInPlace(r, scratch, lock)
						}
						must(e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						r.close()
						if rep == 0 && j == 0 {
							n0, bytes0 = n, wr
						}
						if n != n0 || wr != bytes0 || n <= 0 {
							t.Fatal("native outcome differs", lane, n, wr, n0, bytes0)
						}
						actual, e := os.ReadFile(scratch)
						must(e)
						if !bytes.Equal(actual, orig) {
							t.Fatal("native whole repair differs")
						}
						_, _, e = verifyPackFile(scratch)
						must(e)
						must(os.Remove(scratch))
						t.Logf("records=%d rooted=%v lane=%s arm=%d rep=%d bytes=%d repaired=%d repair_bytes=%d allocation=%d wall=%s", records, rooted, lane, arm, rep, len(orig), n, wr, after.TotalAlloc-before.TotalAlloc, elapsed)
					}
				}
			}
			must(os.Remove(path))
		}
	}
}
