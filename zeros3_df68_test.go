package main

// DF68 S3 response serialization: the direct XML encoder (section 9c) against
// encoding/xml and against a verbatim copy of the prior ListObjectsV2 handler.
//
//	go test -run 'DF68' .
//	go test -run '^$' -fuzz FuzzDF68XMLText -fuzztime 60s .

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// df68Marshal is the oracle: what the prior writeXML emitted for v.
func df68Marshal(t testing.TB, v any) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString(xml.Header)
	if err := xml.NewEncoder(&b).Encode(v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// df68Text returns a string mixing plain ASCII, markup characters, controls,
// multi-byte runes, non-characters, literal U+FFFD and invalid UTF-8.
func df68Text(r *rand.Rand, max int) string {
	pieces := []string{"a", "Z", "0", "/", " ", "-", ".", "~", "%", "+", "=", `"`, "'", "&", "<", ">", "\t", "\n", "\r",
		"\x00", "\x01", "\x1f", "\x7f", "é", "日本", "\u2028", "\ufffd", "\ufffe", "\uffff", "\U0001F600", "\U0010FFFF",
		"\xff", "\xc3", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xe0\x80", "]]>", "&amp;"}
	n := r.IntN(max + 1)
	var sb strings.Builder
	for sb.Len() < n {
		if r.IntN(3) == 0 {
			sb.WriteString(pieces[r.IntN(len(pieces))])
		} else {
			sb.WriteByte(byte('a' + r.IntN(26)))
		}
	}
	return sb.String()
}

func TestDF68XMLTextMatchesEncodingXML(t *testing.T) {
	type elem struct {
		XMLName xml.Name `xml:"K"`
		V       string   `xml:",chardata"`
	}
	check := func(s string) {
		want, err := xml.Marshal(elem{V: s})
		if err != nil {
			t.Fatal(err)
		}
		if got := xmlAppendElem(nil, "K", s); !bytes.Equal(got, want) {
			t.Fatalf("%q:\n got %q\nwant %q", s, got, want)
		}
	}
	for c := 0; c < 256; c++ {
		check(string([]byte{byte(c)}))
		check("x" + string([]byte{byte(c)}) + "y")
	}
	for _, r := range []rune{0x7f, 0x80, 0xd7ff, 0xe000, 0xfffd, 0xfffe, 0xffff, 0x10000, 0x10ffff} {
		check(string(r))
	}
	r := rand.New(rand.NewPCG(68, 1))
	for range 20000 {
		check(df68Text(r, 64))
	}
}

func FuzzDF68XMLText(f *testing.F) {
	for _, s := range []string{"", "a<b", "\xff\xfe", "\ufffe", "日本\r\n", `"'&`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		type elem struct {
			XMLName xml.Name `xml:"K"`
			V       string   `xml:",chardata"`
		}
		want, _ := xml.Marshal(elem{V: s})
		if got := xmlAppendElem(nil, "K", s); !bytes.Equal(got, want) {
			t.Fatalf("%q: got %q want %q", s, got, want)
		}
	})
}

func TestDF68ISO8601(t *testing.T) {
	r := rand.New(rand.NewPCG(68, 2))
	zones := []*time.Location{time.UTC, time.FixedZone("x", -11*3600-1800), time.FixedZone("y", 14*3600)}
	times := []time.Time{{}, time.Unix(0, 0), time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(-1, 1, 1, 0, 0, 0, 0, time.UTC), time.Now()}
	for range 20000 {
		times = append(times, time.Unix(r.Int64N(400e9)-62e9, r.Int64N(1e9)).In(zones[r.IntN(len(zones))]))
	}
	for _, tm := range times {
		want := tm.UTC().Format("2006-01-02T15:04:05.000Z")
		if got := string(appendISO8601(nil, tm)); got != want {
			t.Fatalf("%v: got %q want %q", tm, got, want)
		}
		if got := iso8601(tm); got != want {
			t.Fatalf("iso8601 %v: got %q want %q", tm, got, want)
		}
	}
}

// df68Fill sets every string, int and bool field of v (a pointer to a
// response struct) and gives each slice 0..3 random elements.
func df68Fill(r *rand.Rand, v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if r.IntN(4) > 0 {
			v.SetString(df68Text(r, 24))
		}
	case reflect.Int, reflect.Int64:
		v.SetInt(r.Int64N(1<<40) - 1<<20)
	case reflect.Bool:
		v.SetBool(r.IntN(2) == 0)
	case reflect.Slice:
		if n := r.IntN(4); n > 0 || r.IntN(2) == 0 {
			v.Set(reflect.MakeSlice(v.Type(), n, n))
			for i := range n {
				df68Fill(r, v.Index(i))
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).Name != "XMLName" {
				df68Fill(r, v.Field(i))
			}
		}
	}
}

