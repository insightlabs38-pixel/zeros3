package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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

func ma2885Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2885AuthoritySeals(t *testing.T) {
	const n = 24000
	if !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("expected native grouping defaults", agWanted, agTargetBytes)
	}
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "authority-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("ext4 fixture required, magic=%x", fs.Type)
	}
	t.Logf("MA2885 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2885Body(i)
		ids[i] = sha256.Sum256(body)
		key := fmt.Sprintf("o/%07d", i)
		_, e := live.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := live.HeadObject("audit", key)
		mustOK(t, e)
		m, e := live.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, live.authPublish(&authRecord{SHA: ids[i], Size: m.TotalLength, Gen: 1, Form: authFormPin, Pieces: chunks}))
	}
	groupDir := live.agDir()
	mustOK(t, live.Close())
	s, e := openStore(root, false, nsCheckpointDefault())
	mustOK(t, e)
	defer s.Close()
	before := hashTree(t, groupDir)
	ma2885PreserveGroups(t, groupDir, before)
	if os.Getenv("MA2885_SEED_ONLY") == "1" {
		return
	}
	sample := func() ([]agLoc, [][]agEnt) {
		a := &s.auth.ag
		a.mu.Lock()
		defer a.mu.Unlock()
		mustOK(t, s.agReloadLocked())
		if a.decided() != n {
			t.Fatal("lost grouped records", a.decided())
		}
		w := make([]agLoc, n)
		var sealed [][]agEnt
		for j, k := range ids {
			l, ok := a.get(k)
			if !ok {
				t.Fatal("record lost", j)
			}
			w[j] = l
		}
		for i := uint64(1); i <= a.last; i++ {
			g := a.groups[i]
			if g == nil || !g.sealed {
				continue
			}
			e, _, ok := agReadSeal(g.f, g.seq, g.size)
			if !ok {
				t.Fatal("native seal unreadable")
			}
			sealed = append(sealed, e)
		}
		return w, sealed
	}
	want, groups := sample()
	if len(groups) < 2 {
		t.Fatal("too few sealed groups", len(groups))
	}
	var underlying []agEnt
	for _, g := range groups {
		if len(g) > len(underlying) {
			underlying = g
		}
	}
	ma2885Arm.Store(0)
	payload := agSealPayload(underlying)
	ma2885Arm.Store(3)
	b, more := sample()
	if len(more) != len(groups) {
		t.Fatal("changed sealed group count")
	}
	for i := range want {
		if b[i] != want[i] {
			t.Fatal("wrong native authority record location", i)
		}
	}
	if !bytes.Equal(payload, agSealPayload(underlying)) {
		t.Fatal("seal payload changed")
	}
	for _, mode := range []string{"seal-write", "group-reload"} {
		for pair := range 7 {
			for order := range 2 {
				candidate := (pair+order)%2 == 1
				flag := uint32(0)
				arm := "stock"
				if candidate {
					arm = "reserve"
					if mode == "seal-write" {
						flag = 2
					} else {
						flag = 1
					}
				}
				ma2885Arm.Store(flag)
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				if mode == "seal-write" {
					for range 96 {
						if !bytes.Equal(payload, agSealPayload(underlying)) {
							t.Fatal("seal payload changed")
						}
					}
				} else {
					for range 8 {
						g := &s.auth.ag
						g.mu.Lock()
						e := s.agReloadLocked()
						count := g.decided()
						g.mu.Unlock()
						mustOK(t, e)
						if count != n {
							t.Fatal("reload lost records", count)
						}
					}
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2885 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", mode, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
	}
	for _, mode := range []uint32{0, 3} {
		ma2885Arm.Store(mode)
		v, e := openStore(root, false, nsCheckpointDefault())
		mustOK(t, e)
		srv, signer := newTestServerAndSignerFor(t, v)
		for j := range 48 {
			i := (j*499 + 53) % n
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			dst := httptest.NewRecorder()
			srv.ServeHTTP(dst, req)
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2885Body(i)[7:71]) {
				t.Fatal("signed data changed", mode, i, dst.Code)
			}
		}
		mustOK(t, v.Close())
	}
	ma2885Arm.Store(0)
	if got := hashTree(t, groupDir); got != before {
		t.Fatal("read-only reopen changed native group bytes", got, before)
	}
	t.Logf("MA2885 exact seal records=%d groups=%d largest=%d signed=96 tree=%s", n, len(groups), len(underlying), before)
}

func ma2885PreserveGroups(t *testing.T, src, hash string) {
	t.Helper()
	parent := filepath.Join("..", "tmp")
	dest := filepath.Join(parent, "native-authority-groups")
	if _, e := os.Stat(dest); e == nil {
		if hashTree(t, dest) != hash {
			t.Fatal("divergent existing diagnostic group fixture")
		}
		return
	} else if !os.IsNotExist(e) {
		mustOK(t, e)
	}
	tmp, e := os.MkdirTemp(parent, "native-groups-staging.")
	mustOK(t, e)
	defer os.RemoveAll(tmp)
	ls, e := os.ReadDir(src)
	mustOK(t, e)
	for _, f := range ls {
		if f.IsDir() {
			t.Fatal("unexpected directory in isolated fixture")
		}
		b, e := os.ReadFile(filepath.Join(src, f.Name()))
		mustOK(t, e)
		mustOK(t, os.WriteFile(filepath.Join(tmp, f.Name()), b, 0600))
	}
	if hashTree(t, tmp) != hash {
		t.Fatal("copied diagnostic group bytes differ")
	}
	mustOK(t, os.Rename(tmp, dest))
	t.Logf("MA2885 preserved exact native group fixture=%s", hash)
}
