package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// df86Peer wraps a sync test server: it counts requests by path, can hide
// native batches (an older peer), and can intercept requests.
type df86Peer struct {
	srv       *Server
	ts        *httptest.Server
	creds     Credentials
	region    string
	mu        sync.Mutex
	paths     map[string]int
	uploaded  int64
	old       bool
	intercept func(w http.ResponseWriter, r *http.Request) bool
}

func newDF86Peer(t *testing.T, bucket string) *df86Peer {
	t.Helper()
	_, srv, creds, region := newSyncTestServer(t)
	p := &df86Peer{srv: srv, creds: creds, region: region, paths: map[string]int{}}
	p.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, zeros3SyncChunksPrefix) {
			path = zeros3SyncChunksPrefix
		}
		p.mu.Lock()
		p.paths[r.Method+" "+path]++
		if path == zeros3BulkUploadPath {
			p.uploaded += r.ContentLength
		}
		intercept, old := p.intercept, p.old
		p.mu.Unlock()
		if intercept != nil && intercept(w, r) {
			return
		}
		if old && strings.HasPrefix(r.URL.Path, nativeBatchPrefix) {
			t.Error("native batch reached a peer that did not advertise it")
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if old && r.URL.Path == zeros3SyncInfoPath {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, r)
			var info syncDiscoveryResponse
			mustOK(t, json.Unmarshal(rec.Body.Bytes(), &info))
			info.NativeBatchVersion, info.MaxBatchObjects, info.NativeStream = 0, 0, false
			writeSyncJSON(w, http.StatusOK, info)
			return
		}
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(p.ts.Close)
	createSyncTestBucket(t, p.ts, creds, region, bucket)
	return p
}

func (p *df86Peer) count(key string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paths[key]
}

func (p *df86Peer) cfg() syncClientConfig { return baseDirSyncCfg(p.ts, p.creds, p.region) }

// df86Tree is a tree with cross-file duplicates: whole duplicated files, a
// chunk shared inside larger files, and an empty file.
func df86Tree(n int) map[string][]byte {
	files := map[string][]byte{}
	shared := genRandomBytes(86000, 70_000)
	for i := 0; i < n; i++ {
		switch i % 5 {
		case 0:
			files[fmt.Sprintf("d%02d/f%04d.bin", i%7, i)] = genRandomBytes(int64(86001+i), 3000+i*13)
		case 1:
			files[fmt.Sprintf("d%02d/dup%04d.bin", i%7, i)] = genRandomBytes(86001, 3000) // same bytes as f0000
		case 2:
			files[fmt.Sprintf("big%04d.bin", i)] = append(append(genRandomBytes(int64(87000+i), 40_000), shared...), genRandomBytes(int64(88000+i), 300_000)...)
		case 3:
			files[fmt.Sprintf("e%04d", i)] = nil
		default:
			files[fmt.Sprintf("d%02d/s%04d.txt", i%7, i)] = []byte(strings.Repeat(fmt.Sprintf("line %d\n", i%3), 50))
		}
	}
	return files
}

func df86CheckTree(t *testing.T, p *df86Peer, bucket string, files map[string][]byte) {
	t.Helper()
	for rel, want := range files {
		if got := getSyncObjectBytes(t, p.ts, p.creds, p.region, bucket, rel); !bytes.Equal(got, want) {
			t.Fatalf("%s: content mismatch", rel)
		}
	}
}

