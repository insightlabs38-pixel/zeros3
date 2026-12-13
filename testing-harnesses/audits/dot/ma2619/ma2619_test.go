package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma2619Body struct {
	io.ReadCloser
	n *atomic.Int64
}

func (b ma2619Body) Read(p []byte) (int, error) {
	n, e := b.ReadCloser.Read(p)
	b.n.Add(int64(n))
	return n, e
}

type ma2619Readout struct {
	next                    http.RoundTripper
	requests, success, body atomic.Int64
}

func (m *ma2619Readout) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path != zeros3AuthExportPath {
		return m.next.RoundTrip(r)
	}
	m.requests.Add(1)
	response, e := m.next.RoundTrip(r)
	if e == nil && response.StatusCode == http.StatusOK {
		m.success.Add(1)
		response.Body = ma2619Body{response.Body, &m.body}
	}
	return response, e
}
func TestMA2619AuthorityActualSourceWire(t *testing.T) {
	src, cur, newDest := df88AuthNamespace(t, 3)
	for _, suffix := range []string{"copy1", "copy2", "copy3"} {
		key := "cur/c00" + suffix
		cur[key] = cur["cur/c00"]
		src.put(key, cur[key])
	}
	old := authReplLookahead
	t.Cleanup(func() { authReplLookahead = old })
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	for _, base := range []bool{false, true} {
		var expected syncStats
var looked [2][3]int64
		for rep := range 3 {
			for j := range 2 {
				arm := (j + rep) % 2
				t.Run(fmt.Sprintf("base%t/%d/%d", base, rep, arm), func(t *testing.T) {
					authReplLookahead = []int{1, 4}[arm]
					dst := newDest(base)
					before := map[string]int{}
					for k := range cur {
						before[k] = df88Versions(dst.s, k)
					}
					source := httptest.NewServer(NewServer(src.s, creds, defaultRegion))
					defer source.Close()
					c := source.Client()
					tr := c.Transport
					if tr == nil {
						tr = http.DefaultTransport
					}
					read := &ma2619Readout{next: tr}
					c.Transport = read
					var mu sync.Mutex
					var imports []string
					inner := NewServer(dst.s, creds, defaultRegion)
					dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.URL.Path == zeros3AuthImportPath {
							data, e := io.ReadAll(r.Body)
							if e != nil || len(data) < 4 {
								t.Error("unreadable import", e)
								return
							}
							n := int(binary.BigEndian.Uint32(data[:4]))
							var head authImportRequest
							if n > len(data)-4 || json.Unmarshal(data[4:4+n], &head) != nil {
								t.Error("unreadable native import header")
								return
							}
							mu.Lock()
							imports = append(imports, head.Key)
							mu.Unlock()
							r.Body = io.NopCloser(bytes.NewReader(data))
						}
						inner.ServeHTTP(w, r)
					}))
					defer dest.Close()
					started := time.Now()
					out, e := replicateNamespace(namespaceReplicateConfig{
						Source:       syncClientConfig{Endpoint: source.URL, HTTPClient: c, Bucket: "b", Creds: creds, Region: defaultRegion},
						Dest:         syncClientConfig{Endpoint: dest.URL, HTTPClient: dest.Client(), Bucket: "b", Creds: creds, Region: defaultRegion},
						SourcePrefix: "cur", DestPrefix: "cur", PreferAuthority: true, NativeBatch: true,
					})
					elapsed := time.Since(started)
					mustOK(t, e)
					if !out.OK() || out.Replicated != len(cur) || !slices.IsSorted(imports) {
						t.Fatalf("wrong exact namespace outcome: %+v imports=%v", out, imports)
					}
					for k, want := range cur {
						_, body, e := dst.s.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(body, want) || df88Versions(dst.s, k) != before[k]+1 {
							t.Fatal("content or publication changed", k)
						}
					}
					if expected.LogicalBytes == 0 {
						expected = out.Stats
					} else if out.Stats != expected {
						t.Fatalf("reported stats changed %+v vs %+v", out.Stats, expected)
					}
					looked[arm]=[3]int64{read.requests.Load(),read.success.Load(),read.body.Load()}
				t.Logf("MA2619 bases=%t rep=%d width=%d exports=%d export_ok=%d source_bytes=%d imports=%d import_bytes=%d reported_probe=%d elapsed_ns=%d", base, rep, authReplLookahead, read.requests.Load(), read.success.Load(), read.body.Load(), len(imports), out.Stats.AuthorityBytes, out.Stats.AuthorityProbeBytes, elapsed.Nanoseconds())
				})
			}
			if looked[0] != looked[1] {
				t.Errorf("following aliases sent more source wire after ordered admission: %v",looked)
			}
		}
	}
}