// Every response type written through writeXML or writeS3Error must emit what
// encoding/xml emitted for it.
func TestDF68ResponseTypesMatchEncodingXML(t *testing.T) {
	types := []xmlResponse{s3ErrorBody{}, listAllMyBucketsResult{}, locationConstraintXML{}, deleteResultXML{}, copyObjectResult{},
		copyPartResult{}, initiateMultipartUploadResult{}, completeMultipartUploadResult{}, listPartsResult{}, listMultipartUploadsResult{}}
	r := rand.New(rand.NewPCG(68, 3))
	for _, proto := range types {
		typ := reflect.TypeOf(proto)
		for i := range 3000 {
			p := reflect.New(typ)
			if i > 0 {
				df68Fill(r, p.Elem())
			}
			v := p.Elem().Interface()
			want := df68Marshal(t, v)
			if got := v.(xmlResponse).appendXML(nil); !bytes.Equal(got, want) {
				t.Fatalf("%s:\n got %q\nwant %q", typ, got, want)
			}
		}
	}
}

// writeS3Error keeps its status, media type and body.
func TestDF68ErrorResponse(t *testing.T) {
	for _, c := range []struct{ code, msg, res string }{
		{"NoSuchKey", "the specified key does not exist", "/b/k<&>\"'"},
		{"InternalError", "boom\n\x00\xff", ""},
		{"SlowDown", "", "/"},
	} {
		w := httptest.NewRecorder()
		writeS3Error(w, c.code, c.msg, c.res)
		want := df68Marshal(t, s3ErrorBody{Code: c.code, Message: c.msg, Resource: c.res})
		if w.Code != s3ErrorStatus(c.code) || w.Header().Get("Content-Type") != "application/xml" || !bytes.Equal(w.Body.Bytes(), want) {
			t.Fatalf("%s: %d %v %q", c.code, w.Code, w.Header(), w.Body.Bytes())
		}
	}
}

// df68IncumbentListObjectsV2 is handleListObjectsV2 as of 097a411a (DF65/66
// integration), with its writeXML and iso8601: the byte oracle for LIST.
func df68IncumbentListObjectsV2(srv *Server, w http.ResponseWriter, bucket, rawQuery string) {
	writeXML := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, xml.Header)
		_ = xml.NewEncoder(w).Encode(v)
	}
	iso8601 := func(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
	writeS3Error := func(w http.ResponseWriter, code, message, resource string) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(s3ErrorStatus(code))
		_, _ = io.WriteString(w, xml.Header)
		_ = xml.NewEncoder(w).Encode(s3ErrorBody{Code: code, Message: message, Resource: resource})
	}

	listType, prefix, delimiter, continuationToken, encodingType, maxKeys, err := parseListObjectsV2Query(rawQuery)
	if err != nil {
		writeS3Error(w, "InvalidArgument", err.Error(), "/"+bucket)
		return
	}
	if listType != "2" {
		writeS3Error(w, "InvalidArgument", "only list-type=2 (ListObjectsV2) is supported", "/"+bucket)
		return
	}
	var startAfterKey string
	if continuationToken != "" {
		startAfterKey, err = decodeContinuationToken(continuationToken)
		if err != nil {
			writeS3Error(w, "InvalidArgument", "invalid continuation token", "/"+bucket)
			return
		}
	}
	page, err := srv.store.ListObjectsV2(bucket, prefix, delimiter, startAfterKey, maxKeys)
	if err != nil {
		if errors.Is(err, errNoSuchBucket) {
			writeS3Error(w, "NoSuchBucket", "the specified bucket does not exist", "/"+bucket)
		} else {
			writeS3Error(w, "InternalError", err.Error(), "/"+bucket)
		}
		return
	}
	enc := func(s string) string { return s }
	if encodingType == "url" {
		enc = func(s string) string { return sigv4EncodeBytes([]byte(s)) }
	}
	result := listBucketResult{
		Name:              bucket,
		Prefix:            enc(prefix),
		Delimiter:         enc(delimiter),
		MaxKeys:           maxKeys,
		EncodingType:      encodingType,
		KeyCount:          len(page.contents) + len(page.commonPrefixes),
		IsTruncated:       page.truncated,
		ContinuationToken: continuationToken,
	}
	if page.truncated {
		result.NextContinuationToken = encodeContinuationToken(page.lastConsumedKey)
	}
	h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)
		if merr != nil {
			h.close()
			writeS3Error(w, "InternalError", merr.Error(), "/"+bucket)
			return
		}
		result.Contents = append(result.Contents, xmlContent{
			Key:          enc(obj.key),
			LastModified: iso8601(createdAt),
			ETag:         `"` + obj.entry.etag + `"`,
			Size:         obj.entry.size,
			StorageClass: "STANDARD",
		})
	}
	h.close()
	for _, cp := range page.commonPrefixes {
		result.CommonPrefixes = append(result.CommonPrefixes, xmlCommonPrefix{Prefix: enc(cp)})
	}
	writeXML(w, http.StatusOK, result)
}

