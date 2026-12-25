package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogRetireIncidence797(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_797_ROOT")
	for _, f := range []string{"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "ingest84/corpus/real-cldr-crd-concat"} {
		src, e := os.ReadFile(filepath.Join(root, f))
		if e != nil {
			t.Fatal(e)
		}
		t.Run(filepath.Base(f), func(t *testing.T) {
			d := t.TempDir()
			save := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = save }()
			s, e := OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := map[string][]byte{}
			seen := map[[32]byte]bool{}
			var keys []string
			for at := 0; at+2048 <= len(src) && len(keys) < 256; at += 2048 {
				b := src[at : at+2048]
				sum := sha256.Sum256(b)
				if seen[sum] {
					continue
				}
				seen[sum] = true
				k := fmt.Sprintf("k/%04d", len(keys))
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: 2048, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				keys = append(keys, k)
				want[k] = b
			}
			if len(keys) != 256 {
				t.Fatal("source distinct slices", len(keys))
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			co := defaultCompactOptions()
			co.TargetBytes, co.MinBytes, co.Compress = 1024, 1, false
			if _, e = compactStore(d, co); e != nil {
				t.Fatal(e)
			}
			s, e = openStoreWith(d, true, true, true)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if len(s.packSnap().packs) < 256 {
				t.Fatal("native independent layout", len(s.packSnap().packs))
			}
			var mu sync.Mutex
			var arcs [][2]int
			backlog797Observe = func(total, ready int) { mu.Lock(); arcs = append(arcs, [2]int{total, ready}); mu.Unlock() }
			defer func() { backlog797Observe = nil }()
			off := 0
			for phase, amount := range []int{1, 8, 64, 128} {
				old := s.packSnap()
				first := keys[off]
				sum := sha256.Sum256(want[first])
				loc, ok := old.lookup(sum)
				if !ok {
					t.Fatal("native packed body absent", first)
				}
				hold := phase%2 == 1
				done := func() {}
				if hold {
					done = s.beginRead()
				}
				ended := false
				func() {
					defer func() {
						if !ended {
							done()
						}
					}()
					for _, k := range keys[off : off+amount] {
						if e = s.DeleteObject("b", k); e != nil {
							t.Fatal(e)
						}
						delete(want, k)
					}
					zero := 0
					p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
					if e != nil {
						t.Fatal(e)
					}
					if e = s.ApplyHistoryPrune(&p); e != nil {
						t.Fatal(e)
					}
					opt := defaultMaintOptions()
					opt.MaxSourcePacks, opt.TargetBytes, opt.Wait, opt.MaxLivePercent = 0, 1<<20, 300*time.Millisecond, 101
					opt.RecompressRaw = false
					rep, e := s.maintainOnline(context.Background(), opt)
					if e != nil {
						t.Fatal(e)
					}
					if hold {
						if rep.Deferred == "" || rep.PendingPacks < amount {
							t.Fatal("deferred old reader", rep)
						}
						b, e := old.readPacked(sum, loc)
						if e != nil || sha256.Sum256(b) != sum {
							t.Fatal("old exact pack body", e)
						}
					}
					done()
					ended = true
					if hold {
						rep, e = s.maintainOnline(context.Background(), opt)
						if e != nil {
							t.Fatal(e)
						}
					}
					if rep.PendingPacks != 0 || rep.PacksRetired < amount {
						t.Fatal("retirement did not progress", rep)
					}
					mu.Lock()
					t.Logf("retireincidence797 phase=%d held_reader=%t deleted=%d native_retired=%d readiness=%v", phase, hold, amount, rep.PacksRetired, arcs)
					arcs = nil
					mu.Unlock()
				}()
				off += amount
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			backlog797Observe = nil
			s, e = OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for k, b := range want {
				ent, m, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, b) {
					t.Fatal("exact kept body", e, k)
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep", e, q.Issues)
			}
		})
	}
}
