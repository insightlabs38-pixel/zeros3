package main

// DF93: query-directed reachability membership (queryChunkRootMembership) checked against the store-wide
// walk it replaced, kept here verbatim as an independent oracle; buildObjectDiff and concurrent diff fetches.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df93MembershipOracle is the pre-DF93 computeChunkRootMembership, unchanged apart from its name.
func df93MembershipOracle(s *Store) (map[string]map[rootRef]bool, error) {
	membership := map[string]map[rootRef]bool{}
	add := func(root rootRef, sha string) {
		m, ok := membership[sha]
		if !ok {
			m = map[rootRef]bool{}
			membership[sha] = m
		}
		m[root] = true
	}

	curObjs, err := s.snapshotNamespace()
	if err != nil {
		return nil, err
	}
	histObjs, err := s.snapshotHistory()
	if err != nil {
		return nil, err
	}
	for _, o := range curObjs {
		root := rootRef{"current", o.bucket + "/" + o.key}
		man, err := s.readVerifiedManifest(o.entry.manifestUUID, o.entry.manifestSHA256)
		if err != nil {
			continue
		}
		for _, c := range man.Chunks {
			add(root, c.SHA256)
		}
	}
	for _, o := range histObjs {
		root := rootRef{"historical", fmt.Sprintf("%s/%s@%s", o.bucket, o.key, o.entry.versionID)}
		man, err := s.readVerifiedManifest(o.entry.manifestUUID, o.entry.manifestSHA256)
		if err != nil {
			continue
		}
		for _, c := range man.Chunks {
			add(root, c.SHA256)
		}
	}
	for _, up := range s.snapshotUploads() {
		for _, p := range up.parts {
			root := rootRef{"multipart", fmt.Sprintf("%s/part%d", up.uploadID, p.partNumber)}
			for _, c := range p.chunks {
				add(root, c.SHA256)
			}
		}
	}
	validSnaps, _ := s.scanSnapshots()
	for _, snap := range validSnaps {
		for _, se := range snap.Entries {
			root := rootRef{"snapshot", snap.SnapshotID + ":" + se.Key}
			sum, err := decodeHexSHA256(se.ManifestSHA256)
			if err != nil {
				continue
			}
			man, err := s.readVerifiedManifest(se.ManifestUUID, sum)
			if err != nil {
				continue
			}
			for _, c := range man.Chunks {
				add(root, c.SHA256)
			}
		}
	}
	return membership, nil
}

// df93OracleRows is the pre-DF93 handler's row computation over the oracle membership.
func df93OracleRows(t *testing.T, s *Store, bucket, key string) []chunkReachabilityInfo {
	t.Helper()
	_, man, err := s.HeadObject(bucket, key)
	mustOK(t, err)
	membership, err := df93MembershipOracle(s)
	mustOK(t, err)
	currentRoot := rootRef{"current", bucket + "/" + key}
	seen := map[string]bool{}
	rows := []chunkReachabilityInfo{}
	for _, c := range man.Chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true
		roots := membership[c.SHA256]
		elsewhere := false
		for root := range roots {
			if root != currentRoot {
				elsewhere = true
				break
			}
		}
		rows = append(rows, chunkReachabilityInfo{SHA256: c.SHA256, Length: c.Length, RootCount: len(roots), ReachableElsewhere: elsewhere})
	}
	return rows
}

// df93Populate writes shared, repeated, versioned, deleted, empty, snapshotted and multipart content.
func df93Populate(t *testing.T, s *Store) []string {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	shared := genRandomBytes(93001, 300_000)
	block := genRandomBytes(93002, 70_000)
	rep := slices.Concat(block, block, block, block, block) // repeated chunk runs inside one object
	mustPutObject(t, s, "b", "shared1", shared, "", nil)
	mustPutObject(t, s, "c", "shared2", shared, "", nil)
	mustPutObject(t, s, "b", "rep", rep, "", nil)
	mustPutObject(t, s, "b", "empty", nil, "", nil)
	mustPutObject(t, s, "b", "a b/c%d#e?f@x", genRandomBytes(93003, 5000), "", nil)
	for v := range 3 { // history: three overwrites, the last reusing the shared body
		body := genRandomBytes(int64(93010+v), 120_000)
		if v == 2 {
			body = shared
		}
		mustPutObject(t, s, "b", "ver", body, "", nil)
	}
	mustPutObject(t, s, "b", "gone", rep[:150_000], "", nil)
	df89Snap(t, s, "b", "")
	mustOK(t, s.DeleteObject("b", "gone"))
	mustPutObject(t, s, "b", "ver", genRandomBytes(93020, 90_000), "", nil)
	df89Snap(t, s, "b", "")
	df89Snap(t, s, "c", "")
	for i := range 3 {
		mustPutObject(t, s, "b", fmt.Sprintf("small/%d", i), genRandomBytes(int64(93030+i), 2000+i), "", nil)
	}
	id, err := s.CreateMultipartUpload("b", "mp", "", nil)
	mustOK(t, err)
	_, err = s.UploadPart("b", "mp", id, 1, shared[:200_000])
	mustOK(t, err)
	_, err = s.UploadPart("b", "mp", id, 2, rep)
	mustOK(t, err)
	return []string{"b/shared1", "c/shared2", "b/rep", "b/empty", "b/a b/c%d#e?f@x", "b/ver", "b/small/0", "b/small/2"}
}

