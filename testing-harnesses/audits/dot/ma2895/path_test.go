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

func TestMA2895AuthorityPaths(t *testing.T) {
	for _, root := range []string{"", ".", "a//b/../c", "/", "/a/b/../.", "a space", "a/"} {
		s := &Store{root: root}
		for i := range 512 {
			h := sha256.Sum256([]byte(fmt.Sprint("legacy-path-case", i)))
			ma2895PathFast.Store(false)
			a := s.authPath(h)
			ma2895PathFast.Store(true)
			b := s.authPath(h)
			if b != a {
				t.Fatalf("legacy path structural mismatch root=%q", root)
			}
		}
	}
	ma2895PathFast.Store(false)
}
func TestMA2895MixedAuthorityReads(t *testing.T) {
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
	for j, lane := range []string{"legacy", "grouped", "miss"} {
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
				for k := range 4096 {
					i := j*n + (k*61+pair*11)%n
					v, e := s.authLoad(ids[i])
					mustOK(t, e)
					if (v == nil) != (j == 2) || v != nil && v.SHA != ids[i] {
						t.Fatalf("authority lookup changed %s %d", lane, i)
					}
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2895 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
	}
	svr, signer := newTestServerAndSignerFor(t, s)
	for arm := range 2 {
		ma2895PathFast.Store(arm == 1)
		for lane := range 3 {
			for j := range 24 {
				i := lane*n + (j*53+1)%n
				req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%04d", i), nil)
				req.Header.Set("Range", "bytes=127-4222")
				signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
				r := httptest.NewRecorder()
				svr.ServeHTTP(r, req)
				if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), genRandomBytes(int64(289500+i), 8192)[127:4223]) {
					t.Fatal("signed range changed", arm, lane, i, r.Code)
				}
			}
		}
	}
	t.Logf("MA2895 exact signed=144 native authority lanes=legacy,grouped,miss")
}
