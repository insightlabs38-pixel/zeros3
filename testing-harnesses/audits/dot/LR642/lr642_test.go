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

func lr642FileBlocks(t *testing.T, dir string) int64 {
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
func lr642Seed(t *testing.T, lane string) (string, map[string][]byte, map[string][]byte) {
	t.Helper()
	dir, e := os.MkdirTemp(os.Getenv("LR642_EXT4"), "rebalance-release-")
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

func lr642SignedCurrent(t *testing.T, s *Store, k string, want []byte) {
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

func TestLR642HotCopyLifecycleAndOrdinaryPlacement(t *testing.T) {
	remote := newDF22Remote(t)
	for _, lane := range []string{"curl", "nginx", "zstd"} {
		{
			caseName := lane
			t.Run(caseName, func(t *testing.T) {
				dir, want, old := lr642Seed(t, lane)
				df22Init(t, dir, remote, "price-promotion-"+caseName)
				var reads, writes atomic.Int64
				proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
					bodyObject := strings.Contains(q.URL.Path, "/packs/") || strings.Contains(q.URL.Path, "/bundles/")
					if bodyObject && q.Method == http.MethodPut && q.Body != nil {
						q.Body = &lr642CountReadCloser{q.Body, &writes}
					}
					if bodyObject && q.Method == http.MethodGet {
						w = &lr642CountResponse{ResponseWriter: w, n: &reads}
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
				base := lr642FileBlocks(t, dir)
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
				afterLocal := lr642FileBlocks(t, dir)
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
				lr642SignedCurrent(t, s, k, old[k])
				z := rs.snapshot()
				if z.GetBytes != a.GetBytes || z.Gets != a.Gets {
					t.Fatal("reopened store did not prefer the verified hot body")
				}
				rr, e := s.reachabilityScan(true, nil)
				if e != nil || !rr.OK() {
					t.Fatalf("post-promotion live data %v", e)
				}
				hotMatches := 0
				for sum := range digests {
					loc, ok := s.packLookup(sum)
					if ok && loc.tier == tierHot {
						hotMatches++
					}
				}
				if hotMatches != len(digests) {
					t.Fatalf("repeat warm would need a remote copy: %d/%d hot", hotMatches, len(digests))
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				peek := opt
				peek.Apply = false
				peek.Offload = false
				plan, e := tierRebalance(dir, peek)
				if e != nil || !plan.LiveSetOK {
					t.Fatalf("post-shadow plan: %v", e)
				}
				reads0, writes0 := reads.Load(), writes.Load()
				placed, e := tierRebalance(dir, opt)
				if e != nil || !placed.LiveSetOK || placed.Offload == nil {
					t.Fatalf("ordinary placement after verified hot copy %v", e)
				}
				rebalRead, rebalWrite := reads.Load()-reads0, writes.Load()-writes0
				rebalLocal := lr642FileBlocks(t, dir)
				closeRemoteStore(dir)
				client, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				reads0 = reads.Load()
				lr642SignedCurrent(t, client, k, old[k])
				getAfter := reads.Load() - reads0
				if getAfter != 0 {
					t.Fatalf("ordinary placement lost local primary: %d remote bytes", getAfter)
				}
				if e = client.Close(); e != nil {
					t.Fatal(e)
				}
				staging, e := os.MkdirTemp(os.Getenv("LR642_EXT4"), "backup-shadow-lifecycle-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(staging)
				art, dst := filepath.Join(staging, "artifact"), filepath.Join(staging, "local")
				df38Backup(t, dir, art)
				res, e := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dst, Mode: "local"})
				if e != nil || res.RecalledPacks == 0 {
					t.Fatalf("protected artifact restore after hot copy: %+v %v", res, e)
				}
				want[k] = old[k]
				df38Read(t, dst, want)
				t.Logf("LR642 row %s hot_matches=%d hot_copy_read=%d hot_copy_write=%d extra_local_at_copy=%d ordinary_maintenance_get=%d ordinary_maintenance_put=%d ordinary_pack_writes=%d final_local=%d exact_current_get_wire=%d restored_packs=%d",
					caseName, hotMatches, maintRead, maintWrite, afterLocal-base, rebalRead, rebalWrite, placed.PacksWritten, rebalLocal, getAfter, res.RecalledPacks)
			})
		}
	}
}

type lr642CountReadCloser struct {
	io.ReadCloser
	n *atomic.Int64
}

func (c *lr642CountReadCloser) Read(b []byte) (int, error) {
	n, e := c.ReadCloser.Read(b)
	c.n.Add(int64(n))
	return n, e
}

type lr642CountResponse struct {
	http.ResponseWriter
	n    *atomic.Int64
	code int
}

func (c *lr642CountResponse) WriteHeader(code int) { c.code = code; c.ResponseWriter.WriteHeader(code) }
func (c *lr642CountResponse) Write(b []byte) (int, error) {
	n, e := c.ResponseWriter.Write(b)
	if c.code == http.StatusOK || c.code == http.StatusPartialContent {
		c.n.Add(int64(n))
	}
	return n, e
}
