package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"bytes"
	"path/filepath"
	"fmt"
	"encoding/hex"
	"encoding/json"
	"os"
	"math/rand"
	"crypto/sha256"
	"strings"
	"sync"
	"testing"
	"time"
)

func genRandomBytes(seed int64, n int) []byte {
	r := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	_, _ = r.Read(b)
	return b
}

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func buildManualManifest(chunks [][]byte, contentType string, metadata map[string]string) manifestV1 {
	id := newUUIDv7()
	refs := make([]chunkRef, len(chunks))
	var total int64
	objHash := sha256.New()
	for i, c := range chunks {
		sum := sha256.Sum256(c)
		refs[i] = chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(c))}
		total += int64(len(c))
		objHash.Write(c)
	}
	objSum := objHash.Sum(nil)
	return manifestV1{
		ManifestFormatVersion: manifestFormatVersion,
		CDCFormatVersion:      cdcFormatVersion,
		HashAlgorithm:         "sha256",
		ManifestUUID:          id,
		TotalLength:           total,
		Chunks:                refs,
		ObjectSHA256:          hex.EncodeToString(objSum),
		ETag:                  "manualtestetag0000000000000000",
		ContentType:           contentType,
		Metadata:              sortedMetadataKV(metadata),
		CreatedAt:             time.Now().UTC(),
		VersionID:             id,
	}
}

