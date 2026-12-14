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

func TestMA2940NativeCopyRestore(t *testing.T) {
	tmp, e := os.MkdirTemp(filepath.Join("..", "tmp"), "auth-copy-sealed-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(tmp)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(tmp, &fs))
	if fs.Type != 0xef53 || !agWanted {
		t.Fatal("needs native ext4 authority groups")
	}
	body := func(i int) []byte { return genRandomBytes(int64(293700+i), 1024) }
	key := func(i int) string { return fmt.Sprintf("object/%07d", i) }
	total := 0
	for _, n := range []int{256, 8192} {
		func() {
			s, e := OpenStore(filepath.Join(tmp, fmt.Sprint(n)))
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("audit"))
			mans := make([]manifestV1, n)
			for i := range n {
				b := body(i)
				_, e := s.PutObject("audit", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				cur, _, e := s.HeadObject("audit", key(i))
				mustOK(t, e)
				m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
				mustOK(t, e)
				mans[i] = m
				if i%8 != 7 {
					p, e := chunkPieces(m)
					mustOK(t, e)
					mustOK(t, s.authPublish(&authRecord{SHA: sha256.Sum256(b), Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: p}))
				}
				if i%512 == 511 {
					s.sealSegments()
				}
			}
			history := make([]string, 6)
			for i := range history {
				_, e := s.PutObject("audit", key(i), body(n+i), "application/octet-stream", nil)
				mustOK(t, e)
				s.mu.Lock()
				list, e := s.histFind("audit", key(i))
				s.mu.Unlock()
				mustOK(t, e)
				if len(list) != 1 {
					t.Fatal("expected one true overwritten history row", i, len(list))
				}
				history[i] = list[0].versionID
			}
			s.sealSegments()
			tree := hashTree(t, filepath.Join(s.root, "bodies", "groups"))
			for p := range 2 {
				for q := range 1 {
					mode := (p + q) % 2
					label := "sealed"
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					for j := range 96 {
						i := 32 + (j*97+3)%(n-32)
						got, e := s.authAvailable(mans[i])
						mustOK(t, e)
						if got != (i%8 != 7) {
							t.Fatal("changed authority fallback", i, got)
						}
					}
					pc, pw := df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&z)
					t.Logf("MA2940 files=%d lane=closure pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", n, p, label, pc.Nanoseconds(), pw.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)

					targets := make([]string, 16)
					sources := make([]int, len(targets))
					for j := range targets {
						targets[j] = fmt.Sprintf("copied/%03d/%d/%02d", p, mode, j)
						sources[j] = 64 + (j*71+7)%(n-64)
					}
					runtime.GC()
					runtime.ReadMemStats(&a)
					c, w = df72CPU(), time.Now()
					for j, dst := range targets {
						i := sources[j]
						_, m, e := s.CopyObject(CopyObjectRequest{SrcBucket: "audit", SrcKey: key(i), DstBucket: "audit", DstKey: dst})
						mustOK(t, e)
						if m.ObjectSHA256 != mans[i].ObjectSHA256 || m.TotalLength != mans[i].TotalLength {
							t.Fatal("copy identity changed", i)
						}
					}
					for j, version := range history {
						_, m, e := s.RestoreObjectVersion("audit", key(j), version)
						mustOK(t, e)
						if m.ObjectSHA256 != mans[j].ObjectSHA256 || m.TotalLength != mans[j].TotalLength {
							t.Fatal("restore identity changed", j)
						}
					}
					pc, pw = df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&z)
					t.Logf("MA2940 files=%d lane=copy-restore pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", n, p, label, pc.Nanoseconds(), pw.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
					if p == 0 {
						svr, signer := newTestServerAndSignerFor(t, s)
						for j, path := range append(targets, key(0), key(1), key(2), key(3), key(4), key(5)) {
							i := j - len(targets)
							if j < len(targets) {
								i = sources[j]
							}
							r, path, q := mustAuthTestRequest("GET", "/audit/"+path, nil)
							r.Header.Set("Range", "bytes=3-514")
							signTestRequest(t, r, signer, path, q, nil, time.Now(), nil)
							dst := httptest.NewRecorder()
							svr.ServeHTTP(dst, r)
							if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), body(i)[3:515]) {
								t.Fatal("changed signed copy or restore", n, j, dst.Code)
							}
							total++
						}
					}
				}
			}
			if tree != hashTree(t, filepath.Join(s.root, "bodies", "groups")) {
				t.Fatal("copy or restore rewrote shared authority files")
			}
		}()
	}
	t.Logf("MA2940 complete signed=%d", total)
}

