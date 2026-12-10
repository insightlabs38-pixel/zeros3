package main

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma747SnapSink graphSnap
var ma747IDsSink []string

func TestMA747GraphSnapshotIDs(t *testing.T) {
	p := os.Getenv("MA747_NAMES")
	if p == "" {
		t.Skip("set MA747_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("bad path corpus")
	}
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	defer w.Close()
	mustOK(t, w.CreateBucket("b"))
	for i := range 1440 {
		_, e = w.PutObject("b", names[2*i], p1cBody(i, 120), "", nil)
		mustOK(t, e)
	}
	live, e := w.captureSnapshotEntries("b", "")
	mustOK(t, e)
	const id = "0190a000-0000-7000-8000-000000000747"
	mustOK(t, w.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: live}))
	restored, e := w.readSnapshot(id)
	mustOK(t, e)
	if len(restored.Entries) != 1440 {
		t.Fatal("saved graph root count")
	}
	defer func() { ma747Omit = false; ma747Stack = false; ma747IDsSink = nil }()
	for _, label := range []string{"native", "legacy_mix"} {
		d := restored
		if label == "legacy_mix" {
			d.Entries = slices.Clone(d.Entries)
			for i := range d.Entries {
				if i%7 == 0 {
					d.Entries[i].ManifestUUID = strings.ToUpper(d.Entries[i].ManifestUUID) + "_old"
				}
				if i%9 == 0 {
					d.Entries[i].ManifestUUID = strings.ToUpper(d.Entries[i].ManifestUUID)
				}
			}
		}
		ma747Omit = false
		ma747Stack = false
		old := newGraphSnap(&d, 0)
		if !old.kept || len(old.roots) != len(d.Entries) {
			t.Fatal("old capture")
		}
		ma747Omit = true
		ma747Stack = true
		candidate := newGraphSnap(&d, 0)
		if !candidate.kept || candidate.fp != old.fp || !slices.Equal(candidate.roots, old.roots) {
			t.Fatal("root representation changed")
		}
		for j, r := range candidate.roots {
			if r.id() != d.Entries[j].ManifestUUID {
				t.Fatalf("entry %d identity differs", j)
			}
		}
		if newGraphSnap(&d, graphSnapRootCap).kept {
			t.Fatal("bounded admission changed")
		}
		for _, phase := range []string{"construct", "materialize"} {
			for round := range 7 {
				for slot := range 3 {
					fast := (round+slot)%2 != 0
					ma747Omit = fast && phase == "construct"
					ma747Stack = fast && phase == "materialize"
					if phase == "materialize" {
						ma747IDsSink = make([]string, len(candidate.roots))
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, c0 := time.Now(), df61CPU()
					for range 64 {
						if phase == "construct" {
							ma747SnapSink = newGraphSnap(&d, 0)
						} else {
							for i, r := range candidate.roots {
								ma747IDsSink[i] = r.id()
							}
						}
					}
					wall, cpu := time.Since(start), df61CPU()-c0
					runtime.ReadMemStats(&b)
					if phase == "construct" {
						if ma747SnapSink.fp != old.fp || !slices.Equal(ma747SnapSink.roots, old.roots) {
							t.Fatal("timed graph differs")
						}
					} else {
						for i, x := range ma747IDsSink {
							if x != d.Entries[i].ManifestUUID {
								t.Fatal("timed id differs")
							}
						}
					}
					t.Logf("MA747 cohort=%s phase=%s round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d", label, phase, round, slot, fast, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
	ma747SnapSink = graphSnap{}
}
