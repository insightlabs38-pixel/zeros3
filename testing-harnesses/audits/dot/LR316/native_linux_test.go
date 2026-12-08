package main

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestLR316RecordPrefetchPages(t *testing.T) {
	dir := os.Getenv("LR304_CORPUS")
	if dir == "" {
		t.Skip("exact public release archives needed")
	}
	for _, row := range []struct{ family, older, newer string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	} {
		for _, shape := range []string{"scatter", "cluster"} {
			t.Run(row.family+"/"+shape, func(t *testing.T) {
				useProductionLayout(t)
				backend := newDF22Remote(t)
				local := t.TempDir()
				s, e := OpenStore(local)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				older, e := os.ReadFile(filepath.Join(dir, row.older))
				mustOK(t, e)
				newer, e := os.ReadFile(filepath.Join(dir, row.newer))
				mustOK(t, e)
				want := map[string][]byte{"older": older, "newer": newer}
				for _, name := range slices.Sorted(maps.Keys(want)) {
					_, e := s.PutObject("b", name, want[name], "application/octet-stream", nil)
					mustOK(t, e)
				}
				mustOK(t, s.Close())
				_, e = tierMove(local, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
				df22Init(t, local, backend, "lr315")
				s, e = OpenStore(local)
				mustOK(t, e)
				defer s.Close()
				opt := DefaultRemoteOffloadOptions()
				opt.BundleBelow = 0
				opt.Apply = true
				rep, e := s.remoteOffload(opt)
				mustOK(t, e)
				if rep.Objects < 1 || rep.VerifyBytes != rep.ObjectBytes {
					t.Fatalf("fixture no verified offloads: %+v", rep)
				}
				rs, e := remoteStoreFor(local)
				mustOK(t, e)
				rs.disk = openRemoteDiskCache(filepath.Join(t.TempDir(), "pages"), 256<<20, &rs.stats)
				if rs.disk == nil {
					t.Fatal("scratch cache unavailable")
				}
				st := typeOfLR315{}
				recordDiskPage315 = st.note
				defer func() { recordDiskPage315 = nil }()
				rng := rand.New(rand.NewPCG(315, 15))
				const reads = 48
				for _, name := range slices.Sorted(maps.Keys(want)) {
					raw := want[name]
					for i := range reads {
						a := rng.IntN(len(raw) - 4096)
						if shape == "cluster" {
							a = len(raw)/3 + i*3179
						}
						_, _, got, e := s.GetObjectRange("b", name, byteRange{int64(a), int64(a + 4095)})
						mustOK(t, e)
						if !bytes.Equal(got, raw[a:a+4096]) {
							t.Fatal("real remote range differs")
						}
					}
				}
				deadline := time.Now().Add(5 * time.Second)
				for rs.ahead.Load() != 0 && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
				if rs.ahead.Load() != 0 {
					t.Fatal("native read-ahead did not settle")
				}
				rs.mu.Lock()
				pending := 0
				for _, p := range rs.pages {
					if p.prev == nil {
						pending++
					}
				}
				rs.mu.Unlock()
				if pending != 0 {
					t.Fatalf("unexpected pending native pages: %d", pending)
				}
				// Synchronous short-range workloads can finish ahead goroutines
				// before this point; ensure no future prefetch is holding a hook.
				st.mu.Lock()
				defer st.mu.Unlock()
				if len(st.byID) == 0 {
					t.Fatal("no physical native cache fills")
				}
				for _, key := range slices.Sorted(maps.Keys(st.byID)) {
					for _, i := range slices.Sorted(maps.Keys(st.byID[key])) {
						t.Logf("LR315ROW %s %s %s %d %d", row.family, shape, key, i, st.byID[key][i])
					}
				}
				t.Logf("LR315 exact family=%s shape=%s reads=%d files=%d physicalBytes=%d backendGot=%d prefetchPages=%d", row.family, shape, reads*len(want), len(st.byID), rs.disk.bytes(), rs.stats.GetBytes.Load()-rep.Remote.GetBytes, rs.stats.PrefetchPages.Load())
			})
		}
	}
}

type typeOfLR315 struct {
	mu   sync.Mutex
	byID map[string]map[int64]int
}

func (s *typeOfLR315) note(id string, i int64, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byID == nil {
		s.byID = map[string]map[int64]int{}
	}
	if s.byID[id] == nil {
		s.byID[id] = map[int64]int{}
	}
	if old := s.byID[id][i]; old > 0 && old != n {
		panic(fmt.Sprintf("page width changed %d/%d", old, n))
	}
	s.byID[id][i] = n
}
