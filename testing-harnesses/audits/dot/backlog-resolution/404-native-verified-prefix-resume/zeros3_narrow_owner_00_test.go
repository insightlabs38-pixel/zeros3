package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"bytes"
	"context"
	"path/filepath"
	"fmt"
	"encoding/hex"
	"crypto/hmac"
	"net/http"
	"net/http/httptest"
	"io"
	"encoding/json"
	"os"
	"math/rand"
	"crypto/sha256"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func (s *Store) PutObject(bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	return s.PutObjectChecked(bucket, key, body, contentType, metadata, putCondition{})
}

func (s *Store) PutObjectChecked(bucket, key string, body []byte, contentType string, metadata map[string]string, cond putCondition) (*objectEntry, error) {
	defer s.beginOp()()
	if err := s.HeadBucket(bucket); err != nil {
		return nil, err
	}
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, cond)
}

func (s *Store) readManifestRange(man manifestV1, rng byteRange) ([]byte, error) {
	var out []byte
	rd := s.openObjectReader(man, rng)
	defer rd.close()
	for {
		data, err := rd.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, data...)
	}
}

func (s *Store) GetObject(bucket, key string) (*objectEntry, []byte, error) {
	defer s.beginRead()()
	entry, man, err := s.HeadObject(bucket, key)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.readManifestRange(man, byteRange{start: 0, end: entry.size - 1})
	if err != nil {
		return nil, nil, err
	}
	return entry, data, nil
}

func genRandomBytes(seed int64, n int) []byte {
	r := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	_, _ = r.Read(b)
	return b
}

func testHexSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func testHMAC(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func testCanonicalEncode(raw []byte) string {
	var sb strings.Builder
	for _, b := range raw {
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') ||
			b == '-' || b == '_' || b == '.' || b == '~' {
			sb.WriteByte(b)
		} else {
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String()
}

func testPercentDecode(s string) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err == nil {
				out = append(out, byte(v))
				i += 2
				continue
			}
		}
		out = append(out, s[i])
	}
	return out
}

func testCanonicalURI(rawPath string) string {
	if rawPath == "" {
		rawPath = "/"
	}
	segs := strings.Split(rawPath, "/")
	for i, seg := range segs {
		segs[i] = testCanonicalEncode(testPercentDecode(seg))
	}
	return strings.Join(segs, "/")
}

func testCanonicalQuery(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}
	var pairs [][2]string
	for _, p := range strings.Split(rawQuery, "&") {
		if p == "" {
			continue
		}
		k, v := p, ""
		if idx := strings.IndexByte(p, '='); idx >= 0 {
			k, v = p[:idx], p[idx+1:]
		}
		pairs = append(pairs, [2]string{testCanonicalEncode(testPercentDecode(k)), testCanonicalEncode(testPercentDecode(v))})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p[0] + "=" + p[1]
	}
	return strings.Join(parts, "&")
}

type testSigner struct {
	accessKey, secretKey, region string
}

type signOpts struct {
	extraSignedHeaders          []string
	omitContentSha256FromSigned bool
	badPayloadHash              string
	payloadHash                 string // overrides the signed x-amz-content-sha256, e.g. UNSIGNED-PAYLOAD
}

