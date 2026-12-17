package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA4782SignedDispatchListQuery(t *testing.T) {
	defer func() { reuseListDispatchQueryMA4782 = false }()
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("bkt"); e != nil {
		t.Fatal(e)
	}
	for i := range 96 {
		k := fmt.Sprintf("a/%03d 日本 &%%", i)
		if _, e = s.PutObject("bkt", k, []byte(k), "text/plain", nil); e != nil {
			t.Fatal(e)
		}
	}
	c := Credentials{AccessKeyID: "AKIAMA4782SIGNED", SecretAccessKey: "MA4782LocalSignedFixture1234567890"}
	srv := NewServer(s, c, "us-east-1")
	send := func(q string) df68Response {
		req := httptest.NewRequest(http.MethodGet, "/bkt?"+q, nil)
		empty := sha256.Sum256(nil)
		if e := signSigV4Request(req, c, "us-east-1", hex.EncodeToString(empty[:]), time.Now()); e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, req)
		return df68Response{code: w.Code, hdr: w.Header(), body: w.Body.Bytes()}
	}
	type scenario struct {
		label, query string
		code         int
	}
	cases := []scenario{
		{"zero", "list-type=2&max-keys=0", 200},
		{"small", "list-type=2&max-keys=8&encoding-type=url&prefix=a%2F", 200},
		{"delimiter", "list-type=2&delimiter=%2F&max-keys=9&encoding-type=url", 200},
		{"dups", "list-type=2&list-type=1&max-keys=0&max-keys=25", 200},
		{"bad-encoding", "list-type=2&encoding-type=bad", 400},
		{"bad-count", "list-type=2&max-keys=-1", 400},
		{"bad-token", "list-type=2&continuation-token=not-a-token", 400},
		{"mp-override", "list-type=2&uploads", 200},
	}
	for _, sc := range cases {
		reuseListDispatchQueryMA4782 = false
		want := send(sc.query)
		if want.code != sc.code {
			t.Fatalf("invalid control %s: status=%d body=%s", sc.label, want.code, want.body)
		}
		for r := range 6 {
			for k := range 3 {
				arm := (r + k) % 3
				reuseListDispatchQueryMA4782 = arm == 1
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				for range 48 {
					got := send(sc.query)
					if got.code != want.code || !bytes.Equal(got.body, want.body) || !reflect.DeepEqual(got.hdr, want.hdr) {
						t.Fatalf("signed query differs %s arm=%d", sc.label, arm)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&after)
				fmt.Printf("MA4782 shape=%s round=%d arm=%d ns=%d alloc=%d mallocs=%d\n", sc.label, r, arm, ns, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
			}
		}
	}
	// Go's query parser distinguishes malformed escapes from valid percent
	// literals. Keep exact fallback diagnostics for signed-preparse failures.
	for _, q := range []string{"list-type=2&bad=%xy", "list-type=2;max-keys=4", "list-type=2&prefix=" + strings.Repeat("%", 8)} {
		_, _, _, _, _, _, e := parseListObjectsV2Query(q)
		if e == nil || e.Error() != "malformed query string" {
			t.Fatal("malformed parse contract", q, e)
		}
	}
}
