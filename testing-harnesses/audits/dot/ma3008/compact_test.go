package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA3008Snapshots(t *testing.T) {
	defer ma2999Mode.Store(0)
	defer ma3000ReuseDescriptor.Store(false)
	defer ma3008Tight.Store(false)
	var exact int
	for _, kind := range []string{"legacy", "legacy-wide", "paged-shared", "paged-edited"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			if kind == "paged-shared" || kind == "paged-edited" {
				mustOK(t, s.enableSnapshotPages())
			}
			n := 1536
			if kind == "legacy-wide" {
				n = 8192
			}
			for i := range n {
				mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", i), genRandomBytes(int64(2999005+i), 479), "", nil)
			}
			ids := make([]string, 12)
			for i := range ids {
				if kind == "paged-edited" {
					for j := range 12 {
						k := (j*53 + i*97) % 1536
						mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", k), genRandomBytes(int64(3001005+i*13+j), 480), "", nil)
					}
				}
				ids[i] = df89Snap(t, s, "b", "")
			}
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			cfg := df93Server(t, s)
			k := "k/0000013"
			wantSigned := df93OracleRows(t, s, "b", k)
			valid, issues := s.scanSnapshotRoots()
			if len(issues) > 0 || len(valid) != len(ids) {
				t.Fatal("bad control", len(valid), issues)
			}
			if kind == "paged-shared" || kind == "paged-edited" {
				distinct := map[[32]byte]bool{}
				total := 0
				for _, id := range ids {
					m := s.snapMemoGet(id)
					if m == nil || len(m.pages) == 0 {
						t.Fatal("not paged", id)
					}
					for _, p := range m.pages {
						distinct[p] = true
						total++
					}
				}
				t.Logf("MA3008 pages kind=%s distinct=%d total=%d", kind, len(distinct), total)
				if kind == "paged-shared" && len(distinct)*3 >= total {
					t.Fatal("fixture does not share pages")
				}
				if kind == "paged-edited" && len(distinct) < 4 {
					t.Fatal("fixture not diverse")
				}
			}
			for _, temp := range []string{"warm"} {
				for p := range 6 {
					for o := range 3 {
						arm := (p + o) % 3
						ma2999Mode.Store(2)
						ma3000ReuseDescriptor.Store(true)
						ma3008Tight.Store(arm == 1)
						if temp == "cold" {
							for _, id := range ids {
								s.snapMemoForget(id)
							}
						} else {
							_, z := s.scanSnapshotRoots()
							if len(z) > 0 {
								t.Fatal(z)
							}
						}
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						g, z := s.scanSnapshotRoots()
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						if !reflect.DeepEqual(g, valid) || len(z) > 0 {
							t.Fatal("scan changed", kind, temp, p, arm, z)
						}
						exact++
						t.Logf("MA3008 kind=%s temp=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d", kind, temp, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
					}
				}
			}
			for _, arm := range []int32{0, 1, 2, 3} {
				ma2999Mode.Store(2)
				ma3000ReuseDescriptor.Store(true)
				ma3008Tight.Store(arm%2 == 1)
				got, e := fetchReachability(cfg("b", k))
				mustOK(t, e)
				if !slices.Equal(got.Chunks, wantSigned) {
					t.Fatal("signed query changed", kind, arm)
				}
			}
			if kind == "paged-shared" || kind == "paged-edited" {
				m := s.snapMemoGet(ids[0])
				if m == nil || len(m.pages) == 0 {
					t.Fatal("no restored warm memo")
				}
				h := m.pages[0]
				f := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(h[:]))
				body, e := os.ReadFile(f)
				mustOK(t, e)
				bad := slices.Clone(body)
				bad[len(bad)/2] ^= 1
				mustOK(t, os.WriteFile(f, bad, 0o600))
				ma2999Mode.Store(0)
				g, w := s.scanSnapshotRoots()
				if len(w) == 0 || len(g) >= len(valid) {
					t.Fatal("control missed damaged page")
				}
				for _, arm := range []int32{1, 2, 3} {
					ma2999Mode.Store(arm)
					alt, issues := s.scanSnapshotRoots()
					if !reflect.DeepEqual(g, alt) || !reflect.DeepEqual(w, issues) {
						t.Fatal("changed damage result", arm, w, issues)
					}
				}
				mustOK(t, os.WriteFile(f, body, 0o600))
				fixed, issues := s.scanSnapshotRoots()
				if !reflect.DeepEqual(fixed, valid) || len(issues) > 0 {
					t.Fatal("restored bytes were not accepted", issues)
				}
			}
			ma2999Mode.Store(0)
		})
	}
	t.Logf("MA3008 complete scans=%d signed=16", exact)
}

func TestMA3008Oracles(t *testing.T) {
	ma2999Mode.Store(3)
	ma3000ReuseDescriptor.Store(true)
	ma3008Tight.Store(true)
	defer ma2999Mode.Store(0)
	defer ma3000ReuseDescriptor.Store(false)
	defer ma3008Tight.Store(false)
	t.Run("memo", TestDF93SnapshotRootMemo)
	t.Run("stats", TestDF93StatsSnapshotRoots)
}

func TestMA3008HashBounds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "payload")
	buf := make([]byte, metaPageLimit+1)
	for _, n := range []int{0, 1, 4096, 256 << 10, (256 << 10) + 2, 1 << 20} {
		mustOK(t, os.WriteFile(p, genRandomBytes(int64(3000012+n), n), 0o600))
		for _, limit := range []int64{0, 1, 4096, 256 << 10, 1 << 20} {
			h, hn, e := hashBoundedFile(p, limit)
			got, gn, gerr := hashBoundedFileWithScratch(p, limit, buf)
			if e != nil || gerr != nil || h != got || hn != gn {
				t.Fatal(n, limit, hn, gn, e, gerr)
			}
		}
	}
	if _, _, e := hashBoundedFileWithScratch(p+"missing", 5, buf); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	t.Log("MA3008 hash limit parity exact=30")
}
