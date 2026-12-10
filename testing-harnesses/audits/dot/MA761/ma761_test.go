package main

import (
	"bytes"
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

func TestMA761NativeScanSnapshots(t *testing.T) {
	p := os.Getenv("MA761_NAMES")
	if p == "" {
		t.Skip("set MA761_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("authentic fixture")
	}
	defer func() { ma761Copy = false }()
	for _, f := range []struct {
		paged bool
		keys  string
	}{{false, "real"}, {true, "short"}, {true, "real"}, {true, "long"}} {
		paged := f.paged
		root := t.TempDir()
		w, e := OpenStore(root)
		mustOK(t, e)
		mustOK(t, w.CreateBucket("b"))
		for i := range 960 {
			k := names[3*i]
			switch f.keys {
			case "short":
				k = fmt.Sprintf("s/%05d", i)
			case "long":
				k = strings.Repeat("cluster/temp/", 12) + k
			}
			_, e = w.PutObject("b", k, p1cBody(i, 112), "application/x-test", nil)
			mustOK(t, e)
		}
		if paged {
			mustOK(t, w.Close())
			key := sha256.Sum256([]byte("MA761 scratch pages"))
			mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), key[:], 0600))
			w, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
			mustOK(t, e)
		}
		entries, e := w.captureSnapshotEntries("b", "")
		mustOK(t, e)
		if len(entries) != 960 {
			t.Fatal("wrong entry count")
		}
		var exact []snapshotDescriptorV1
		for i := range 3 {
			id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7530+i)
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(i), 0).UTC(), Entries: entries}
			mustOK(t, w.publishSnapshot(d))
			body, e := os.ReadFile(w.snapshotPath(id))
			mustOK(t, e)
			if bytes.HasPrefix(body, []byte(snapshotPagesMagic)) != paged {
				t.Fatal("wrong physical mode")
			}
			r, wire, e := w.readSnapshotFrame(id)
			mustOK(t, e)
			want, e := encodeSnapshotDescriptor(d)
			mustOK(t, e)
			if !bytes.Equal(wire, want) || !reflect.DeepEqual(d, r) {
				t.Fatal("public portable result differs")
			}
			exact = append(exact, d)
		}
		for mode := range 2 {
			ma761Copy = mode != 0
			d, issues := w.scanSnapshots()
			if len(issues) != 0 || !reflect.DeepEqual(d, exact) {
				t.Fatal("native descriptor or issue differs")
			}
		}
		for round := range 9 {
			for slot := range 3 {
				fast := (round+slot)%2 != 0
				ma761Copy = fast
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0, c0 := time.Now(), df61CPU()
				var out []snapshotDescriptorV1
				for range 12 {
					var issues []VerifyIssue
					out, issues = w.scanSnapshots()
					if len(issues) != 0 || len(out) != 3 {
						t.Fatal("timed scan differs")
					}
				}
				wall, cpu := time.Since(t0), df61CPU()-c0
				runtime.ReadMemStats(&b)
				if !reflect.DeepEqual(out, exact) {
					t.Fatal("exact descriptor changed")
				}
				t.Logf("MA761 paged=%t keys=%s round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d", paged, f.keys, round, slot, fast, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		mustOK(t, w.Close())
	}
}
