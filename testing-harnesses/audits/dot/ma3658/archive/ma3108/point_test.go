package main

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3108ProjectionOracle(t *testing.T) {
	d := newNSDict(nil)
	list := []*historyVersionEntry{
		{manifestUUID: "00000000-0000-0000-0000-000000000001", versionID: "00000000-0000-0000-0000-000000000001", etag: strings.Repeat("a", 32), archivedAt: time.Unix(135, 12).UTC(), seq: 19, reason: "overwrite", size: 88, manifestSHA256: [32]byte{12}},
		{manifestUUID: "plain archived name", versionID: "00000000-0000-0000-0000-000000000002", etag: "text tag", archivedAt: time.Unix(328, 553).In(time.FixedZone("fixed", 7200)), seq: 230, reason: "delete", size: 12, contentType: "application/example", manifestSHA256: [32]byte{5}},
		{manifestUUID: "00000000-0000-0000-0000-000000000003", versionID: "old exact RAW id", etag: strings.Repeat("b", 32), archivedAt: time.Unix(5001, 900).UTC(), seq: 620, reason: "delete", size: 14, manifestSHA256: [32]byte{17}},
	}
	data, e := d.appendHistory(nil, list)
	mustOK(t, e)
	g := nsGen{strs: d.strs}
	want, e := g.decodeHistory(data)
	mustOK(t, e)
	for _, v := range want {
		got, e := g.ma3108Version(data, v.versionID)
		mustOK(t, e)
		if !reflect.DeepEqual(got, v) {
			t.Fatal("materialized row differs", got, v)
		}
	}
	if _, e = g.ma3108Version(data, "absent"); !errors.Is(e, errNoSuchVersion) {
		t.Fatal("missing status", e)
	}
	if _, e = g.ma3108Version(data[:len(data)-1], list[0].versionID); !errors.Is(e, errNSCorrupt) {
		t.Fatal("matched row hid an incomplete suffix", e)
	}
	tail := append(append([]byte(nil), data...), 0)
	if _, e = g.ma3108Version(tail, list[0].versionID); !errors.Is(e, errNSCorrupt) {
		t.Fatal("matched row hid an extra suffix", e)
	}
	// The legacy decoder returns the first exact match even if two
	// inputs carry the same textual version ID.
	duplicate := *list[2]
	duplicate.versionID = list[0].versionID
	c := newNSDict(nil)
	row, e := c.appendHistory(nil, append(append([]*historyVersionEntry(nil), list...), &duplicate))
	mustOK(t, e)
	dec := nsGen{strs: c.strs}
	first, e := dec.ma3108Version(row, list[0].versionID)
	mustOK(t, e)
	if !reflect.DeepEqual(first, want[0]) {
		t.Fatal("first matching version changed")
	}
	t.Log("MA3108 exact encoding and validation controls=7")
}

func TestMA3108PersistedVersion(t *testing.T) {
	defer ma3108Projection.Store(false)
	exact := 0
	for _, width := range []int{8, 64, 512} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s, dir := df48Store(t)
			for i := 0; i <= width; i++ {
				_, e := s.PutObject("b", "release/key", b4Body(1000+i, 303+i%30), "application/octet-stream", nil)
				mustOK(t, e)
			}
			mustOK(t, s.nsConsolidate(true))
			ck := nsKey("b", "release/key")
			s.mu.Lock()
			_, present := s.ns.histMut.find(ck)
			_, found, e := s.ns.hist.get(ck)
			s.mu.Unlock()
			if e != nil || present || !found {
				t.Fatal("history is not a persisted base row", e)
			}
			hist, _, e := s.ListVersions("b", "release/key")
			mustOK(t, e)
			if len(hist) != width {
				t.Fatal("wrong number of persisted versions")
			}
			versions := []string{hist[0].versionID, hist[width/2].versionID, hist[width-1].versionID, "definitely missing"}
			for rep, order := range [5][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {0, 2, 1}, {1, 0, 2}} {
				for _, arm := range order {
					ma3108Projection.Store(arm == 1)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for j := 0; j < 30; j++ {
						for k, v := range versions {
							got, e := s.findHistoryVersion("b", "release/key", v)
							if k == 3 {
								if !errors.Is(e, errNoSuchVersion) {
									t.Fatal("inexact missing lookup", e)
								}
							} else if e != nil || !reflect.DeepEqual(got, hist[[3]int{0, width / 2, width - 1}[k]]) {
								t.Fatalf("wrong row width=%d return=%d error=%v", width, k, e)
							}
							exact++
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("MA3108_PAIR width=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d", width, rep, arm, elapsed.Nanoseconds()/120, (b.TotalAlloc-a.TotalAlloc)/120, (b.Mallocs-a.Mallocs)/120)
				}
			}
			ma3108Projection.Store(true)
			_, _, e = s.RestoreObjectVersion("b", "release/key", hist[width/2].versionID)
			mustOK(t, e)
			mustOK(t, s.Close())
			re, e := OpenStore(dir)
			mustOK(t, e)
			defer re.Close()
			_, got, e := re.GetObject("b", "release/key")
			mustOK(t, e)
			if !bytes.Equal(got, b4Body(1000+width/2, 303+(width/2)%30)) {
				t.Fatal("restored body mismatch")
			}
		})
	}
	t.Logf("MA3108 exact persisted version lookups=%d and restored bodies=3", exact)
}
