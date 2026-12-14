package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestMA3309BoundedExactPageCompare(t *testing.T) {
	f := filepath.Join(t.TempDir(), "existing")
	for _, n := range []int{0, 1, 4095, 4096, 4097, 65536, 65537, 65538} {
		data := bytes.Repeat([]byte{123}, n)
		mustOK(t, os.WriteFile(f, data, 0o600))
		want, e := readBoundedFile(f, metaPageLimit)
		mustOK(t, e)
		for _, value := range [][]byte{data, bytes.Clone(want), append(bytes.Clone(want), 1), data[:n/2], bytes.Repeat([]byte{7}, n)} {
			got, e := equalStoredSnapshotPage(f, value, metaPageLimit)
			mustOK(t, e)
			if got != bytes.Equal(want, value) {
				t.Fatal("equal classification changed", n, len(value), got)
			}
		}
	}
	if _, e := equalStoredSnapshotPage(f+"/missing", nil, metaPageLimit); e == nil {
		t.Fatal("not a directory error absorbed")
	}
	t.Log("MA3309 exact bounded file classification")
}

func TestMA3309AtomicWriterCut(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_MA3309_PAGE_CHILD"); dir != "" {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.enableSnapshotPages())
		df89Put(t, s, 3000, "c") // every leaf changes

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
	cmd := exec.Command(os.Args[0], "-test.run=^TestMA3309AtomicWriterCut$")
	cmd.Env = append(os.Environ(), "ZEROS3_TEST_MA3309_PAGE_CHILD="+dir)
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
	t.Log("MA3309 exact writer crash cut retained the earlier snapshot and swept unpublished pages")
}
