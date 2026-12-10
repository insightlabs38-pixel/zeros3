package main

import (
	"crypto/sha256"

	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA762SnapshotPageSharing(t *testing.T) {
	p := os.Getenv("MA762_NAMES")
	if p == "" {
		t.Skip("set MA762_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("input")
	}
	const keys = 1440
	for _, mode := range []string{"one", "cluster", "spread", "wide"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range keys {
				_, e = s.PutObject("b", names[2*i], p1cBody(i, 180), "application/test", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
			k := sha256.Sum256([]byte("MA762 snapshot metadata fixture"))
			mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
			s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
			mustOK(t, e)
			defer s.Close()
			var want []snapshotDescriptorV1
			snaps := 6
			if mode == "one" {
				snaps = 1
			}
			for epoch := range snaps {
				n := 0
				if epoch > 0 {
					switch mode {
					case "cluster", "spread":
						n = keys / 100
					case "wide":
						n = keys / 4
					}
				}
				for j := range n {
					i := (epoch*71 + j*53) % keys
					if mode == "cluster" {
						i = (epoch*211 + j) % keys
					}
					_, e = s.PutObject("b", names[2*i], p1cBody(keys*(epoch+1)+i, 180), "application/test", nil)
					mustOK(t, e)
				}
				x, e := s.captureSnapshotEntries("b", "")
				mustOK(t, e)
				if len(x) != keys {
					t.Fatal("wrong rows")
				}
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7560+epoch)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(epoch), 0).UTC(), Entries: x}
				mustOK(t, s.publishSnapshot(d))
				want = append(want, d)
			}
			ma762Mode = 0
			verify := func(n int) []snapshotDescriptorV1 {
				ma762Mode = n
				out, issues := s.scanSnapshots()
				if len(issues) != 0 || !reflect.DeepEqual(out, want) {
					t.Fatal("native scan evidence changed")
				}
				return out
			}
			base := verify(0)
			for arm := 1; arm < 4; arm++ {
				if !reflect.DeepEqual(base, verify(arm)) {
					t.Fatal("memo changes exact results")
				}
			}
			ma762Mode = 0
			visitCount := 0
			if _, issues := s.scanSnapshotsWithPages(func([32]byte) { visitCount++ }); len(issues) != 0 || visitCount == 0 {
				t.Fatal("invalid page visits")
			}
			for round := range 9 {
				for slot := range 4 {
					arm := (round + slot) % 4
					ma762Mode = arm
					runtime.GC()
					var pre runtime.MemStats
					runtime.ReadMemStats(&pre)
					ma762Footprint = true
					foot, problem := s.scanSnapshots()
					ma762Footprint = false
					if len(problem) != 0 || !reflect.DeepEqual(foot, want) {
						t.Fatal("footprint pass differs")
					}
					retained := int64(ma762Live) - int64(pre.HeapAlloc)
					foot = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, c0 := time.Now(), df61CPU()
					var out []snapshotDescriptorV1
					reads, hits, maxBytes := 0, 0, 0
					for range 8 {
						var issues []VerifyIssue
						out, issues = s.scanSnapshotsWithPages(func([32]byte) { reads++ })
						if len(issues) != 0 || len(out) != len(want) {
							t.Fatal("timed scan issues")
						}
						hits += ma762Last[0]
						maxBytes = max(maxBytes, ma762Last[3])
						if ma762Last[3] > ma762Budget || ma762Last[2] > 64 {
							t.Fatal("memo bound")
						}
					}
					wall, cpu := time.Since(start), df61CPU()-c0
					runtime.ReadMemStats(&b)
					if reads != 8*visitCount || !reflect.DeepEqual(out, want) {
						t.Fatal("read/correctness invariant")
					}
					t.Logf("MA762 case=%s arm=%d round=%d slot=%d reads=%d hits=%d max_est_B=%d cpu_us=%d wall_us=%d alloc_B=%d retained_B=%d", mode, arm, round, slot, reads, hits, maxBytes, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, retained)
				}
			}
		})
	}
}
