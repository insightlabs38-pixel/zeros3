package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type signOpts struct {
	extraSignedHeaders          []string
	omitContentSha256FromSigned bool
	badPayloadHash              string
	payloadHash                 string // overrides the signed x-amz-content-sha256, e.g. UNSIGNED-PAYLOAD
}

type testSigner struct {
	accessKey, secretKey, region string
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

func doListMultipartUploadsQuery(t *testing.T, client *http.Client, baseURL string, signer testSigner, bucket, extraQuery string) (listMultipartUploadsResult, int) {
	t.Helper()
	path := "/" + bucket + "?uploads"
	if extraQuery != "" {
		path += "&" + extraQuery
	}
	resp := doSignedRequest(t, client, baseURL, signer, http.MethodGet, path, nil, nil)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var result listMultipartUploadsResult
	if resp.StatusCode == http.StatusOK {
		if err := xml.Unmarshal(data, &result); err != nil {
			t.Fatalf("failed to parse ListMultipartUploadsResult: %v", err)
		}
	}
	return result, resp.StatusCode
}

func createMPUForKeys(t *testing.T, client *http.Client, baseURL string, signer testSigner, bucket string, keys []string) []string {
	t.Helper()
	ids := make([]string, len(keys))
	for i, k := range keys {
		ids[i] = doCreateMultipartUpload(t, client, baseURL, signer, bucket, k)
	}
	return ids
}

func TestListMultipartUploads_Pagination_PrefixMarkerPositions(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	bucket := "mpu-prefix-marker"
	if err := doCreateBucket(t, client, ts.URL, signer, bucket); err != nil {
		t.Fatal(err)
	}
	createMPUForKeys(t, client, ts.URL, signer, bucket, []string{"in/a", "in/b", "in/c"})

	cases := []struct {
		name      string
		keyMarker string
		want      []string
	}{
		{"marker-before-range", "aaa", []string{"in/a", "in/b", "in/c"}},
		{"marker-inside-range", "in/a", []string{"in/b", "in/c"}},
		{"marker-after-range", "zzz", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := "prefix=" + url.QueryEscape("in/") + "&key-marker=" + url.QueryEscape(tc.keyMarker)
			lmu, status := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q)
			if status != http.StatusOK {
				t.Fatalf("status=%d", status)
			}
			var got []string
			for _, u := range lmu.Upload {
				got = append(got, u.Key)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestListMultipartUploads_Pagination_MarkerNearCommonPrefixBoundary(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	bucket := "mpu-marker-boundary"
	if err := doCreateBucket(t, client, ts.URL, signer, bucket); err != nil {
		t.Fatal(err)
	}
	createMPUForKeys(t, client, ts.URL, signer, bucket, []string{"a/sub/1", "a/sub/2", "a/x", "a/z"})

	q := func(marker string) string {
		return "prefix=a/&delimiter=" + url.QueryEscape("/") + "&key-marker=" + url.QueryEscape(marker)
	}

	cases := []struct {
		name          string
		marker        string
		wantUploads   []string
		wantCommonPfx []string
	}{
		{"marker-just-before-group", "a/su", []string{"a/x", "a/z"}, []string{"a/sub/"}},
		{"marker-exactly-equals-group-text", "a/sub/", []string{"a/x", "a/z"}, nil},
		{"marker-exactly-last-group-member", "a/sub/2", []string{"a/x", "a/z"}, nil},
		{"marker-just-after-group-text", "a/subz", []string{"a/x", "a/z"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lmu, status := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q(tc.marker))
			if status != http.StatusOK {
				t.Fatalf("status=%d", status)
			}
			var gotU []string
			for _, u := range lmu.Upload {
				gotU = append(gotU, u.Key)
			}
			if len(gotU) != len(tc.wantUploads) {
				t.Fatalf("marker %q: uploads = %v, want %v", tc.marker, gotU, tc.wantUploads)
			}
			for i := range tc.wantUploads {
				if gotU[i] != tc.wantUploads[i] {
					t.Fatalf("marker %q: uploads = %v, want %v", tc.marker, gotU, tc.wantUploads)
				}
			}
			var gotCP []string
			for _, cp := range lmu.CommonPrefixes {
				gotCP = append(gotCP, cp.Prefix)
			}
			if len(gotCP) != len(tc.wantCommonPfx) {
				t.Fatalf("marker %q: commonPrefixes = %v, want %v", tc.marker, gotCP, tc.wantCommonPfx)
			}
			for i := range tc.wantCommonPfx {
				if gotCP[i] != tc.wantCommonPfx[i] {
					t.Fatalf("marker %q: commonPrefixes = %v, want %v", tc.marker, gotCP, tc.wantCommonPfx)
				}
			}
		})
	}
}

func TestListMultipartUploads_Pagination_SameKeyMultipleUploadIDs_PageSplit(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	bucket := "mpu-samekey"
	if err := doCreateBucket(t, client, ts.URL, signer, bucket); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := 0; i < 4; i++ {
		ids = append(ids, doCreateMultipartUpload(t, client, ts.URL, signer, bucket, "dup"))
	}
	sort.Strings(ids)

	var allIDs []string
	keyMarker, uploadIDMarker := "", ""
	for i := 0; i < 10; i++ {
		q := fmt.Sprintf("max-uploads=1&key-marker=%s&upload-id-marker=%s", url.QueryEscape(keyMarker), url.QueryEscape(uploadIDMarker))
		lmu, status := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q)
		if status != http.StatusOK {
			t.Fatalf("status=%d", status)
		}
		if len(lmu.Upload) != 1 || lmu.Upload[0].Key != "dup" {
			t.Fatalf("expected exactly one dup upload per page, got %+v", lmu.Upload)
		}
		allIDs = append(allIDs, lmu.Upload[0].UploadId)
		if !lmu.IsTruncated {
			break
		}
		keyMarker, uploadIDMarker = lmu.NextKeyMarker, lmu.NextUploadIdMarker
	}
	if len(allIDs) != len(ids) {
		t.Fatalf("paginated upload IDs = %v, want %v", allIDs, ids)
	}
	for i := range ids {
		if allIDs[i] != ids[i] {
			t.Fatalf("paginated upload IDs = %v, want %v", allIDs, ids)
		}
	}
}

func TestListMultipartUploads_Pagination_CommonPrefixBoundary(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	bucket := "mpu-cp-boundary"
	if err := doCreateBucket(t, client, ts.URL, signer, bucket); err != nil {
		t.Fatal(err)
	}
	subXID := doCreateMultipartUpload(t, client, ts.URL, signer, bucket, "a/sub/x")
	subYID := doCreateMultipartUpload(t, client, ts.URL, signer, bucket, "a/sub/y")
	doCreateMultipartUpload(t, client, ts.URL, signer, bucket, "a/file1")
	doCreateMultipartUpload(t, client, ts.URL, signer, bucket, "a/z")
	_ = subXID

	q := func(extra string) string { return "prefix=a/&delimiter=" + url.QueryEscape("/") + extra }

	t.Run("max-uploads-2-page-1", func(t *testing.T) {
		lmu, status := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q("&max-uploads=2"))
		if status != http.StatusOK {
			t.Fatalf("status=%d", status)
		}
		if len(lmu.Upload) != 1 || lmu.Upload[0].Key != "a/file1" {
			t.Fatalf("expected direct upload a/file1, got %+v", lmu.Upload)
		}
		if len(lmu.CommonPrefixes) != 1 || lmu.CommonPrefixes[0].Prefix != "a/sub/" {
			t.Fatalf("expected CommonPrefix a/sub/, got %+v", lmu.CommonPrefixes)
		}
		if !lmu.IsTruncated {
			t.Fatalf("expected truncated (a/z still pending)")
		}
		if lmu.NextKeyMarker != "a/sub/y" || lmu.NextUploadIdMarker != subYID {
			t.Fatalf("next marker = (%q,%q), want (%q,%q)", lmu.NextKeyMarker, lmu.NextUploadIdMarker, "a/sub/y", subYID)
		}

		t.Run("page-2-resumes-at-a-z-only", func(t *testing.T) {
			q2 := q("&max-uploads=2&key-marker=" + url.QueryEscape(lmu.NextKeyMarker) + "&upload-id-marker=" + url.QueryEscape(lmu.NextUploadIdMarker))
			lmu2, status2 := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q2)
			if status2 != http.StatusOK {
				t.Fatalf("status=%d", status2)
			}
			if len(lmu2.Upload) != 1 || lmu2.Upload[0].Key != "a/z" {
				t.Fatalf("expected exactly a/z, got upload=%+v commonPrefixes=%+v", lmu2.Upload, lmu2.CommonPrefixes)
			}
			if len(lmu2.CommonPrefixes) != 0 {
				t.Fatalf("a/sub/ must not be re-exposed on page 2, got %+v", lmu2.CommonPrefixes)
			}
			if lmu2.IsTruncated {
				t.Fatalf("expected not truncated")
			}
		})
	})

	t.Run("max-uploads-1-three-page-walk", func(t *testing.T) {
		// Page 1: ends on the direct upload a/file1.
		lmu1, status := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q("&max-uploads=1"))
		if status != http.StatusOK {
			t.Fatalf("status=%d", status)
		}
		if len(lmu1.Upload) != 1 || lmu1.Upload[0].Key != "a/file1" || len(lmu1.CommonPrefixes) != 0 {
			t.Fatalf("page 1 = upload=%+v commonPrefixes=%+v, want just a/file1", lmu1.Upload, lmu1.CommonPrefixes)
		}
		if !lmu1.IsTruncated {
			t.Fatalf("page 1: expected truncated")
		}

		// Page 2: ends on the CommonPrefix a/sub/ (consuming exactly one
		// slot despite two underlying uploads).
		q2 := q("&max-uploads=1&key-marker=" + url.QueryEscape(lmu1.NextKeyMarker) + "&upload-id-marker=" + url.QueryEscape(lmu1.NextUploadIdMarker))
		lmu2, status2 := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q2)
		if status2 != http.StatusOK {
			t.Fatalf("status=%d", status2)
		}
		if len(lmu2.Upload) != 0 || len(lmu2.CommonPrefixes) != 1 || lmu2.CommonPrefixes[0].Prefix != "a/sub/" {
			t.Fatalf("page 2 = upload=%+v commonPrefixes=%+v, want just CommonPrefix a/sub/", lmu2.Upload, lmu2.CommonPrefixes)
		}
		if !lmu2.IsTruncated {
			t.Fatalf("page 2: expected truncated (a/z still pending)")
		}
		if lmu2.NextKeyMarker != "a/sub/y" || lmu2.NextUploadIdMarker != subYID {
			t.Fatalf("page 2 next marker = (%q,%q), want (%q,%q)", lmu2.NextKeyMarker, lmu2.NextUploadIdMarker, "a/sub/y", subYID)
		}

		// Page 3: immediately after the CommonPrefix, exactly a/z.
		q3 := q("&max-uploads=1&key-marker=" + url.QueryEscape(lmu2.NextKeyMarker) + "&upload-id-marker=" + url.QueryEscape(lmu2.NextUploadIdMarker))
		lmu3, status3 := doListMultipartUploadsQuery(t, client, ts.URL, signer, bucket, q3)
		if status3 != http.StatusOK {
			t.Fatalf("status=%d", status3)
		}
		if len(lmu3.Upload) != 1 || lmu3.Upload[0].Key != "a/z" || len(lmu3.CommonPrefixes) != 0 {
			t.Fatalf("page 3 = upload=%+v commonPrefixes=%+v, want just a/z", lmu3.Upload, lmu3.CommonPrefixes)
		}
		if lmu3.IsTruncated {
			t.Fatalf("page 3: expected not truncated")
		}
	})
}