func df93Server(t *testing.T, s *Store) func(bucket, key string) syncClientConfig {
	t.Helper()
	creds := Credentials{AccessKeyID: "AKIASYNCTESTACCESSKEY1", SecretAccessKey: "SyncTestSecretKeyForZeroS3M6Tests0123456"}
	ts := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	t.Cleanup(ts.Close)
	return func(bucket, key string) syncClientConfig {
		return syncClientConfig{Endpoint: ts.URL, Bucket: bucket, Key: key, Creds: creds, Region: "us-east-1", HTTPClient: ts.Client()}
	}
}

func df93CheckAll(t *testing.T, s *Store, cfg func(bucket, key string) syncClientConfig, keys []string) {
	t.Helper()
	for _, bk := range keys {
		bucket, key := bk[:1], bk[2:]
		got, err := fetchReachability(cfg(bucket, key))
		mustOK(t, err)
		want := df93OracleRows(t, s, bucket, key)
		if !slices.Equal(got.Chunks, want) {
			t.Fatalf("%s: rows differ from the oracle\n got %+v\nwant %+v", bk, got.Chunks, want)
		}
	}
}

// TestDF93ReachabilityMatchesOracle compares every response row (order, digest, length, root count,
// reachable-elsewhere) with the store-wide walk across manifest encodings and storage layouts, and after
// one historical manifest is damaged (its roots then contribute nothing, as before).
func TestDF93ReachabilityMatchesOracle(t *testing.T) {
	for _, enc := range []string{"", "zmf2", "off"} {
		t.Run("manifest="+enc, func(t *testing.T) {
			forEachLayout(t, func(t *testing.T) {
				t.Setenv("ZEROS3_MANIFEST_BINARY", enc)
				dir := t.TempDir()
				s, err := OpenStore(dir)
				mustOK(t, err)
				t.Cleanup(func() { s.Close() })
				keys := df93Populate(t, s)
				cfg := df93Server(t, s)
				df93CheckAll(t, s, cfg, keys)

				// Damage one manifest file a historical root of "ver" names, if it is a file in this layout.
				hist, err := s.snapshotHistory()
				mustOK(t, err)
				damaged := false
				for _, h := range hist {
					p := filepath.Join(dir, "manifests", h.entry.manifestUUID+".json")
					if h.key == "ver" && !damaged {
						if _, err := os.Stat(p); err == nil {
							mustOK(t, os.WriteFile(p, []byte("{damaged"), 0o644))
							damaged = true
						}
					}
				}
				t.Logf("damaged a historical manifest file: %v", damaged)
				df93CheckAll(t, s, cfg, keys)
			})
		})
	}
}

