package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestMA1630DryCollection(t *testing.T) {
	for _, n := range []int{32, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			defer s.Close()
			body := b4Body(32100, 24<<10)
			_, e = s.PutObject("b", "keep", body, "application/octet-stream", nil)
			mustOK(t, e)
			s.sealSegments()
			// Build valid durable-record contents for a data directory whose roots
			// were previously retired. No unrelated files or directories are touched.
			for i := range n {
				blob := []byte(fmt.Sprintf("unreferenced immutable block %08d", i))
				sum := sha256.Sum256(blob)
				path := s.chunkPath(sum)
				mustOK(t, os.MkdirAll(filepath.Dir(path), 0700))
				mustOK(t, os.WriteFile(path, blob, 0600))
				if i%4 == 0 {
					m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(blob))}}, int64(len(blob)), sum, "e", "application/octet-stream", nil)
					raw, e := s.marshalManifest(m)
					mustOK(t, e)
					mustOK(t, os.WriteFile(filepath.Join(root, "manifests", m.ManifestUUID+".json"), raw, 0600))
				}
			}
			var matched GCResult
			defer func() { ma1630Legacy = false; ma1630RetentionProbe = nil }()
			for round := range 7 {
				for _, legacy := range []bool{round%2 == 0, round%2 != 0} {
					ma1630Legacy = legacy
					var retained, slots int
					ma1630RetentionProbe = func(a, b []string) {
						slots = cap(a) + cap(b)
						for _, list := range [][]string{a, b} {
							for _, path := range list {
								retained += len(path)
							}
						}
					}
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1624CPU(t)
					got, e := s.gcOffline(false)
					cp := ma1624CPU(t) - c
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if got.Applied || !got.LiveSetOK || got.ManifestsUnreachable != n/4 || got.ChunksUnreachable != n || got.BytesDeleted != 0 {
						t.Fatal("unexpected dry report")
					}
					if matched.ChunksUnreachable == 0 {
						matched = got
					}
					if !reflect.DeepEqual(got, matched) {
						t.Fatal("report changed")
					}
					t.Logf("MA1630 dry n=%d round=%d legacy=%v slots=%d retained=%d alloc=%d count=%d cpu_ns=%d", n, round, legacy, slots, retained, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cp)
				}
			}
			ma1630Legacy = false
			ma1630RetentionProbe = nil
			got, e := s.gcOffline(true)
			mustOK(t, e)
			if got.ChunksDeleted != n || got.ManifestsDeleted != n/4 {
				t.Fatal("wrong scratch deletion counts")
			}
			ma1625Verify(t, s, "keep", body)
		})
	}
}
