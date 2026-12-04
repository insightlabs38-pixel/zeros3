package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	ma13String string
	ma13Bool   bool
	ma13Code   int
)

func ma13Open(tb testing.TB) (*Server, Credentials) {
	tb.Helper()
	s, err := OpenStore(tb.TempDir())
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { s.Close() })
	if err := s.CreateBucket("audit"); err != nil {
		tb.Fatal(err)
	}
	c := Credentials{AccessKeyID: "MA13LOCALCREDENTIAL", SecretAccessKey: "MA13-local-only-fixture-not-a-real-credential"}
	return NewServer(s, c, "us-east-1"), c
}

func ma13Sign(tb testing.TB, credentials Credentials, method, target string, content ...[]byte) *http.Request {
	tb.Helper()
	var body []byte
	if len(content) > 0 {
		body = content[0]
	}
	r := httptest.NewRequest(method, "http://localhost"+target, bytes.NewReader(body))
	r.RequestURI = target
	sum := sha256.Sum256(body)
	if err := signSigV4Request(r, credentials, "us-east-1", hex.EncodeToString(sum[:]), time.Now()); err != nil {
		tb.Fatal(err)
	}
	return r
}

const ma13ListRich = "/audit?list-type=2&prefix=src%2F&delimiter=%2F&encoding-type=url&max-keys=13&ignored=ordinary%20sdk%20context&ignored=second&region=us-east-1"

func BenchmarkMA13Composite(b *testing.B) {
	for _, size := range []int{4, 20, 32} {
		algo := map[int]checksumAlgo{4: checksumCRC32, 20: checksumSHA1, 32: checksumSHA256}[size]
		input := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, size))
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma13Bool = isMultipartChecksum(input, "127", algo)
			}
			if !ma13Bool {
				b.Fatal("expected composite")
			}
		})
	}
}

func BenchmarkMA13Cursor(b *testing.B) {
	for _, n := range []int{12, 94, 240, 1000} {
		key := strings.Repeat("x", n-8) + "+résumé"
		token := encodeContinuationToken(key)
		b.Run(fmt.Sprintf("encode-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma13String = encodeContinuationToken(key)
			}
			if ma13String != token {
				b.Fatal("changed token")
			}
		})
		b.Run(fmt.Sprintf("decode-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma13String, _ = decodeContinuationToken(token)
			}
			if ma13String != key {
				b.Fatal("changed cursor")
			}
		})
	}
}

func BenchmarkMA13List(b *testing.B) {
	s, c := ma13Open(b)
	for _, sub := range []struct{ name, target string }{
		{"page-min", "/audit?list-type=2&max-keys=0"},
		{"page-rich", ma13ListRich},
	} {
		r := ma13Sign(b, c, http.MethodGet, sub.target)
		b.Run(sub.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				ma13Code = w.Code
			}
			if ma13Code != 200 {
				b.Fatal(ma13Code)
			}
		})
	}
}

func ma13DeleteBody(n, skipModulo int, quiet bool) []byte {
	var body strings.Builder
	body.WriteString("<Delete>")
	if quiet {
		body.WriteString("<Quiet>true</Quiet>")
	}
	for i := range n {
		fmt.Fprintf(&body, "<Object><Key>examples/%04d.txt</Key>", i)
		if skipModulo != 0 && i%skipModulo == 0 {
			body.WriteString("<VersionId>elsewhere</VersionId>")
		} else if i%4 == 1 {
			body.WriteString("<VersionId>null</VersionId>")
		}
		body.WriteString("</Object>")
	}
	body.WriteString("</Delete>")
	return []byte(body.String())
}

func BenchmarkMA13Delete(b *testing.B) {
	s, _ := ma13Open(b)
	for _, c := range []struct{ n, mod int }{{8, 0}, {256, 0}, {1000, 3}, {1000, 1}} {
		body := ma13DeleteBody(c.n, c.mod, true)
		b.Run(fmt.Sprintf("%d/mod%d", c.n, c.mod), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.handleDeleteObjects(w, "audit", body)
				ma13Code = w.Code
			}
			if ma13Code != 200 {
				b.Fatal(ma13Code)
			}
		})
	}
}

func ma13Revision(i int) verifiedReplayRevision {
	return verifiedReplayRevision{key: "stable-name", cacheEpoch: uint64(i)}
}

func BenchmarkMA13Verified(b *testing.B) {
	for _, name := range []string{"count-full", "bytes-full-pinned", "all-pinned", "priced"} {
		b.Run(name, func(b *testing.B) {
			data := make([]byte, 1024)
			c := newVerifiedBodyCache(256 << 10)
			if name == "bytes-full-pinned" {
				c.limit = 64 << 10
			}
			var price func(verifiedReplayRevision, int64, int) float64
			if name == "priced" {
				price = func(_ verifiedReplayRevision, build int64, _ int) float64 { return float64(build) }
			}
			goal := min(c.limit/len(data), 128)
			for i := range goal {
				c.clock++
				c.putLocked(ma13Revision(i), data, 1, price)
				if (name == "bytes-full-pinned" && i%4 == 0) || name == "all-pinned" {
					c.cache[ma13Revision(i)].refs = 1
				}
			}
			b.ReportAllocs()
			i := goal
			for b.Loop() {
				i++
				c.clock++
				c.putLocked(ma13Revision(i), data, int64(i), price)
			}
			if len(c.cache) != goal {
				b.Fatal("bad cache accounting", len(c.cache), goal)
			}
		})
	}
}