// TestDF93ReachabilityQueryDirect covers inputs the HTTP path cannot produce: no digests, digests no root
// names, non-canonical spellings (matched only by an identical spelling), repeats in one root, equal root
// names and an own root that does not name the digest.
func TestDF93ReachabilityQueryDirect(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	df93Populate(t, s)
	counts, elsewhere, err := s.queryChunkRootMembership(rootRef{"current", "b/rep"}, nil)
	mustOK(t, err)
	if len(counts) != 0 || len(elsewhere) != 0 {
		t.Fatalf("empty query: %v %v", counts, elsewhere)
	}
	membership, err := df93MembershipOracle(s)
	mustOK(t, err)
	var q []string
	for d := range membership {
		q = append(q, d)
	}
	slices.Sort(q)
	upper := []byte(q[0])
	for i := range upper {
		if upper[i] >= 'a' && upper[i] <= 'f' {
			upper[i] -= 'a' - 'A'
		}
	}
	q = append(q, string(upper), "zz", "0000000000000000000000000000000000000000000000000000000000000000")
	for _, own := range []rootRef{{"current", "b/rep"}, {"current", "b/ver"}, {"current", "b/nonexistent"}, {"snapshot", "x:y"}} {
		counts, elsewhere, err := s.queryChunkRootMembership(own, q)
		mustOK(t, err)
		for i, d := range q {
			roots := membership[d]
			want := false
			for r := range roots {
				if r != own {
					want = true
				}
			}
			if counts[i] != len(roots) || elsewhere[i] != want {
				t.Fatalf("own %v digest %s: got (%d,%v) want (%d,%v)", own, d, counts[i], elsewhere[i], len(roots), want)
			}
		}
	}
}

// TestDF93ReachabilityConcurrent runs queries while roots change (writes, deletes, snapshots, uploads) and
// while a slot is held and the client cancels; every response is well formed, a canceled wait releases
// nothing it did not take, and once quiet every key matches the oracle again.
func TestDF93ReachabilityConcurrent(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	keys := df93Populate(t, s)
	cfg := df93Server(t, s)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		r := rand.New(rand.NewSource(93))
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			k := fmt.Sprintf("churn/%d", r.Intn(8))
			switch i % 5 {
			case 0, 1:
				if _, err := s.PutObject("b", k, genRandomBytes(int64(i), 1000+r.Intn(200_000)), "", nil); err != nil {
					t.Error(err)
				}
			case 2:
				_ = s.DeleteObject("b", k)
			case 3:
				entries, err := s.captureSnapshotEntries("b", "churn/")
				if err == nil {
					_ = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
						CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "churn/", Entries: entries})
				}
			case 4:
				if _, err := s.PutObject("b", "ver", genRandomBytes(int64(i), 50_000), "", nil); err != nil {
					t.Error(err)
				}
			}
		}
	}()
	var qwg sync.WaitGroup
	for w := range 4 {
		qwg.Add(1)
		go func() {
			defer qwg.Done()
			for i := range 15 {
				bk := keys[(w+i)%len(keys)]
				got, err := fetchReachability(cfg(bk[:1], bk[2:]))
				if err != nil {
					t.Error(err)
					return
				}
				for _, c := range got.Chunks {
					if c.ReachableElsewhere && c.RootCount == 0 || c.RootCount < 0 {
						t.Errorf("%s: inconsistent row %+v", bk, c)
					}
				}
			}
		}()
	}
	// A request canceled while every slot is taken leaves without one.
	for range cap(reachQuerySlots) {
		reachQuerySlots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	c := cfg("b", "rep")
	_, _, err = c.signAndDo(ctx, http.MethodGet, zeros3ReachabilityPath+"?bucket=b&key=rep", nil, nil)
	cancel()
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Logf("canceled request returned %v", err)
	}
	for range cap(reachQuerySlots) {
		<-reachQuerySlots
	}
	qwg.Wait()
	close(stop)
	wg.Wait()
	if n := len(reachQuerySlots); n != 0 {
		t.Fatalf("%d reachability slots still held", n)
	}
	for i := range 8 {
		if _, _, err := s.HeadObject("b", fmt.Sprintf("churn/%d", i)); err == nil {
			keys = append(keys, fmt.Sprintf("b/churn/%d", i))
		}
	}
	df93CheckAll(t, s, cfg, keys)
}