// Windows report exactly what sequential per-file syncs report, with far
// fewer requests; an older peer takes the per-file path unchanged.
func TestDF86DirSyncWindowsMatchPerFile(t *testing.T) {
	files := df86Tree(60)
	root := t.TempDir()
	writeDirSyncTree(t, root, files)

	old := newDF86Peer(t, "b")
	old.old = true
	want, err := syncDirectory(root, "b", "", old.cfg())
	mustOK(t, err)
	if !want.OK() || want.Synced != len(files) {
		t.Fatalf("per-file sync: %+v", want)
	}
	if old.count(http.MethodPost+" "+zeros3SyncCommitPath) != len(files) {
		t.Fatalf("older peer was not synced per file: %v", old.paths)
	}

	p := newDF86Peer(t, "b")
	got, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if got.Stats != want.Stats || got.Synced != want.Synced || got.Failed != 0 {
		t.Fatalf("windowed stats differ from per-file:\n got  %+v\n want %+v", got.Stats, want.Stats)
	}
	if p.count(http.MethodGet+" "+zeros3SyncInfoPath) != 1 || p.count(http.MethodPost+" "+nativeBatchCommit) != 1 ||
		p.count(http.MethodHead+" /b/"+mapsFirstKey(files)) != 0 || p.count(http.MethodPost+" "+zeros3SyncCommitPath) != 0 {
		t.Fatalf("unexpected request pattern: %v", p.paths)
	}
	if p.uploaded > old.uploaded {
		t.Fatalf("windows uploaded %d bytes, per file %d", p.uploaded, old.uploaded)
	}
	df86CheckTree(t, p, "b", files)

	// A rerun publishes a new version of every file and uploads nothing.
	again, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if !again.OK() || again.Stats.UploadedBytes != 0 || again.Stats.ChunksReused != again.Stats.TotalChunks {
		t.Fatalf("identical rerun: %+v", again.Stats)
	}
	for rel := range files {
		history, cur, err := p.srv.store.ListVersions("b", rel)
		mustOK(t, err)
		if cur == nil || len(history) != 1 {
			t.Fatalf("%s: rerun left %d prior versions, want 1", rel, len(history))
		}
	}
}

func mapsFirstKey(m map[string][]byte) string {
	for k := range m {
		return k
	}
	return ""
}

// A file changed after its scan fails alone: a chunk it shares with another
// file is read from that file instead, so the other file still commits.
func TestDF86DirSyncMutationFailsOnlyThatFile(t *testing.T) {
	shared := genRandomBytes(86100, 50_000)
	files := map[string][]byte{
		"a-changes.bin": append(bytes.Clone(shared), genRandomBytes(86101, 2000)...),
		"b-keeps.bin":   append(bytes.Clone(shared), genRandomBytes(86102, 2000)...),
		"c-other.bin":   genRandomBytes(86103, 9000),
	}
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	p := newDF86Peer(t, "b")
	var once sync.Once
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == zeros3BulkNegotiatePath {
			once.Do(func() { // after the scan, before the upload re-reads the file
				changed := bytes.Clone(files["a-changes.bin"])
				changed[10] ^= 0xff
				mustOK(t, os.WriteFile(filepath.Join(root, "a-changes.bin"), changed, 0o644))
			})
		}
		return false
	}
	result, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if result.Synced != 2 || result.Failed != 1 || filepath.Base(result.Failures[0].LocalPath) != "a-changes.bin" ||
		!errors.Is(result.Failures[0].Err, errSyncLocalMutation) {
		t.Fatalf("unexpected result: %+v", result)
	}
	if getSyncObjectStatus(t, p.ts, p.creds, p.region, "b", "a-changes.bin") != http.StatusNotFound {
		t.Fatal("the mutated file became visible")
	}
	delete(files, "a-changes.bin")
	df86CheckTree(t, p, "b", files)
}

// A shared request that fails sends the window's files through syncFile one
// at a time; nothing is reported as synced that was not committed.
func TestDF86DirSyncSharedFailureFallsBackPerFile(t *testing.T) {
	for _, target := range []string{nativeBatchDescribe, zeros3BulkNegotiatePath, zeros3BulkUploadPath, nativeBatchCommit} {
		t.Run(strings.TrimPrefix(target, "/_zeros3/"), func(t *testing.T) {
			files := df86Tree(12)
			root := t.TempDir()
			writeDirSyncTree(t, root, files)
			p := newDF86Peer(t, "b")
			// The first request to target fails, and so does every replay of it
			// (DF124: a replay-safe request is retried, so one 500 alone is absorbed).
			var failed []byte
			hit := false
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path != target {
					return false
				}
				body := df86ReplayableBody(r)
				if failed == nil {
					failed, hit = body, true
				}
				fail := bytes.Equal(body, failed)
				if fail {
					writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
				}
				return fail
			}
			result, err := syncDirectory(root, "b", "", p.cfg())
			mustOK(t, err)
			if !hit || !result.OK() || result.Synced != len(files) {
				t.Fatalf("fallback: hit=%v %+v", hit, result)
			}
			if p.count(http.MethodPost+" "+zeros3SyncCommitPath) == 0 {
				t.Fatalf("no per-file commit after a failed %s: %v", target, p.paths)
			}
			df86CheckTree(t, p, "b", files)
		})
	}
	// A persistent failure fails every file, never a success.
	files := df86Tree(6)
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	p := newDF86Peer(t, "b")
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if strings.Contains(r.URL.Path, "commit") {
			writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
			return true
		}
		return false
	}
	result, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if result.OK() || result.Synced != 0 || result.Failed != len(files) {
		t.Fatalf("persistent commit failure: %+v", result)
	}
}