func TestMA13Composite(t *testing.T) {
	reference := func(txt, parts string, algo checksumAlgo) bool {
		p, e := base64.StdEncoding.DecodeString(txt)
		n, f := strconv.Atoi(parts)
		return e == nil && len(p) == algo.size() && f == nil && n >= 1 && n <= maxPartNumber && strconv.Itoa(n) == parts
	}
	for algo := checksumNone; algo <= checksumSHA256; algo++ {
		txt := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{93}, algo.size()))
		for _, forms := range []string{txt, "\n" + txt + "\r\n", txt + strings.Repeat("\r\n", 50), "", "abc", txt + "x"} {
			for _, part := range []string{"", "0", "001", "1", "9", "10", "127", "9999", "10000", "10001", "010000", "+1", "-1", "1_3", " 3", "3 ", "999999999999999999999"} {
				if got, want := isMultipartChecksum(forms, part, algo), reference(forms, part, algo); got != want {
					t.Fatalf("%d %q: %v != %v", algo, part, got, want)
				}
			}
		}
	}
}

func TestMA13Cursor(t *testing.T) {
	for n := range 1400 {
		raw := make([]byte, n)
		for i := range raw {
			raw[i] = byte((17*i + n) % 256)
		}
		k := string(raw)
		token := encodeContinuationToken(k)
		want := base64.RawURLEncoding.EncodeToString([]byte(continuationTokenVersion + k))
		if token != want {
			t.Fatal(n, "changed token")
		}
		d, err := decodeContinuationToken(token)
		if d != k || err != nil {
			t.Fatal(n, "changed cursor", err)
		}
	}
	for _, c := range []struct{ token, error string }{
		{"a", "invalid continuation token"},
		{base64.RawURLEncoding.EncodeToString([]byte("other-version:key")), "unsupported or corrupt continuation token"},
	} {
		if _, e := decodeContinuationToken(c.token); e == nil || e.Error() != c.error {
			t.Fatalf("%v: %v", c, e)
		}
	}
}

func TestMA13SignedList(t *testing.T) {
	s, c := ma13Open(t)
	for _, key := range []string{"src/01 & a", "src/02 + é", "src/group/b"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, ma13Sign(t, c, http.MethodPut, "/audit/"+url.PathEscape(key), []byte("contents")))
		if w.Code != http.StatusOK {
			t.Fatalf("put %s: %d %s", key, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct {
		url, text string
		code      int
	}{
		{ma13ListRich, "src%2F01%20%26%20a", 200},
		{"/audit?list-type=2&max-keys=1", "<NextContinuationToken>", 200},
		{"/audit?list-type=2&list-type=1", "<Key>src/01 &amp; a</Key>", 200},
		{"/audit?list-type=2&continuation-token=" + encodeContinuationToken("src/01 & a"), "src/02 + é", 200},
		{"/audit?list-type=2&max-keys=0", "<KeyCount>0</KeyCount>", 200},
		{"/audit?list-type=2&encoding-type=text", "invalid encoding-type", 400},
		{"/audit?list-type=1", "only list-type=2", 400},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, ma13Sign(t, c, http.MethodGet, tc.url))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.text) {
			t.Fatalf("%s -> %d %s", tc.url, w.Code, w.Body.String())
		}
	}
}

func TestMA13Verified(t *testing.T) {
	c := newVerifiedBodyCache(120)
	put := func(id, n int, price func(verifiedReplayRevision, int64, int) float64) {
		c.clock++
		c.putLocked(ma13Revision(id), make([]byte, n), int64(id), price)
	}
	put(1, 30, nil)
	put(2, 30, nil)
	put(3, 30, nil)
	c.cache[ma13Revision(1)].refs = 1
	put(4, 35, nil) // needs five; remove oldest unpinned exactly once
	if c.cache[ma13Revision(2)] != nil || c.cache[ma13Revision(1)] == nil || c.size != 95 || c.stats.Evicted != 1 {
		t.Fatal(c.stats, c.size)
	}
	put(5, 85, nil) // needs two unpinned copies, preserving pinned oldest
	if len(c.cache) != 2 || c.size != 115 || c.stats.Evicted != 3 {
		t.Fatal(c.stats, c.size)
	}
	c.cache[ma13Revision(5)].refs = 1
	put(6, 30, nil)
	if len(c.cache) != 2 || c.stats.Refused != 1 || c.size != 115 {
		t.Fatal(c.stats, c.size)
	}
	c.cache[ma13Revision(5)].refs = 0
	put(7, 10, func(k verifiedReplayRevision, _ int64, _ int) float64 {
		if k.cacheEpoch == 7 {
			return 0
		}
		return 1
	})
	if len(c.cache) != 2 || c.stats.Refused != 2 || c.size != 115 {
		t.Fatal(c.stats, c.size)
	}
}
