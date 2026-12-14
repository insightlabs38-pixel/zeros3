package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func ma3175WideSnapshot(t *testing.T, s *Store, n int) string {
	t.Helper()
	mustOK(t, s.enableSnapshotPages())
	const distinct = 96
	seeds := make([]snapshotEntryV1, distinct)
	for i := range seeds {
		b := genRandomBytes(770013+int64(i), 383+i)
		obj, err := s.PutObject("b", fmt.Sprintf("material/seed-%02d", i), b, "application/octet-stream", nil)
		mustOK(t, err)
		seeds[i] = snapshotEntryV1{ManifestUUID: obj.manifestUUID, ManifestSHA256: hex.EncodeToString(obj.manifestSHA256[:]), Size: obj.size, ETag: obj.etag, ContentType: obj.contentType}
	}
	entries := make([]snapshotEntryV1, n)
	for i := range entries {
		z := seeds[i%len(seeds)]
		z.Key = fmt.Sprintf("src/dir-%05d/object-%06d.bin", i/32, i)
		entries[i] = z
	}
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "src", Entries: entries}))
	return id
}

func ma3175Heap() runtime.MemStats {
	runtime.GC()
	runtime.GC()
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return s
}

func TestMA3179SignedHeap(t *testing.T) {
	arm, err := strconv.Atoi(os.Getenv("MA3179_ARM"))
	mustOK(t, err)
	if arm != 0 && arm != 1 {
		t.Fatal("unknown arm")
	}
	ma3171Compact.Store(arm == 1)
	defer ma3171Compact.Store(false)
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
	defer closeFn()
	id := ma3175WideSnapshot(t, srv.store, 32768)
	c, first := fb02OpenSession(t, cfg, id)
	if c != 200 || first.Entries != 32768 {
		t.Fatal("warm-open", c, first.Entries)
	}
	closeSnapshotSession(cfg, first.Session)

	// Build a byte oracle before timing. Small number of fresh full
	// descriptor reads deliberately remains outside the signed hot segment.
	var keys []string
	var replies [][]byte
	var codes []int
	for _, i := range []int{0, 7919, 15838, 23757, 31676, 32767, 32768} {
		key := fmt.Sprintf("src/dir-%05d/object-%06d.bin", i/32, i)
		code, ref := fb02SnapshotGet(t, cfg, id, key, "")
		if (i < 32768 && code != 200) || (i == 32768 && code != 404) {
			t.Fatal("source proof missing", i, code)
		}
		keys = append(keys, key)
		replies = append(replies, ref)
		codes = append(codes, code)
	}
	before := ma3175Heap()
	var tokens []string
	for i := 0; i < 4; i++ {
		code, session := fb02OpenSession(t, cfg, id)
		if code != 200 || session.Entries != 32768 || session.Session == "" {
			t.Fatal("wide open", i, code, session.Entries)
		}
		tokens = append(tokens, session.Session)
	}
	held := ma3175Heap()
	srv.snapSessions.mu.Lock()
	charge := srv.snapSessions.bytes
	srv.snapSessions.mu.Unlock()
	if charge < 4*1000000 {
		t.Fatal("charge not exercised", charge)
	}
	var mem0, mem1 runtime.MemStats
	runtime.ReadMemStats(&mem0)
	start := time.Now()
	cpu0 := fb13CPU()
	count := 0
	proof := sha256.New()
	for n := 0; n < 16; n++ {
		for i, key := range keys {
			for _, token := range tokens {
				code, b := fb02SnapshotGet(t, cfg, id, key, token)
				if code != codes[i] || !bytes.Equal(b, replies[i]) {
					t.Fatal("signed describe differed", code, codes[i], key)
				}
				// Time includes this same serial checking overhead in all arms.
				// Exclude version IDs from cross-process hashes: fresh stores mint
				// different identities, while each run proves exact full replies.
				fmt.Fprintf(proof, "%d:%s\n", code, key)
				count++
			}
		}
	}
	elapsed := time.Since(start)
	cpu := fb13CPU() - cpu0
	runtime.ReadMemStats(&mem1)
	for _, token := range tokens {
		closeSnapshotSession(cfg, token)
	}
	closed := ma3175Heap()
	if count != 448 {
		t.Fatal("unexpected request count", count)
	}
	t.Logf("MA3179_RESULT arm=%d exact=%d proof=%x charge=%d live=%d released=%d open_alloc=%d signed_alloc=%d ns=%d cpu=%d gc=%d pause_ns=%d", arm, count, proof.Sum(nil), charge, int64(held.HeapAlloc)-int64(before.HeapAlloc), int64(held.HeapAlloc)-int64(closed.HeapAlloc), held.TotalAlloc-before.TotalAlloc, mem1.TotalAlloc-mem0.TotalAlloc, elapsed.Nanoseconds(), cpu.Nanoseconds(), mem1.NumGC-mem0.NumGC, mem1.PauseTotalNs-mem0.PauseTotalNs)
}
