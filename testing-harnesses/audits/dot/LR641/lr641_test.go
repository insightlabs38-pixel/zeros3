package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
)

func lr641FileBlocks(t *testing.T, dir string) int64 {
	t.Helper()
	var volume syscall.Statfs_t
	if e := syscall.Statfs(dir, &volume); e != nil || volume.Type != 0xef53 {
		t.Fatalf("expected ext4 workspace %#x %v", volume.Type, e)
	}
	var bytes int64
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			bytes += allocatedBytes(p)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return bytes
}
func lr641Seed(t *testing.T, lane string) (string, map[string][]byte, map[string][]byte) {
	t.Helper()
	dir, e := os.MkdirTemp(os.Getenv("LR641_EXT4"), "rebalance-release-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), lane+"-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("pinned release family required", len(paths), e)
	}
	sizes := []int{685073, 871461, 634197, 941353, 827113}
	want := map[string][]byte{}
	oldest := map[string][]byte{}
	for _, p := range paths {
		blob, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		for off, i := 0, 0; off < len(blob); i++ {
			end := min(off+sizes[i%len(sizes)], len(blob))
			name := fmt.Sprintf("part-%03d", i)
			b := blob[off:end]
			if _, e = s.PutObject("b", name, b, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			if oldest[name] == nil {
				oldest[name] = b
			}
			want[name] = b
			off = end
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	return dir, want, oldest
}

func lr641SignedCurrent(t *testing.T, s *Store, k string, want []byte) {
	t.Helper()
	service, sig := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(service)
	defer ts.Close()
	resp := doSignedRequest(t, ts.Client(), ts.URL, sig, http.MethodGet, "/b/"+k, nil, nil)
	got, e := io.ReadAll(resp.Body)
	resp.Body.Close()
	if e != nil || resp.StatusCode != http.StatusOK || !bytes.Equal(got, want) {
		t.Fatalf("current restore mismatch status=%d bytes=%d err=%v", resp.StatusCode, len(got), e)
	}
}

func TestLR641BoundedVerifiedHotCopyAfterPromotion(t *testing.T) {
	remote := newDF22Remote(t)
	for _, lane := range []string{"curl", "nginx", "zstd"} {
		{
			caseName := lane
			t.Run(caseName, func(t *testing.T) {
				dir, want, old := lr641Seed(t, lane)
				df22Init(t, dir, remote, "price-promotion-"+caseName)
				var reads, writes atomic.Int64
				proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
					bodyObject := strings.Contains(q.URL.Path, "/packs/") || strings.Contains(q.URL.Path, "/bundles/")
					if bodyObject && q.Method == http.MethodPut && q.Body != nil {
						q.Body = &lr641CountReadCloser{q.Body, &writes}
					}
					if bodyObject && q.Method == http.MethodGet {
						w = &lr641CountResponse{ResponseWriter: w, n: &reads}
					}
					df38Forward(w, q, remote.url)
				}))
				defer proxy.Close()
				df38Repoint(t, dir, proxy.URL)

				opt := rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true, Offload: true}
				first, e := tierRebalance(dir, opt)
				if e != nil || first.Offload == nil || first.Offload.Packs == 0 {
					t.Fatalf("initial historical offload %v", e)
				}
				base := lr641FileBlocks(t, dir)
				const k = "part-000"
				if bytes.Equal(want[k], old[k]) {
					t.Fatal("need distinct saved historical file bytes")
				}
				closeRemoteStore(dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				var rs *remoteStore
				hs := historyFor(t, s, "b", k)
				if len(hs) < 3 {
					t.Fatal("need three actual historical versions", len(hs))
				}
				startReads, startWrites := reads.Load(), writes.Load()
				_, promoted, err := s.RestoreObjectVersion("b", k, hs[0].versionID)
				if err != nil {
					t.Fatal(err)
				}
				beforeCopyReads := reads.Load()
				beforeCopyWrites := writes.Load()
				if len(promoted.Chunks) == 0 || len(old[k]) > 1<<20 {
					t.Fatal("bounded normal promoted object expected")
				}
				writer, err := s.newPackBuilder(tierHot, nil, len(promoted.Chunks))
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Abort()
				digests := map[[32]byte]bool{}
				var copied int64
				for _, x := range promoted.Chunks {
					sum, err := decodeHexSHA256(x.SHA256)
					if err != nil {
						t.Fatal(err)
					}
					if digests[sum] {
						continue
					}
					digests[sum] = true
					plain, err := s.casRead(sum)
					if err != nil || sha256.Sum256(plain) != sum {
						t.Fatalf("existing verified cold body: %v", err)
					}
					copied += int64(len(plain))
					if copied > 1<<20 {
						t.Fatal("copy budget exceeded")
					}
					writer.Add(sum, plain)
				}
				staged, entries, err := writer.Finish()
				if err != nil {
					t.Fatal(err)
				}
				if _, err = s.publishPack(tierHot, staged, entries); err != nil {
					t.Fatal(err)
				}
				maintRead, maintWrite := reads.Load()-beforeCopyReads, writes.Load()-beforeCopyWrites
				if writes.Load() != startWrites || beforeCopyReads != startReads {
					t.Fatal("metadata promotion or verified copy did unexpected remote writes/reads")
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				afterLocal := lr641FileBlocks(t, dir)
				closeRemoteStore(dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				rs, e = remoteStoreFor(dir)
				if e != nil {
					t.Fatal(e)
				}
				a := rs.snapshot()
				lr641SignedCurrent(t, s, k, old[k])
				z := rs.snapshot()
				if z.GetBytes != a.GetBytes || z.Gets != a.Gets {
					t.Fatal("reopened store did not prefer the verified hot body")
				}
				rr, e := s.reachabilityScan(true, nil)
				if e != nil || !rr.OK() {
					t.Fatalf("post-promotion live data %v", e)
				}
				t.Logf("LR641 row %s logical=%d copied_unique_bytes=%d local_added=%d remote_read=%d remote_write=%d subsequent_remote_gets=%d exact=true", caseName, len(old[k]), copied, afterLocal-base, maintRead, maintWrite, z.Gets-a.Gets)
			})
		}
	}
}

type lr641CountReadCloser struct {
	io.ReadCloser
	n *atomic.Int64
}

func (c *lr641CountReadCloser) Read(b []byte) (int, error) {
	n, e := c.ReadCloser.Read(b)
	c.n.Add(int64(n))
	return n, e
}

type lr641CountResponse struct {
	http.ResponseWriter
	n    *atomic.Int64
	code int
}

func (c *lr641CountResponse) WriteHeader(code int) { c.code = code; c.ResponseWriter.WriteHeader(code) }
func (c *lr641CountResponse) Write(b []byte) (int, error) {
	n, e := c.ResponseWriter.Write(b)
	if c.code == http.StatusOK || c.code == http.StatusPartialContent {
		c.n.Add(int64(n))
	}
	return n, e
}
