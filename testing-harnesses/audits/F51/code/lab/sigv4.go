package main

// Minimal AWS SigV4 header signing for a loopback ZeroS3 lab server (research client only).
// Copied unchanged from audit F50 code/lab/sigv4.go (fc6aa78da).

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type signer struct{ ak, sk, region string }

func hmacSHA(k []byte, s string) []byte { h := hmac.New(sha256.New, k); h.Write([]byte(s)); return h.Sum(nil) }

func uriEncode(s string, slash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' || (c == '/' && !slash) {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}

func (s signer) sign(req *http.Request, body []byte) { s.signPayload(req, body, false) }

// signPayload (F51): unsigned=true signs "UNSIGNED-PAYLOAD" instead of hashing the body, so a
// lab client does not spend host CPU hashing bodies the server hashes anyway.
func (s signer) signPayload(req *http.Request, body []byte, unsigned bool) {
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	var phx string
	if unsigned {
		phx = "UNSIGNED-PAYLOAD"
	} else {
		ph := sha256.Sum256(body)
		phx = hex.EncodeToString(ph[:])
	}
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", phx)
	// canonical query
	q := req.URL.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var cq []string
	for _, k := range keys {
		vs := q[k]
		sort.Strings(vs)
		for _, v := range vs {
			cq = append(cq, uriEncode(k, true)+"="+uriEncode(v, true))
		}
	}
	hdrs := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	for k := range req.Header {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-amz-") && lk != "x-amz-date" && lk != "x-amz-content-sha256" {
			hdrs = append(hdrs, lk)
		}
	}
	sort.Strings(hdrs)
	var ch strings.Builder
	for _, h := range hdrs {
		v := req.Header.Get(h)
		if h == "host" {
			v = req.URL.Host
		}
		ch.WriteString(h + ":" + strings.TrimSpace(v) + "\n")
	}
	path := req.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	creq := req.Method + "\n" + path + "\n" + strings.Join(cq, "&") + "\n" + ch.String() + "\n" + strings.Join(hdrs, ";") + "\n" + phx
	cr := sha256.Sum256([]byte(creq))
	scope := day + "/" + s.region + "/s3/aws4_request"
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(cr[:])
	k := hmacSHA([]byte("AWS4"+s.sk), day)
	k = hmacSHA(k, s.region)
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(k, sts))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.ak+"/"+scope+", SignedHeaders="+strings.Join(hdrs, ";")+", Signature="+sig)
}

func objPath(bucket, key string) string { return "/" + bucket + "/" + uriEncode(key, false) }

var _ = url.QueryEscape
