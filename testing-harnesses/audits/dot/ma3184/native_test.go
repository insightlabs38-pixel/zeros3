package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func ma3175WideSnapshot(t *testing.T, s *Store, keys []string) string {
	n := len(keys)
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
		z.Key = keys[i]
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

func TestMA3184SignedArchiveKeys(t *testing.T) {
	arm, err := strconv.Atoi(os.Getenv("MA3184_ARM"))
	mustOK(t, err)
	if arm < 0 || arm > 2 {
		t.Fatal("unknown arm")
	}
	ma3171Compact.Store(true)
	ma3184Mode.Store(int32(arm))
	defer ma3184Mode.Store(0)
	defer ma3171Compact.Store(false)
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
	defer closeFn()
	actual := ma3184Names(t)
	n := len(actual)
	if n != 29126 {
		t.Fatal("CMake namespace changed", n)
	}
	id := ma3175WideSnapshot(t, srv.store, actual)
	c, first := fb02OpenSession(t, cfg, id)
	if c != 200 || first.Entries != n {
		t.Fatal("warm-open", c, first.Entries)
	}
	closeSnapshotSession(cfg, first.Session)

	// Build a byte oracle before timing. Small number of fresh full
	// descriptor reads deliberately remains outside the signed hot segment.
	var keys []string
	var replies [][]byte
	var codes []int
	for _, i := range []int{0, 3919, 7838, 15757, 21676, n - 1, n} {
		key := "src/no-such-file/!missing"
		if i < n {
			key = actual[i]
		}
		code, ref := fb02SnapshotGet(t, cfg, id, key, "")
		if (i < n && code != 200) || (i == n && code != 404) {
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
		if code != 200 || session.Entries != n || session.Session == "" {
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
	t.Logf("MA3184_RESULT arm=%d exact=%d proof=%x charge=%d live=%d released=%d open_alloc=%d signed_alloc=%d ns=%d cpu=%d gc=%d pause_ns=%d", arm, count, proof.Sum(nil), charge, int64(held.HeapAlloc)-int64(before.HeapAlloc), int64(held.HeapAlloc)-int64(closed.HeapAlloc), held.TotalAlloc-before.TotalAlloc, mem1.TotalAlloc-mem0.TotalAlloc, elapsed.Nanoseconds(), cpu.Nanoseconds(), mem1.NumGC-mem0.NumGC, mem1.PauseTotalNs-mem0.PauseTotalNs)
}

func ma3184Names(t *testing.T) []string {
	t.Helper()
	p := filepath.Join(os.Getenv("MA3184_ROOT"), "lr735", "fixture", "cmake-4.3.6.tar.gz")
	f, e := os.Open(p)
	mustOK(t, e)
	defer f.Close()
	g, e := gzip.NewReader(f)
	mustOK(t, e)
	defer g.Close()
	r := tar.NewReader(g)
	var keys []string
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		_, k, ok := strings.Cut(h.Name, "/")
		if ok {
			keys = append(keys, "src/"+k)
		}
	}
	sort.Strings(keys)
	return slices.Compact(keys)
}
