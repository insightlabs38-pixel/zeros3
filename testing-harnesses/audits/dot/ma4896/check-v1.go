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
	"slices"
	"strings"
	"testing"
)

type ma4896Stream struct {
	pattern []byte
	rem     int64
	i       int
}

func (r *ma4896Stream) Read(p []byte) (int, error) {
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
func TestMA4896SignedLengthBoundary(t *testing.T) {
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
				in, e := s.ingestStream(&ma4896Stream{pattern: block, rem: size}, true, ingestOptions{size: size, overlapFlush: true})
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
			var auth *authRecord
			if s.authMay() {
				digest, err := decodeHexSHA256(man.ObjectSHA256)
				mustOK(t, err)
				rec, err := s.authLoad(digest)
				if err == nil && rec != nil && rec.Size == man.TotalLength {
					auth = rec
				}
			}
			reference, e := json.Marshal(syncObjectDescriptor{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
				Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: key, VersionID: entry.manifestUUID, ObjectSHA256: man.ObjectSHA256, Authoritative: auth != nil,
				Size: entry.size, ETag: entry.etag, ContentType: entry.contentType, Metadata: map[string]string{"special": "é<&"}, Chunks: routeRefs})
			mustOK(t, e)
			if (len(man.Chunks) >= minCompactSyncDescribeChunks) != (size >= 128<<20) || size == 16<<20 && len(reference) <= 8192 {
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
					short, err := c.signAndDoStream(t.Context(), http.MethodGet, path, nil, nil)
					mustOK(t, err)
					if short.StatusCode != http.StatusOK || short.ContentLength != int64(len(reference)) {
						t.Fatal("wrong stream headers")
					}
					var prefix [257]byte
					_, err = io.ReadFull(short.Body, prefix[:])
					_ = short.Body.Close()
					mustOK(t, err)
					if !bytes.Equal(prefix[:], reference[:len(prefix)]) {
						t.Fatal("wrong stream prefix")
					}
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
				if size >= 128<<20 {
					res, body, e = c.signAndDo(t.Context(), http.MethodGet, path+"&closure=1", nil, nil)
					mustOK(t, e)
					var desc syncObjectDescriptor
					mustOK(t, json.Unmarshal(body, &desc))
					components := man.Chunks
					if auth != nil {
						var err error
						components, err = s.authRecordChunks(auth)
						mustOK(t, err)
					}
					want := make([]string, 0, min(len(components), maxAuthAdvertisedComponents))
					for _, chunk := range components[:min(len(components), maxAuthAdvertisedComponents)] {
						sum, err := decodeHexSHA256(chunk.SHA256)
						mustOK(t, err)
						if size, err := s.casStat(sum); err == nil && size == chunk.Length {
							want = append(want, chunk.SHA256)
						}
					}
					desc.AuthorityComponents = nil
					exact, e := json.Marshal(desc)
					mustOK(t, e)
					if res.StatusCode != 200 || res.ContentLength != -1 || !bytes.Equal(exact, reference) {
						t.Fatal("closure did not use original response")
					}
					mustOK(t, json.Unmarshal(body, &desc))
					if !slices.Equal(desc.AuthorityComponents, want) {
						t.Fatal("closure lost held chunks")
					}
				}
				t.Logf("MA4896 proto=%d size=%d JSON=%d declared=%d", res.ProtoMajor, size, len(body), res.ContentLength)
			}
			if size >= 128<<20 {
				// The native batch caller still captures the typed v1 reply
				// and serializes its own envelope, not the compact wire writer.
				req, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: []nativeBatchObject{{Bucket: "b", Key: key}, {Bucket: "b", Key: "does-not-exist"}}})
				mustOK(t, e)
				missing, e := json.Marshal(syncErrorBody{Code: "NoSuchKey", Message: "the specified key does not exist"})
				mustOK(t, e)
				wantBatch, e := json.Marshal(nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: []nativeBatchItem{{Status: 200, Body: reference}, {Status: 404, Body: missing}}})
				mustOK(t, e)
				for _, c := range []syncClientConfig{cfg, h2} {
					r, b, e := c.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
					mustOK(t, e)
					if r.StatusCode != 200 || r.ContentLength != int64(len(wantBatch)) || !bytes.Equal(b, wantBatch) {
						t.Fatal("native batch encoding changed")
					}
				}
				func() {
					defer s.beginOp()()
					in, e := s.ingestStream(bytes.NewReader([]byte("replacement")), true, ingestOptions{size: 11})
					mustOK(t, e)
					_, e = s.commitIngested("b", key, in, "text/plain", nil, putCondition{})
					mustOK(t, e)
				}()
				rows, _, e := s.ListVersions("b", key)
				mustOK(t, e)
				if len(rows) != 1 {
					t.Fatal("missing retained control")
				}
				var retired syncObjectDescriptor
				mustOK(t, json.Unmarshal(reference, &retired))
				retired.RetainedVersion = rows[0].versionID
				want, e := json.Marshal(retired)
				mustOK(t, e)
				for i, c := range []syncClientConfig{cfg, h2} {
					r, body, e := c.signAndDo(t.Context(), http.MethodGet, path+"&retained-version="+url.QueryEscape(retired.RetainedVersion), nil, nil)
					mustOK(t, e)
					if r.StatusCode != 200 || r.ContentLength != -1 || r.ProtoMajor != i+1 || !bytes.Equal(body, want) {
						t.Fatal("retained description changed")
					}
					t.Logf("MA4896 retained proto=%d bytes=%d", r.ProtoMajor, len(body))
				}
			}
		})
	}
}