type df68Response struct {
	code int
	hdr  http.Header
	body []byte
}

func df68Serve(f func(http.ResponseWriter)) df68Response {
	w := httptest.NewRecorder()
	f(w)
	return df68Response{w.Code, w.Header(), w.Body.Bytes()}
}

func df68Compare(t *testing.T, srv *Server, bucket, rawQuery string) df68Response {
	t.Helper()
	want := df68Serve(func(w http.ResponseWriter) { df68IncumbentListObjectsV2(srv, w, bucket, rawQuery) })
	got := df68Serve(func(w http.ResponseWriter) { srv.handleListObjectsV2(w, bucket, rawQuery) })
	if got.code != want.code || !reflect.DeepEqual(got.hdr, want.hdr) || !bytes.Equal(got.body, want.body) {
		t.Fatalf("%s?%s:\n got %d %v %q\nwant %d %v %q", bucket, rawQuery, got.code, got.hdr, got.body, want.code, want.hdr, want.body)
	}
	return got
}

// df68Store builds a bucket whose keys exercise escaping, Unicode, URL
// encoding and delimiter grouping.
func df68Store(t testing.TB, n int, seed uint64) (*Server, []string) {
	t.Helper()
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("bkt"); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(seed, 4))
	dirs := []string{"a/", "a/b/", "x<&>/", "日本/", "sp ace/", "q\"'/", "", "%2F/", "+=?/"}
	seen := map[string]bool{}
	var keys []string
	for len(keys) < n {
		k := dirs[r.IntN(len(dirs))] + df68Text(r, 16)
		if r.IntN(10) == 0 {
			k = strings.Repeat("long", 200) + strconv.Itoa(len(keys))
		}
		if k == "" || seen[k] {
			continue
		}
		if _, err := store.PutObject("bkt", k, []byte(k), "application/octet-stream", nil); err != nil {
			continue // a key the store refuses is not a LIST case
		}
		seen[k] = true
		keys = append(keys, k)
	}
	return NewServer(store, Credentials{}, "us-east-1"), keys
}

func TestDF68ListObjectsV2MatchesIncumbent(t *testing.T) {
	srv, keys := df68Store(t, 300, 68)
	r := rand.New(rand.NewPCG(68, 5))
	queries := []string{"list-type=2", "list-type=2&max-keys=0", "list-type=2&max-keys=1", "list-type=2&encoding-type=url",
		"list-type=2&delimiter=/", "list-type=2&delimiter=/&encoding-type=url", "list-type=2&prefix=a/&delimiter=/",
		"list-type=2&prefix=" + url.QueryEscape("x<&>/") + "&delimiter=" + url.QueryEscape("&"),
		"list-type=2&delimiter=" + url.QueryEscape("日"), "list-type=2&prefix=nomatch", "list-type=2&max-keys=-1",
		"list-type=2&encoding-type=gzip", "list-type=1", "list-type=", "list-type=2&continuation-token=%%%",
		"list-type=2&continuation-token=bm90LWEtdG9rZW4", "list-type=2&max-keys=7&continuation-token=" + encodeContinuationToken(keys[0])}
	for _, q := range queries {
		df68Compare(t, srv, "bkt", q)
	}
	df68Compare(t, srv, "missing", "list-type=2")
	// Random walks: follow NextContinuationToken through the whole bucket.
	for range 60 {
		q := url.Values{"list-type": {"2"}, "max-keys": {strconv.Itoa(1 + r.IntN(40))}}
		if r.IntN(2) == 0 {
			q.Set("delimiter", []string{"/", "a", "<", "日"}[r.IntN(4)])
		}
		if r.IntN(2) == 0 {
			q.Set("encoding-type", "url")
		}
		if r.IntN(3) == 0 {
			k := keys[r.IntN(len(keys))]
			q.Set("prefix", k[:r.IntN(len(k)+1)])
		}
		for pages := 0; pages < 200; pages++ {
			got := df68Compare(t, srv, "bkt", q.Encode())
			var res listBucketResult
			if err := xml.Unmarshal(got.body, &res); err != nil {
				t.Fatal(err)
			}
			if !res.IsTruncated {
				break
			}
			q.Set("continuation-token", res.NextContinuationToken)
		}
	}
}

