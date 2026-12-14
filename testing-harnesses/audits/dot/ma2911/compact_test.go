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
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2911Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2911NativeAuthorityCompaction(t *testing.T) {
	ma2911ExactScratch(t)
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
	t.Logf("MA2911 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2911Body(i)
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

	var drop [][32]byte
	for i, k := range ids {
		if i%10 != 0 {
			drop = append(drop, k)
		}
	}
	mustOK(t, live.authRetireMany(drop, false))
	groupDir := live.agDir()
	mustOK(t, live.Close())
	backup, e := os.MkdirTemp(filepath.Join("..", "tmp"), "ma2893-groups.")
	mustOK(t, e)
	defer os.RemoveAll(backup)
	mustOK(t, os.CopyFS(backup, os.DirFS(groupDir)))
	original := hashTree(t, groupDir)
	if backupHash := hashTree(t, backup); backupHash != original {
		t.Fatal("seed groups mismatch", backupHash, original)
	}

	mustOK(t, os.RemoveAll(groupDir))
	mustOK(t, os.CopyFS(groupDir, os.DirFS(backup)))
	if got := hashTree(t, groupDir); got != original {
		t.Fatal("native reclaim seed drifted", got)
	}
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.agRefresh())
	rep, e := s.agCompact(false)
	mustOK(t, e)
	if rep.Compacted != 3 || rep.BytesReclaimed != 4710511 || rep.BytesCopied != 230400 {
		t.Fatal("native reclaim outcome differs", rep)
	}
	v, e := s.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	svr, signer := newTestServerAndSignerFor(t, s)
	for j := range 48 {
		i := (j*499 + 53) % n
		req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
		req.Header.Set("Range", "bytes=7-70")
		signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
		dst := httptest.NewRecorder()
		svr.ServeHTTP(dst, req)
		if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2911Body(i)[7:71]) {
			t.Fatal("native signed survivor changed", i, dst.Code)
		}
	}
	mustOK(t, s.Close())
	hash := hashTree(t, groupDir)
	if hash != "94674e96443fb8e5030c99f395bd38e68711604b23c1285d769a7075f8566fe0" {
		t.Fatal("native reclaim group bytes differ", hash)
	}
	t.Logf("MA2911 exact signed=48 compacted=%d reclaimed=%d copied=%d group-tree=%s", rep.Compacted, rep.BytesReclaimed, rep.BytesCopied, hash)
}

func ma2911ExactScratch(t *testing.T) {
	const seq = 7
	scratch := make([]agEnt, 0, 512)
	for _, count := range []int{320, 31, 0, 11} {
		body := agHeader(seq)
		for i := range count {
			sha := sha256.Sum256(ma2911Body(i))
			if i%5 == 0 {
				body = append(body, agTomb(sha, 2)...)
				continue
			}
			r := authRecord{SHA: sha, Size: 128, Form: authFormPin, Gen: 1, Pieces: []authPiece{{SHA: sha, Len: 128}}}
			p, e := r.marshal()
			mustOK(t, e)
			body = append(body, agFrame(agRecordFrame, p)...)
		}
		a, aEnd, aSeal, aDamage := agScan(body, seq, agHeaderLen)
		b, bEnd, bSeal, bDamage := agScanInto(body, seq, agHeaderLen, scratch)
		if !slices.Equal(a, b) || aEnd != bEnd || aSeal != bSeal || !slices.Equal(aDamage, bDamage) || len(b) != count {
			t.Fatal("typed reuse retained previous frame rows", count)
		}
		scratch = b[:0]
	}
}
