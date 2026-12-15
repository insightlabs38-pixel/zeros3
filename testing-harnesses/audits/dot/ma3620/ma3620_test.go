package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestMA3620NativePlan(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	var body []byte
	for i := 0; i < 96; i++ {
		body = bytes.Repeat([]byte(fmt.Sprint(i)), 30+i)
		_, e := s.PutObject("b", "key", body, "application/octet-stream", nil)
		mustOK(t, e)
	}
	keep := 15
	opt := historyPruneOptions{Bucket: "b", Key: "key", KeepLast: &keep}
	active, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	if active.HistoricalSelected != 80 || active.HistoricalRetained != 15 {
		t.Fatal("unexpected actual plan counts")
	}
	mustOK(t, s.ApplyHistoryPrune(&active))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	versions, _, e := s.ListVersions("b", "key")
	mustOK(t, e)
	_, got, e := s.GetObject("b", "key")
	mustOK(t, e)
	if len(versions) != keep || !bytes.Equal(got, body) {
		t.Fatal("reopen retained different rows or current bytes")
	}
	t.Log("MA3620 exact: real archive prune plan and durable retained rows after reopen")
}

func TestMA3620Cutoff(t *testing.T) {
	now := time.Unix(1760000000, 0).UTC()
	rows := make([]*historyVersionEntry, 5)
	for i, v := range []int{-1, 7, -3, 0, -9} {
		rows[i] = &historyVersionEntry{seq: uint64(i + 1), archivedAt: now.Add(time.Duration(v) * time.Second)}
	}
	keep := 1
	out := selectPruneVersions(rows, &keep, &now)
	if len(out) != 2 || cap(out) != 2 || out[0] != rows[0] || out[1] != rows[2] {
		t.Fatal("lost hole, equality cutoff or protected latest")
	}
	swapped := []*historyVersionEntry{rows[2], rows[0], rows[4], rows[1], rows[3]}
	order := selectPruneVersions(swapped, &keep, &now)
	if len(order) != 2 || order[0] != rows[0] || order[1] != rows[2] {
		t.Fatal("unordered legacy fallback reordered output")
	}
	keep = len(rows)
	if selectPruneVersions(swapped, &keep, nil) != nil {
		t.Fatal("all-protected result not nil")
	}
	t.Log("MA3620 exact: sequence fallback, backward clock, strict cutoff, and keep-all")
}