// Consecutive windows: a chunk missing in two windows is sent once even
// when the second window negotiates before the first finishes its upload,
// and a solo file still takes syncFile.
func TestDF86DirSyncWindowsShareDeliveredChunks(t *testing.T) {
	files := map[string][]byte{}
	same := genRandomBytes(86200, 30_000)
	for i := 0; i < maxNativeBatchObjects+40; i++ {
		files[fmt.Sprintf("f%05d", i)] = []byte(fmt.Sprintf("small %d", i))
	}
	files["f00000"] = same
	files[fmt.Sprintf("f%05d", maxNativeBatchObjects+20)] = same
	files["zz-solo.bin"] = genRandomBytes(86201, 200_000)
	defer func(v int64) { dirSyncSoloBytes = v }(dirSyncSoloBytes)
	dirSyncSoloBytes = 100_000
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	p := newDF86Peer(t, "b")
	second := make(chan struct{})
	var negotiations, uploads sync.Mutex
	n := 0
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		switch r.URL.Path {
		case zeros3BulkNegotiatePath:
			negotiations.Lock()
			n++
			if n == 2 {
				close(second)
			}
			negotiations.Unlock()
		case zeros3BulkUploadPath:
			uploads.Lock()
			defer uploads.Unlock()
			select { // hold the first window's upload until the second window negotiated
			case <-second:
			case <-time.After(5 * time.Second):
			}
		}
		return false
	}
	result, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if !result.OK() || result.Synced != len(files) {
		t.Fatalf("result: %+v", result)
	}
	var unique int64
	seen := map[string]bool{}
	for _, data := range files {
		chunks, _, err := scanLocalFileForSync(writeSyncTempFile(t, t.TempDir(), "x", data))
		mustOK(t, err)
		for _, c := range chunks {
			if !seen[c.SHA256] {
				seen[c.SHA256] = true
				unique += c.Length
			}
		}
	}
	if result.Stats.UploadedBytes != unique {
		t.Fatalf("uploaded %d, unique %d", result.Stats.UploadedBytes, unique)
	}
	if p.count(http.MethodPost+" "+nativeBatchCommit) != 2 || p.count(http.MethodPost+" "+zeros3SyncCommitPath) != 1 {
		t.Fatalf("windows or solo path not taken: %v", p.paths)
	}
	df86CheckTree(t, p, "b", files)
}

// df86ReplPeers is a source and destination that advertise native batches
// of width objects, counting destination requests and allowing intercepts.
type df86ReplPeers struct {
	src, dst  *Server
	cfg       namespaceReplicateConfig
	mu        sync.Mutex
	paths     map[string]int
	intercept func(w http.ResponseWriter, r *http.Request) bool
}