func signTestRequest(t *testing.T, req *http.Request, signer testSigner, rawPath, rawQuery string, body []byte, when time.Time, opts *signOpts) {
	t.Helper()
	if opts == nil {
		opts = &signOpts{}
	}
	amzDate := when.UTC().Format("20060102T150405Z")
	dateStamp := when.UTC().Format("20060102")
	payloadHash := testHexSHA256(body)

	req.Header.Set("X-Amz-Date", amzDate)
	if opts.payloadHash != "" {
		req.Header.Set("X-Amz-Content-Sha256", opts.payloadHash)
	} else if opts.badPayloadHash != "" {
		req.Header.Set("X-Amz-Content-Sha256", opts.badPayloadHash)
	} else {
		req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	}

	names := map[string]bool{"host": true, "x-amz-date": true}
	if !opts.omitContentSha256FromSigned {
		names["x-amz-content-sha256"] = true
	}
	for _, n := range opts.extraSignedHeaders {
		names[strings.ToLower(n)] = true
	}
	var sortedNames []string
	for n := range names {
		sortedNames = append(sortedNames, n)
	}
	sort.Strings(sortedNames)

	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	var chb strings.Builder
	for _, n := range sortedNames {
		var v string
		if n == "host" {
			v = host
		} else {
			v = req.Header.Get(n)
		}
		chb.WriteString(n + ":" + strings.TrimSpace(v) + "\n")
	}
	signedHeaders := strings.Join(sortedNames, ";")

	canonicalRequest := strings.Join([]string{
		req.Method,
		testCanonicalURI(rawPath),
		testCanonicalQuery(rawQuery),
		chb.String(),
		signedHeaders,
		req.Header.Get("X-Amz-Content-Sha256"),
	}, "\n")

	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, signer.region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256", amzDate, scope, testHexSHA256([]byte(canonicalRequest)),
	}, "\n")

	kDate := testHMAC([]byte("AWS4"+signer.secretKey), dateStamp)
	kRegion := testHMAC(kDate, signer.region)
	kService := testHMAC(kRegion, "s3")
	kSigning := testHMAC(kService, "aws4_request")
	sig := hex.EncodeToString(testHMAC(kSigning, stringToSign))

	req.Header.Set("Authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		signer.accessKey, scope, signedHeaders, sig))
}

func mustSignedRequest(t *testing.T, signer testSigner, method, rawURL string, body []byte) *http.Request {
	t.Helper()
	return mustSignedRequestWithOpts(t, signer, method, rawURL, body, nil)
}

func mustSignedRequestWithOpts(t *testing.T, signer testSigner, method, rawURL string, body []byte, opts *signOpts) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, rawURL, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	signTestRequest(t, req, signer, req.URL.Path, req.URL.RawQuery, body, time.Now(), opts)
	return req
}