// TestDF93SnapshotRootMemo: the second query reads the snapshots' stored bytes but decodes none; a damaged
// or same-ID replaced descriptor is decoded in full (and judged as the full scan judges it); with no budget
// every query decodes. Each answer is compared with the oracle, legacy and paged.
func TestDF93SnapshotRootMemo(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s, err := OpenStore(t.TempDir())
			mustOK(t, err)
			t.Cleanup(func() { s.Close() })
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			keys := df93Populate(t, s)
			cfg := df93Server(t, s)
			decodes := 0
			withTestHook(t, func(p string) {
				if p == hookSnapshotCatalogDecode {
					decodes++
				}
			})
			query := func(want int) {
				t.Helper()
				decodes = 0
				_, err := fetchReachability(cfg("b", "shared1"))
				mustOK(t, err)
				if want >= 0 && decodes != want {
					t.Fatalf("query decoded %d snapshots, want %d", decodes, want)
				}
				df93CheckAll(t, s, cfg, keys)
			}
			query(-1)
			query(0)
			sets, _ := s.scanSnapshotRoots()
			ids := []string{sets[0].id, sets[1].id}
			path := s.snapshotPath(ids[0])
			orig, err := os.ReadFile(path)
			mustOK(t, err)
			bad := slices.Clone(orig)
			bad[len(bad)/2] ^= 1
			mustOK(t, os.WriteFile(path, bad, 0o600))
			query(1)
			mustOK(t, os.WriteFile(path, orig, 0o600))
			query(0)    // the original bytes again: their memo still answers
			if !paged { // a valid descriptor with the same ID and fewer entries replaces the file
				d, err := s.readSnapshot(ids[0])
				mustOK(t, err)
				d.Entries = d.Entries[:1]
				frame, err := encodeSnapshotDescriptor(d)
				mustOK(t, err)
				mustOK(t, os.WriteFile(path, frame, 0o600))
				query(1)
				query(0)
			}
			old := snapshotMemoMaxRootBytes
			snapshotMemoMaxRootBytes = 0
			t.Cleanup(func() { snapshotMemoMaxRootBytes = old })
			mustOK(t, s.CreateBucket("z"))
			mustPutObject(t, s, "z", "k", genRandomBytes(93099, 10_000), "", nil)
			df89Snap(t, s, "z", "") // with no budget, a full decode drops the tables and none is attached again
			query(-1)
			query(len(sets) + 1)
			query(len(sets) + 1)
			mustOK(t, s.deleteSnapshot(ids[1]))
			query(-1)
		})
	}
}

// TestDF93StatsSnapshotRoots: the reachability scan stats runs, with snapshot roots from validated root
// tables, equals the full-decode scan (every result field), and serialized stats are identical across the
// first (decoding) and later (table) calls, after damage and restoration, legacy and paged, in both layouts.
func TestDF93StatsSnapshotRoots(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			forEachLayout(t, func(t *testing.T) {
				s, err := OpenStore(t.TempDir())
				mustOK(t, err)
				t.Cleanup(func() { s.Close() })
				if paged {
					mustOK(t, s.enableSnapshotPages())
				}
				df93Populate(t, s)
				scan := func(tables bool) reachabilityResult {
					t.Helper()
					rr, err := s.reachabilityScanOpts(reachOpts{dependencies: true, fullSnapshots: !tables})
					mustOK(t, err)
					return rr
				}
				same := func(label string) {
					t.Helper()
					a, b := scan(false), scan(true)
					// manTbl is filled from a map in iteration order: compare it as a set.
					ka, kb := slices.Clone(a.manTbl.keys), slices.Clone(b.manTbl.keys)
					cmp32 := func(x, y [32]byte) int { return slices.Compare(x[:], y[:]) }
					slices.SortFunc(ka, cmp32)
					slices.SortFunc(kb, cmp32)
					if !slices.Equal(ka, kb) {
						t.Fatalf("%s: live manifest sets differ", label)
					}
					a.manTbl, b.manTbl = nil, nil
					// authListed comes from a map too.
					la, lb := slices.Clone(a.authListed), slices.Clone(b.authListed)
					slices.SortFunc(la, cmp32)
					slices.SortFunc(lb, cmp32)
					if !slices.Equal(la, lb) {
						t.Fatalf("%s: record listings differ", label)
					}
					a.authListed, b.authListed = nil, nil
					t.Logf("%s: authority record files %d", label, b.AuthFiles)
					if b.AuthFiles > 0 || b.AuthFaults > 0 { // stats' authority accounting: the scan's listing or a fresh one
						rr := scan(true)
						got, err := s.authorityStorage(rr)
						mustOK(t, err)
						rr = scan(true)
						rr.authListed = nil
						want, err := s.authorityStorage(rr)
						mustOK(t, err)
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("%s: authority storage differs:\n got %+v\nwant %+v", label, got, want)
						}
					}
					if !reflect.DeepEqual(a, b) {
						va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
						for i := range va.NumField() {
							if fa, fb := fmt.Sprintf("%+v", va.Field(i)), fmt.Sprintf("%+v", vb.Field(i)); fa != fb {
								t.Errorf("field %s differs", va.Type().Field(i).Name)
							}
						}
						t.Fatalf("%s: scan with root tables differs from the full scan\nfull %+v\ntables %+v", label, a, b)
					}
				}
				stats := func() string {
					t.Helper()
					var out []byte
					for _, sel := range []statsScope{{}, {bucket: "b"}, {bucket: "b", prefix: "small/"}, {bucket: "b", key: "ver"}, {bucket: "c"}} {
						res, err := s.computeStats(sel)
						mustOK(t, err)
						j, _ := json.Marshal(res)
						out = append(out, j...)
					}
					return string(out)
				}
				first := stats()
				same("tables")
				if again := stats(); again != first {
					t.Fatalf("stats changed between calls:\n%s\n%s", first, again)
				}
				sets, _ := s.scanSnapshotRoots()
				path := s.snapshotPath(sets[0].id)
				orig, err := os.ReadFile(path)
				mustOK(t, err)
				bad := slices.Clone(orig)
				bad[len(bad)/2] ^= 1
				mustOK(t, os.WriteFile(path, bad, 0o600))
				same("damaged")
				if rr := scan(true); rr.OK() {
					t.Fatal("a damaged snapshot must be an issue")
				}
				mustOK(t, os.WriteFile(path, orig, 0o600))
				same("restored")
				if again := stats(); again != first {
					t.Fatalf("stats changed after restoration:\n%s\n%s", first, again)
				}
			})
		})
	}
}

