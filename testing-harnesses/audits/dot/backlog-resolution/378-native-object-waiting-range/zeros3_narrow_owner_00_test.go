package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"bytes"
	"fmt"
	"encoding/hex"
	"crypto/hmac"
	"net/http"
	"net/http/httptest"
	"io"
	"math/rand"
	"crypto/sha256"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"encoding/xml"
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

func newTestServerAndSigner(t *testing.T) (*Server, testSigner) {
	t.Helper()
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	srv := NewServer(store, creds, "us-east-1")
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	return srv, signer
}

func newTestServerAndSignerFor(t *testing.T, store *Store) (*Server, testSigner) {
	t.Helper()
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	return NewServer(store, creds, "us-east-1"), testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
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

func doCreateMultipartUpload(t *testing.T, client *http.Client, baseURL string, signer testSigner, bucket, key string) string {
	t.Helper()
	resp := doSignedRequest(t, client, baseURL, signer, http.MethodPost, "/"+bucket+"/"+key+"?uploads", nil, nil)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("CreateMultipartUpload failed: %d %s", resp.StatusCode, data)
	}
	var result initiateMultipartUploadResult
	if err := xml.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to parse InitiateMultipartUploadResult: %v", err)
	}
	if result.UploadId == "" {
		t.Fatalf("empty UploadId in InitiateMultipartUploadResult")
	}
	return result.UploadId
}

