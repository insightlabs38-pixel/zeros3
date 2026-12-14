package main

import (
	"context"
	"encoding/hex"
	"reflect"
	"testing"
)

func TestMA3160RemoteEagerCopyIsKept(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	peer := newDF22Remote(t)
	dir, bodies := df22Store(t, 4, 800_000)
	df22Init(t, dir, peer, "ma3160")
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	ver := s.formatSnapshot().StoreFormatVersion
	opts := DefaultRemoteOffloadOptions()
	opts.Apply = true
	res, err := s.remoteOffload(opts)
	mustOK(t, err)
	if res.Packs == 0 {
		t.Fatal("an actual offloaded pack is required")
	}
	files, err := listPackInventory(dir, ver)
	mustOK(t, err)
	var target packInventoryFile
	for _, f := range files {
		if remoteBodyAt(f.path) != nil {
			target = f
			break
		}
	}
	if target.path == "" {
		t.Fatal("no matching remote sidecar")
	}
	info, rows, err := loadPackFile(target.path)
	mustOK(t, err)
	if len(rows) == 0 {
		t.Fatal("empty remote fixture")
	}
	row := rows[0]
	req := map[int]packScrubIssue{0: {SHA256: hex.EncodeToString(row.sha[:]), Length: row.logical, Offset: row.off}}
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	type driver func(*Store, context.Context, packInventoryFile, map[int]packScrubIssue,
		func(context.Context, string) ([]byte, error), map[[32]byte][]byte, *packScrubRepairReport) (int, error)
	var ref [2]int64
	for i, fn := range []driver{(*Store).ma3151_stock, (*Store).ma3151_candidate} {
		from := rs.snapshot()
		var report packScrubRepairReport
		ma3151Copied.Store(0)
		changed, err := fn(s, t.Context(), target, req, nil, map[[32]byte][]byte{}, &report)
		mustOK(t, err)
		if changed != 0 || ma3151Copied.Load() != info.size || !reflect.DeepEqual(report, packScrubRepairReport{}) {
			t.Fatal("eager remote staging or proof changed")
		}
		stats := remoteStatsDelta(rs.snapshot(), from)
		cost := [2]int64{stats.Gets, stats.GetBytes}
		if cost[0] == 0 || cost[1] == 0 {
			t.Fatal("cold remote I/O was not measured")
		}
		if i == 0 {
			ref = cost
		} else if cost != ref {
			t.Fatalf("remote signed counts changed: want=%v got=%v", ref, cost)
		}
		t.Logf("MA3160_LANE arm=%d staging=%d gets=%d wire=%d", i, ma3151Copied.Load(), stats.Gets, stats.GetBytes)
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	df22ReadAll(t, s, bodies)
	t.Log("MA3160 exact remote staging controls=2")
}