// TestDF93DiffFetchesConcurrently: the server holds the first descriptor request until the second
// arrives, which only a concurrent diff satisfies within the deadline; when both objects are missing the
// error names object A; when only B is missing, B.
func TestDF93DiffFetchesConcurrently(t *testing.T) {
	_, srv, creds, region := newSyncTestServer(t)
	mustOK(t, srv.store.CreateBucket("b"))
	mustPutObject(t, srv.store, "b", "x", genRandomBytes(93101, 300_000), "", nil)
	mustPutObject(t, srv.store, "b", "y", genRandomBytes(93102, 300_000), "", nil)
	var mu sync.Mutex
	arrived := 0
	both := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		arrived++
		if arrived == 2 {
			close(both)
		}
		mu.Unlock()
		select {
		case <-both:
		case <-time.After(5 * time.Second):
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	cfg := func(key string) syncClientConfig {
		return syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: key, Creds: creds, Region: region, HTTPClient: ts.Client()}
	}
	start := time.Now()
	d, err := diffObjects(cfg("x"), cfg("y"))
	mustOK(t, err)
	if el := time.Since(start); el > 4*time.Second {
		t.Fatalf("the two descriptor reads were not concurrent (%v)", el)
	}
	if d.ContentEqual || d.UniqueChunksA == 0 {
		t.Fatalf("unexpected diff %+v", d)
	}
	plain := httptest.NewServer(srv)
	defer plain.Close()
	pcfg := func(key string) syncClientConfig {
		return syncClientConfig{Endpoint: plain.URL, Bucket: "b", Key: key, Creds: creds, Region: region, HTTPClient: plain.Client()}
	}
	for range 20 {
		_, err := diffObjects(pcfg("nope-a"), pcfg("nope-b"))
		if err == nil || !strings.Contains(err.Error(), "object A (s3://b/nope-a)") {
			t.Fatalf("both missing: %v", err)
		}
		_, err = diffObjects(pcfg("x"), pcfg("nope-b"))
		if err == nil || !strings.Contains(err.Error(), "object B (s3://b/nope-b)") {
			t.Fatalf("B missing: %v", err)
		}
	}
}

