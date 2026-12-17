package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"syscall"
	"testing"
	"time"
)

var ma4854Sink []byte

func ma4854CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4854KnownPeerReplies(t *testing.T) {
	old := knownBufferedMA4854.Load()
	defer func() { knownBufferedMA4854.Store(old); ma4854Sink = nil }()
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	_, err := s.PutObject("b", "small", []byte("ordinary small object"), "text/plain", nil)
	mustOK(t, err)
	// Reuse one deterministic 256 KiB block so storage remains bounded
	// while CDC and the signed describe path see a real 64 MiB object.
	large := bytes.Repeat(genRandomBytes(170, 256<<10), 256)
	_, err = s.PutObject("b", "wide", large, "application/octet-stream", nil)
	mustOK(t, err)
	large = nil
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint = tls.URL
	cfg.HTTPClient = tls.Client()
	makeNeg := func(n int) []byte {
		q := syncNegotiateRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm}
		for i := range n {
			d := sha256.Sum256([]byte(fmt.Sprintf("missing catalogue chunk %d", i)))
			q.Chunks = append(q.Chunks, syncChunkDescriptor{SHA256: hex.EncodeToString(d[:]), Length: 1024})
		}
		b, e := json.Marshal(q)
		mustOK(t, e)
		return b
	}
	for _, item := range []struct {
		name, method, path string
		query              []byte
		wide               bool
		status             int
	}{
		{"describe-small", http.MethodGet, zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {"small"}}).Encode(), nil, false, 200},
		{"describe-wide", http.MethodGet, zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {"wide"}}).Encode(), nil, true, 200},
		{"negotiate-small", http.MethodPost, zeros3SyncNegotiatePath, makeNeg(4), false, 200},
		{"negotiate-wide", http.MethodPost, zeros3SyncNegotiatePath, makeNeg(maxSyncBatchDescriptors), true, 200},
		{"bad-negotiate", http.MethodPost, zeros3SyncNegotiatePath, []byte("{"), false, 400},
	} {
		t.Run(item.name, func(t *testing.T) {
			knownBufferedMA4854.Store(false)
			d, b, e := cfg.signAndDo(t.Context(), item.method, item.path, item.query, nil)
			mustOK(t, e)
			if d.ProtoMajor != 2 || d.StatusCode != item.status || (len(b) >= 8192) != item.wide {
				t.Fatalf("wanted fixture: HTTP %d proto=%s bytes=%d", d.StatusCode, d.Proto, len(b))
			}
			bytesReply := len(b)
			want := sha256.Sum256(b)
			baselineLen := d.ContentLength
			if item.wide && baselineLen != -1 {
				t.Fatal("expected wide stock body to be undeclared")
			}
			if item.name == "describe-wide" {
				var got syncObjectDescriptor
				mustOK(t, json.Unmarshal(b, &got))
				if got.Size != 64<<20 || len(got.Chunks) < 100 {
					t.Fatalf("unexpected real descriptor size=%d chunks=%d", got.Size, len(got.Chunks))
				}
				t.Logf("MA4854 actual wide object chunk references=%d", len(got.Chunks))
			}
			for r := range 3 {
				for j := range 3 {
					arm := (r + j) % 3
					knownBufferedMA4854.Store(arm == 1)
					ma4854Sink = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, begin := ma4854CPU(t), time.Now()
					resp, data, err := cfg.signAndDo(t.Context(), item.method, item.path, item.query, nil)
					ns := time.Since(begin).Nanoseconds()
					cpu = ma4854CPU(t) - cpu
					if err != nil || resp.ProtoMajor != 2 || resp.StatusCode != item.status {
						t.Fatalf("signed fixture %v %v", resp, err)
					}
					ma4854Sink = data
					runtime.ReadMemStats(&b)
					expect := baselineLen
					if item.wide && arm == 1 {
						expect = int64(bytesReply)
					}
					if resp.ContentLength != expect || sha256.Sum256(data) != want {
						t.Fatal("signed header/body changed unexpectedly")
					}
					t.Logf("MA4854 case=%s round=%d arm=%d n=%d alloc=%d cpu_ns=%d ns=%d", item.name, r, arm, bytesReply, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
			if item.wide {
				for _, known := range []bool{false, true} {
					knownBufferedMA4854.Store(known)
					out, body, err := cfg.signAndDoLimit(t.Context(), item.method, item.path, item.query, nil, int64(bytesReply-1))
					if !errors.Is(err, errPeerResponseTooLarge) || out != nil || body != nil {
						t.Fatalf("low-bound refusal changed known=%v err=%v", known, err)
					}
				}
			}
		})
	}
}