func newDF86ReplPeers(t *testing.T, width int) *df86ReplPeers {
	t.Helper()
	_, source, srcCreds, region := newSyncTestServer(t)
	_, destination, dstCreds, dstRegion := newSyncTestServer(t)
	mustOK(t, source.store.CreateBucket("source"))
	mustOK(t, destination.store.CreateBucket("destination"))
	p := &df86ReplPeers{src: source, dst: destination, paths: map[string]int{}}
	wrap := func(name string, srv *Server) *httptest.Server {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p.mu.Lock()
			p.paths[name+" "+r.URL.Path]++
			intercept := p.intercept
			p.mu.Unlock()
			if intercept != nil && intercept(w, r) {
				return
			}
			if r.URL.Path == zeros3SyncInfoPath {
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, r)
				var info syncDiscoveryResponse
				mustOK(t, json.Unmarshal(rec.Body.Bytes(), &info))
				info.MaxBatchObjects = width
				writeSyncJSON(w, http.StatusOK, info)
				return
			}
			srv.ServeHTTP(w, r)
		}))
		t.Cleanup(ts.Close)
		return ts
	}
	p.cfg = namespaceReplicateConfig{Source: mustPeerConfig(wrap("source", source), srcCreds, region),
		Dest:         mustPeerConfig(wrap("destination", destination), dstCreds, dstRegion),
		SourcePrefix: "objects", DestPrefix: "replica", NativeBatch: true, Workers: 4}
	p.cfg.Source.Bucket, p.cfg.Dest.Bucket = "source", "destination"
	return p
}

func (p *df86ReplPeers) count(path string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paths[path]
}

// df86ReplObjects puts n objects; objects 2, 6 and 10 (three windows of
// four) share one payload.
func df86ReplObjects(t *testing.T, s *Server, n int) map[string][]byte {
	bodies := map[string][]byte{}
	for i := 0; i < n; i++ {
		data := bytes.Repeat([]byte(fmt.Sprintf("payload %d\n", i)), 64)
		if i%4 == 2 && i <= 10 {
			data = genRandomBytes(86300, 20_000)
		}
		key := fmt.Sprintf("objects/%03d", i)
		bodies[key] = data
		_, err := s.store.PutObject("source", key, data, "text/plain", map[string]string{"n": fmt.Sprint(i)})
		mustOK(t, err)
	}
	return bodies
}

func df86CheckReplica(t *testing.T, s *Server, bodies map[string][]byte) {
	t.Helper()
	for key, want := range bodies {
		_, got, err := s.store.GetObject("destination", "replica/"+strings.TrimPrefix(key, "objects/"))
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: replica differs", key)
		}
	}
}

// Overlapped windows report exactly what strictly sequential windows report
// and send a payload shared across windows once, even when the next window
// negotiated before the previous one delivered it.
func TestDF86ReplicationWindowsOverlap(t *testing.T) {
	sequential := newDF86ReplPeers(t, 4)
	bodies := df86ReplObjects(t, sequential.src, 18)
	objects, _, err := namespaceReplicationObjects(sequential.cfg)
	mustOK(t, err)
	session := newSyncSession()
	src, err := session.discover(sequential.cfg.Source)
	mustOK(t, err)
	dst, err := session.discover(sequential.cfg.Dest)
	mustOK(t, err)
	want := nsReplicateResult{Discovered: len(objects)}
	replicateNativeWindows(sequential.cfg, src, dst, 4, 4, objects, &want, session)
	if !want.OK() || want.Replicated != len(bodies) {
		t.Fatalf("sequential windows: %+v", want)
	}

	p := newDF86ReplPeers(t, 4)
	df86ReplObjects(t, p.src, 18)
	second := make(chan struct{})
	var once sync.Once
	var streams sync.Mutex
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		switch r.URL.Path {
		case nativeBatchNegotiate:
			if p.count("destination "+nativeBatchNegotiate) == 2 {
				once.Do(func() { close(second) })
			}
		case nativeBatchStream:
			streams.Lock()
			defer streams.Unlock()
			select { // hold the first window's payload until the second window negotiated
			case <-second:
			case <-time.After(5 * time.Second):
			}
		}
		return false
	}
	got, err := replicateNamespace(p.cfg)
	mustOK(t, err)
	if got.Stats != want.Stats || got.Replicated != want.Replicated || !got.OK() {
		t.Fatalf("overlapped windows differ from sequential:\n got  %+v\n want %+v", got.Stats, want.Stats)
	}
	if got.Stats.UploadedBytes != want.Stats.UploadedBytes || p.count("destination "+nativeBatchCommit) != 5 {
		t.Fatalf("unexpected windows: %v", p.paths)
	}
	df86CheckReplica(t, p.dst, bodies)
}

