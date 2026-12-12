//go:build linux

package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1972OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1972CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1972OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma1972Put(s *Store, key string, data []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket("demo"); e != nil {
		return nil, e
	}
	in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested("demo", key, in, "application/octet-stream", nil, putCondition{})
}
func TestMA1974TwoRecentBundleVectors(t *testing.T) {
	orig, e := os.ReadFile(os.Getenv("MA1974_CORPUS"))
	ma1972OK(t, e)
	s, e := OpenStore(t.TempDir())
	ma1972OK(t, e)
	defer s.Close()
	ma1972OK(t, s.CreateBucket("demo"))
	var large []byte
	const size = 19 << 20
	for len(large) < size {
		n := min(size-len(large), len(orig))
		large = append(large, orig[:n]...)
	}
	obj, e := ma1972Put(s, "root-a", large)
	ma1972OK(t, e)
	man, _, e := s.readManifestSHA(obj.manifestUUID, obj.manifestSHA256)
	ma1972OK(t, e)
	if len(man.Chunks) == 0 {
		t.Fatal("source must have real chunks")
	}
	aliases := min(1800, max(240, 140000/len(man.Chunks)+1))
	publish := func(src string) string {
		for i := range aliases {
			from := src
			if src == "alternating" {
				from = "root-a"
				if i%2 == 1 {
					from = "root-b"
				}
			}
			_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: "demo", SrcKey: from, DstBucket: "demo", DstKey: fmt.Sprintf("copy-%05d", i)})
			ma1972OK(t, e)
		}
		x, e := s.captureSnapshotEntries("demo", "")
		ma1972OK(t, e)
		id := newUUIDv7()
		ma1972OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: x}))
		return id
	}
	base := publish("root-a")
	for i := size / 4; i < size/4+(2<<20); i++ {
		large[i] ^= byte(i%7 + 41)
	}
	_, e = ma1972Put(s, "root-b", large)
	ma1972OK(t, e)
	target := publish("root-b")
	alternate := publish("alternating")
	for i := range 48 {
		const n = 768 << 10
		offset := i * 65741 % (len(orig) - n)
		data := bytes.Clone(orig[offset : offset+n])
		data[0] = byte(i)
		data[1] = byte(i * 31)
		_, e = ma1972Put(s, fmt.Sprintf("unique/%03d", i), data)
		ma1972OK(t, e)
	}
	entries, e := s.captureSnapshotEntries("demo", "unique/")
	ma1972OK(t, e)
	onlyUnique := newUUIDv7()
	ma1972OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: onlyUnique, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: entries}))
	for i, id := range []string{base, target, alternate, onlyUnique} {
		want, e := s.planBundleSnapshot(id)
		ma1972OK(t, e)
		copyPlan, e := s.ma1973Plan(id)
		ma1972OK(t, e)
		if i != 3 && want.occurrences < 1<<16 || !slices.Equal(want.plan, copyPlan.plan) || want.occurrences != copyPlan.occurrences || want.uniqueBytes != copyPlan.uniqueBytes || !slices.Equal(want.refs, copyPlan.refs) || !bytes.Equal(want.frame, copyPlan.frame) {
			t.Fatal("verified inventory changed", i, want.occurrences, copyPlan.occurrences)
		}
		for rep := range 5 {
			for step := range 3 {
				mode := (rep + step) % 3
				runtime.GC()
				var before, end runtime.MemStats
				runtime.ReadMemStats(&before)
				c := ma1972CPU(t)
				now := time.Now()
				var got bundleSnapshotPlan
				var err error
				switch mode {
				case 0:
					got, err = s.planBundleSnapshot(id)
				case 1:
					got, err = s.ma1973Plan(id)
				case 2:
					got, err = s.ma1974Plan(id)
				}
				cpu := ma1972CPU(t) - c
				wall := time.Since(now)
				runtime.ReadMemStats(&end)
				ma1972OK(t, err)
				if got.occurrences != want.occurrences || !slices.Equal(got.plan, want.plan) {
					t.Fatal("plan changed during repeat", i, mode)
				}
				t.Logf("MA1974 row fixture=%d mode=%d rep=%d refs=%d occurrences=%d unique=%d cap=%d alloc=%d cpu_ns=%d wall_ns=%d",
					i, mode, rep, len(got.refs), got.occurrences, len(got.plan), cap(got.plan), end.TotalAlloc-before.TotalAlloc, cpu, wall.Nanoseconds())
			}
		}
	}
}
