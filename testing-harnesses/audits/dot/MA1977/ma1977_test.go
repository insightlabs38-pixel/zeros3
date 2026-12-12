//go:build linux

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1977OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1977CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1977OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma1977Put(s *Store, key string, data []byte) error {
	defer s.beginOp()()
	if e := s.HeadBucket("demo"); e != nil {
		return e
	}
	in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("demo", key, in, "application/octet-stream", nil, putCondition{})
	return e
}
func TestMA1977BundleUniqueVectorControl(t *testing.T) {
	orig, e := os.ReadFile(os.Getenv("MA1977_CORPUS"))
	ma1977OK(t, e)
	s, e := OpenStore(t.TempDir())
	ma1977OK(t, e)
	defer s.Close()
	ma1977OK(t, s.CreateBucket("demo"))
	for i := range 48 {
		const n = (2 << 20) + 4096
		start := i * 65839 % (len(orig) - n)
		b := bytes.Clone(orig[start : start+n])
		binary.LittleEndian.PutUint64(b[:8], uint64(i))
		ma1977OK(t, ma1977Put(s, fmt.Sprintf("unique/%03d", i), b))
	}
	entries, e := s.captureSnapshotEntries("demo", "unique")
	ma1977OK(t, e)
	if len(entries) != 48 {
		t.Fatal("unique control was not captured", len(entries))
	}
	id := newUUIDv7()
	ma1977OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", SourcePrefix: "unique", Entries: entries}))
	want, e := s.planBundleSnapshot(id)
	ma1977OK(t, e)
	eligible := 0
	hashes := map[string]bool{}
	for _, r := range want.refs {
		_, m, e := s.readBundleManifest(r)
		ma1977OK(t, e)
		if len(m.Chunks) >= 8 {
			eligible++
		}
		hashes[m.ObjectSHA256] = true
	}
	if eligible < 32 || len(hashes) != 48 || want.occurrences < 384 {
		t.Fatal("unique-vector control precondition", eligible, len(hashes), want.occurrences)
	}
	for rep := range 7 {
		for step := range 3 {
			mode := (rep + step) % 3
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			c := ma1977CPU(t)
			now := time.Now()
			var got bundleSnapshotPlan
			switch mode {
			case 0:
				got, e = s.planBundleSnapshot(id)
			case 1:
				got, e = s.ma1973Plan(id)
			case 2:
				got, e = s.ma1974Plan(id)
			}
			cpu := ma1977CPU(t) - c
			wall := time.Since(now)
			runtime.ReadMemStats(&b)
			ma1977OK(t, e)
			if got.occurrences != want.occurrences || !slices.Equal(got.plan, want.plan) || !slices.Equal(got.refs, want.refs) || !bytes.Equal(got.frame, want.frame) {
				t.Fatal("valid unique plan changed", mode)
			}
			t.Logf("MA1977 row mode=%d rep=%d refs=%d eligible=%d occurrences=%d unique=%d alloc=%d cpu_ns=%d wall_ns=%d", mode, rep, len(got.refs), eligible, got.occurrences, len(got.plan), b.TotalAlloc-a.TotalAlloc, cpu, wall.Nanoseconds())
		}
	}
}
