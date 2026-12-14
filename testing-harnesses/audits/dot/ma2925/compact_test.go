package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func ma2925Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for j := 8; j < len(b); j++ {
		b[j] = byte((i*41 + j*3) & 255)
	}
	return b[:]
}
func ma2925Descriptors(t *testing.T, dir string) int {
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
func TestMA2925GroupedClose(t *testing.T) {
	const n = 256
	b9Grouped(t, 64)
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "close-fds-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	var rlimit syscall.Rlimit
	mustOK(t, syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rlimit))
	files, e := os.ReadDir("/proc/self/fd")
	mustOK(t, e)
	if rlimit.Cur < uint64(n*4+len(files)+256) {
		t.Skip("insufficient headroom for safe descriptor count")
	}
	ma2925FixClose.Store(true)
	defer ma2925FixClose.Store(false)
	owner, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, owner.CreateBucket("audit"))
	for i := range n {
		b := ma2925Body(i)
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
	if got := ma2925Descriptors(t, gd); got != n {
		t.Fatal("writer fd inventory wrong", got)
	}
	mustOK(t, owner.Close())
	if got := ma2925Descriptors(t, gd); got != 0 {
		t.Fatal("fixed writer did not close handles", got)
	}
	signed := 0
	tree := hashTree(t, gd)
	for _, fixed := range []bool{false, true} {
		ma2925FixClose.Store(fixed)
		open := make([]*Store, 0, 3)
		for round := range 3 {
			p, e := openStore(dir, false, nsCheckpointDefault())
			mustOK(t, e)
			mustOK(t, p.agRefresh())
			open = append(open, p)
			expected := n
			if !fixed {
				expected = (round + 1) * n
			}
			if got := ma2925Descriptors(t, gd); got != expected {
				t.Fatal("open slope drift", fixed, got, expected)
			}
			svr, signer := newTestServerAndSignerFor(t, p)
			for j := range 24 {
				i := (j*67 + round*127) % n
				req, q, r := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
				req.Header.Set("Range", "bytes=7-70")
				signTestRequest(t, req, signer, q, r, nil, time.Now(), nil)
				out := httptest.NewRecorder()
				svr.ServeHTTP(out, req)
				if out.Code != http.StatusPartialContent || !bytes.Equal(out.Body.Bytes(), ma2925Body(i)[7:71]) {
					t.Fatal("reopened bytes changed", fixed, round, i)
				}
				signed++
			}
			mustOK(t, p.Close())
			after := ma2925Descriptors(t, gd)
			if (!fixed && after != expected) || (fixed && after != 0) {
				t.Fatal("descriptor close test not discriminating", fixed, round, expected, after)
			}
			t.Logf("MA2925 fixed=%t round=%d open=%d retained-after-close=%d", fixed, round, expected, after)
		}
		// Clean up held stock Store objects after recording their deterministic behavior.
		if !fixed {
			for _, p := range open {
				p.auth.ag.mu.Lock()
				p.auth.ag.reset()
				p.auth.ag.mu.Unlock()
			}
		}
		runtime.KeepAlive(open)
	}
	ma2925FixClose.Store(true)
	p, e := openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	mustOK(t, p.agRefresh())
	key := sha256.Sum256(ma2925Body(129))
	var wg sync.WaitGroup
	start := make(chan struct{})
	unexpected := make(chan error, 4)
	for range 4 {
		wg.Go(func() {
			<-start
			for range 128 {
				rec, e := p.authLoad(key)
				if e != nil && errors.Is(e, errStoreClosed) {
					return
				}
				if e != nil {
					unexpected <- e
					return
				}
				if rec == nil || rec.Gen != 1 {
					unexpected <- fmt.Errorf("invalid record during close: %v", rec)
					return
				}
			}
		})
	}
	close(start)
	mustOK(t, p.Close())
	wg.Wait()
	close(unexpected)
	for e := range unexpected {
		t.Fatal(e)
	}
	if err := p.agRefresh(); !errors.Is(err, errStoreClosed) {
		t.Fatal("closed object refreshed its index", err)
	}
	if ma2925Descriptors(t, gd) != 0 || hashTree(t, gd) != tree {
		t.Fatal("close changed group files or reopened descriptors")
	}
	t.Logf("MA2925 complete exact signed=%d groups=%d closed-reader=deterministic tree=%s", signed, n, tree)
}
