package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestDF20OnlineCompactionShardReadiness: online compaction removes the
// shard directories it empties. A later loose publication on the same open
// store must recreate them instead of trusting stale readiness bits (DF20
// lifecycle: the second optimize-and-place epoch failed with ENOENT).
func TestDF20OnlineCompactionShardReadiness(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	first := []byte("df20 first loose chunk")
	_, err = s.PutObject("b", "first", first, "application/octet-stream", nil)
	mustOK(t, err)
	sum := sha256.Sum256(first)
	if _, err := os.Stat(s.chunkPath(sum)); err != nil {
		t.Fatalf("fixture did not write a loose chunk: %v", err)
	}
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	_, err = s.compactLive(rr.liveSet(), compactOptions{TargetBytes: 1 << 20, MinBytes: 1})
	mustOK(t, err)
	aa := filepath.Dir(filepath.Dir(s.chunkPath(sum)))
	if _, err := os.Stat(aa); !os.IsNotExist(err) {
		t.Fatalf("compaction kept %s (%v); the case needs the emptied shard removed", aa, err)
	}
	// A body whose single chunk shares the first-level shard of the compacted
	// chunk but not its second level: the parent is gone, the cache said ready.
	var second []byte
	for i := 0; ; i++ {
		second = fmt.Appendf(nil, "df20 second loose chunk %d", i)
		if s2 := sha256.Sum256(second); s2[0] == sum[0] && s2[1] != sum[1] {
			break
		}
	}
	_, err = s.PutObject("b", "second", second, "application/octet-stream", nil)
	mustOK(t, err)
	for key, want := range map[string][]byte{"first": first, "second": second} {
		_, man := repManifestOf(t, s, "b", key)
		if got := repReadAll(t, s, man, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			t.Fatalf("%s reads back differently", key)
		}
	}
	// A stale first-level bit with no compaction involved (the directory went
	// away behind the store): the second-level mkdir heals it.
	var third []byte
	var sum3 [32]byte
	for i := 0; ; i++ {
		third = fmt.Appendf(nil, "df20 third loose chunk %d", i)
		if sum3 = sha256.Sum256(third); !fileExists(filepath.Dir(filepath.Dir(s.chunkPath(sum3)))) {
			break
		}
	}
	s.shardAA[sum3[0]].Store(true)
	_, err = s.PutObject("b", "third", third, "application/octet-stream", nil)
	mustOK(t, err)
	if _, err := os.Stat(s.chunkPath(sum3)); err != nil {
		t.Fatalf("third chunk was not published loose: %v", err)
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
}

// TestDF20RepackMinBenefit: with MinBenefit a recompressing repack leaves a
// fully live pack whose only raw records are incompressible (legacy
// selection rewrites it on every pass) and still compresses a raw pack of
// compressible records. Every object stays exact and the store verifies.
func TestDF20RepackMinBenefit(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	text := func(tag string, n int) []byte {
		var b bytes.Buffer
		for i := 0; b.Len() < n; i++ {
			fmt.Fprintf(&b, "%s line %d: the quick brown fox %d jumps\n", tag, i, i*7919%1000)
		}
		return b.Bytes()[:n]
	}
	mixed := append(text("a", 2<<20), genRandomBytes(2020, 600<<10)...)
	_, err = s.PutObject("b", "mixed", mixed, "application/octet-stream", nil)
	mustOK(t, err)
	repack := func(minBenefit float64) RepackResult {
		t.Helper()
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		res, err := s.repack(rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, MinBenefit: minBenefit})
		mustOK(t, err)
		return res
	}
	if res := repack(0); res.PacksRewritten == 0 || res.CompressedRecords == 0 || res.RawRecords == 0 {
		t.Fatalf("first recompression should leave compressed and raw records: %+v", res)
	}
	if res := repack(0); res.PacksRewritten == 0 {
		t.Fatalf("legacy selection no longer rewrites the mixed pack: %+v", res)
	}
	if res := repack(0.25); res.PacksRewritten != 0 || res.BytesWritten != 0 || res.BenefitSkipped != 1 || res.BenefitProbeBytes == 0 {
		t.Fatalf("min benefit rewrote an incompressible remainder: %+v", res)
	}
	fresh := text("b", 1<<20)
	_, err = s.PutObject("b", "fresh", fresh, "application/octet-stream", nil)
	mustOK(t, err)
	res := repack(0.25)
	if res.PacksRewritten == 0 || res.BenefitSkipped != 1 || res.CompressedRecords == 0 {
		t.Fatalf("min benefit should compress the raw packs and keep the mixed one: %+v", res)
	}
	for _, u := range res.Selected {
		if u.CompressedRecs != 0 {
			t.Fatalf("min benefit selected the recompressed pack %s", u.ID)
		}
	}
	for key, want := range map[string][]byte{"mixed": mixed, "fresh": fresh} {
		_, man := repManifestOf(t, s, "b", key)
		if got := repReadAll(t, s, man, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			t.Fatalf("%s reads back differently", key)
		}
	}
	vr, err := s.Verify(true)
	if err != nil || !vr.OK() {
		t.Fatalf("deep verify: %v %v", err, vr.Issues)
	}
}
