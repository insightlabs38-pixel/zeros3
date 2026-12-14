package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func ma2908Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2908FullyLiveGroups(t *testing.T) {
	const n = 24000
	if !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("require default grouped threshold")
	}
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "spotless-clean-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required", fs.Type)
	}
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2908Body(i)
		ids[i] = sha256.Sum256(body)
		key := fmt.Sprintf("o/%07d", i)
		_, e := s.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := s.HeadObject("audit", key)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, s.authPublish(&authRecord{SHA: ids[i], Size: m.TotalLength, Gen: 1, Form: authFormPin, Pieces: chunks}))
	}
	dir := s.agDir()
	seed := hashTree(t, dir)
	blocks := ma2908Allocated(t, dir)
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.agRefresh())
	var checks int
	check := func(pass int, retired bool) {
		svr, signer := newTestServerAndSignerFor(t, s)
		for j := range 24 {
			i := (j*499 + pass*641 + 53) % n
			if retired {
				i = i / 10 * 10
			}
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			out := httptest.NewRecorder()
			svr.ServeHTTP(out, req)
			if out.Code != http.StatusPartialContent || !bytes.Equal(out.Body.Bytes(), ma2908Body(i)[7:71]) {
				t.Fatal("signed bytes differ", i, out.Code)
			}
			checks++
		}
	}
	for k := range 3 {
		rep, e := s.agCompact(false)
		mustOK(t, e)
		if rep.Compacted != 0 || rep.BytesCopied != 0 || hashTree(t, dir) != seed || ma2908Allocated(t, dir) != blocks {
			t.Fatal("idle group churn", rep)
		}
		check(k, false)
	}
	drop := make([][32]byte, 0, n*9/10)
	for i, v := range ids {
		if i%10 != 0 {
			drop = append(drop, v)
		}
	}
	mustOK(t, s.authRetireMany(drop, false))
	rep, e := s.agCompact(false)
	mustOK(t, e)
	if rep.Compacted != 3 || rep.BytesCopied != 230400 || rep.BytesReclaimed != 4710511 {
		t.Fatal("true retirement did not reclaim exactly", rep)
	}
	check(3, true)
	proof, e := s.Verify(true)
	mustOK(t, e)
	if !proof.OK() {
		t.Fatal(proof.Issues)
	}
	tree := hashTree(t, dir)
	if tree != "94674e96443fb8e5030c99f395bd38e68711604b23c1285d769a7075f8566fe0" {
		t.Fatal("retirement tree changed", tree)
	}
	t.Logf("MA2908 exact signed=%d idle-copy=0 retired-compacted=%d retired-copied=%d tree=%s", checks, rep.Compacted, rep.BytesCopied, tree)
}

func ma2908Allocated(t *testing.T, dir string) int64 {
	files, e := os.ReadDir(dir)
	mustOK(t, e)
	var sum int64
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		st, e := f.Info()
		mustOK(t, e)
		sum += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return sum
}

// Distinct owner/peer file handles exercise the incremental tail path,
// including a seal after the peer indexed the formerly active group.
func TestMA2908GroupAccountingTail(t *testing.T) {
	b9Grouped(t, 4<<10)
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "accounting-tail.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	owner, e := OpenStore(dir)
	mustOK(t, e)
	defer owner.Close()
	mustOK(t, owner.CreateBucket("audit"))
	var records []authRecord
	seed := func(i int) {
		key := fmt.Sprintf("tail/%04d", i)
		body := ma2908Body(i)
		_, e := owner.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := owner.HeadObject("audit", key)
		mustOK(t, e)
		m, e := owner.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		r := authRecord{SHA: sha256.Sum256(body), Form: authFormPin, Size: m.TotalLength, Gen: 1, Pieces: pieces}
		mustOK(t, owner.authPublish(&r))
		records = append(records, r)
	}
	for i := range 25 {
		seed(i)
	}
	peer, e := openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	defer peer.Close()
	mustOK(t, peer.agRefresh())
	peer.auth.ag.mu.RLock()
	original := peer.auth.ag.groups[1]
	validActive := original != nil && !original.sealed && original.frameBytes > 0
	peer.auth.ag.mu.RUnlock()
	if !validActive {
		t.Fatal("no baseline active group")
	}
	for i := 25; i < 120; i++ {
		seed(i)
	}
	for _, r := range records[:17] {
		r.Gen++
		mustOK(t, owner.authPublish(&r))
	}
	keys := [][32]byte{records[1].SHA, records[80].SHA}
	mustOK(t, owner.authRetireMany(keys, false))
	mustOK(t, peer.agRefresh())
	type accounting struct {
		frame, live int64
		tomb, seal  bool
	}
	capture := func(x *agLog) map[uint64]accounting {
		z := make(map[uint64]accounting)
		for q, g := range x.groups {
			z[q] = accounting{g.frameBytes, g.live, g.hasTomb, g.sealed}
		}
		return z
	}
	x := &peer.auth.ag
	x.mu.Lock()
	if x.groups[1] != original || !original.sealed || len(x.groups) < 3 {
		x.mu.Unlock()
		t.Fatal("same original active group was not incrementally sealed")
	}
	incremental := capture(x)
	e = peer.agReloadLocked()
	reloaded := capture(x)
	x.mu.Unlock()
	mustOK(t, e)
	if !maps.Equal(incremental, reloaded) || incremental[1].live >= incremental[1].frame {
		t.Fatal("tail, seal or generation counters changed on full reload", incremental, reloaded)
	}
	var tombSeen bool
	for _, v := range incremental {
		tombSeen = tombSeen || v.tomb
	}
	if !tombSeen {
		t.Fatal("missing persisted tomb accounting")
	}
	t.Logf("MA2908 exact tail and full reload group counters=%d", len(reloaded))
}
