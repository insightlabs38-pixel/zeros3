package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeSSTRestart2947(t *testing.T) {
	var manifest []struct {
		Name, SHA256 string
		Bytes        int
	}
	path := "/tmp/zs-resume/studies/1988/data"
	b, e := os.ReadFile(filepath.Join(path, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	for _, v := range manifest {
		body, e := os.ReadFile(filepath.Join(path, v.Name+".sst"))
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
				t.Fatal(e)
			}
			rec, e := repSSParseRecipe(recipe, repStructuredSSTLimits())
			if e != nil {
				t.Fatal(e)
			}
			stock := repSSIndexStride(rec, 1)
			sparse := repSSIndex(rec)
			if form == repSSFormUKV {
				if sparse.stride != 8 || len(sparse.starts) >= len(stock.starts)/4 {
					t.Fatal("sparse UKV geometry")
				}
			} else if sparse.stride != 1 || len(sparse.starts) != len(stock.starts) {
				t.Fatal("preserve dense block geometry")
			}
			for i := 0; i < len(rec.Blocks); i++ {
				for _, off := range []int64{stock.starts[i], stock.starts[i+1] - 1} {
					a, b, c := stock.blockAt(off)
					x, y, z := sparse.blockAt(off)
					if a != x || b != y || c != z {
						t.Fatal("block")
					}
					if form != repSSFormBlocks {
						a, b := stock.groupAt(c)
						x, y := sparse.groupAt(c)
						if a != x || b != y {
							t.Fatal("group")
						}
					}
				}
			}
			type read struct {
				i  int
				id repSSID
			}
			decode := func(x *repSSIndexed, off, n int64) ([]byte, repSSRangeStats, []read, time.Duration, error) {
				var out bytes.Buffer
				var calls []read
				start := time.Now()
				st, e := repSSdecodeIndexed(&out, x, func(i int, id repSSID) ([]byte, error) {
					calls = append(calls, read{i, id})
					p, ok := store[id]
					if !ok {
						return nil, fmt.Errorf("missing")
					}
					return p, nil
				}, off, n, repStructuredSSTLimits())
				return out.Bytes(), st, calls, time.Since(start), e
			}
			var aTime, bTime time.Duration
			ranges := [][2]int64{{0, -1}, {0, 4096}, {int64(len(body)) / 2, 4096}, {int64(len(body)) - 4096, 4096}, {int64(len(body)), 0}}
			var q uint64 = 9876123
			for i := 0; i < 64; i++ {
				q = q*6364136223846793005 + 1
				off := int64((q >> 16) % uint64(len(body)))
				ranges = append(ranges, [2]int64{off, min(int64(4096), int64(len(body))-off)})
			}
			for j, s := range ranges {
				a, as, at, ad, e := decode(stock, s[0], s[1])
				if e != nil {
					t.Fatal(e)
				}
				b, bs, bt, bd, e := decode(sparse, s[0], s[1])
				if e != nil || !bytes.Equal(a, b) || as != bs || !reflect.DeepEqual(at, bt) {
					t.Fatal("native exact replay", v.Name, form, s, e)
				}
				n := s[1]
				if n < 0 {
					n = int64(len(body)) - s[0]
				}
				if !bytes.Equal(b, body[s[0]:s[0]+n]) {
					t.Fatal("source bytes")
				}
				if j > 0 {
					aTime += ad
					bTime += bd
				}
			}
			t.Logf("%s form=%v blocks=%d group=%d directory=%d→%d retained=%d→%d selected wall stock=%.3fms sparse=%.3fms", v.Name, form, len(rec.Blocks), len(rec.Groups), 8*(len(stock.starts)+len(stock.before)+len(stock.groups)), 8*(len(sparse.starts)+len(sparse.before)+len(sparse.groups)), stock.retained(len(recipe)), sparse.retained(len(recipe)), float64(aTime.Microseconds())/1000, float64(bTime.Microseconds())/1000)
		}
	}
	// Small UKV and other wire forms preserve stock dense arrays.
	for _, f := range []repSSForm{repSSFormUKV, repSSFormFull} {
		n := 512
		if f != repSSFormUKV {
			n = 2048
		}
		rec := &repSSRecipe{Form: f, Blocks: make([]repSSBlockRec, n)}
		if repSSIndex(rec).stride != 1 {
			t.Fatal("ungated form")
		}
	}
	// Empty/small and wide physical offsets remain exact without uint32 truncation.
	rec := &repSSRecipe{Blocks: make([]repSSBlockRec, 3)}
	for i := range rec.Blocks {
		rec.Blocks[i].CSize = 1 << 32
	}
	x := repSSIndex(rec)
	if x.stride != 1 {
		t.Fatal("tiny path")
	}
	i, p, _ := x.blockAt((1 << 32) + repSStrailerLen)
	if i != 1 || p != (1<<32)+repSStrailerLen {
		t.Fatal("wide offset")
	}
}
