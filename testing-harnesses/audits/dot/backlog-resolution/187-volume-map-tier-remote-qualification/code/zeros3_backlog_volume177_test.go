package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func backlog177Class(t *testing.T, s *Store, split bool) (maps, data map[[32]byte]int64) {
	t.Helper()
	maps, data = map[[32]byte]int64{}, map[[32]byte]int64{}
	c := s.captureVolumes(nil)
	if len(c.issues) > 0 {
		t.Fatal(c.issues)
	}
	s.volWalk(c.roots, func(n *volWalkNode, p volParsed, e error) {
		if e != nil {
			t.Fatal(e)
		}
		maps[n.ref.sum] = int64(n.ref.n)
		for _, sum := range p.blocks {
			data[sum] = p.bs
		}
	})
	pol, e := loadTierPolicy(s.root)
	if e != nil {
		t.Fatal(e)
	}
	tg := &tierTargets{want: map[string]chunkWant{}, pol: pol}
	rr, e := s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	if e != nil || !rr.OK() {
		t.Fatal(e, rr.Issues)
	}
	want := tierCold
	if split {
		want = tierHot
	}
	for sum := range maps {
		w, ok := tg.of(sum)
		if !ok || w.t != want {
			t.Fatal("map target", hex.EncodeToString(sum[:]), ok, w.t, want)
		}
	}
	for sum := range data {
		w, ok := tg.of(sum)
		if !ok || w.t != tierCold {
			t.Fatal("data target", hex.EncodeToString(sum[:]), ok, w.t)
		}
	}
	if len(maps) == 0 || len(data) == 0 {
		t.Fatal("missing native map/data")
	}
	return maps, data
}
func backlog177Locations(t *testing.T, s *Store, maps, data map[[32]byte]int64, split bool) {
	t.Helper()
	for sum := range maps {
		loc, ok := s.packLookup(sum)
		if split {
			if ok && loc.tier != tierHot {
				t.Fatal("map not hot", loc.tier)
			}
		} else if !ok || loc.tier != tierCold {
			t.Fatal("map not cold", ok, loc.tier)
		}
	}
	for sum := range data {
		loc, ok := s.packLookup(sum)
		if !ok || loc.tier != tierCold {
			t.Fatal("data not cold", ok, loc.tier)
		}
	}
}
func TestBacklogVolume177Tier(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const size = 4 << 20
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	v, e := s.VolumeCreate(size, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := w.WriteAt(raw[:size], 0); e != nil || n != size {
		t.Fatal(n, e)
	}
	v, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = tierPolicySet(dir, tierPolicyRule{Scope: "current", Bucket: "~volumes", Tier: "cold"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 1 << 20}); e != nil {
		t.Fatal(e)
	}
	s, e = openStoreWith(dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	maps, data := backlog177Class(t, s, false)
	backlog177Locations(t, s, maps, data, false)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = tierPolicySet(dir, tierPolicyRule{Scope: "current", Bucket: "~volumes", Prefix: "map/", Tier: "hot"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 1 << 20}); e != nil {
		t.Fatal(e)
	}
	s, e = openStoreWith(dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	maps, data = backlog177Class(t, s, true)
	backlog177Locations(t, s, maps, data, true)
	// Install the native incremental mark, then commit an ordinary update
	// and place it without changing the policy or deleting its earlier root.
	opt := MaintOptions{GC: true, Placement: true, Repack: true, TargetBytes: 1 << 20, MaxSourcePacks: 64, MaxLivePercent: 100}
	rep, e := s.maintainOnline(context.Background(), opt)
	if e != nil || !rep.LiveSetOK {
		t.Fatal("initial online", e, rep.Issues)
	}
	if s.graph == nil || s.graph.tiers == nil {
		t.Fatal("incremental tier graph absent")
	}
	w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	patch := raw[size : size+32768]
	if n, e := w.WriteAt(patch, 65536); e != nil || n != len(patch) {
		t.Fatal(n, e)
	}
	v2, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	s.sealSegments()
	for _, reuse := range []bool{true, false} {
		opt.reuse = reuse
		rep, e = s.maintainOnline(context.Background(), opt)
		if e != nil || !rep.LiveSetOK {
			t.Fatal("incremental online", e, rep.Issues)
		}
		want := "audit"
		if reuse {
			want = "delta"
		}
		t.Logf("graph_mark=%s graph_volume_reads=%d graph_audit=%s", rep.GraphMark, rep.GraphVolumeReads, rep.GraphAudit)
		if rep.GraphMark != want {
			t.Fatal("graph path", rep.GraphMark, want)
		}
	}
	maps, data = backlog177Class(t, s, true)
	backlog177Locations(t, s, maps, data, true)
	if s.graph == nil || s.graph.tiers == nil {
		t.Fatal("incremental tier graph lost")
	}
	var mapBytes, dataBytes int64
	for _, n := range maps {
		mapBytes += n
	}
	for _, n := range data {
		dataBytes += n
	}
	t.Logf("map_nodes=%d map_bytes=%d data_chunks=%d data_bytes=%d", len(maps), mapBytes, len(data), dataBytes)
	for i, r := range []*VolumeRoot{v, v2} {
		rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		got := make([]byte, size)
		n, e := rd.ReadAt(got, 0)
		rd.Close()
		if e != nil || n != size {
			t.Fatal(n, e)
		}
		want := bytes.Clone(raw[:size])
		if i == 1 {
			copy(want[65536:], patch)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("volume data mismatch", i)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = openStoreWith(dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	maps, data = backlog177Class(t, s, true)
	backlog177Locations(t, s, maps, data, true)
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
}
