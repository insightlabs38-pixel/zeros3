package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogAnchorOccupancyFilter2416(t *testing.T) {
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
		t.Fatal("owner sources")
	}
	change := func(b []byte) []byte {
		p := bytes.Clone(b)
		for i := 4096; i < len(p); i += 4096 {
			p[i] ^= 1
		}
		return p
	}
	type fixture struct {
		name  string
		bases [][]byte
		to    []byte
	}
	fs := []fixture{{"source-near", [][]byte{raw[:1<<20]}, change(raw[:1<<20])}, {"source-rebase", [][]byte{raw[2<<20 : 3<<20]}, change(raw[:1<<20])}, {"elf-near", [][]byte{elf[:1<<20]}, change(elf[:1<<20])}, {"unrelated", [][]byte{raw[:1<<20]}, elf[:1<<20]}, {"multi-cross", [][]byte{raw[:350000], elf[100000:450000], nil, raw[2<<20 : (2<<20)+350000]}, append(bytes.Clone(raw[2<<20:(2<<20)+210000]), elf[120000:340000]...)}}
	for _, f := range fs {
		start := time.Now()
		x, e := dwDcoreBuildIndex(f.bases, dwDcoreDefaultParams())
		must(e)
		indexTime := time.Since(start)
		build := func() []uint64 {
			out := make([]uint64, (len(x.table)+63)/64)
			for i, v := range x.table {
				if v != 0 {
					out[i>>6] |= 1 << uint(i&63)
				}
			}
			return out
		}
		var times []int64
		var bm []uint64
		for range 5 {
			start := time.Now()
			bm = build()
			times = append(times, time.Since(start).Nanoseconds())
		}
		slices.Sort(times)
		for i, v := range x.table {
			if (v != 0) != (bm[i>>6]&(1<<uint(i&63)) != 0) {
				t.Fatal("exact bitmap")
			}
		}
		for _, loc := range []int{0, 32} {
			stock := x.MatchLocal(f.to, loc)
			var c bitmapCounts2416
			count := x.MatchCount2416(f.to, loc, &c)
			candidate := x.MatchBitmap2416(f.to, loc, bm)
			if !reflect.DeepEqual(stock, count) || !reflect.DeepEqual(stock, candidate) {
				t.Fatal("exact operation", f.name, loc)
			}
			var out []byte
			for _, op := range candidate {
				if op.TPos != int64(len(out)) {
					t.Fatal("positions")
				}
				if op.Base < 0 {
					out = append(out, op.Lit...)
				} else {
					out = append(out, f.bases[op.Base][op.Off:op.Off+op.N]...)
				}
			}
			if !bytes.Equal(out, f.to) {
				t.Fatal("exact reconstruction")
			}
			var elapsed [2][]int64
			for rep := range 5 {
				for j := range 2 {
					arm := (rep + j) % 2
					runtime.GC()
					start := time.Now()
					var o []dwDcoreOp
					for range 3 {
						if arm == 0 {
							o = x.MatchLocal(f.to, loc)
						} else {
							o = x.MatchBitmap2416(f.to, loc, bm)
						}
					}
					elapsed[arm] = append(elapsed[arm], time.Since(start).Nanoseconds()/3)
					if !reflect.DeepEqual(o, stock) {
						t.Fatal("timed exact")
					}
					runtime.KeepAlive(o)
				}
			}
			for i := range elapsed {
				slices.Sort(elapsed[i])
			}
			t.Logf("input=%s loc=%d table_words=%d occupied=%d bitmap_bytes=%d index_build_ns=%d bitmap_build_median_ns=%d calls=%d first_empty=%d stock_match_median_ns=%d filtered_match_median_ns=%d raw=%v", f.name, loc, len(x.table), x.Anchors, len(bm)*8, indexTime.Nanoseconds(), times[2], c.calls, c.firstEmpty, elapsed[0][2], elapsed[1][2], elapsed)
		}
	}
}
