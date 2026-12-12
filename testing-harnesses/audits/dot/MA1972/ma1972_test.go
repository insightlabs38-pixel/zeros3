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
func TestMA1972LiveBundlePlansFromCopyFanout(t *testing.T) {
	orig, e := os.ReadFile(os.Getenv("MA1972_CORPUS"))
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
			_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: "demo", SrcKey: src, DstBucket: "demo", DstKey: fmt.Sprintf("copy-%05d", i)})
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
	type expected struct {
		occ    int64
		unique []bundleChunkDesc
	}
	var want [2]expected
	for i, id := range []string{base, target} {
		p, e := s.planBundleSnapshot(id)
		ma1972OK(t, e)
		if cap(p.plan) < 1<<16 || len(p.plan) > cap(p.plan)/4 {
			t.Fatal("not a genuinely heavily repeated snapshot", len(p.plan), cap(p.plan), p.occurrences)
		}
		want[i] = expected{p.occurrences, slices.Clone(p.plan)}
	}
	for rep := range 5 {
		for step := range 2 {
			mode := (rep + step) % 2
			runtime.GC()
			var a, mid, b, after runtime.MemStats
			runtime.ReadMemStats(&a)
			var measured [2]bundleSnapshotPlan
			c := ma1972CPU(t)
			for i, id := range []string{base, target} {
				p, e := s.planBundleSnapshot(id)
				ma1972OK(t, e)
				if mode == 1 && cap(p.plan) >= 1<<16 && len(p.plan) <= cap(p.plan)/4 {
					small := make([]bundleChunkDesc, len(p.plan))
					copy(small, p.plan)
					p.plan = small
				}
				if p.occurrences != want[i].occ || !slices.Equal(p.plan, want[i].unique) {
					t.Fatal("canonical bundle inventory changed", mode, i)
				}
				measured[i] = p
				if i == 0 {
					runtime.ReadMemStats(&mid)
				}
			}
			cpu := ma1972CPU(t) - c
			runtime.ReadMemStats(&b)
			runtime.GC()
			runtime.ReadMemStats(&after)
			t.Logf("MA1972 row mode=%d rep=%d aliases=%d base_occ=%d target_occ=%d base_unique=%d target_unique=%d pair_live_bytes=%d phase_alloc=%d first_alloc=%d cpu_ns=%d",
				mode, rep, aliases, measured[0].occurrences, measured[1].occurrences, len(measured[0].plan), len(measured[1].plan),
				int64(after.HeapAlloc)-int64(a.HeapAlloc), b.TotalAlloc-a.TotalAlloc, mid.TotalAlloc-a.TotalAlloc, cpu)
			runtime.KeepAlive(measured)
		}
	}
}