// A manifest that fails verification mid-page yields the same InternalError
// and no partial 200, wherever it sits in the page.
func TestDF68ListObjectsV2ManifestError(t *testing.T) {
	srv, keys := df68Store(t, 40, 69)
	page, err := srv.store.ListObjectsV2("bkt", "", "", "", 1000)
	if err != nil || len(page.contents) != len(keys) {
		t.Fatal(err, len(page.contents))
	}
	for _, i := range []int{0, len(page.contents) / 2, len(page.contents) - 1} {
		e := page.contents[i].entry
		saved := e.manifestSHA256
		e.manifestSHA256[0] ^= 0xff
		srv.store.purgeReadCaches()
		got := df68Compare(t, srv, "bkt", "list-type=2")
		e.manifestSHA256 = saved
		if got.code != http.StatusInternalServerError || !bytes.Contains(got.body, []byte("<Code>InternalError</Code>")) {
			t.Fatalf("row %d: %d %q", i, got.code, got.body)
		}
	}
	if got := df68Compare(t, srv, "bkt", "list-type=2"); got.code != http.StatusOK {
		t.Fatal(got.code)
	}
}

// df68IncumbentObjectHeaders is writeObjectHeaders as of 097a411a.
func df68IncumbentObjectHeaders(w http.ResponseWriter, entry *objectEntry, man manifestV1) {
	h := w.Header()
	v := []string{entry.contentType, `"` + entry.etag + `"`, strconv.FormatInt(entry.size, 10), man.CreatedAt.UTC().Format(http.TimeFormat), "bytes"}
	if entry.contentType != "" {
		h["Content-Type"] = v[0:1:1]
	}
	h["Etag"], h["Content-Length"], h["Last-Modified"], h["Accept-Ranges"] = v[1:2:2], v[2:3:3], v[3:4:4], v[4:5:5]
	for _, kv := range man.Metadata {
		h["x-amz-meta-"+strings.ToLower(kv.Key)] = []string{kv.Value} // since DF196, as S3 sends it
	}
}

func TestDF68ObjectHeaders(t *testing.T) {
	r := rand.New(rand.NewPCG(68, 6))
	zones := []*time.Location{time.UTC, time.FixedZone("x", -11*3600-1800), time.FixedZone("y", 14*3600)}
	times := []time.Time{{}, time.Unix(0, 0), time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(-5, 3, 1, 0, 0, 0, 0, time.UTC), time.Now()}
	for range 20000 {
		times = append(times, time.Unix(r.Int64N(400e9)-62e9, r.Int64N(1e9)).In(zones[r.IntN(len(zones))]))
	}
	for i, tm := range times {
		if got, want := string(appendHTTPDate(nil, tm)), tm.UTC().Format(http.TimeFormat); got != want {
			t.Fatalf("%v: got %q want %q", tm, got, want)
		}
		entry := &objectEntry{etag: strings.Repeat("0123456789abcdef", r.IntN(9)) + "-" + strconv.Itoa(i), size: r.Int64N(1 << uint(r.IntN(63)))}
		if r.IntN(3) > 0 {
			entry.contentType = "text/x-" + strconv.Itoa(i)
		}
		man := manifestV1{CreatedAt: tm}
		for j := range r.IntN(3) {
			man.Metadata = append(man.Metadata, metadataKV{Key: "k" + strconv.Itoa(j), Value: df68Text(r, 8)})
		}
		got, want := httptest.NewRecorder(), httptest.NewRecorder()
		writeObjectHeaders(got, entry, man)
		df68IncumbentObjectHeaders(want, entry, man)
		if !reflect.DeepEqual(got.Header(), want.Header()) {
			t.Fatalf("%d:\n got %v\nwant %v", i, got.Header(), want.Header())
		}
	}
}