func doSignedRequest(t *testing.T, client *http.Client, baseURL string, signer testSigner, method, path string, body []byte, headers map[string]string) *http.Response {
	t.Helper()
	req := mustSignedRequest(t, signer, method, baseURL+path, body)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func doCreateBucket(t *testing.T, client *http.Client, baseURL string, signer testSigner, bucket string) error {
	t.Helper()
	resp := doSignedRequest(t, client, baseURL, signer, http.MethodPut, "/"+bucket, nil, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create bucket failed: %d %s", resp.StatusCode, b)
	}
	return nil
}

func newSyncTestServer(t *testing.T) (dir string, srv *Server, creds Credentials, region string) {
	t.Helper()
	dir = t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	creds = Credentials{AccessKeyID: "AKIASYNCTESTACCESSKEY1", SecretAccessKey: "SyncTestSecretKeyForZeroS3M6Tests0123456"}
	region = "us-east-1"
	srv = NewServer(store, creds, region)
	return dir, srv, creds, region
}

func writeSyncTempFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func createSyncTestBucket(t *testing.T, ts *httptest.Server, creds Credentials, region, bucket string) {
	t.Helper()
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	if err := doCreateBucket(t, ts.Client(), ts.URL, signer, bucket); err != nil {
		t.Fatal(err)
	}
}

func newReplicateTestServerPair(t *testing.T) (srcDir string, srcSrv *Server, dstDir string, dstSrv *Server, creds Credentials, region string) {
	t.Helper()
	srcDir, srcSrv, creds, region = newSyncTestServer(t)
	dstDir, dstSrv, _, _ = newSyncTestServer(t)
	return srcDir, srcSrv, dstDir, dstSrv, creds, region
}

func mustPutSourceObject(t *testing.T, srv *Server, bucket, key string, body []byte, contentType string, metadata map[string]string) *objectEntry {
	t.Helper()
	if err := srv.store.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
	entry, err := srv.store.PutObject(bucket, key, body, contentType, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func mustCreateReplicateBucket(t *testing.T, srv *Server, bucket string) {
	t.Helper()
	if err := srv.store.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
}

func mustCreateLocalStore(t *testing.T) (dir string, store *Store) {
	t.Helper()
	dir = t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return dir, store
}

func mustPutObject(t *testing.T, store *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) *objectEntry {
	t.Helper()
	entry, err := store.PutObject(bucket, key, body, contentType, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func mustManifestFor(t *testing.T, store *Store, entry *objectEntry) manifestV1 {
	t.Helper()
	man, err := store.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
	if err != nil {
		t.Fatal(err)
	}
	return man
}

func corruptChunkOnDisk(t *testing.T, store *Store, hexDigest string) {
	t.Helper()
	sum, err := decodeHexSHA256(hexDigest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.chunkPath(sum)); err != nil {
		corruptChunkAnyLayout(t, store, sum) // packed (or segment) copy: same-length garbage in place
		return
	}
	if err := os.WriteFile(store.chunkPath(sum), []byte("deliberately corrupted bytes that do not match this digest"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func deleteChunkOnDisk(t *testing.T, store *Store, hexDigest string) {
	t.Helper()
	sum, err := decodeHexSHA256(hexDigest)
	if err != nil {
		t.Fatal(err)
	}
	removeChunkAnyLayout(t, store, sum)
}

func primePeerWithObject(t *testing.T, peerSrv *Server, bucket, key string, body []byte, contentType string, metadata map[string]string) {
	t.Helper()
	if err := peerSrv.store.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
	if _, err := peerSrv.store.PutObject(bucket, key, body, contentType, metadata); err != nil {
		t.Fatal(err)
	}
}

func v1OnlyHandler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, zeros3BulkPathPrefix):
			writeSyncError(w, http.StatusNotFound, "UnknownOperation", "unknown ZeroS3 sync extension operation")
		case r.URL.Path == zeros3SyncInfoPath && r.Method == http.MethodGet:
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			var d map[string]json.RawMessage
			if rec.Code == http.StatusOK && json.Unmarshal(rec.Body.Bytes(), &d) == nil {
				for _, k := range []string{"bulk_protocol_version", "max_bulk_chunks", "max_bulk_bytes"} {
					delete(d, k)
				}
				writeSyncJSON(w, http.StatusOK, d)
				return
			}
			for k, v := range rec.Header() {
				w.Header()[k] = v
			}
			w.WriteHeader(rec.Code)
			_, _ = w.Write(rec.Body.Bytes())
		default:
			h.ServeHTTP(w, r)
		}
	})
}

func putPackTestObjects(t *testing.T, dir string, data map[string][]byte, keys ...string) {
	t.Helper()
	fixtureImage(t, dir, packFixtureKey(data, keys), func(d string) { putPackTestObjectsIn(t, d, data, keys...) })
}

func putPackTestObjectsIn(t *testing.T, dir string, data map[string][]byte, keys ...string) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		if _, err := s.PutObject("b", k, data[k], "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
}

func packTestStats(t *testing.T, s *Store) StatsResult {
	t.Helper()
	st, err := s.computeStats(statsScope{})
	if err != nil {
		t.Fatal(err)
	}
	return st
}

var compressTestOpt = compactOptions{TargetBytes: 256 << 10, MinBytes: 32 << 10, Compress: true}

var corpusWords = strings.Fields("the of and to in is that for it as was with be by on not he this are or his from at which but have an had they you were their one all we can her has there been if more when will would who so no")

func corpusEnglish(seed int64, n int) []byte {
	r := rand.New(rand.NewSource(seed))
	var b bytes.Buffer
	for b.Len() < n {
		b.WriteString(corpusWords[int(float64(len(corpusWords))*r.Float64()*r.Float64())])
		switch r.Intn(12) {
		case 0:
			b.WriteString(".\n")
		case 1:
			b.WriteString(", ")
		default:
			b.WriteByte(' ')
		}
	}
	return b.Bytes()[:n]
}

func bulkTestDesc(data []byte) syncChunkDescriptor {
	s := sha256.Sum256(data)
	return syncChunkDescriptor{SHA256: hex.EncodeToString(s[:]), Length: int64(len(data))}
}

func bulkTestFrame(chunks ...[]byte) []byte {
	var total int64
	for _, c := range chunks {
		total += int64(len(c))
	}
	b := appendBulkHeader(nil, bulkKindData, len(chunks), total)
	for _, c := range chunks {
		b = appendBulkDesc(b, sha256.Sum256(c), len(c))
		b = append(b, c...)
	}
	return b
}

func parseBulkTestFrame(b []byte, kind byte, lim bulkLimits) (records int, err error) {
	br, err := newBulkReader(bytes.NewReader(b), kind, lim)
	if err != nil {
		return 0, err
	}
	scratch := make([]byte, maxSyncChunkBytes)
	for {
		if _, err := br.next(scratch); err == io.EOF {
			break
		} else if err != nil {
			return records, err
		}
		records++
	}
	return records, br.finish()
}

type bulkTestCounter struct {
	mu    sync.Mutex
	reqs  map[string]int
	bytes map[string]int64
}

func newBulkTestCounter() *bulkTestCounter {
	return &bulkTestCounter{reqs: map[string]int{}, bytes: map[string]int64{}}
}

func (c *bulkTestCounter) key(r *http.Request) string {
	switch {
	case strings.HasPrefix(r.URL.Path, zeros3SyncChunksPrefix):
		return "v1 " + r.Method + " chunk"
	case strings.HasPrefix(r.URL.Path, "/_zeros3/"):
		return r.Method + " " + r.URL.Path
	}
	return "s3"
}

type bulkCountingWriter struct {
	http.ResponseWriter
	n int64
}

func (w *bulkCountingWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, err
}

func (c *bulkTestCounter) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := c.key(r)
		cw := &bulkCountingWriter{ResponseWriter: w}
		h.ServeHTTP(cw, r)
		c.mu.Lock()
		c.reqs[k]++
		c.bytes[k] += cw.n
		c.mu.Unlock()
	})
}

