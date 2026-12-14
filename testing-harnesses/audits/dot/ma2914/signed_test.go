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

type ma2914Object struct {
	key  string
	body []byte
}

func TestMA2914SignedRefresh(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "signed-refresh-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	old, explicit := agWanted, agExplicit
	agWanted, agExplicit = true, true
	defer func() { agWanted, agExplicit = old, explicit; ma2914Mode.Store(0) }()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	lanes := []struct {
		name    string
		n, size int
		pinned  bool
	}{
		{"one", 64, 8192, true}, {"wide", 3, 3 << 20, true}, {"control", 16, 8192, false},
	}
	league := make([][]ma2914Object, len(lanes))
	for i, l := range lanes {
		for j := range l.n {
			key := fmt.Sprintf("%s-%03d", l.name, j)
			body := genRandomBytes(int64(2904000+i*100+j), l.size)
			league[i] = append(league[i], ma2914Object{key, body})
			_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
			mustOK(t, e)
			if !l.pinned {
				continue
			}
			cur, _, e := s.HeadObject("audit", key)
			mustOK(t, e)
			m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
			mustOK(t, e)
			chunks, e := chunkPieces(m)
			mustOK(t, e)
			if (i == 0 && len(chunks) != 1) || (i == 1 && len(chunks) < 8) {
				t.Fatal("wrong natural pin width", key, len(chunks))
			}
			if i == 1 {
				t.Logf("MA2914 fixture key=%s natural-pieces=%d", key, len(chunks))
			}
			mustOK(t, s.authPublish(&authRecord{SHA: sha256.Sum256(body), Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: chunks}))
		}
	}
	mustOK(t, s.Close())
	s, e = openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.agRefresh())
	if !s.agHasGroups() {
		t.Fatal("missing native grouped records")
	}
	s.auth.ag.mu.RLock()
	g := s.auth.ag.groups[s.auth.ag.last]
	active := g != nil && !g.sealed
	s.auth.ag.mu.RUnlock()
	if !active {
		t.Fatal("active grouped file required")
	}
	svr, signer := newTestServerAndSignerFor(t, s)
	const n = 512
	for i, l := range lanes {
		reqs := make([]*http.Request, n)
		expected := make([][]byte, n)
		for j := range n {
			x := league[i][(j*19+2)%len(league[i])]
			pos := (j*12347 + 119) % (len(x.body) - 4096)
			r, p, q := mustAuthTestRequest("GET", "/audit/"+x.key, nil)
			r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", pos, pos+4095))
			signTestRequest(t, r, signer, p, q, nil, time.Now(), nil)
			reqs[j], expected[j] = r, x.body[pos:pos+4096]
		}
		replay := func() {
			for j, r := range reqs {
				w := httptest.NewRecorder()
				svr.ServeHTTP(w, r)
				if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), expected[j]) {
					t.Fatalf("wrong signed bytes: %s %d %d", l.name, j, w.Code)
				}
			}
		}
		replay()
		var count uint64
		for pair := range 7 {
			for order := range 3 {
				mode := uint32((pair + order) % 3)
				arm := []string{"stock", "controlconn", "fd"}[mode]
				ma2914Mode.Store(mode)
				runtime.GC()
				ma2914Stats.Store(0)
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				replay()
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				got := ma2914Stats.Load()
				if pair == 0 && order == 0 {
					count = got
				}
				if got != count || (l.pinned && got < n) {
					t.Fatal("active refresh stat not exercised consistently", l.name, count, got)
				}
				t.Logf("MA2914 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d fstats=%d", l.name, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, got)
			}
		}
		ma2914Mode.Store(0)
	}
	t.Logf("MA2914 complete signed=%d exact plus warmup", n*3*7*len(lanes))
}
