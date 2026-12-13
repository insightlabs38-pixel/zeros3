package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMA2664SignedPackHoldout(t *testing.T) {
	oldCache, oldGap, oldAdaptive, oldAhead := remoteCacheBytes, remoteGapBytes, remoteAdaptive, remoteReadahead
	t.Cleanup(func() {
		remoteCacheBytes, remoteGapBytes, remoteAdaptive, remoteReadahead = oldCache, oldGap, oldAdaptive, oldAhead
	})
	remoteAdaptive = true
	for _, fixture := range []struct{ name, path string }{
		{"curl", os.Getenv("MA2664_CURL")}, {"nginx", os.Getenv("MA2664_NGINX")},
	} {
		data, err := os.ReadFile(fixture.path)
		mustOK(t, err)
		for _, cache := range []int64{128 << 10, 512 << 10} {
			t.Run(fmt.Sprintf("%s_cache%d", fixture.name, cache>>10), func(t *testing.T) {
				remoteCacheBytes = cache
				destination := newDF22Remote(t)
				root := filepath.Join(t.TempDir(), "archive")
				initial, err := OpenStore(root)
				mustOK(t, err)
				defer initial.Close()
				mustOK(t, initial.CreateBucket("b"))
				_, err = initial.PutObject("b", "archive", data, "application/octet-stream", nil)
				mustOK(t, err)
				mustOK(t, initial.Close())
				_, err = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, err)
				mustOK(t, RemoteInit(root, remoteConfig{Endpoint: destination.url, Bucket: destination.bucket, Prefix: "holdout", Region: "us-east-1"}))
				s, err := OpenStore(root)
				mustOK(t, err)
				defer s.Close()
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				rep, err := s.remoteOffload(opt)
				mustOK(t, err)
				if rep.Packs == 0 {
					t.Fatal("fixture did not offload a pack")
				}
				rs, err := remoteStoreFor(root)
				mustOK(t, err)
				_, m, err := s.HeadObject("b", "archive")
				mustOK(t, err)
				if len(m.Chunks) < 6 {
					t.Fatal("fixture did not yield enough CDC boundaries")
				}
				cred := Credentials{AccessKeyID: "AKIAMA2664HOLDOUT001", SecretAccessKey: "MA2664HoldoutSecretForLoopbackOnly012345"}
				signer := testSigner{accessKey: cred.AccessKeyID, secretKey: cred.SecretAccessKey, region: "us-east-1"}
				server := httptest.NewServer(NewServer(s, cred, "us-east-1"))
				defer server.Close()
				var points []int64
				pos := int64(0)
				for i, ch := range m.Chunks {
					pos += ch.Length
					if i == 1 || i == 2 || i == len(m.Chunks)/2 || i == len(m.Chunks)-3 {
						points = append(points, pos)
					}
				}
				archiveSize := int64(len(data))
				var n int
				for pass := 0; pass < 2; pass++ {
					before := rs.snapshot()
					for _, at := range points {
						for _, wide := range []int64{4096, 32 << 10, 224 << 10} {
							lo := max(0, at-wide/2)
							hi := min(archiveSize, lo+wide)
							req := mustSignedRequest(t, signer, http.MethodGet, server.URL+"/b/archive", nil)
							req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, hi-1))
							resp, err := server.Client().Do(req)
							mustOK(t, err)
							got, err := io.ReadAll(resp.Body)
							mustOK(t, resp.Body.Close())
							mustOK(t, err)
							if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, data[lo:hi]) {
								t.Fatalf("range response mismatch %d %d:%d", resp.StatusCode, lo, hi)
							}
							n++
						}
					}
					rs.fills.settle()
					after := rs.snapshot()
					delta := remoteStatsDelta(after, before)
					t.Logf("MA2664 holdout=%s arm=%s cache_kib=%d pass=%d gets=%d get_bytes=%d exact_reads=%d", fixture.name, os.Getenv("MA2664_ARM"), cache>>10, pass, delta.Gets, delta.GetBytes, len(points)*3)
					if pass == 0 && delta.Gets == 0 {
						t.Fatal("cold holdout fetched no remote bytes")
					}
				}
				if n != len(points)*6 {
					t.Fatal("read matrix incomplete")
				}
			})
		}
	}
}