func doUploadPart(t *testing.T, client *http.Client, baseURL string, signer testSigner, bucket, key, uploadID string, partNumber int, body []byte) (etag string, status int, respBody []byte) {
	t.Helper()
	path := fmt.Sprintf("/%s/%s?partNumber=%d&uploadId=%s", bucket, key, partNumber, uploadID)
	resp := doSignedRequest(t, client, baseURL, signer, http.MethodPut, path, body, nil)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return strings.Trim(resp.Header.Get("ETag"), `"`), resp.StatusCode, data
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

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

type putFixture struct {
	t      *testing.T
	srv    *Server
	signer testSigner
	ts     *httptest.Server
}

func newPutFixture(t *testing.T) *putFixture {
	t.Helper()
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	if err := doCreateBucket(t, ts.Client(), ts.URL, signer, "b"); err != nil {
		t.Fatal(err)
	}
	return &putFixture{t: t, srv: srv, signer: signer, ts: ts}
}

func (f *putFixture) put(key string, body []byte, payloadHash string, hdr map[string]string, wrap func(io.Reader) io.Reader, chunked bool) (int, string) {
	f.t.Helper()
	req, err := http.NewRequest(http.MethodPut, f.ts.URL+"/b/"+key, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	signTestRequest(f.t, req, f.signer, req.URL.Path, req.URL.RawQuery, body, time.Now(), &signOpts{payloadHash: payloadHash})
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if len(body) == 0 {
		req.Body = http.NoBody
	} else {
		var r io.Reader = bytes.NewReader(body)
		if wrap != nil {
			r = wrap(r)
		}
		req.Body = io.NopCloser(r)
		req.ContentLength = int64(len(body))
		if chunked {
			req.ContentLength = -1
		}
	}
	resp, err := f.ts.Client().Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var e s3ErrorBody
	_ = xml.Unmarshal(raw, &e)
	return resp.StatusCode, e.Code
}

func (f *putFixture) get(key string) (int, []byte) {
	f.t.Helper()
	resp := doSignedRequest(f.t, f.ts.Client(), f.ts.URL, f.signer, http.MethodGet, "/b/"+key, nil, nil)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func (f *putFixture) getBody(key string, hdr map[string]string) (*http.Response, []byte, error) {
	f.t.Helper()
	resp := doSignedRequest(f.t, f.ts.Client(), f.ts.URL, f.signer, http.MethodGet, "/b/"+key, nil, hdr)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp, body, err
}

type awsFrame struct {
	declared int
	data     []byte
	sig      string
	header   string
}

func awsChunkSig(signer testSigner, when time.Time, prev string, data []byte) string {
	date := when.UTC().Format("20060102")
	scope := fmt.Sprintf("%s/%s/s3/aws4_request", date, signer.region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256-PAYLOAD", when.UTC().Format("20060102T150405Z"), scope, prev, testHexSHA256(nil), testHexSHA256(data),
	}, "\n")
	kDate := testHMAC([]byte("AWS4"+signer.secretKey), date)
	kSigning := testHMAC(testHMAC(testHMAC(kDate, signer.region), "s3"), "aws4_request")
	return hex.EncodeToString(testHMAC(kSigning, stringToSign))
}

func signedAWSFrames(signer testSigner, when time.Time, seed string, payload []byte, sizes []int) []awsFrame {
	var frames []awsFrame
	prev := seed
	for i := 0; len(payload) > 0; i++ {
		n := len(payload)
		if len(sizes) > 0 && sizes[i%len(sizes)] < n {
			n = sizes[i%len(sizes)]
		}
		sig := awsChunkSig(signer, when, prev, payload[:n])
		frames = append(frames, awsFrame{declared: n, data: payload[:n], sig: sig})
		prev, payload = sig, payload[n:]
	}
	return append(frames, awsFrame{sig: awsChunkSig(signer, when, prev, nil)})
}

func encodeAWSFrames(frames []awsFrame) []byte {
	var b bytes.Buffer
	for _, fr := range frames {
		if fr.header != "" {
			b.WriteString(fr.header)
		} else {
			fmt.Fprintf(&b, "%x;chunk-signature=%s", fr.declared, fr.sig)
		}
		b.WriteString("\r\n")
		b.Write(fr.data)
		b.WriteString("\r\n")
	}
	return b.Bytes()
}

type awsChunkedPut struct {
	path        string
	payload     []byte
	sizes       []int
	payloadHash string
	signer      *testSigner
	decodedLen  string // "" = real length, "-" = header omitted
	encoding    string // "" = aws-chunked, "-" = header omitted
	hdr         map[string]string
	frames      func([]awsFrame) []awsFrame
	raw         func([]byte) []byte
}

func (f *putFixture) putChunked(c awsChunkedPut) (int, string) {
	f.t.Helper()
	signer := f.signer
	if c.signer != nil {
		signer = *c.signer
	}
	hash := c.payloadHash
	if hash == "" {
		hash = "STREAMING-AWS4-HMAC-SHA256-PAYLOAD"
	}
	req, err := http.NewRequest(http.MethodPut, f.ts.URL+c.path, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	signed := []string{"content-encoding", "x-amz-decoded-content-length"}
	switch c.encoding {
	case "":
		req.Header.Set("Content-Encoding", "aws-chunked")
	case "-":
		signed = signed[1:]
	default:
		req.Header.Set("Content-Encoding", c.encoding)
	}
	switch c.decodedLen {
	case "":
		req.Header.Set("X-Amz-Decoded-Content-Length", strconv.Itoa(len(c.payload)))
	case "-":
		signed = signed[:len(signed)-1]
	default:
		req.Header.Set("X-Amz-Decoded-Content-Length", c.decodedLen)
	}
	now := time.Now()
	signTestRequest(f.t, req, signer, req.URL.Path, req.URL.RawQuery, nil, now, &signOpts{payloadHash: hash, extraSignedHeaders: signed})
	for k, v := range c.hdr {
		req.Header.Set(k, v)
	}
	auth := req.Header.Get("Authorization")
	seed := auth[strings.LastIndex(auth, "Signature=")+len("Signature="):]
	frames := signedAWSFrames(signer, now, seed, c.payload, c.sizes)
	if c.frames != nil {
		frames = c.frames(frames)
	}
	body := encodeAWSFrames(frames)
	if c.raw != nil {
		body = c.raw(body)
	}
	req.Body, req.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	resp, err := f.ts.Client().Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var e s3ErrorBody
	_ = xml.Unmarshal(raw, &e)
	return resp.StatusCode, e.Code
}

func flipSig(sig string) string {
	if sig[0] == '0' {
		return "1" + sig[1:]
	}
	return "0" + sig[1:]
}
