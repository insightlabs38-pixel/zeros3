package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func snapshot217Tagged(s *Store, sha [32]byte) (n int, bytes int64) {
	for i := range s.ccache.shards {
		sh := &s.ccache.shards[i]
		sh.mu.RLock()
		for _, e := range sh.m {
			if e.tag == sha {
				n++
				bytes += e.cost
			}
		}
		sh.mu.RUnlock()
	}
	return
}
func TestBacklogSnapshot217CacheTags(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "16")
	for _, mode := range []string{"chunk-only", "native-default"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if mode == "chunk-only" {
				s.win.Store(nil)
			} // controlled isolate; do not alter expiry/proofs
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := raw[:1<<20]
			if _, e = seal199Put(s, "b", "snapshot/object", body, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 4; i++ {
				if _, e = seal199Put(s, "b", "unrelated", raw[(i+2)<<20:(i+3)<<20], "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			entries, e := s.captureSnapshotEntries("b", "snapshot")
			if e != nil || len(entries) != 1 {
				t.Fatal(e, len(entries))
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "snapshot", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			sha, e := decodeHexSHA256(entries[0].ManifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			read := func() {
				rd, e := s.SnapshotOpenFile(d.SnapshotID, "snapshot/object")
				if e != nil {
					t.Fatal(e)
				}
				if rd.sm.sha != sha {
					t.Fatal("snapshot does not bind manifest digest")
				}
				buf := make([]byte, len(body))
				n, e := rd.ReadAt(buf, 0)
				if e != nil || n != len(buf) || !bytes.Equal(buf, body) {
					t.Fatal(n, e)
				}
			}
			check := func(label string) {
				before := s.ccache.stats()
				a, b := snapshot217Tagged(s, sha)
				at := time.Now()
				for range 4 {
					read()
				}
				wall := time.Since(at)
				after := s.ccache.stats()
				c, d := snapshot217Tagged(s, sha)
				t.Logf("mode=%s stage=%s tags_before=%d bytes_before=%d tags_after=%d bytes_after=%d hits=%d misses=%d admits=%d precise=%d wholesale=%d wall=%s", mode, label, a, b, c, d, after.Hits-before.Hits, after.Misses-before.Misses, after.Admits-before.Admits, s.retired.st.precise.Load(), s.retired.st.wholesale.Load(), wall)
			}
			check("warm")
			keep := 0
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "unrelated", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&plan); e != nil {
				t.Fatal(e)
			}
			check("unrelated-prune")
			// Retained snapshot still names old root after its namespace history is
			// removed. Measure conservative cache behavior; never override retirement.
			if _, e = seal199Put(s, "b", "snapshot/object", raw[1<<20:2<<20], "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			plan, e = s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "snapshot/object", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&plan); e != nil {
				t.Fatal(e)
			}
			check("pinned-old-root-prune")
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(fmt.Sprint(e), proof.Issues)
			}
		})
	}
}
