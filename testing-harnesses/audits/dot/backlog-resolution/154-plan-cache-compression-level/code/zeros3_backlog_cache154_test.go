package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type cache154Item struct {
	name  string
	raw   []byte
	stock int
}

func cache154Inflate(z []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(z))
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, rgPlanCacheEntry+1))
	if e == nil && len(b) > rgPlanCacheEntry {
		return nil, fmt.Errorf("native entry limit")
	}
	return b, e
}
func cache154Items(t *testing.T, s *Store) []cache154Item {
	t.Helper()
	c := &rgPlanCache{dir: filepath.Join(s.root, rgPlanCacheDir), budget: 1 << 30, start: time.Now(), used: map[string]bool{}}
	c.loadSmall()
	var out []cache154Item
	for name, v := range c.small {
		b, e := cache154Inflate(v.payload)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, cache154Item{name, b, len(v.payload)})
	}
	entries, e := os.ReadDir(c.dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range entries {
		name := v.Name()
		if len(name) != 65 || v.IsDir() {
			continue
		}
		key, e := hex.DecodeString(name[1:])
		if e != nil || len(key) != 32 {
			continue
		}
		var h [32]byte
		copy(h[:], key)
		file, e := os.ReadFile(filepath.Join(c.dir, name))
		if e != nil {
			t.Fatal(e)
		}
		p, ok := rgPlanCacheOpen(file, name[0], h)
		if !ok {
			continue
		}
		b, e := cache154Inflate(p)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, cache154Item{name, b, len(p)})
	}
	slices.SortFunc(out, func(a, b cache154Item) int { return bytes.Compare([]byte(a.name), []byte(b.name)) })
	return out
}
func cache154Compress(b []byte, level int) []byte {
	var z bytes.Buffer
	w := xdFlateGet(level, &z)
	_, _ = w.Write(b)
	_ = w.Close()
	xdFlatePut(level, w)
	return z.Bytes()
}
func TestBacklogCache154(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, family := range []string{"source", "elf"} {
		t.Run(family, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			for i, id := range ids {
				path := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
				if family == "elf" {
					path = filepath.Join(root, "exe71", id, "zeros3")
				}
				p, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				p = p[:3<<20]
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("family/v%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			policy := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 2, Candidates: 6, Workers: 2, MinSaving: .01}, Profile: "hot", Algorithm: "global"}
			cold, e := s.AuthorityOptimize(t.Context(), policy)
			if e != nil {
				t.Fatal(e)
			}
			warm, e := s.AuthorityOptimize(t.Context(), policy)
			if e != nil {
				t.Fatal(e)
			}
			if warm.Reuse == nil || warm.Reuse.OptionHits == 0 || warm.Reuse.Corrupt != 0 || !reflect.DeepEqual(warm.Planned, cold.Planned) {
				t.Fatalf("native cache exact plan and hits %+v", warm.Reuse)
			}
			items := cache154Items(t, s)
			if len(items) < 8 {
				t.Fatalf("real cache entries %d", len(items))
			}
			var raw, stock int
			for _, v := range items {
				raw += len(v.raw)
				stock += v.stock
			}
			t.Logf("native real cache items=%d raw=%d stock_payload=%d allocated=%d", len(items), raw, stock, warm.Reuse.Bytes)
			for rep := 0; rep < 4; rep++ {
				ls := []int{1, 3, 6, 9}
				for k := range ls {
					lev := ls[(k+rep)%len(ls)]
					start := time.Now()
					outputs := make([][]byte, len(items))
					for i, v := range items {
						outputs[i] = cache154Compress(v.raw, lev)
					}
					elapsed := time.Since(start)
					var payload, large, small, nSmall int64
					kind := map[byte]int64{}
					for i, v := range items {
						z := outputs[i]
						b, e := cache154Inflate(z)
						if e != nil || sha256.Sum256(b) != sha256.Sum256(v.raw) {
							t.Fatal("exact recompression", e)
						}
						if lev == 1 && len(z) != v.stock {
							t.Fatal("native level1 payload differs")
						}
						n := int64(len(z))
						payload += n
						kind[v.name[0]] += n
						if n <= int64(rgPlanSmallEntry) {
							small += n + 37
							nSmall++
						} else {
							large += (n + 45 + 4095) &^ 4095
						}
					}
					modeled := large
					if small > 0 {
						modeled += ((small + 64 + 4095) &^ 4095)
					}
					t.Logf("rep=%d level=%d payload=%d modeled_alloc=%d small=%d compression_wall=%s kind=%v", rep, lev, payload, modeled, nSmall, elapsed, kind)
				}
			}
		})
	}
}
