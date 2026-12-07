package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMA306ProjectedWireExact(t *testing.T) {
	flavors := []string{"safe", "x&<>ᚦ🪺\r\n", "bad\xff\x01\x80z", strings.Repeat("valid🐈/\x80", 240)}
	for i := 0; i < 750; i++ {
		var rows []listedObject
		var stamps []time.Time
		p := listBucketResult{Name: "bucket", Prefix: flavors[i%4], Delimiter: flavors[i/4%4], MaxKeys: 1000, KeyCount: i % 50, IsTruncated: i%7 == 1}
		var enc func(string) string
		if i%2 == 0 {
			enc = func(s string) string { return s }
		} else {
			enc = func(s string) string { return sigv4EncodeBytes([]byte(s)) }
			p.EncodingType = "url"
		}
		for j := 0; j < i%50; j++ {
			key := flavors[(i+j)%4]
			etag := flavors[(i+2*j)%4]
			ts := time.Date(1+i*37%9999, time.Month(1+i%12), 1+j%28, i%24, j%60, 0, 872912345, time.FixedZone("west", -3600))
			sz := int64(i*j) * -4096
			rows = append(rows, listedObject{key: key, entry: &objectEntry{etag: etag, size: sz}})
			stamps = append(stamps, ts)
			p.Contents = append(p.Contents, xmlContent{Key: enc(key), LastModified: iso8601(ts), ETag: `"` + etag + `"`, Size: sz, StorageClass: "STANDARD"})
		}
		stock, next := httptest.NewRecorder(), httptest.NewRecorder()
		writeXML(stock, http.StatusOK, p)
		p.Contents = nil
		writeListObjectsV2XMLView(next, p, rows, stamps, enc)
		if stock.Code != next.Code || stock.Header().Get("Content-Type") != next.Header().Get("Content-Type") || !bytes.Equal(stock.Body.Bytes(), next.Body.Bytes()) {
			t.Fatalf("cell %d: stock=%d candidate=%d", i, stock.Body.Len(), next.Body.Len())
		}
	}
}
