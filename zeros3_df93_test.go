package main

// DF93: query-directed reachability membership (queryChunkRootMembership) checked against the store-wide
// walk it replaced, kept here verbatim as an independent oracle; buildObjectDiff and concurrent diff fetches.

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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
			ids, _ := s.scanSnapshotRoots()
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
			query(len(ids) + 1)
			query(len(ids) + 1)
			mustOK(t, s.deleteSnapshot(ids[1]))
			query(-1)
		})
	}
}
