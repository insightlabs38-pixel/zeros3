package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeDegradedHelperLatency2430(t *testing.T) {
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
	b, e := store.newPackBuilderAs(tierCold, nil, 128, true)
	must(e)
	for i := range 128 {
		src := raw
		if i%2 == 1 {
			src = elf
		}
		n := 4096 << uint(i%6)
		at := (i * 117903) % (len(src) - n)
		p := src[at : at+n]
		b.Add(sha256.Sum256(p), p)
	}
	path, _, e := b.Finish()
	must(e)
	defer os.Remove(path)
	_, _, e = verifyPackFile(path)
	must(e)
	orig, e := os.ReadFile(path)
	must(e)
	_, sum, e := readPackLayout(bytes.NewReader(orig), int64(len(orig)))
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
		t.Fatal("actual source set")
	}
	rows := g.slices(0)
	if rows < 32 {
		t.Fatal("geometry")
	}
	lanes := []struct {
		name    string
		missing int
		delay   func(row, j int) time.Duration
	}{
		{"healthy", 1, func(row, j int) time.Duration { return 0 }},
		{"persistent", 1, func(row, j int) time.Duration {
			if j == 1 {
				return 2 * time.Millisecond
			}
			return 0
		}},
		{"drift", 1, func(row, j int) time.Duration {
			if row < rows/2 && j == 1 || row >= rows/2 && j == 2 {
				return 2 * time.Millisecond
			}
			return 0
		}},
		{"all-pressure", 1, func(row, j int) time.Duration { return time.Millisecond }},
		{"no-spare", 2, func(row, j int) time.Duration {
			if j == 2 {
				return 2 * time.Millisecond
			}
			return 0
		}},
	}
	for _, lane := range lanes {
		stock, e := openProtSet(sets[id][0], places, "")
		must(e)
		for j := range lane.missing {
			stock.src[j] = nil
		}
		for s := range rows {
			actual, e := stock.row(s, []int{0})
			must(e)
			lo, hi := g.span(0, s)
			if !bytes.Equal(actual[0], orig[lo:hi]) {
				t.Fatal("native original row proof")
			}
		}
		stock.close()
		for _, adaptive := range []bool{false, true} {
			r, e := openProtSet(sets[id][0], places, "")
			must(e)
			for j := range lane.missing {
				r.src[j] = nil
			}
			var seen [6]int
			var scores [6]float64
			var selected [6]int
			var totalDelay time.Duration
			samples := make([]time.Duration, 0, rows)
			start := time.Now()
			for s := range rows {
				order := []int{1, 2, 3, 4, 5}
				if adaptive {
					// Prior-only observations, unknown first. Periodically reconsider an aged/unselected healthy helper.
					slices.SortStableFunc(order, func(a, b int) int {
						if seen[a] == 0 && seen[b] > 0 {
							return -1
						}
						if seen[b] == 0 && seen[a] > 0 {
							return 1
						}
						return cmp.Compare(scores[a], scores[b])
					})
					if s%8 == 7 {
						j := order[len(order)-1]
						order = append([]int{j}, order[:len(order)-1]...)
					}
				}
				before := time.Now()
				var use []int
				var got [][]byte
				for _, j := range order {
					if len(use) == r.g.k {
						break
					}
					lo, hi := r.g.span(j, s)
					if lo == hi {
						use = append(use, j)
						got = append(got, nil)
						continue
					}
					if len(r.src[j]) == 0 {
						continue
					}
					wait := lane.delay(s, j)
					totalDelay += wait
					at := time.Now()
					if wait > 0 {
						time.Sleep(wait)
					}
					v := r.slice(j, s)
					elapsed := float64(time.Since(at).Nanoseconds())
					if seen[j] == 0 {
						scores[j] = elapsed
					} else {
						scores[j] = 0.65*scores[j] + 0.35*elapsed
					}
					seen[j]++
					if v == nil {
						continue
					}
					selected[j]++
					use = append(use, j)
					got = append(got, v)
				}
				if len(use) != r.g.k {
					t.Fatal("needed independent verified helper count")
				}
				inv, e := protDecoder(r.g.k, use)
				must(e)
				lo, hi := r.g.span(0, s)
				out := make([]byte, hi-lo)
				for j := range use {
					protMulAdd(out, got[j], inv[0][j])
				}
				if !bytes.Equal(out, orig[lo:hi]) || sha256.Sum256(out) != r.sums[0][s] {
					t.Fatal("exact reconstructed native target", lane.name, s)
				}
				samples = append(samples, time.Since(before))
			}
			elapsed := time.Since(start)
			slices.Sort(samples)
			t.Logf("lane=%s adaptive=%v rows=%d native_verified_helper_bytes=%d induced_service_us=%d observed_wall_us=%d p95_us=%d selected=%v native_bad=%d", lane.name, adaptive, rows, r.read, totalDelay.Microseconds(), elapsed.Microseconds(), samples[(len(samples)-1)*95/100].Microseconds(), selected, r.bad)
			r.close()
		}
	}
}
