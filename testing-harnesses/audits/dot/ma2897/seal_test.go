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
	"syscall"
	"testing"
	"time"
)

func ma2889Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2897AuthoritySeals(t *testing.T) {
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
	t.Logf("MA2897 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2889Body(i)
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
	if before != "f3231c4ce2099342304cb4d45790ab6c48718885a72dc0db8bce1bb17aa9606e" {
		t.Fatal("native group bytes changed", before)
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
	got, again := sample()
	if len(groups) < 2 || len(groups) != len(again) || len(want) != len(got) {
		t.Fatal("native seals disappear across reindex")
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal("native deciding locations changed", i)
		}
	}
	for i, g := range groups {
		if !bytes.Equal(agSealPayload(g), agSealPayload(again[i])) {
			t.Fatal("native seal payload mismatch", i)
		}
	}
	for mode := range 2 {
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
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2889Body(i)[7:71]) {
				t.Fatal("signed data changed", mode, i, dst.Code)
			}
		}
		mustOK(t, v.Close())
	}
	if got := hashTree(t, groupDir); got != before {
		t.Fatal("read-only reopen changed native group bytes", got, before)
	}
	t.Logf("MA2897 exact seal records=%d groups=%d largest=%d signed=96 tree=%s", n, len(groups), len(groups[0]), before)
}