type ma4896Writer struct {
	headers               http.Header
	status, calls, failAt int
	short                 bool
	bytes.Buffer
}

func (w *ma4896Writer) Header() http.Header {
	if w.headers == nil {
		w.headers = make(http.Header)
	}
	return w.headers
}
func (w *ma4896Writer) WriteHeader(n int) {
	if w.status != 0 {
		panic("redundant write header")
	}
	w.status = n
}
func (w *ma4896Writer) Write(p []byte) (int, error) {
	if len(p) > compactSyncDescribeBuffer {
		panic("writer exceeded its buffer")
	}
	w.calls++
	if w.calls == w.failAt {
		if w.short {
			return w.Buffer.Write(p[:len(p)/2])
		}
		return 0, io.ErrClosedPipe
	}
	return w.Buffer.Write(p)
}

func TestMA4896BoundedWriterAndRefusal(t *testing.T) {
	const count = minCompactSyncDescribeChunks + 111
	var sm servedManifest
	sm.sums = genRandomBytes(3764, count*32)
	reply := syncObjectDescriptor{Metadata: map[string]string{"é<&": "\t-\n<>&"}, Key: "escaped\n<>&"}
	sm.ends = make([]int64, count)
	for i := range sm.ends {
		sm.ends[i] = sm.start(i) + int64(i%8)*(1<<31) + (int64(i) % 111)
	}
	want := reply
	want.Chunks = make([]syncChunkDescriptor, count)
	for i, r := range sm.manifest().Chunks {
		want.Chunks[i] = syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length}
	}
	stock, err := json.Marshal(want)
	mustOK(t, err)
	var w ma4896Writer
	if !writeCompactSyncDescribe(&w, reply, &sm) || w.calls < 3 || w.status != 200 ||
		w.Header().Get("Content-Length") != fmt.Sprint(len(stock)) || !bytes.Equal(w.Bytes(), stock) {
		t.Fatal("bounded direct response differed")
	}
	for _, short := range []bool{false, true} {
		for _, cut := range []int{1, 2, w.calls} {
			f := ma4896Writer{failAt: cut, short: short}
			if !writeCompactSyncDescribe(&f, reply, &sm) || f.calls != cut || !bytes.HasPrefix(stock, f.Bytes()) {
				t.Fatal("continued or retried a partially written response")
			}
		}
	}
	for _, refusal := range []struct {
		h syncObjectDescriptor
		m *servedManifest
	}{
		{reply, &servedManifest{}},
		{syncObjectDescriptor{Key: strings.Repeat("<", 6000)}, &sm},
		// Only length is consulted in the sizing pass. Assert an over-limit
		// description never touches the writer or enters the emission pass.
		{reply, &servedManifest{ends: make([]int64, maxPeerResponseBytes/80)}},
	} {
		var f ma4896Writer
		if writeCompactSyncDescribe(&f, refusal.h, refusal.m) || f.calls != 0 || f.status != 0 || len(f.headers) != 0 {
			t.Fatal("refusal wrote headers or body")
		}
	}
}
