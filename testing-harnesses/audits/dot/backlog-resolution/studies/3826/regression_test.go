package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"unsafe"
)

func TestBacklogNativeMumblingRankSelect3826(t *testing.T) {
	var fixtures []struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixtures); e != nil {
		t.Fatal(e)
	}
	if len(fixtures) != 33 {
		t.Fatal("fixture count")
	}
	maxPrefix, totalRank, totalSelect := 0, 0, 0
	for i, x := range fixtures {
		p := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		wire, e := os.ReadFile(filepath.Join(p, "official.bin"))
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(filepath.Join(p, "positions.bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != x.Ref || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Positions {
			t.Fatal("actual source")
		}
		values := make([]int, 0, x.Cardinality)
		for j := 0; j < len(raw); j += 4 {
			values = append(values, int(binary.LittleEndian.Uint32(raw[j:])))
		}
		q, e := OpenMumblingBitmap(context.Background(), wire)
		if e != nil {
			t.Fatal(e)
		}
		if q.Cardinality() != len(values) {
			t.Fatal("actual source count")
		}
		for j := range wire {
			wire[j] ^= 0xff
		}
		if len(q.view.rankPrefix) != (len(q.view.descs)+31)/32+1 {
			t.Fatal("rank prefix geometry")
		}
		maxPrefix = max(maxPrefix, cap(q.view.rankPrefix)*int(unsafe.Sizeof(uint32(0))))
		wantRank := func(p int) int { return sort.SearchInts(values, p) }
		check := func(p int) {
			v, e := q.Rank(p)
			if e != nil || v != wantRank(p) {
				t.Fatal(x.Name, p, v, wantRank(p), e)
			}
			totalRank++
		}
		check(0)
		check(mumblingPositionLimit)
		rnd := rand.New(rand.NewSource(int64(3826 + i)))
		for j := 0; j < 257; j++ {
			a := rnd.Intn(mumblingPositionLimit + 1)
			b := rnd.Intn(mumblingPositionLimit + 1)
			check(a)
			check(b)
			lo, hi := min(a, b), max(a, b)
			v, e := q.RangeCardinality(lo, hi)
			if e != nil || v != wantRank(hi)-wantRank(lo) {
				t.Fatal("actual range", x.Name, lo, hi, v, e)
			}
		}
		for j := 0; j <= len(q.view.descs); j += 31 {
			check(j * 256)
		}
		step := max(1, len(values)/4096)
		for j := 0; j < len(values); j += step {
			v, e := q.Select(j)
			if e != nil || v != values[j] {
				t.Fatal("actual select", x.Name, j, v, e)
			}
			totalSelect++
			check(v)
			if v < mumblingPositionLimit {
				check(v + 1)
			}
		}
		if len(values) > 0 {
			v, e := q.Select(len(values) - 1)
			if e != nil || v != values[len(values)-1] {
				t.Fatal("last select", x.Name, v, e)
			}
		}
		if _, e = q.Select(len(values)); e == nil {
			t.Fatal("past end select")
		}
		if _, e = q.Select(-1); e == nil {
			t.Fatal("negative select")
		}
		if _, e = q.Rank(-1); e == nil {
			t.Fatal("negative rank")
		}
		if _, e = q.Rank(mumblingPositionLimit + 1); e == nil {
			t.Fatal("past end rank")
		}
		if _, e = q.RangeCardinality(2, 1); e == nil {
			t.Fatal("invalid range")
		}
		if len(values) > 4096 {
			var wg sync.WaitGroup
			for k := 0; k < 4; k++ {
				wg.Add(1)
				go func(k int) {
					defer wg.Done()
					for j := k; j < len(values); j += 127 {
						v, e := q.Select(j)
						if e != nil || v != values[j] {
							t.Errorf("concurrent immutable select")
						}
						r, e := q.Rank(v)
						if e != nil || r != j {
							t.Errorf("concurrent immutable rank")
						}
					}
				}(k)
			}
			wg.Wait()
		}
	}
	var nilBitmap *MumblingBitmap
	if _, e = nilBitmap.Rank(0); e == nil {
		t.Fatal("nil rank")
	}
	if _, e = nilBitmap.Select(0); e == nil {
		t.Fatal("nil select")
	}
	t.Logf("actual %d fixtures, exact rank queries=%d ordinal checks=%d max prefix structural bytes=%d", len(fixtures), totalRank, totalSelect, maxPrefix)
}
