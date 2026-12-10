package main

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA751DeltaMarkFingerprint(t *testing.T) {
	p := os.Getenv("MA751_NAMES")
	if p == "" {
		t.Skip("set MA751_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("names fixture")
	}
	g1CDCSpecific(t, "cdcbaseline")
	defer func() { ma751Size = 0 }()
	for _, snaps := range []int{0, 1, 12} {
		t.Run(fmt.Sprint(snaps), func(t *testing.T) {
			s, _ := df48Store(t)
			defer s.Close()
			for i := range 720 {
				_, e := s.PutObject("b", names[4*i], p1cBody(i, 240), "", nil)
				mustOK(t, e)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			if len(entries) != 720 {
				t.Fatal("native keys")
			}
			for i := range snaps {
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", i+751)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(1810000000+int64(i), 0).UTC(), SourceBucket: "b", Entries: entries}
				mustOK(t, s.publishSnapshot(d))
			}
			s.sealSegments()
			ma751Size = 0
			df49Mark(t, s, true)
			want, rep := df49Mark(t, s, true)
			if rep.GraphMark != "delta" || !want.OK() {
				t.Fatalf("not a stable delta mark: %q", rep.GraphMark)
			}
			wChunks, wMans := df49Sets(want)
			df49Check(t, s, "unmodified footprint", want)
			ma751Size = 256
			probe, rep := df49Mark(t, s, true)
			if rep.GraphMark != "delta" || !probe.OK() {
				t.Fatal("staged fingerprint caused rebuild")
			}
			df49Check(t, s, "staged footprint", probe)
			pChunks, pMans := df49Sets(probe)
			if !maps.Equal(pChunks, wChunks) || !maps.Equal(pMans, wMans) {
				t.Fatal("live evidence differs")
			}
			for round := range 9 {
				for slot := range 3 {
					fast := (round+slot)%2 != 0
					ma751Size = 0
					if fast {
						ma751Size = 256
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), df61CPU()
					for range 8 {
						probe, rep = df49Mark(t, s, true)
						if rep.GraphMark != "delta" || !probe.OK() {
							t.Fatalf("changed native mark path %q", rep.GraphMark)
						}
					}
					wall, cpu := time.Since(t0), df61CPU()-c0
					runtime.ReadMemStats(&b)
					got, gm := df49Sets(probe)
					if !maps.Equal(wChunks, got) || !maps.Equal(wMans, gm) {
						t.Fatal("timed sets differ")
					}
					t.Logf("MA751 snapshots=%d round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d", snaps, round, slot, fast, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
