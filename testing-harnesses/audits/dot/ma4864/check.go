package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma4864Repeat struct {
	buf  []byte
	left int64
	at   int
}

func (r *ma4864Repeat) Read(p []byte) (int, error) {
	if r.left == 0 {
		return 0, io.EOF
	}
	n := int(min(int64(len(p)), r.left))
	for done := 0; done < n; {
		x := copy(p[done:n], r.buf[r.at:])
		done += x
		r.at = (r.at + x) % len(r.buf)
	}
	r.left -= int64(n)
	return n, nil
}

var ma4864Hold []byte

func ma4864CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4864SignedChunkViews(t *testing.T) {
	old := borrowDescriptorChunksMA4864.Load()
	defer func() { borrowDescriptorChunksMA4864.Store(old); ma4864Hold = nil }()
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint = tls.URL
	cfg.HTTPClient = tls.Client()
	_, err := s.PutObject("b", "empty", nil, "text/plain", nil)
	mustOK(t, err)
	_, err = s.PutObject("b", "small", []byte("small verified"), "text/plain", nil)
	mustOK(t, err)
	const large = int64(256 << 20)
	key := "wide-%-é"
	var original *objectEntry
	func() {
		defer s.beginOp()()
		stream := &ma4864Repeat{buf: genRandomBytes(1327, 256<<10), left: large}
		ing, e := s.ingestStream(stream, true, ingestOptions{size: large, overlapFlush: true})
		mustOK(t, e)
		original, e = s.commitIngested("b", key, ing, "application/octet-stream", map[string]string{"special": "é<&"}, putCondition{})
		mustOK(t, e)
	}()
	makeLive := func(k, version string) string {
		q := url.Values{"bucket": {"b"}, "key": {k}}
		if version != "" {
			q.Set("retained-version", version)
		}
		return zeros3SyncObjectPath + "?" + q.Encode()
	}
	makeSnap := func(id, k, session string) string {
		q := url.Values{"id": {id}, "key": {k}}
		if session != "" {
			q.Set("session", session)
		}
		return zeros3SnapshotObjectPath + "?" + q.Encode()
	}
	describe := func(n, path string, expectedSize int64, wide bool) {
		t.Run(n, func(t *testing.T) {
			borrowDescriptorChunksMA4864.Store(false)
			resp, ref, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			mustOK(t, e)
			if resp.StatusCode != 200 || resp.ProtoMajor != 2 {
				t.Fatalf("unexpected route status %v", resp)
			}
			var d syncObjectDescriptor
			mustOK(t, json.Unmarshal(ref, &d))
			if d.Size != expectedSize || d.Chunks == nil || (wide && len(d.Chunks) < 1024) {
				t.Fatalf("unexpected descriptor size=%d chunks=%d", d.Size, len(d.Chunks))
			}
			if wide {
				seen := map[string]bool{}
				for _, c := range d.Chunks {
					seen[c.SHA256] = true
				}
				if len(seen) >= len(d.Chunks) {
					t.Fatal("missing repeated ordered chunks")
				}
			}
			sha := sha256.Sum256(ref)
			for r := range 3 {
				for j := range 3 {
					arm := (r + j) % 3
					borrowDescriptorChunksMA4864.Store(arm == 1)
					ma4864Hold = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := ma4864CPU(t), time.Now()
					out, body, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
					ns := time.Since(start).Nanoseconds()
					cpu = ma4864CPU(t) - cpu
					if err != nil || out.StatusCode != 200 || out.ProtoMajor != 2 {
						t.Fatalf("signed request failed %v %v", out, err)
					}
					ma4864Hold = body
					runtime.ReadMemStats(&b)
					if sha256.Sum256(body) != sha || !bytes.Equal(body, ref) || out.ContentLength != resp.ContentLength {
						t.Fatal("exact descriptor bytes or framing changed")
					}
					t.Logf("MA4864 %s r=%d arm=%d refs=%d alloc=%d cpu_ns=%d ns=%d", n, r, arm, len(d.Chunks), b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
	describe("empty", makeLive("empty", ""), 0, false)
	describe("small", makeLive("small", ""), 14, false)
	describe("live", makeLive(key, ""), large, true)
	entries, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: entries}))
	_, err = s.PutObject("b", key, []byte("new current"), "text/plain", nil)
	mustOK(t, err)
	items, err := s.histFind("b", key)
	mustOK(t, err)
	var version string
	for _, x := range items {
		if x.manifestUUID == original.manifestUUID {
			version = x.versionID
			break
		}
	}
	if version == "" {
		t.Fatal("old manifest missing from retained history")
	}
	describe("retained", makeLive(key, version), large, true)
	describe("snapshot", makeSnap(id, key, ""), large, true)
	token := openSnapshotSession(cfg, id)
	if token == "" {
		t.Fatal("expected real snapshot session")
	}
	defer closeSnapshotSession(cfg, token)
	describe("session", makeSnap(id, key, token), large, true)
}
