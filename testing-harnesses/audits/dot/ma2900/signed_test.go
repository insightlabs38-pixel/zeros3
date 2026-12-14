package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2900SignedAuthorityReads(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "auth-path-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	current, explicit := agWanted, agExplicit
	defer func() { agWanted, agExplicit = current, explicit; ma2895PathFast.Store(false) }()
	agWanted = false
	agExplicit = false
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	const n = 256
	var ids [3 * n][32]byte
	for i := range ids {
		body := genRandomBytes(int64(289500+i), 8192)
		ids[i] = sha256.Sum256(body)
		key := fmt.Sprintf("o/%04d", i)
		_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		if i >= 2*n {
			continue
		}
		if i == n {
			agWanted = true
		}
		cur, _, e := s.HeadObject("audit", key)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, s.authPublish(&authRecord{SHA: ids[i], Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: chunks}))
	}
	mustOK(t, s.Close())
	s, e = openStore(root, false, nsCheckpointDefault())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.agRefresh())
	if !s.agHasGroups() {
		t.Fatal("missing grouped route")
	}

	svr, signer := newTestServerAndSignerFor(t, s)
	const probes = 192
	for j, lane := range []string{"legacy", "grouped", "miss"} {
		requests := make([]*http.Request, probes)
		expected := make([][]byte, probes)
		at := time.Now()
		for k := range probes {
			i := j*n + (k*61+19)%n
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%04d", i), nil)
			req.Header.Set("Range", "bytes=127-4222")
			signTestRequest(t, req, signer, p, q, nil, at, nil)
			requests[k] = req
			expected[k] = genRandomBytes(int64(289500+i), 8192)[127:4223]
		}
		for k, req := range requests {
			warm := httptest.NewRecorder()
			svr.ServeHTTP(warm, req)
			if warm.Code != http.StatusPartialContent || !bytes.Equal(warm.Body.Bytes(), expected[k]) {
				t.Fatal("warm signed bytes differ", lane, k)
			}
		}
		for pair := range 7 {
			for order := range 2 {
				cand := (pair+order)%2 == 1
				arm := "stock"
				if cand {
					arm = "direct"
				}
				ma2895PathFast.Store(cand)
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				for k, req := range requests {
					r := httptest.NewRecorder()
					svr.ServeHTTP(r, req)
					if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), expected[k]) {
						t.Fatal("signed response changed", lane, arm, k, r.Code)
					}
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2900 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
	}
	t.Logf("MA2900 exact signed=%d plus warmup=%d", probes*2*7*3, probes*3)
}