func TestMA2940DeltaCopyRestore(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "auth-copy-chain-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 || !agWanted {
		t.Fatal("needs native ext4 grouping")
	}
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	base := genRandomBytes(294000, 120000)
	last := base
	for j := range 3 {
		next := bytes.Clone(last)
		next[65531+j*187] ^= byte(21 + j)
		df82Delta(t, s, last, next)
		last = next
	}
	_, e = s.PutObject("audit", "history", last, "application/octet-stream", nil)
	mustOK(t, e)
	old, _, e := s.HeadObject("audit", "history")
	mustOK(t, e)
	man, e := s.readVerifiedManifest(old.manifestUUID, old.manifestSHA256)
	mustOK(t, e)
	_, e = s.PutObject("audit", "history", genRandomBytes(294009, 120000), "application/octet-stream", nil)
	mustOK(t, e)
	s.mu.Lock()
	rows, e := s.histFind("audit", "history")
	s.mu.Unlock()
	mustOK(t, e)
	if len(rows) != 1 {
		t.Fatal("fixture expected an actual version archive", len(rows))
	}
	s.sealSegments()
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	r, e := s.authLoad(sha256.Sum256(last))
	mustOK(t, e)
	if r == nil || r.Form != authFormDelta || r.Depth != 3 {
		t.Fatal("fixture did not retain a real three-deep delta", r)
	}
	ok, e := s.authAvailable(man)
	mustOK(t, e)
	if !ok {
		t.Fatal("historical delta was not handled")
	}
	errCh := make(chan error, 1)
	go func() {
		for i := range 96 {
			b := genRandomBytes(294010+int64(i), 128)
			p, e := s.casWrite(b)
			if e == nil {
				e = s.authPublish(&authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: []authPiece{{SHA: p, Len: int64(len(b))}}})
			}
			if e != nil {
				errCh <- e
				return
			}
		}
		errCh <- nil
	}()
	rejoined := false
	defer func() {
		if !rejoined {
			<-errCh
		}
	}()
	for j := range 12 {
		_, rest, e := s.RestoreObjectVersion("audit", "history", rows[0].versionID)
		mustOK(t, e)
		_, copied, e := s.CopyObject(CopyObjectRequest{SrcBucket: "audit", SrcKey: "history", DstBucket: "audit", DstKey: fmt.Sprintf("delta/%03d", j)})
		mustOK(t, e)
		if copied.ObjectSHA256 != man.ObjectSHA256 || rest.ObjectSHA256 != man.ObjectSHA256 {
			t.Fatal("native delta identity changed", j)
		}
	}
	e = <-errCh
	rejoined = true
	mustOK(t, e)
	v, e := openStore(root, false, nsCheckpointDefault())
	mustOK(t, e)
	defer v.Close()
	srv, signer := newTestServerAndSignerFor(t, v)
	authBefore := v.auth.rangeReads.Load()
	for j := range 24 {
		name := fmt.Sprintf("delta/%03d", j%12)
		start := 65000 + j*17
		r, p, q := mustAuthTestRequest("GET", "/audit/"+name, nil)
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, start+511))
		signTestRequest(t, r, signer, p, q, nil, time.Now(), nil)
		dst := httptest.NewRecorder()
		srv.ServeHTTP(dst, r)
		if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), last[start:start+512]) {
			t.Fatal("bad signed delta copy", j, dst.Code)
		}
	}
	if v.auth.rangeReads.Load()-authBefore != 24 {
		t.Fatal("signed holdout did not route through authority")
	}
	t.Log("MA2940 delta exact signed=24 depth=3 unrelated-publications=96")
}
