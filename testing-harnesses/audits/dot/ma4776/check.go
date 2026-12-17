package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA4776DeleteAllocationDecomposition(t *testing.T) {
	old := rootDeleteShapeMA4776
	defer func() { rootDeleteShapeMA4776 = old }()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	c := Credentials{AccessKeyID: "AKIAMA4776SIGNED", SecretAccessKey: "MA4776LocalSignedFixture1234567890"}
	srv := NewServer(s, c, "us-east-1")
	req := func(body []byte) df68Response {
		r := httptest.NewRequest(http.MethodPost, "/b?delete", bytes.NewReader(body))
		sum := sha256.Sum256(body)
		if e := signSigV4Request(r, c, "us-east-1", hex.EncodeToString(sum[:]), time.Now()); e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return df68Response{code: w.Code, hdr: w.Header(), body: w.Body.Bytes()}
	}
	for _, n := range []int{32, 1000} {
		for _, q := range []bool{false, true} {
			var b strings.Builder
			b.WriteString("<Delete>")
			if q {
				b.WriteString("<Quiet>true</Quiet>")
			}
			for i := range n {
				fmt.Fprintf(&b, "<Object><Key>absent/%04d&amp;é</Key>", i)
				if i%8 == 0 {
					b.WriteString("<VersionId>unsupported</VersionId>")
				}
				b.WriteString("</Object>")
			}
			b.WriteString("</Delete>")
			payload := []byte(b.String())
			rootDeleteShapeMA4776 = 0
			want := req(payload)
			var x deleteResultXML
			if e := xml.Unmarshal(want.body, &x); e != nil || want.code != 200 || len(x.Errors) != n/8 || (!q && len(x.Deleted) != 7*n/8) || (q && len(x.Deleted) != 0) {
				t.Fatalf("invalid fixture %d %+v %v", want.code, x, e)
			}
			arms := []int{0, 1, 2, 4, 7, 0}
			for round := range 6 {
				for k := range arms {
					arm := (round + k) % len(arms)
					rootDeleteShapeMA4776 = arms[arm]
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					for range 4 {
						got := req(payload)
						if got.code != want.code || !bytes.Equal(got.body, want.body) || !reflect.DeepEqual(got.hdr, want.hdr) {
							t.Fatal("signed mixed delete response differs", arm)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					fmt.Printf("MA4776 n=%d quiet=%t round=%d arm=%d ns=%d bytes=%d mallocs=%d\n", n, q, round, arm, ns, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
				}
			}
		}
	}
}
