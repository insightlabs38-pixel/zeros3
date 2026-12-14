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

func ma2896Body(i int) []byte {
	var p [256]byte
	binary.LittleEndian.PutUint64(p[:8], uint64(i))
	for j := 8; j < len(p); j++ {
		p[j] = byte((j*29 + i*37) & 255)
	}
	return p[:]
}
func TestMA2896NativeRepeatedGroupHistory(t *testing.T) {
	const keys = 64
	const generations = 384
	parent, e := os.MkdirTemp(filepath.Join("..", "tmp"), "older-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(parent)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(parent, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	root := filepath.Join(parent, "seed")
	st, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, st.CreateBucket("audit"))
	ids := make([][32]byte, keys)
	records := make([]authRecord, keys)
	for i := range keys {
		key := fmt.Sprintf("k/%04d", i)
		body := ma2896Body(i)
		ids[i] = sha256.Sum256(body)
		_, e := st.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		r, _, e := st.HeadObject("audit", key)
		mustOK(t, e)
		m, e := st.readVerifiedManifest(r.manifestUUID, r.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		records[i] = authRecord{SHA: ids[i], Size: m.TotalLength, Form: authFormPin, Pieces: pieces}
	}
	for gen := 1; gen <= generations; gen++ {
		for i := range records {
			next := records[i]
			next.Gen = uint64(gen)
			mustOK(t, st.authPublish(&next))
		}
	}
	dir := st.agDir()
	mustOK(t, st.Close())
	source := hashTree(t, dir)
	z, e := openStore(root, false, nsCheckpointDefault())
	mustOK(t, e)

	idx := &z.auth.ag
	idx.mu.Lock()
	mustOK(t, z.agReloadLocked())
	if idx.decided() != keys || len(idx.groups) != 3 {
		t.Fatal("wrong native grouped shape", idx.decided(), len(idx.groups))
	}
	slots := 0
	for _, history := range idx.older {
		for i := 1; i < len(history); i++ {
			if history[i] == history[i-1] {
				t.Fatal("duplicate adjacent group sequence")
			}
		}
		slots += len(history)
	}
	for _, k := range ids {
		l, ok := idx.get(k)
		if !ok || l.kind != agRecordFrame {
			t.Fatal("live authority record lost")
		}
	}
	idx.mu.Unlock()
	if slots != 192 {
		t.Fatal("wrong distinct old group memberships", slots)
	}
	t.Logf("MA2896 exact older memberships=%d ext4=%x", slots, fs.Type)
	mustOK(t, z.Close())
	if got := hashTree(t, dir); got != source {
		t.Fatal("read-only compare changed groups", got)
	}
	for i := range 1 {
		dst := filepath.Join(parent, fmt.Sprintf("compact-%d", i))
		mustOK(t, os.CopyFS(dst, os.DirFS(root)))
		v, e := OpenStore(dst)
		mustOK(t, e)
		mustOK(t, v.authRetireMany(ids[:16], false))
		rep, e := v.agCompact(false)
		mustOK(t, e)
		if rep.Compacted == 0 {
			t.Fatal("did not compact a native group")
		}
		svr, signer := newTestServerAndSignerFor(t, v)
		for i := range keys {
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/k/%04d", i), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			r := httptest.NewRecorder()
			svr.ServeHTTP(r, req)
			if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), ma2896Body(i)[7:71]) {
				t.Fatal("signed survivor mismatch", i, r.Code)
			}
		}
		vdir := v.agDir()
		mustOK(t, v.Close())
		h := hashTree(t, vdir)

		if h != "9ff0c22d9facd64f7dc69934937d9c9a200b403e188f8c064020f1f7f8d5f140" {
			t.Fatal("native reclaimed group bytes differ", h)
		}
		t.Logf("MA2896 exact signed=64 compacted=%d group-tree=%s", rep.Compacted, h)
	}
}
