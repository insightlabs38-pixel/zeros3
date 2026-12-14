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

func ma2927Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for j := 8; j < len(b); j++ {
		b[j] = byte((i*41 + j*3) & 255)
	}
	return b[:]
}
func ma2927Descriptors(t *testing.T, dir string) int {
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
func TestMA2927GroupedClose(t *testing.T) {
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
	owner, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, owner.CreateBucket("audit"))
	for i := range n {
		b := ma2927Body(i)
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
	if got := ma2927Descriptors(t, gd); got != n {
		t.Fatal("writer fd inventory wrong", got)
	}
	mustOK(t, owner.Close())
	if got := ma2927Descriptors(t, gd); got != 0 {
		t.Fatal("fixed writer did not close handles", got)
	}
	signed := 0
	tree := hashTree(t, gd)
	exact := func(p *Store, i int) {
		svr, signer := newTestServerAndSignerFor(t, p)
		req, q, r := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
		req.Header.Set("Range", "bytes=7-70")
		signTestRequest(t, req, signer, q, r, nil, time.Now(), nil)
		out := httptest.NewRecorder()
		svr.ServeHTTP(out, req)
		if out.Code != http.StatusPartialContent || !bytes.Equal(out.Body.Bytes(), ma2927Body(i)[7:71]) {
			t.Fatal("reopened bytes changed", i)
		}
		signed++
	}
	retained := make([]*Store, 0, 3)
	for round := range 3 {
		p, e := openStore(dir, false, nsCheckpointDefault())
		mustOK(t, e)
		mustOK(t, p.agRefresh())
		retained = append(retained, p)
		if got := ma2927Descriptors(t, gd); got != n {
			t.Fatal("open slope changed", round, got)
		}
		for j := range 24 {
			exact(p, (j*67+round*127)%n)
		}
		mustOK(t, p.Close())
		if got := ma2927Descriptors(t, gd); got != 0 {
			t.Fatal("closed handle remained", round, got)
		}
	}
	runtime.KeepAlive(retained)
	first, e := openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	mustOK(t, first.agRefresh())
	second, e := openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	mustOK(t, second.agRefresh())
	if got := ma2927Descriptors(t, gd); got != 2*n {
		t.Fatal("wanted two independent readers", got)
	}
	mustOK(t, first.Close())
	if got := ma2927Descriptors(t, gd); got != n {
		t.Fatal("close affected independent reader", got)
	}
	for j := range 16 {
		exact(second, (j*31+3)%n)
	}
	mustOK(t, second.Close())
	if got := ma2927Descriptors(t, gd); got != 0 {
		t.Fatal("peer leaked authority handles", got)
	}

	p, e := openStore(dir, false, nsCheckpointDefault())
	mustOK(t, e)
	mustOK(t, p.agRefresh())
	key := sha256.Sum256(ma2927Body(129))
	var wg sync.WaitGroup
	start := make(chan struct{})
	var ready sync.WaitGroup
	ready.Add(4)
	unexpected := make(chan error, 4)
	for range 4 {
		wg.Go(func() {
			rec, e := p.authLoad(key)
			ready.Done()
			if e != nil || rec == nil || rec.Gen != 1 {
				unexpected <- fmt.Errorf("initial reader not live: %v %v", rec, e)
				return
			}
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
	ready.Wait()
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
	if ma2927Descriptors(t, gd) != 0 || hashTree(t, gd) != tree {
		t.Fatal("close changed group files or reopened descriptors")
	}
	t.Logf("MA2927 exact signed=%d groups=%d no-retained-handles current-peer=unaffected tree=%s", signed, n, tree)
}
