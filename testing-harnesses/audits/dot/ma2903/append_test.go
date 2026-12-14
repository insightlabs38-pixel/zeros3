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

func TestMA2903NativeGroupAppend(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "group-frame-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	seed := filepath.Join(root, "source")
	s, e := OpenStore(seed)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	const keys = 64
	ids := make([][32]byte, keys)
	base := make([]authRecord, keys)
	for i := range keys {
		key := fmt.Sprintf("o/%05d", i)
		body := genRandomBytes(int64(290300+i), 512)
		ids[i] = sha256.Sum256(body)
		_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := s.HeadObject("audit", key)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		base[i] = authRecord{SHA: ids[i], Size: m.TotalLength, Form: authFormPin, Pieces: pieces}
	}
	mustOK(t, s.Close())
	var published, retired string
	for pair := range 7 {
		for order := range 2 {
			cand := (pair+order)%2 == 1
			ma2903Borrow.Store(cand)
			arm := "stock"
			if cand {
				arm = "borrow"
			}
			work := filepath.Join(root, fmt.Sprintf("trial-%d-%d", pair, order))
			mustOK(t, os.CopyFS(work, os.DirFS(seed)))
			v, e := OpenStore(work)
			mustOK(t, e)
			run := func(lane string, f func()) {
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				f()
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2903 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
			run("publish", func() {
				for gen := 1; gen <= 16; gen++ {
					for i := range base {
						rec := base[i]
						rec.Gen = uint64(gen)
						mustOK(t, v.authPublish(&rec))
					}
				}
			})
			h := hashTree(t, v.agDir())
			if published == "" {
				published = h
			} else if h != published {
				t.Fatal("published groups differ", h, published)
			}
			run("retire", func() { mustOK(t, v.authRetireMany(ids, false)) })
			h = hashTree(t, v.agDir())
			if retired == "" {
				retired = h
			} else if h != retired {
				t.Fatal("retirement groups differ", h, retired)
			}
			if pair == 0 {
				vv, e := v.Verify(true)
				mustOK(t, e)
				if !vv.OK() {
					t.Fatal(vv.Issues)
				}
				srv, signer := newTestServerAndSignerFor(t, v)
				for i := range keys {
					req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%05d", i), nil)
					req.Header.Set("Range", "bytes=23-318")
					signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
					r := httptest.NewRecorder()
					srv.ServeHTTP(r, req)
					if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), genRandomBytes(int64(290300+i), 512)[23:319]) {
						t.Fatal("signed fallback differs", i, cand)
					}
				}
			}
			mustOK(t, v.Close())
			mustOK(t, os.RemoveAll(work))
		}
	}
	ma2903Borrow.Store(false)
	t.Logf("MA2903 exact publish=%s retire=%s signed=128", published, retired)
}