func (c *bulkTestCounter) n(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reqs[key]
}

func (c *bulkTestCounter) respBytes(key string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes[key]
}

func (c *bulkTestCounter) transfers() int {
	return c.n("v1 GET chunk") + c.n("v1 PUT chunk") + c.n("POST "+zeros3BulkFetchPath) + c.n("POST "+zeros3BulkUploadPath)
}

const (
	bulkFetchKey  = "POST " + zeros3BulkFetchPath
	bulkUploadKey = "POST " + zeros3BulkUploadPath
	bulkNegKey    = "POST " + zeros3BulkNegotiatePath
)

type bulkTestNode struct {
	srv   *Server
	ts    *httptest.Server
	cnt   *bulkTestCounter
	cfg   syncClientConfig
	creds Credentials
}

func newBulkTestNode(t *testing.T, srv *Server, creds Credentials, region, bucket string, wrap func(http.Handler) http.Handler) *bulkTestNode {
	t.Helper()
	n := &bulkTestNode{srv: srv, cnt: newBulkTestCounter(), creds: creds}
	var h http.Handler = srv
	if wrap != nil {
		h = wrap(h)
	}
	n.ts = httptest.NewServer(n.cnt.wrap(h))
	t.Cleanup(n.ts.Close)
	n.cfg = syncClientConfig{Endpoint: n.ts.URL, Bucket: bucket, Creds: creds, Region: region, HTTPClient: n.ts.Client()}
	return n
}

func bulkOnlyIf(bulk bool, wrap func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		if wrap != nil {
			h = wrap(h)
		}
		if !bulk {
			h = v1OnlyHandler(h)
		}
		return h
	}
}

func newBulkTestPair(t *testing.T, srcBulk, dstBulk bool, body []byte, wrapDst func(http.Handler) http.Handler) (src, dst *bulkTestNode) {
	t.Helper()
	_, srcSrv, _, dstSrv, creds, region := newReplicateTestServerPair(t)
	mustPutSourceObject(t, srcSrv, "src", "obj.bin", body, "application/octet-stream", map[string]string{"k": "v"})
	mustCreateReplicateBucket(t, dstSrv, "dst")
	src = newBulkTestNode(t, srcSrv, creds, region, "src", bulkOnlyIf(srcBulk, nil))
	dst = newBulkTestNode(t, dstSrv, creds, region, "dst", bulkOnlyIf(dstBulk, wrapDst))
	src.cfg.Key, dst.cfg.Key = "obj.bin", "obj.bin"
	return src, dst
}

func bulkTestReplicate(src, dst *bulkTestNode, workers int) (syncStats, error) {
	return replicateObject(replicateConfig{Source: src.cfg, Dest: dst.cfg, Workers: workers})
}

func bulkTestSetTarget(t *testing.T, n int64) {
	t.Helper()
	old := bulkTargetBytes
	bulkTargetBytes = n
	t.Cleanup(func() { bulkTargetBytes = old })
}