// df93BuildObjectDiffOracle is the pre-DF93 buildObjectDiff, unchanged apart from its name.
func df93BuildObjectDiffOracle(a, b syncObjectDescriptor) objectDiffResult {
	uniqueA := make(map[string]int64, len(a.Chunks))
	for _, c := range a.Chunks {
		uniqueA[c.SHA256] = c.Length
	}
	uniqueB := make(map[string]int64, len(b.Chunks))
	for _, c := range b.Chunks {
		uniqueB[c.SHA256] = c.Length
	}

	shared := 0
	for sha := range uniqueA {
		if _, ok := uniqueB[sha]; ok {
			shared++
		}
	}

	var aReuse, bReuse int64
	for _, c := range a.Chunks {
		if _, ok := uniqueB[c.SHA256]; ok {
			aReuse += c.Length
		}
	}
	for _, c := range b.Chunks {
		if _, ok := uniqueA[c.SHA256]; ok {
			bReuse += c.Length
		}
	}

	result := objectDiffResult{
		A: a, B: b,
		SharedUniqueChunks:    shared,
		UniqueChunksA:         len(uniqueA),
		UniqueChunksB:         len(uniqueB),
		APayloadReusableFromB: aReuse,
		AOnlyPayload:          a.Size - aReuse,
		BPayloadReusableFromA: bReuse,
		BOnlyPayload:          b.Size - bReuse,
	}
	// Content equality is the object SHA-256 and size when both sides
	// carry them, or else the same ordered chunk digests; never the ETag,
	// which differs between multipart and single-part writes of the same
	// bytes (FB-02 M-A5, F5-REPL-02).
	sameChunks := len(a.Chunks) == len(b.Chunks) && a.Size == b.Size
	for i := 0; sameChunks && i < len(a.Chunks); i++ {
		sameChunks = a.Chunks[i] == b.Chunks[i]
	}
	idA, idB := descriptorIdentity(a), descriptorIdentity(b)
	if idA.known && idB.known {
		result.ContentEqual = idA.sha == idB.sha && idA.size == idB.size
	} else {
		result.ContentEqual = sameChunks
	}
	result.ExactMatch = result.ContentEqual
	result.MetadataEqual = a.ContentType == b.ContentType && stringMapsEqual(a.Metadata, b.Metadata)

	n := len(a.Chunks)
	if len(b.Chunks) < n {
		n = len(b.Chunks)
	}
	var off int64
	diverged := false
	for i := 0; i < n; i++ {
		if a.Chunks[i].SHA256 != b.Chunks[i].SHA256 {
			diverged = true
			break
		}
		off += a.Chunks[i].Length
	}
	if !diverged && len(a.Chunks) != len(b.Chunks) {
		diverged = true
	}
	result.HasDivergence = diverged
	result.FirstDivergingOffset = off
	return result
}

// TestDF93BuildObjectDiffMatchesOracle compares every field with the two-map version over random
// descriptors: repeated digests (with equal and differing claimed lengths), permutations, prefixes,
// unequal sizes, empty lists, known and unknown identities, non-canonical digest text and metadata.
func TestDF93BuildObjectDiffMatchesOracle(t *testing.T) {
	r := rand.New(rand.NewSource(9393))
	pool := make([]string, 40)
	for i := range pool {
		pool[i] = fmt.Sprintf("%064x", r.Uint64())
	}
	pool[39] = "ABC" // non-canonical text is compared as text
	gen := func() syncObjectDescriptor {
		var d syncObjectDescriptor
		n := r.Intn(30)
		if r.Intn(8) == 0 {
			n = 0
		}
		for range n {
			d.Chunks = append(d.Chunks, syncChunkDescriptor{SHA256: pool[r.Intn(len(pool))], Length: int64(1 + r.Intn(4))})
		}
		for _, c := range d.Chunks {
			d.Size += c.Length
		}
		if r.Intn(4) == 0 {
			d.Size += int64(r.Intn(5)) // a size the chunks do not sum to
		}
		if r.Intn(2) == 0 {
			d.ObjectSHA256 = pool[r.Intn(3)]
		}
		if r.Intn(3) == 0 {
			d.Metadata = map[string]string{"k": pool[r.Intn(2)]}
		}
		d.ContentType = []string{"", "a/b"}[r.Intn(2)]
		d.ETag = pool[r.Intn(2)]
		return d
	}
	for i := range 20000 {
		a := gen()
		var b syncObjectDescriptor
		switch i % 4 {
		case 0:
			b = gen()
		case 1: // a permutation of a
			b = a
			b.Chunks = slices.Clone(a.Chunks)
			r.Shuffle(len(b.Chunks), func(x, y int) { b.Chunks[x], b.Chunks[y] = b.Chunks[y], b.Chunks[x] })
		case 2: // a prefix of a
			b = a
			b.Chunks = a.Chunks[:r.Intn(len(a.Chunks)+1)]
		case 3: // a with one occurrence's length changed
			b = a
			b.Chunks = slices.Clone(a.Chunks)
			if len(b.Chunks) > 0 {
				b.Chunks[r.Intn(len(b.Chunks))].Length += 1
			}
		}
		got, want := buildObjectDiff(a, b), df93BuildObjectDiffOracle(a, b)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("case %d differs:\n got %+v\nwant %+v", i, got, want)
		}
	}
}
