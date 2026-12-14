package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func ma3307Arm(a int) {
	ma3307Reuse.Store(a == 1 || a == 3)
	ma3307Workers.Store(a == 2 || a == 3)
}

func TestMA3307BoundedExactPageCompare(t *testing.T) {
	f := filepath.Join(t.TempDir(), "existing")
	for _, n := range []int{0, 1, 4095, 4096, 4097, 65536, 65537, 65538} {
		data := bytes.Repeat([]byte{123}, n)
		mustOK(t, os.WriteFile(f, data, 0o600))
		want, e := readBoundedFile(f, metaPageLimit)
		mustOK(t, e)
		for _, value := range [][]byte{data, bytes.Clone(want), append(bytes.Clone(want), 1), data[:n/2], bytes.Repeat([]byte{7}, n)} {
			got, e := ma3307CompareBounded(f, value, metaPageLimit)
			mustOK(t, e)
			if got != bytes.Equal(want, value) {
				t.Fatal("equal classification changed", n, len(value), got)
			}
		}
	}
	if _, e := ma3307CompareBounded(f+"/missing", nil, metaPageLimit); e == nil {
		t.Fatal("not a directory error absorbed")
	}
	t.Log("MA3307 exact bounded file classification")
}

func TestMA3307PublishWritersAndPrices(t *testing.T) {
	defer ma3307Arm(0)
	sizes, rounds := []int{64, 3000}, 1
	if os.Getenv("ZS3307_PRICE") == "1" {
		sizes = append(sizes, 16000)
		rounds = 4
	}
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, dir := df89Store(t, true)
			df89Put(t, s, n, "base")
			for change := range 2 {
				if change == 1 {
					df89Put(t, s, min(n, 40), "changed")
				}
				entries, e := s.captureSnapshotEntries("b", "p")
				mustOK(t, e)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: entries}
				legacy, e := encodeSnapshotDescriptor(d)
				mustOK(t, e)
				ma3307Arm(0)
				want, e := s.buildSnapshotPages(d, legacy)
				mustOK(t, e)
				files := df100PageFiles(t, dir)
				if len(files) == 0 {
					t.Fatal("snapshot fixture has no real pages")
				}
				for round := range rounds {
					for arm := range 5 {
						ma3307Arm(arm)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						before := time.Now()
						x, e := s.buildSnapshotPages(d, legacy)
						dt := time.Since(before)
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						if !bytes.Equal(x, want) || !reflect.DeepEqual(files, df100PageFiles(t, dir)) {
							t.Fatal("tree or shared page set changed")
						}
						t.Logf("MA3307 sample n=%d change=%d round=%d arm=%d pages=%d ns=%d bytes=%d mallocs=%d", n, change, round, arm, len(files), dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
				ma3307Arm(3)
				mustOK(t, s.publishSnapshot(d))
				got, frame, e := s.readSnapshotFrame(d.SnapshotID)
				mustOK(t, e)
				if got.SnapshotID != d.SnapshotID || !bytes.Equal(frame, legacy) {
					t.Fatal("stored portable descriptor changed", sha256.Sum256(frame))
				}
				t.Logf("MA3307 exact publish n=%d change=%d pages=%d", n, change, len(files))
			}
		})
	}
}

func TestMA3307AtomicWriterCut(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_MA3307_PAGE_CHILD"); dir != "" {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.enableSnapshotPages())
		df89Put(t, s, 3000, "c") // every leaf changes
		ma3307Arm(3)
		var n atomic.Int32
		testHook = func(point string) {
			if point == hookSnapshotPageWrite {
				if n.Add(1) == 9 {
					os.Exit(93)
				}
			}
		}
		df89Snap(t, s, "b", "p")
		os.Exit(94)
	}
	s, dir := df89Store(t, true)
	df89Put(t, s, 3000, "a")
	first := df89Snap(t, s, "b", "p")
	before := df100PageFiles(t, dir)
	mustOK(t, s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestMA3307AtomicWriterCut$")
	cmd.Env = append(os.Environ(), "ZEROS3_TEST_MA3307_PAGE_CHILD="+dir)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 93 {
		t.Fatalf("did not reach the cut: %v %s", err, out)
	}
	if len(df100PageFiles(t, dir)) <= len(before) {
		t.Fatal("the cut wrote no page")
	}
	r, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	snaps, err := r.listSnapshots()
	mustOK(t, err)
	if len(snaps) != 1 || snaps[0].SnapshotID != first {
		t.Fatalf("snapshots after the cut: %d", len(snaps))
	}
	mustOK(t, r.Close())
	report, err := sweepSnapshotPages(dir, true)
	mustOK(t, err)
	if report.Removed == 0 || len(df100PageFiles(t, dir)) != len(before) {
		t.Fatalf("sweep %+v left %d pages, want %d", report, len(df100PageFiles(t, dir)), len(before))
	}
	r, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer r.Close()
	if _, err := r.readSnapshot(first); err != nil {
		t.Fatal(err)
	}
	if v, err := r.Verify(true); err != nil || !v.OK() {
		t.Fatalf("verify: %v %+v", err, v.Issues)
	}
	t.Log("MA3307 exact writer crash cut retained the earlier snapshot and swept unpublished pages")
}