func bulkTestDestHas(t *testing.T, dst *bulkTestNode, body []byte) {
	t.Helper()
	_, got, err := dst.srv.store.GetObject("dst", "obj.bin")
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("destination object differs from the source (err %v, %d bytes, want %d)", err, len(got), len(body))
	}
	if res, err := dst.srv.store.Verify(true); err != nil || !res.OK() {
		t.Fatalf("destination deep verify: %v %+v", err, res)
	}
}

type bulkTestFixture struct {
	srv     *Server
	creds   Credentials
	region  string
	store   *Store
	bodies  map[string][]byte
	classes map[string][]syncChunkDescriptor
	chunks  map[string][]byte // digest -> logical bytes
}

func newBulkTestFixture(t *testing.T) *bulkTestFixture {
	t.Helper()
	dir, _, creds, region := newSyncTestServer(t)
	fx := &bulkTestFixture{creds: creds, region: region, classes: map[string][]syncChunkDescriptor{}, chunks: map[string][]byte{},
		bodies: map[string][]byte{"packed-raw": genRandomBytes(7001, 700_000), "packed-deflate": corpusEnglish(7002, 600_000), "loose": genRandomBytes(7003, 500_000)}}
	putPackTestObjects(t, dir, fx.bodies, "packed-raw", "packed-deflate")
	compactTestDirWith(t, dir, compressTestOpt)
	putPackTestObjects(t, dir, fx.bodies, "loose")
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	fx.store = store
	fx.srv = NewServer(store, creds, region)
	for name, body := range fx.bodies {
		entry, err := store.lookupObject("b", name)
		if err != nil {
			t.Fatal(err)
		}
		var off int64
		for _, c := range mustManifestFor(t, store, entry).Chunks {
			fx.classes[name] = append(fx.classes[name], syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
			fx.chunks[c.SHA256] = body[off : off+c.Length]
			off += c.Length
		}
	}
	st := packTestStats(t, store)
	if st.PackedCompressedRecs == 0 || st.PackedRawRecords == 0 || st.LooseChunkCount == 0 {
		t.Fatalf("fixture must mix representations: %+v", st.PackSummary)
	}
	return fx
}

func compactTestDirWith(t *testing.T, dir string, opt compactOptions) {
	t.Helper()
	if _, err := compactStore(dir, opt); err != nil {
		t.Fatal(err)
	}
}

func (fx *bulkTestFixture) node(t *testing.T) *bulkTestNode {
	return newBulkTestNode(t, fx.srv, fx.creds, fx.region, "b", nil)
}

func (fx *bulkTestFixture) all() []syncChunkDescriptor {
	var out []syncChunkDescriptor
	for _, name := range []string{"packed-raw", "packed-deflate", "loose"} {
		out = append(out, fx.classes[name]...)
	}
	return out
}

func flipLooseChunkByte(t *testing.T, s *Store, hexDigest string) {
	t.Helper()
	sum, err := decodeHexSHA256(hexDigest)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.chunkPath(sum))
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 0xff
	if err := os.WriteFile(s.chunkPath(sum), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func corruptPackedChunk(t *testing.T, s *Store, hexDigest string) {
	t.Helper()
	sum, err := decodeHexSHA256(hexDigest)
	if err != nil {
		t.Fatal(err)
	}
	loc, ok := s.packLookup(sum)
	if !ok {
		t.Fatalf("chunk %s is not packed", hexDigest)
	}
	f, err := os.OpenFile(s.packSnap().packs[loc.pack].path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b [1]byte
	at := int64(loc.off) + int64(loc.stored)/2
	if _, err := f.ReadAt(b[:], at); err != nil {
		t.Fatal(err)
	}
	b[0] ^= 0xff
	if _, err := f.WriteAt(b[:], at); err != nil {
		t.Fatal(err)
	}
}

func rawBulkPost(t *testing.T, cfg syncClientConfig, path string, frame []byte) (int, []byte) {
	t.Helper()
	resp, body, err := cfg.signAndDo(context.Background(), http.MethodPost, path, frame, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, body
}

func bulkTestUploadServer(t *testing.T, wrap func(http.Handler) http.Handler) *bulkTestNode {
	_, srv, creds, region := newSyncTestServer(t)
	return newBulkTestNode(t, srv, creds, region, "b", wrap)
}

func (n *bulkTestNode) has(d syncChunkDescriptor) bool {
	sum, _, _ := normalizedSyncDigest(d.SHA256, d.Length)
	_, err := n.srv.store.casStat(sum)
	return err == nil
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
