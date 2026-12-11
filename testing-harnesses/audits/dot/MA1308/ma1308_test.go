package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func ma1308LegacyFrames(vs []historyPruneVersion, target int) ([][]byte, error) {
	var frames [][]byte
	var cur journalPruneHistoryPayload
	size := 0
	flush := func() error {
		if len(cur.Entries) == 0 {
			return nil
		}
		b, err := json.Marshal(cur)
		if err != nil {
			return err
		}
		frames = append(frames, b)
		cur, size = journalPruneHistoryPayload{}, 0
		return nil
	}
	for _, v := range vs {
		n := len(cur.Entries)
		if n == 0 || cur.Entries[n-1].Bucket != v.Bucket || cur.Entries[n-1].Key != v.Key {
			cur.Entries = append(cur.Entries, journalPruneHistoryEntry{Bucket: v.Bucket, Key: v.Key})
			size += len(v.Bucket) + len(v.Key) + 64
			n++
		}
		cur.Entries[n-1].VersionIDs = append(cur.Entries[n-1].VersionIDs, v.VersionID)
		size += len(v.VersionID) + 4
		if size >= target {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return frames, nil
}

func ma1308Exact(t *testing.T, want, got [][]byte) {
	t.Helper()
	if len(want) != len(got) || (want == nil) != (got == nil) {
		t.Fatal("frame count changed", len(want), len(got))
	}
	for i := range want {
		if !bytes.Equal(want[i], got[i]) {
			t.Fatal("frame bytes changed", i)
		}
	}
}
func TestMA1308PruneFrameFlatIDs(t *testing.T) {
	old, e := ma1308LegacyFrames(nil, 120)
	mustOK(t, e)
	newer, e := buildPruneFrames(nil, 120)
	mustOK(t, e)
	ma1308Exact(t, old, newer)
	for _, lane := range []struct {
		name                string
		keys, depth, target int
	}{
		{"wide", 4096, 1, 48 << 10}, {"mixed", 512, 7, 48 << 10}, {"deep", 64, 97, 48 << 10}, {"narrow", 128, 12, 120},
	} {
		t.Run(lane.name, func(t *testing.T) {
			v := make([]historyPruneVersion, 0, lane.keys*lane.depth)
			for i := range lane.keys {
				key := fmt.Sprintf("archive/prefix-%02d/object-%05d", i%3, i)
				if i%9 == 0 {
					key += " λ & a/b"
				}
				for k := range lane.depth {
					id := fmt.Sprintf("%08x-0000-4000-8000-%012x", i+7, k+1)
					v = append(v, historyPruneVersion{Bucket: fmt.Sprintf("scope-%02d", i%3), Key: key, VersionID: id})
				}
			}
			want, e := ma1308LegacyFrames(v, lane.target)
			mustOK(t, e)
			seen := 0
			for _, payload := range want {
				typed, e := parsePruneHistoryPayload(payload)
				mustOK(t, e)
				for _, entry := range typed.Entries {
					seen += len(entry.VersionIDs)
				}
			}
			if seen != len(v) {
				t.Fatal("did not exercise complete input", seen, len(v))
			}
			for pair := range 7 {
				for arm := range 2 {
					mode := (pair + arm) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var got [][]byte
					var e error
					for range 5 {
						if mode == 0 {
							got, e = ma1308LegacyFrames(v, lane.target)
						} else {
							got, e = buildPruneFrames(v, lane.target)
						}
						mustOK(t, e)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					ma1308Exact(t, want, got)
					t.Logf("lane=%s keys=%d ids=%d frames=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d", lane.name, lane.keys, len(v), len(want), pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
