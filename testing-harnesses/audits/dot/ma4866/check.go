package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type ma4866Stream struct {
	pattern []byte
	rem     int64
	i       int
}

func (r *ma4866Stream) Read(p []byte) (int, error) {
	if r.rem == 0 {
		return 0, io.EOF
	}
	n := int(min(r.rem, int64(len(p))))
	for a := 0; a < n; {
		w := copy(p[a:n], r.pattern[r.i:])
		a += w
		r.i = (r.i + w) % len(r.pattern)
	}
	r.rem -= int64(n)
	return n, nil
}
func TestMA4866SignedLengthBoundary(t *testing.T) {
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	h2 := cfg
	h2.Endpoint, h2.HTTPClient = tls.URL, tls.Client()
	block := genRandomBytes(1979, 256<<10)
	for _, size := range []int64{0, 16 << 20, 128 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			key := fmt.Sprintf("bodies/%%/%d", size)
			func() {
				defer s.beginOp()()
				in, e := s.ingestStream(&ma4866Stream{pattern: block, rem: size}, true, ingestOptions{size: size, overlapFlush: true})
				mustOK(t, e)
				_, e = s.commitIngested("b", key, in, "application/octet-stream", map[string]string{"special": "é<&"}, putCondition{})
				mustOK(t, e)
			}()
			entry, man, e := s.HeadObject("b", key)
			mustOK(t, e)
			var routeRefs = make([]syncChunkDescriptor, len(man.Chunks))
			for i, c := range man.Chunks {
				routeRefs[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
			}
			reference, e := json.Marshal(syncObjectDescriptor{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
				Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: key, VersionID: entry.manifestUUID, ObjectSHA256: man.ObjectSHA256,
				Size: entry.size, ETag: entry.etag, ContentType: entry.contentType, Metadata: map[string]string{"special": "é<&"}, Chunks: routeRefs})
			mustOK(t, e)
			if (len(reference) >= 64<<10) != (size >= 128<<20) || size == 16<<20 && len(reference) <= 8192 {
				t.Fatalf("bad threshold fixture: size=%d JSON=%d", size, len(reference))
			}
			path := zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {key}}).Encode()
			for i, c := range []syncClientConfig{cfg, h2} {
				res, body, e := c.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
				mustOK(t, e)
				if res.StatusCode != 200 || res.ProtoMajor != i+1 || !bytes.Equal(body, reference) {
					t.Fatalf("exact body changed: proto=%d status=%d", res.ProtoMajor, res.StatusCode)
				}
				if size >= 128<<20 {
					if res.ContentLength != int64(len(reference)) {
						t.Fatal("wide reply did not declare exact length")
					}
					out, got, err := c.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, int64(len(reference)-1))
					if !errors.Is(err, errPeerResponseTooLarge) || out != nil || got != nil {
						t.Fatalf("lower reader bound changed: %v", err)
					}
				} else if size == 16<<20 && res.ContentLength != -1 {
					t.Fatal("short wide-like framing changed")
				}
				t.Logf("MA4866 proto=%d size=%d JSON=%d declared=%d", res.ProtoMajor, size, len(body), res.ContentLength)
			}
		})
	}
}