func putManualObject(t *testing.T, s *Store, bucket, key string, chunks [][]byte) *objectEntry {
	t.Helper()
	for _, c := range chunks {
		if _, err := s.casWrite(c); err != nil {
			t.Fatal(err)
		}
	}
	man := buildManualManifest(chunks, "application/octet-stream", nil)
	manUUID, manSHA, err := s.publishManifest(man)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := s.commitObjectRoot(bucket, key, manUUID, manSHA, man)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func TestStats_ExactSharingArrangement(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	chunkA := bytes.Repeat([]byte{0xA1}, 1000)
	chunkB := bytes.Repeat([]byte{0xB2}, 2000)
	chunkC := bytes.Repeat([]byte{0xC3}, 3000)

	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b2"); err != nil {
		t.Fatal(err)
	}
	putManualObject(t, s, "b", "x", [][]byte{chunkA, chunkB})
	putManualObject(t, s, "b", "y", [][]byte{chunkB, chunkC})
	putManualObject(t, s, "b2", "z", [][]byte{chunkC})

	whole, err := s.computeStats(statsScope{})
	if err != nil {
		t.Fatal(err)
	}
	if whole.BucketCount != 2 {
		t.Fatalf("bucket_count: got %d want 2", whole.BucketCount)
	}
	if whole.CurrentObjectCount != 3 {
		t.Fatalf("current_object_count: got %d want 3", whole.CurrentObjectCount)
	}
	if whole.LogicalCurrentBytes != 11000 {
		t.Fatalf("logical_current_bytes: got %d want 11000", whole.LogicalCurrentBytes)
	}
	if whole.LogicalChunkReferenceCount != 5 {
		t.Fatalf("logical_chunk_reference_count: got %d want 5", whole.LogicalChunkReferenceCount)
	}
	if whole.LogicalChunkReferenceBytes != 11000 {
		t.Fatalf("logical_chunk_reference_bytes: got %d want 11000", whole.LogicalChunkReferenceBytes)
	}
	if whole.ScopeUniqueChunkCount != 3 {
		t.Fatalf("scope_unique_chunk_count (whole store): got %d want 3", whole.ScopeUniqueChunkCount)
	}
	if whole.ScopeUniqueChunkBytes != 6000 {
		t.Fatalf("scope_unique_chunk_bytes (whole store): got %d want 6000", whole.ScopeUniqueChunkBytes)
	}
	if whole.ScopeExclusiveChunkBytes != 6000 || whole.ScopeSharedChunkBytes != 0 {
		t.Fatalf("whole-store scope must be entirely exclusive: exclusive=%d shared=%d", whole.ScopeExclusiveChunkBytes, whole.ScopeSharedChunkBytes)
	}
	if whole.UniqueReachableChunkBytes != 6000 {
		t.Fatalf("unique_reachable_chunk_bytes: got %d want 6000", whole.UniqueReachableChunkBytes)
	}
	if units := s.txnUnitBytes.Load(); whole.ChunkStoreFileBytes != 6000+units { // DF75: publication units are records, not chunks
		t.Fatalf("chunk_store_file_bytes: got %d want 6000 + %d unit bytes (each of A/B/C published exactly once)", whole.ChunkStoreFileBytes, units)
	}
	if whole.DedupAvoidedBytes != 5000 {
		t.Fatalf("dedup_avoided_bytes: got %d want 5000", whole.DedupAvoidedBytes)
	}
	if wantReduction := 5000.0 / 11000.0; whole.DedupReduction < wantReduction-1e-9 || whole.DedupReduction > wantReduction+1e-9 {
		t.Fatalf("dedup_reduction: got %v want %v", whole.DedupReduction, wantReduction)
	}

	bScope, err := s.computeStats(statsScope{bucket: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if bScope.CurrentObjectCount != 2 || bScope.LogicalCurrentBytes != 8000 {
		t.Fatalf("bucket b scope: objects=%d bytes=%d, want 2/8000", bScope.CurrentObjectCount, bScope.LogicalCurrentBytes)
	}
	if bScope.LogicalChunkReferenceCount != 4 || bScope.LogicalChunkReferenceBytes != 8000 {
		t.Fatalf("bucket b chunk refs: count=%d bytes=%d, want 4/8000", bScope.LogicalChunkReferenceCount, bScope.LogicalChunkReferenceBytes)
	}
	if bScope.ScopeUniqueChunkCount != 3 || bScope.ScopeUniqueChunkBytes != 6000 {
		t.Fatalf("bucket b unique chunks: count=%d bytes=%d, want 3/6000", bScope.ScopeUniqueChunkCount, bScope.ScopeUniqueChunkBytes)
	}
	if bScope.ScopeExclusiveChunkBytes != 3000 {
		t.Fatalf("bucket b exclusive bytes (A+B): got %d want 3000", bScope.ScopeExclusiveChunkBytes)
	}
	if bScope.ScopeSharedChunkBytes != 3000 {
		t.Fatalf("bucket b shared bytes (C, also referenced by b2): got %d want 3000", bScope.ScopeSharedChunkBytes)
	}
	if bScope.DedupAvoidedBytes != 2000 {
		t.Fatalf("bucket b dedup_avoided_bytes (B referenced twice within scope): got %d want 2000", bScope.DedupAvoidedBytes)
	}

	b2Scope, err := s.computeStats(statsScope{bucket: "b2"})
	if err != nil {
		t.Fatal(err)
	}
	if b2Scope.CurrentObjectCount != 1 || b2Scope.LogicalCurrentBytes != 3000 {
		t.Fatalf("bucket b2 scope: objects=%d bytes=%d, want 1/3000", b2Scope.CurrentObjectCount, b2Scope.LogicalCurrentBytes)
	}
	if b2Scope.ScopeExclusiveChunkBytes != 0 || b2Scope.ScopeSharedChunkBytes != 3000 {
		t.Fatalf("bucket b2's only chunk (C) must be entirely shared: exclusive=%d shared=%d", b2Scope.ScopeExclusiveChunkBytes, b2Scope.ScopeSharedChunkBytes)
	}

	yScope, err := s.computeStats(statsScope{bucket: "b", key: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if yScope.CurrentObjectCount != 1 || yScope.LogicalCurrentBytes != 5000 {
		t.Fatalf("object y scope: objects=%d bytes=%d, want 1/5000", yScope.CurrentObjectCount, yScope.LogicalCurrentBytes)
	}
	if yScope.ScopeExclusiveChunkBytes != 0 {
		t.Fatalf("object y has no chunk exclusive to it (both B and C are used elsewhere): got exclusive=%d", yScope.ScopeExclusiveChunkBytes)
	}
	if yScope.ScopeSharedChunkBytes != 5000 {
		t.Fatalf("object y: expected all 5000 unique bytes to be shared with other objects, got %d", yScope.ScopeSharedChunkBytes)
	}
}

func TestStats_ReclaimableAfterDelete(t *testing.T) {
	useLooseLayout(t, "inspects manifest files and chunk files by path")
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	chunkA := bytes.Repeat([]byte{0xA1}, 1000)
	chunkB := bytes.Repeat([]byte{0xB2}, 2000)
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	putManualObject(t, s, "b", "x", [][]byte{chunkA})
	entryY := putManualObject(t, s, "b", "y", [][]byte{chunkA, chunkB})
	yManInfo, err := os.Stat(filepath.Join(dir, "manifests", entryY.manifestUUID+".json"))
	if err != nil {
		t.Fatal(err)
	}

	before, err := s.computeStats(statsScope{})
	if err != nil {
		t.Fatal(err)
	}
	if before.ReclaimableBytes != 0 {
		t.Fatalf("expected nothing reclaimable before any delete, got %d", before.ReclaimableBytes)
	}

	if err := s.DeleteObject("b", "y"); err != nil {
		t.Fatal(err)
	}

	after, err := s.computeStats(statsScope{})
	if err != nil {
		t.Fatal(err)
	}
	// M5-C: DELETE archives the deleted root into history rather than
	// abandoning it, and the authoritative reachability model (section 12a)
	// treats a retained historical version as a live root exactly like a
	// current object. So chunk B and y's own manifest remain fully
	// reachable/live -- NOT reclaimable -- even though y is no longer a
	// current object: this is precisely what "safe GC must never delete a
	// retained historical version's payload" (K2) requires.
	if after.UniqueReachableChunkBytes != 3000 {
		t.Fatalf("unique_reachable_chunk_bytes after delete: got %d want 3000 (B stays live via history)", after.UniqueReachableChunkBytes)
	}
	if after.ChunkStoreFileBytes != 3000 {
		t.Fatalf("chunk_store_file_bytes must be unchanged by a DELETE (deletion changes roots, not chunks): got %d want 3000", after.ChunkStoreFileBytes)
	}
	if after.ReclaimableBytes != 0 {
		t.Fatalf("reclaimable_bytes after deleting y: got %d want 0 (y's manifest/chunks are retained as history, not garbage)", after.ReclaimableBytes)
	}
	if after.HistoricalVersionCount != 1 || after.HistoricalVersionLogicalBytes != entryY.size {
		t.Fatalf("historical version accounting after delete: got count=%d bytes=%d, want 1/%d",
			after.HistoricalVersionCount, after.HistoricalVersionLogicalBytes, entryY.size)
	}
	_ = yManInfo // manifest size no longer expected to become reclaimable; kept for reference only.

	verifyRes, err := s.Verify(false)
	if err != nil {
		t.Fatal(err)
	}
	if !verifyRes.OK() {
		t.Fatalf("unreachable garbage must not be reported as an integrity failure: %+v", verifyRes)
	}
	if verifyRes.UnreachableChunks != 0 || verifyRes.UnreachableManifests != 0 || verifyRes.ReclaimableBytes != 0 {
		t.Fatalf("verify reclaimable accounting: unreachable_chunks=%d unreachable_manifests=%d reclaimable_bytes=%d, want 0/0/0 (history keeps y live)",
			verifyRes.UnreachableChunks, verifyRes.UnreachableManifests, verifyRes.ReclaimableBytes)
	}
}

func TestStats_JSONFieldNamesMatchSpec(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	res, err := s.computeStats(statsScope{})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	js := string(data)
	for _, field := range []string{
		"bucket_count", "current_object_count", "version_count",
		"logical_current_bytes", "logical_version_bytes",
		"logical_chunk_reference_bytes", "logical_chunk_reference_count",
		"scope_unique_chunk_bytes", "scope_unique_chunk_count",
		"scope_exclusive_chunk_bytes", "scope_shared_chunk_bytes",
		"unique_reachable_chunk_bytes", "chunk_store_file_bytes",
		"manifest_file_bytes", "journal_file_bytes", "temporary_file_bytes",
		"reclaimable_bytes", "actual_store_file_bytes",
		"dedup_avoided_bytes", "dedup_reduction", "unique_to_logical_ratio",
		"historical_version_count", "historical_version_logical_bytes",
		"active_multipart_upload_count", "active_multipart_logical_bytes",
	} {
		if !strings.Contains(js, `"`+field+`"`) {
			t.Fatalf("expected stable JSON field name %q in stats output, got: %s", field, js)
		}
	}
}

func TestConcurrency_StatsDuringWrites(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			key := fmt.Sprintf("k%d", i%20)
			if _, err := s.PutObject("b", key, genRandomBytes(int64(i), 2000), "application/octet-stream", nil); err != nil {
				t.Errorf("PutObject: %v", err)
				return
			}
		}
	}()

	for i := 0; i < 50; i++ {
		if _, err := s.computeStats(statsScope{}); err != nil {
			t.Fatalf("stats during concurrent writes: %v", err)
		}
	}
	close(stop)
	wg.Wait()
}

func mustPutObject(t *testing.T, store *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) *objectEntry {
	t.Helper()
	entry, err := store.PutObject(bucket, key, body, contentType, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}