// A failed window replicates its objects one at a time; the windows before
// and after it stay native, and nothing is reported as replicated that was
// not committed.
func TestDF86ReplicationWindowFailureFallsBack(t *testing.T) {
	for _, target := range []string{nativeBatchDescribe, nativeBatchNegotiate, nativeBatchStream, nativeBatchCommit} {
		t.Run(strings.TrimPrefix(target, nativeBatchPrefix), func(t *testing.T) {
			p := newDF86ReplPeers(t, 4)
			bodies := df86ReplObjects(t, p.src, 12)
			// The second request to target fails, and so does every replay of it
			// (DF124: a replay-safe request is retried, so one 500 alone is absorbed).
			var n int
			var failed []byte
			var mu sync.Mutex
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path != target || r.Host != strings.TrimPrefix(p.cfg.Dest.Endpoint, "http://") {
					return false
				}
				body := df86ReplayableBody(r)
				mu.Lock()
				n++
				if n == 2 {
					failed = body
				}
				fail := failed != nil && bytes.Equal(body, failed)
				mu.Unlock()
				if fail {
					writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
				}
				return fail
			}
			result, err := replicateNamespace(p.cfg)
			mustOK(t, err)
			if !result.OK() || result.Replicated != len(bodies) || p.count("destination "+zeros3SyncCommitPath) != 4 {
				t.Fatalf("fallback: %+v %v", result, p.paths)
			}
			df86CheckReplica(t, p.dst, bodies)
		})
	}
	p := newDF86ReplPeers(t, 4)
	bodies := df86ReplObjects(t, p.src, 12)
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, "commit") && r.Host == strings.TrimPrefix(p.cfg.Dest.Endpoint, "http://") {
			writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
			return true
		}
		return false
	}
	result, err := replicateNamespace(p.cfg)
	mustOK(t, err)
	if result.OK() || result.Replicated != 0 || result.Failed != len(bodies) {
		t.Fatalf("persistent commit failure: %+v", result)
	}
}

// Windows report a file changed after its upload, and a destination that
// changed since it was described, with syncFile's own errors.
func TestDF86DirSyncFailuresMatchPerFile(t *testing.T) {
	run := func(old bool) dirSyncResult {
		files := map[string][]byte{"grows.txt": []byte("before"), "taken.txt": []byte("mine"), "fine.txt": []byte("ok")}
		root := t.TempDir()
		writeDirSyncTree(t, root, files)
		p := newDF86Peer(t, "b")
		p.old = old
		syncTestHookBeforeMutationCheck = func(cfg syncClientConfig) {
			switch filepath.Base(cfg.LocalPath) {
			case "grows.txt":
				mustOK(t, os.WriteFile(cfg.LocalPath, []byte("before and after"), 0o644))
			case "taken.txt": // another writer publishes the key first
				_, err := p.srv.store.PutObject("b", "taken.txt", []byte("theirs"), "text/plain", nil)
				mustOK(t, err)
			}
		}
		defer func() { syncTestHookBeforeMutationCheck = nil }()
		result, err := syncDirectory(root, "b", "", p.cfg())
		mustOK(t, err)
		return result
	}
	want, got := run(true), run(false)
	if len(want.Failures) != 2 || len(got.Failures) != 2 || got.Synced != 1 {
		t.Fatalf("failures: per file %+v, windows %+v", want.Failures, got.Failures)
	}
	for i := range want.Failures {
		w, g := want.Failures[i], got.Failures[i]
		if filepath.Base(w.LocalPath) != filepath.Base(g.LocalPath) || w.Err.Error() != g.Err.Error() {
			t.Fatalf("failure %d: per file %s: %v, windows %s: %v", i, w.LocalPath, w.Err, g.LocalPath, g.Err)
		}
	}
	if !errors.Is(got.Failures[0].Err, errSyncLocalMutation) || !errors.Is(got.Failures[1].Err, errSyncRemoteConflict) {
		t.Fatalf("windows: %v / %v", got.Failures[0].Err, got.Failures[1].Err)
	}
}

// df86ReplayableBody reads r's body and puts it back, so an intercept can
// recognize a replay of the same request.
func df86ReplayableBody(r *http.Request) []byte {
	b, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(b))
	return b
}
