package main

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma748TestSink [32]byte

func TestMA748GraphFingerprint(t *testing.T) {
	p := os.Getenv("MA748_NAMES")
	if p == "" {
		t.Skip("set MA748_NAMES")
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
	const id = "0190a000-0000-7000-8000-000000000748"
	mustOK(t, w.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: live}))
	restored, e := w.readSnapshot(id)
	mustOK(t, e)
	if len(restored.Entries) != 1440 {
		t.Fatal("snapshot entries")
	}
	defer func() { ma748Size = 0 }()
	for _, name := range []string{"native", "empty", "short", "long"} {
		d := restored
		switch name {
		case "empty":
			d.Entries = nil
		case "short":
			d.Entries = d.Entries[:16]
		case "long":
			d.Entries = slices.Clone(d.Entries[:64])
			for i := range d.Entries {
				d.Entries[i].Key = strings.Repeat("x", i*251) + "\x00" + d.Entries[i].Key
			}
		}
		ma748Size = 0
		want := graphSnapPrint(&d)
		for _, size := range []int{256, 1024, 4096} {
			ma748Size = size
			if graphSnapPrint(&d) != want {
				t.Fatal("fingerprint changed")
			}
		}
		for round := range 9 {
			for slot := range 4 {
				ma748Size = []int{0, 256, 1024, 4096}[(round+slot)%4]
				runtime.GC()
				count := 128
				switch name {
				case "empty":
					count = 65536
				case "short":
					count = 4096
				}
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, c0 := time.Now(), df61CPU()
				for range count {
					ma748TestSink = graphSnapPrint(&d)
				}
				wall, cpu := time.Since(start), df61CPU()-c0
				runtime.ReadMemStats(&b)
				if ma748TestSink != want {
					t.Fatal("timed digest changed")
				}
				t.Logf("MA748 cohort=%s round=%d slot=%d size=%d reps=%d cpu_us=%d wall_us=%d alloc_B=%d", name, round, slot, ma748Size, count, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
