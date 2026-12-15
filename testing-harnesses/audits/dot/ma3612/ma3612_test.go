package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestMA3612SignedEncodingXML(t *testing.T) {
	useProductionLayout(t)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	id := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "p")
	s.mu.Lock()
	for x := 1; x <= 1200; x++ {
		n := fmt.Sprintf("<&%032x", x)
		s.uploads[id].parts[x] = &multipartPart{partNumber: x, size: int64(x * 613), etag: n, uploadedAt: time.Unix(1760000000+int64(x), int64(x)*1000003).In(time.FixedZone("west", -3*3600))}
	}
	for x := 0; x < 1300; x++ {
		k, n := fmt.Sprintf("pré/グループ%03d--%04d-a\r\t&%s", x%13, x, strings.Repeat("心", 92)), fmt.Sprintf("seed:%d", x)
		if x%17 == 0 {
			k = fmt.Sprintf("pré/tail%05d", x)
		}
		s.uploads[n] = &multipartUpload{bucket: "b", key: k, uploadID: n, createdAt: time.Unix(1760000000+int64(x), int64(x)*137133)}
	}
	s.mu.Unlock()
	verify := func(path string, schema any) {
		wire, e := xml.Marshal(schema)
		mustOK(t, e)
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, path, nil, nil)
		v, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, e)
		if resp.StatusCode != 200 || !bytes.Equal(v, append([]byte(xml.Header), wire...)) {
			t.Fatalf("schema bytes changed at %s (status %d lengths %d/%d)", path, resp.StatusCode, len(v), len(wire)+len(xml.Header))
		}
	}
	for _, marker := range []int{0, 1011, 1199, 1200} {
		for _, n := range []int{1, 32, 1000} {
			p, e := s.ListPartsPage("b", "p", id, marker, n)
			mustOK(t, e)
			r := listPartsResult{Bucket: "b", Key: "p", UploadId: id, PartNumberMarker: marker, NextPartNumberMarker: p.nextPartNumberMarker, MaxParts: n, IsTruncated: p.truncated}
			for _, row := range p.parts {
				r.Part = append(r.Part, partXML{PartNumber: row.partNumber, Size: row.size, ETag: `"` + row.etag + `"`, LastModified: iso8601(row.uploadedAt)})
			}
			verify(fmt.Sprintf("/b/p?uploadId=%s&part-number-marker=%d&max-parts=%d", url.QueryEscape(id), marker, n), r)
		}
	}
	for _, prefix := range []string{"", "pré/", "not-present"} {
		for _, delim := range []string{"", "--"} {
			for _, max := range []int{1, 32, 1000} {
				marker := ""
				if prefix == "pré/" && max == 32 {
					marker = "pré/グループ007--"
				}
				p, e := s.ListMultipartUploads("b", prefix, delim, marker, "", max)
				mustOK(t, e)
				r := listMultipartUploadsResult{Bucket: "b", KeyMarker: marker, NextKeyMarker: p.nextKeyMarker, NextUploadIdMarker: p.nextUploadIDMarker, Prefix: prefix, Delimiter: delim, MaxUploads: max, IsTruncated: p.truncated}
				for _, x := range p.uploads {
					r.Upload = append(r.Upload, uploadXML{Key: x.key, UploadId: x.uploadID, Initiated: iso8601(x.createdAt)})
				}
				for _, x := range p.commonPrefixes {
					r.CommonPrefixes = append(r.CommonPrefixes, xmlCommonPrefix{Prefix: x})
				}
				q := url.Values{"uploads": {""}, "prefix": {prefix}, "delimiter": {delim}, "key-marker": {marker}, "max-uploads": {fmt.Sprint(max)}}
				verify("/b?"+q.Encode(), r)
			}
		}
	}
	t.Log("MA3612 exact: 30 signed bodies equal encoding/xml, with exact escaping and empty schema")
}
