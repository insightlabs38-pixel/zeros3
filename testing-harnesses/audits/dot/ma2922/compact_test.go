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
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma2922Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for j := 8; j < len(b); j++ {
		b[j] = byte((i*41 + j*3) & 255)
	}
	return b[:]
}
func ma2922Descriptors(t *testing.T, dir string) int {
	files, e := os.ReadDir("/proc/self/fd")
	mustOK(t, e)
	dir, e = filepath.Abs(dir)
	mustOK(t, e)
	count := 0
	for _, f := range files {
		link, e := os.Readlink(filepath.Join("/proc/self/fd", f.Name()))
		if os.IsNotExist(e) {
			continue
		}
		mustOK(t, e)
		if strings.HasPrefix(link, dir+string(filepath.Separator)) && strings.HasSuffix(link, agSuffix) {
			count++
		}
	}
	return count
}
func TestMA2922AuthorityDescriptorScale(t *testing.T) {
	const n = 1024
	// Force one true record/group without allocating a gigabyte of data.
	b9Grouped(t, 64)
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "descriptor-slope-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	var limit syscall.Rlimit
	mustOK(t, syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit))
	current, e := os.ReadDir("/proc/self/fd")
	mustOK(t, e)
	if limit.Cur < uint64(2*n+len(current)+256) {
		t.Skipf("current descriptor headroom too small for this test: %d", limit.Cur)
	}
	owner, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, owner.CreateBucket("audit"))
	for i := range n {
		b := ma2922Body(i)
		key := fmt.Sprintf("o/%07d", i)
		_, e := owner.PutObject("audit", key, b, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := owner.HeadObject("audit", key)
		mustOK(t, e)
		m, e := owner.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, owner.authPublish(&authRecord{SHA: sha256.Sum256(b), Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: chunks}))
	}
	gd := owner.agDir()
	mustOK(t, owner.Close())
	if ma2922Descriptors(t, gd) != 0 {
		t.Fatal("writer leaked authority handles")
	}
	tree := hashTree(t, gd)
	readers := 4
	if limit.Cur < uint64(readers*n+len(current)+256) {
		readers = 2
	}
	var open []*Store
	var signed int
	for j := range readers {
		s, e := openStore(dir, false, nsCheckpointDefault())
		mustOK(t, e)
		open = append(open, s)
		mustOK(t, s.agRefresh())
		if len(s.auth.ag.groups) != n {
			t.Fatal("group count not representative", len(s.auth.ag.groups))
		}
		got := ma2922Descriptors(t, gd)
		expected := (j + 1) * n
		if got != expected {
			t.Fatal("different descriptor slope", j, got, expected)
		}
		t.Logf("MA2922 readers=%d native-groups=%d authority-fds=%d soft-limit=%d", j+1, n, got, limit.Cur)
		svr, signer := newTestServerAndSignerFor(t, s)
		for i := range 48 {
			k := (i*331 + j*101 + 19) % n
			req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", k), nil)
			req.Header.Set("Range", "bytes=7-70")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			rw := httptest.NewRecorder()
			svr.ServeHTTP(rw, req)
			if rw.Code != http.StatusPartialContent || !bytes.Equal(rw.Body.Bytes(), ma2922Body(k)[7:71]) {
				t.Fatal("signed descriptor-cohort changed", j, i, rw.Code)
			}
			signed++
		}
	}
	for i, p := range open {
		mustOK(t, p.Close())
		if got := ma2922Descriptors(t, gd); got != (readers-i-1)*n {
			t.Fatal("did not release group descriptors", i, got)
		}
	}
	if hashTree(t, gd) != tree {
		t.Fatal("readers changed grouped files")
	}
	t.Logf("MA2922 exact signed=%d opens=%d closure=all tree=%s", signed, readers, tree)
}
