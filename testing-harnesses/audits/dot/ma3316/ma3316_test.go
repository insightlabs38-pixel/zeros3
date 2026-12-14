package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func ma3316Rows(n int) []historyPruneVersion {
	out := make([]historyPruneVersion, n)
	for i := range out {
		out[i] = historyPruneVersion{Bucket: "b", Key: fmt.Sprintf("v/rôle-%06d", i/40), VersionID: fmt.Sprintf("12345678-1234-4321-8765-%012x", i)}
	}
	return out
}
func TestMA3316FrameParity(t *testing.T) {
	for _, bad := range []string{"none", "key", "bucket", "id", "caps", "empty"} {
		for _, limit := range []int{1, 80, 1024, 256 << 10} {
			r := ma3316Rows(137)
			switch bad {
			case "key":
				r[17].Key += "\xff"
			case "bucket":
				r[17].Bucket += "\xff"
			case "id":
				r[17].VersionID = "bad\xff"
			case "caps":
				r[17].VersionID = strings.ToUpper("abcdef01-1234-4321-8765-123456789abc")
			case "empty":
				r[17].Key = ""
			}
			old, e := buildPruneFrames(r, limit)
			mustOK(t, e)
			i := 0
			e = ma3316PruneFrames(r, limit, func(p journalPruneHistoryPayload, b []byte) error {
				if i >= len(old) || !bytes.Equal(b, old[i]) {
					t.Fatal("frame changed", bad, limit, i)
				}
				a, e := parsePruneHistoryPayload(old[i])
				actual, err := ma3316AcceptPrune(p, b, true)
				if fmt.Sprint(e) != fmt.Sprint(err) || !reflect.DeepEqual(a, actual) {
					t.Fatalf("typed payload changed %s/%d/%d: %v/%v", bad, limit, i, e, err)
				}
				i++
				return nil
			})
			mustOK(t, e)
			if i != len(old) {
				t.Fatal("lost frame", bad, limit, i, len(old))
			}
			t.Logf("MA3316 exact case=%s target=%d frames=%d", bad, limit, i)
		}
	}
}
func TestMA3316FrameRetention(t *testing.T) {
	rows := ma3316Rows(360000)
	for round := range 4 {
		for arm := range 4 {
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			t0 := time.Now()
			held, frames, entries := 0, 0, 0
			if arm == 0 || arm == 3 {
				b, e := buildPruneFrames(rows, pruneFrameTargetBytes)
				mustOK(t, e)
				for _, p := range b {
					held += cap(p)
				}
				for _, p := range b {
					f, e := parsePruneHistoryPayload(p)
					mustOK(t, e)
					frames++
					entries += len(f.Entries)
				}
			} else {
				e := ma3316PruneFrames(rows, pruneFrameTargetBytes, func(p journalPruneHistoryPayload, b []byte) error {
					held = max(held, cap(b))
					f, e := ma3316AcceptPrune(p, b, arm == 2)
					frames++
					entries += len(f.Entries)
					return e
				})
				mustOK(t, e)
			}
			ns := time.Since(t0).Nanoseconds()
			runtime.ReadMemStats(&m1)
			if frames == 0 || entries < 9000 {
				t.Fatal("frame price did not cover input", frames, entries)
			}
			t.Logf("MA3316 sample round=%d arm=%d frames=%d entries=%d payload_hold=%d ns=%d bytes=%d", round, arm, frames, entries, held, ns, m1.TotalAlloc-m0.TotalAlloc)
		}
	}
}
func TestMA3316LiveCheckpoint(t *testing.T) {
	ma3316Streaming.Store(true)
	defer ma3316Streaming.Store(false)
	ma3316Typed.Store(true)
	defer ma3316Typed.Store(false)
	TestDF100PruneCheckpoint(t)
	t.Log("MA3316 exact native prune/checkpoint with typed stream")
}
