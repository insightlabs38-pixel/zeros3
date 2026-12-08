package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma624ScanHint(s *Store, tbl *digestTable) (map[[32]byte]int64, error) {
	var prefix [64]uint64
	for _, k := range tbl.keys {
		u := uint16(k[0])<<4 | uint16(k[1]>>4)
		prefix[u>>6] |= 1 << (u & 63)
	}
	out := map[[32]byte]int64{}
	err := filepath.WalkDir(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			if os.IsNotExist(e) {
				return nil
			}
			return e
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		if len(name) != 64 {
			return nil
		}
		a, b, c := servedHexVal[name[0]], servedHexVal[name[1]], servedHexVal[name[2]]
		if a|b|c > 15 {
			return nil
		}
		u := uint16(a)<<8 | uint16(b)<<4 | uint16(c)
		if prefix[u>>6]&(1<<(u&63)) == 0 {
			return nil
		}
		sum, ok := hexDigest(name)
		if !ok || !tbl.has(sum) {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		out[sum] = info.Size()
		return nil
	})
	return out, err
}

func TestMA624LooseWalkDensity(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, dead := range []int{0, 4096, 16384} {
		t.Run(fmt.Sprint(dead), func(t *testing.T) {
			s, dir := df49LooseStore(t)
			defer s.Close()
			for i := range 1024 {
				_, e := s.PutObject("b", fmt.Sprintf("root/%04d", i), b4Body(624000+i, 1024), "application/octet-stream", nil)
				mustOK(t, e)
			}
			for i := range dead {
				b := b4Body(634000+i, 64)
				path := s.chunkPath(sha256.Sum256(b))
				mustOK(t, os.MkdirAll(filepath.Dir(path), 0755))
				mustOK(t, os.WriteFile(path, b, 0644))
			}
			mustOK(t, os.WriteFile(filepath.Join(dir, "chunks", "not-a-digest"), []byte("owned fixture control"), 0644))
			first := b4Body(624000, 1024)
			firstPath := s.chunkPath(sha256.Sum256(first))
			upper := strings.ToUpper(filepath.Base(firstPath))
			if upper == filepath.Base(firstPath) {
				t.Fatal("case control not meaningful")
			}
			mustOK(t, os.WriteFile(filepath.Join(filepath.Dir(firstPath), upper), first, 0644))

			var names int
			mustOK(t, filepath.WalkDir(filepath.Join(dir, "chunks"), func(_ string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if _, ok := hexDigest(d.Name()); !d.IsDir() && ok {
					names++
				}
				return nil
			}))
			if names != 1024+dead {
				t.Fatalf("live/dead physical fixture mismatch: %d", names)
			}
			rs := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "root/", Tier: "warm"}}}.resolver()
			build := func(text bool) (reachabilityResult, *tierTargets) {
				tg := &tierTargets{raw616: map[[32]byte]chunkWant{}}
				rr, e := s.tierPlacementScan618(tg, rs, text)
				mustOK(t, e)
				if !rr.OK() || rr.CurrentRootCount != 1024 || rr.tbl.len() != 1024 {
					t.Fatal("bad native reachability census")
				}
				return rr, tg
			}
			stock, _ := build(true)
			thin, _ := build(false)
			want, e := s.scanLooseLive(stock.ReferencedChunks)
			mustOK(t, e)
			if len(want) != 1024 {
				t.Fatal("baseline did not see all actual live loose files")
			}
			type arm struct {
				name string
				scan func() (map[[32]byte]int64, error)
			}
			runs := []arm{
				{"text", func() (map[[32]byte]int64, error) { return s.scanLooseLive(stock.ReferencedChunks) }},
				{"binary", func() (map[[32]byte]int64, error) { return s.scanLooseLive618(thin.tbl) }},
				{"hint", func() (map[[32]byte]int64, error) { return ma624ScanHint(s, thin.tbl) }},
				{"alias", func() (map[[32]byte]int64, error) { return s.scanLooseLive(stock.ReferencedChunks) }},
			}
			if os.Getenv("MA624_REVERSE") == "1" {
				slices.Reverse(runs)
			}
			for _, a := range runs {
				got, e := a.scan()
				mustOK(t, e)
				if !reflect.DeepEqual(want, got) {
					t.Fatal("walk changed authoritative names or sizes")
				}
				for i := range 5 {
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					c, w := ma483CPU(t), time.Now()
					const n = 4
					for range n {
						got, e := a.scan()
						mustOK(t, e)
						if len(got) != 1024 {
							t.Fatal("changed loose census")
						}
					}
					cost, elapsed := ma483CPU(t)-c, time.Since(w)
					runtime.ReadMemStats(&after)
					t.Logf("MA624 dead=%d lane=walk arm=%s sample=%d reps=%d cpuNS=%d wallNS=%d allocB=%d", dead, a.name, i, n, cost, elapsed, after.TotalAlloc-before.TotalAlloc)
				}
			}
			opts := rebalanceOptions{TargetBytes: defaultPackTargetBytes}
			var truth RebalanceResult
			for _, n := range []bool{true, false} {
				rr, tg := build(n)
				v, e := s.rebalance(rr, tg, opts)
				mustOK(t, e)
				if n {
					truth = v
				} else if !reflect.DeepEqual(truth, v) {
					t.Fatal("real thin dry-run changed output")
				}
			}
			modes := []string{"text", "binary", "alias"}
			if os.Getenv("MA624_REVERSE") == "1" {
				slices.Reverse(modes)
			}
			for _, mode := range modes {
				text := mode != "binary"
				for i := range 5 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := ma483CPU(t), time.Now()
					const n = 3
					for range n {
						rr, tg := build(text)
						v, e := s.rebalance(rr, tg, opts)
						mustOK(t, e)
						if v.LoosePackWarm != truth.LoosePackWarm || v.LoosePackCold != truth.LoosePackCold {
							t.Fatal("dry run summary drift")
						}
					}
					cost, elapsed := ma483CPU(t)-c, time.Since(w)
					runtime.ReadMemStats(&b)
					t.Logf("MA624 dead=%d lane=whole arm=%s sample=%d reps=%d cpuNS=%d wallNS=%d allocB=%d", dead, mode, i, n, cost, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
